//go:build windows

package transport

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/ljn7/budctl-desktop/backend/model"
	"golang.org/x/sys/windows"
)

const (
	defaultDeviceName     = "OnePlus Buds Pro 3"
	defaultDeviceAddress  = "40:72:18:BB:E4:70"
	primaryRFCOMMChannel  = 15
	fallbackRFCOMMChannel = 12
	afBTH                 = 32
	sockStream            = 1
	bthProtoRFCOMM        = 3
	solSocket             = 0xFFFF
	soRcvTimeout          = 0x1006
	sockaddrBthSize       = 30
	inputKeyboard         = 1
	inputMouse            = 0
	keyeventfKeyup        = 0x0002
	mouseeventfLeftDown   = 0x0002
	mouseeventfLeftUp     = 0x0004
	mouseeventfRightDown  = 0x0008
	mouseeventfRightUp    = 0x0010
	mouseeventfWheel      = 0x0800
	vkMediaPlayPause      = 0xB3
	vkMediaNextTrack      = 0xB0
	vkMediaPrevTrack      = 0xB1
	vkVolumeMute          = 0xAD
	wheelDelta            = 120
)

var (
	ws2_32          = windows.NewLazySystemDLL("ws2_32.dll")
	procWSAStartup  = ws2_32.NewProc("WSAStartup")
	procWSACleanup  = ws2_32.NewProc("WSACleanup")
	procSocket      = ws2_32.NewProc("socket")
	procConnect     = ws2_32.NewProc("connect")
	procSend        = ws2_32.NewProc("send")
	procRecv        = ws2_32.NewProc("recv")
	procClosesocket = ws2_32.NewProc("closesocket")
	procSetsockopt  = ws2_32.NewProc("setsockopt")

	user32        = windows.NewLazySystemDLL("user32.dll")
	procSendInput = user32.NewProc("SendInput")

	bthprops              = windows.NewLazySystemDLL("bthprops.cpl")
	procBTFindFirstDevice = bthprops.NewProc("BluetoothFindFirstDevice")
	procBTFindNextDevice  = bthprops.NewProc("BluetoothFindNextDevice")
	procBTFindDeviceClose = bthprops.NewProc("BluetoothFindDeviceClose")
)

// bluetoothDeviceSearchParams mirrors BLUETOOTH_DEVICE_SEARCH_PARAMS (40 bytes on 64-bit).
type bluetoothDeviceSearchParams struct {
	dwSize              uint32
	returnAuthenticated uint32
	returnRemembered    uint32
	returnUnknown       uint32
	returnConnected     uint32
	issueInquiry        uint32
	timeoutMultiplier   uint8
	_                   [7]byte // pad HANDLE to 8-byte boundary
	radio               uintptr // HANDLE, 0 = all radios
}

// bluetoothDeviceInfo mirrors BLUETOOTH_DEVICE_INFO (560 bytes on 64-bit).
type bluetoothDeviceInfo struct {
	dwSize        uint32
	_             [4]byte // pad BTH_ADDR (uint64) to 8-byte boundary
	address       uint64  // BTH_ADDR — MSB first
	classOfDevice uint32
	connected     uint32
	remembered    uint32
	authenticated uint32
	lastSeen      [8]uint16 // SYSTEMTIME
	lastUsed      [8]uint16 // SYSTEMTIME
	szName        [248]uint16
}

type LegacyAdapter struct {
	mu             sync.RWMutex
	sendMu         sync.Mutex
	sink           EventSink
	fd             uintptr
	wsaStarted     bool
	connected      bool
	channel        int
	deviceName     string
	deviceAddress  string
	lastBattery    model.BatteryStatus
	gestureMap     map[model.GestureType]model.GestureAction
	debugMode      bool
	seqNum         uint32
	ctx            context.Context
	cancel         context.CancelFunc
	batteryWaiters []chan model.BatteryStatus
}

type wsaData struct {
	Version      uint16
	HighVersion  uint16
	MaxSockets   uint16
	MaxUdpDg     uint16
	VendorInfo   *byte
	Description  [257]byte
	SystemStatus [129]byte
}

type inputUnion struct {
	Type    uint32
	Payload [40]byte
}

func NewLegacyAdapter(cfg model.Config) *LegacyAdapter {
	gestureMap := map[model.GestureType]model.GestureAction{
		model.GestureDoubleTap: model.ActionMediaPlayPause,
		model.GestureTripleTap: model.ActionMediaNext,
		model.GestureLongPress: model.ActionMouseClick,
	}
	for key, value := range cfg.GestureMappings {
		gestureMap[key] = value
	}
	return &LegacyAdapter{
		deviceName:    defaultDeviceName,
		deviceAddress: defaultDeviceAddress,
		gestureMap:    gestureMap,
		debugMode:     cfg.DebugMode,
		seqNum:        0x20,
	}
}

func (l *LegacyAdapter) Attach(sink EventSink) {
	l.sink = sink
}

func (l *LegacyAdapter) Start(ctx context.Context) error {
	l.ctx, l.cancel = context.WithCancel(ctx)
	return nil
}

func (l *LegacyAdapter) Stop() error {
	if l.cancel != nil {
		l.cancel()
	}
	_ = l.disconnectLocked()
	l.stopWinsock()
	return nil
}

func (l *LegacyAdapter) Connect(_ context.Context, device string, channels []int) (model.ConnectionState, error) {
	l.mu.Lock()

	if l.connected {
		state := l.connectionStateLocked("")
		l.mu.Unlock()
		return state, nil
	}
	if err := l.ensureWinsockLocked(); err != nil {
		l.mu.Unlock()
		return model.ConnectionState{}, err
	}

	deviceName, address := resolveDevice(device)
	fd, channel, err := l.connectWithFallback(address, channels)
	if err != nil {
		l.stopWinsockLocked()
		l.mu.Unlock()
		return model.ConnectionState{}, err
	}

	l.fd = fd
	l.channel = channel
	l.deviceName = deviceName
	l.deviceAddress = address
	l.connected = true
	l.setRecvTimeout(fd, 5000)
	state := l.connectionStateLocked("")
	// Release the mutex BEFORE starting readLoop and running doHandshake.
	// The device sends battery/ANC responses during handshake; readLoop must
	// be able to acquire l.mu to process them, or the socket buffer fills and
	// the protocol gets confused.
	l.mu.Unlock()

	go l.readLoop(fd)
	time.Sleep(200 * time.Millisecond)
	l.doHandshake(fd)
	// Buds often emit battery/state frames slightly after the subscribe/register
	// batch completes. A short settle period reduces immediate query timeouts.
	time.Sleep(1500 * time.Millisecond)

	return state, nil
}

func (l *LegacyAdapter) Disconnect(context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.disconnectLocked()
}

func (l *LegacyAdapter) SetANCMode(_ context.Context, mode model.ANCMode) error {
	l.mu.RLock()
	fd := l.fd
	connected := l.connected
	l.mu.RUnlock()
	if !connected {
		return errors.New("device not connected")
	}

	// Verified against physical device (btsnoop code comments were inverted):
	//   0x02 = ANC noise-cancelling ON
	//   0x01 = ANC OFF (all modes disabled)
	//   0x04 = Transparency
	var code byte
	switch mode {
	case model.ANCOn:
		code = 0x02
	case model.ANCOff:
		code = 0x01
	default: // transparency
		code = 0x04
	}

	seq := l.nextSeq()
	command := []byte{0xAA, 0x0A, 0x00, 0x00, 0x04, 0x04, seq, 0x03, 0x00, 0x01, 0x01, code}
	l.sendRaw(fd, command, fmt.Sprintf("ANC %s", mode))
	if l.sink != nil {
		l.sink.OnANCMode(mode)
	}
	return nil
}

func (l *LegacyAdapter) QueryBattery(_ context.Context) (model.BatteryStatus, error) {
	l.mu.RLock()
	fd := l.fd
	connected := l.connected
	last := l.lastBattery
	l.mu.RUnlock()
	if !connected {
		return model.BatteryStatus{}, errors.New("device not connected")
	}

	if status, err := l.queryBatteryWithPacket(fd, []byte{
		0xAA, 0x07, 0x00, 0x00, 0x06, 0x01, l.nextSeq(), 0x00, 0x00,
	}, 4*time.Second, "BATTERY QUERY"); err == nil {
		return status, nil
	}

	// Some devices stop answering battery reads unless the subscription/register
	// sequence is refreshed on the live RFCOMM socket. This mirrors the working
	// CLI pattern of handshaking before battery commands.
	l.doHandshake(fd)
	time.Sleep(1200 * time.Millisecond)
	if status, err := l.queryBatteryWithPacket(fd, []byte{
		0xAA, 0x07, 0x00, 0x00, 0x06, 0x01, l.nextSeq(), 0x00, 0x00,
	}, 5*time.Second, "BATTERY QUERY AFTER HANDSHAKE"); err == nil {
		return status, nil
	}

	// Some firmware builds respond more reliably to the fixed query sequence
	// observed in working captures / CLI experiments.
	if status, err := l.queryBatteryWithPacket(fd, []byte{
		0xAA, 0x07, 0x00, 0x00, 0x06, 0x01, 0x25, 0x00, 0x00,
	}, 5*time.Second, "BATTERY QUERY RETRY"); err == nil {
		return status, nil
	}

	// Return last known value if it is meaningful; otherwise signal failure
	// so the caller (RefreshBattery) does not push zeros to the frontend.
	if last.Left > 0 || last.Right > 0 || last.Case > 0 {
		return last, nil
	}
	if status, err := l.queryBatteryViaCLI(); err == nil {
		l.mu.Lock()
		l.lastBattery = status
		l.mu.Unlock()
		if l.sink != nil {
			l.sink.OnBattery(status)
			l.sink.OnLog(legacyLogEntry("system", "", "Battery recovered via CLI fallback"))
		}
		return status, nil
	}
	return model.BatteryStatus{}, errors.New("battery query timed out")
}

func (l *LegacyAdapter) queryBatteryWithPacket(fd uintptr, packet []byte, timeout time.Duration, label string) (model.BatteryStatus, error) {
	waiter := make(chan model.BatteryStatus, 1)
	l.mu.Lock()
	l.batteryWaiters = append(l.batteryWaiters, waiter)
	l.mu.Unlock()

	l.sendRaw(fd, packet, label)

	select {
	case status := <-waiter:
		return status, nil
	case <-time.After(timeout):
		return model.BatteryStatus{}, errors.New("timed out waiting for battery response")
	}
}

func (l *LegacyAdapter) SendRawHex(_ context.Context, input string) error {
	l.mu.RLock()
	fd := l.fd
	connected := l.connected
	l.mu.RUnlock()
	if !connected {
		return errors.New("device not connected")
	}

	data, err := hex.DecodeString(strings.ReplaceAll(input, " ", ""))
	if err != nil {
		return err
	}
	l.sendRaw(fd, data, "RAW")
	return nil
}

func (l *LegacyAdapter) ScanChannels(_ context.Context, device string) ([]int, error) {
	_, address := resolveDevice(device)
	results := make([]int, 0, 8)
	hello, _ := hex.DecodeString("AA07000000010000")
	for ch := 1; ch <= 30; ch++ {
		fd, err := l.connectRFCOMM(address, ch)
		if err != nil {
			continue
		}
		results = append(results, ch)
		l.setRecvTimeout(fd, 2000)
		l.sendRaw(fd, hello, fmt.Sprintf("PROBE ch%d", ch))
		time.Sleep(500 * time.Millisecond)
		buf := make([]byte, 1024)
		if n := l.recvBytes(fd, buf); n > 0 && l.sink != nil {
			l.sink.OnLog(model.LogEntry{
				ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
				Direction: "rx",
				Hex:       strings.ToUpper(hex.EncodeToString(buf[:n])),
				Summary:   fmt.Sprintf("Probe response ch %d", ch),
				Timestamp: time.Now().Format(time.RFC3339Nano),
			})
		}
		closesocket(fd)
	}
	return results, nil
}

func (l *LegacyAdapter) SetDebugMode(_ context.Context, enabled bool) error {
	l.mu.Lock()
	l.debugMode = enabled
	l.mu.Unlock()
	return nil
}

func (l *LegacyAdapter) UpdateGestureMapping(_ context.Context, gesture model.GestureType, action model.GestureAction) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.gestureMap[gesture] = action
	return nil
}

func (l *LegacyAdapter) KnownDevices(context.Context) []model.DeviceOption {
	devices, err := enumBluetoothDevices()
	if err != nil || len(devices) == 0 {
		return []model.DeviceOption{{Name: defaultDeviceName, Address: defaultDeviceAddress}}
	}
	return devices
}

func (l *LegacyAdapter) disconnectLocked() error {
	if !l.connected {
		l.stopWinsockLocked()
		return nil
	}
	fd := l.fd
	l.connected = false
	l.fd = 0
	l.channel = 0
	closesocket(fd)
	if l.sink != nil {
		l.sink.OnConnection(l.connectionStateLocked(""))
	}
	l.stopWinsockLocked()
	return nil
}

func (l *LegacyAdapter) ensureWinsockLocked() error {
	if l.wsaStarted {
		return nil
	}
	if err := wsaStartup(); err != nil {
		return err
	}
	l.wsaStarted = true
	return nil
}

func (l *LegacyAdapter) stopWinsock() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.stopWinsockLocked()
}

func (l *LegacyAdapter) stopWinsockLocked() {
	if !l.wsaStarted {
		return
	}
	wsaCleanup()
	l.wsaStarted = false
}

func (l *LegacyAdapter) connectionStateLocked(lastError string) model.ConnectionState {
	return model.ConnectionState{
		Connected: l.connected,
		Device:    l.deviceName,
		Address:   l.deviceAddress,
		Channel:   l.channel,
		LastError: lastError,
		UpdatedAt: time.Now().Format(time.RFC3339Nano),
	}
}

func (l *LegacyAdapter) connectWithFallback(mac string, channels []int) (uintptr, int, error) {
	toTry := channels
	if len(toTry) == 0 {
		toTry = []int{primaryRFCOMMChannel, fallbackRFCOMMChannel}
	}
	seen := map[int]bool{}
	for _, ch := range toTry {
		if ch <= 0 || seen[ch] {
			continue
		}
		seen[ch] = true
		fd, err := l.connectRFCOMM(mac, ch)
		if err == nil {
			return fd, ch, nil
		}
		if l.sink != nil {
			l.sink.OnLog(legacyLogEntry("system", "", fmt.Sprintf("connect failed on RFCOMM %d: %v", ch, err)))
		}
	}
	for _, ch := range []int{primaryRFCOMMChannel, fallbackRFCOMMChannel} {
		if seen[ch] {
			continue
		}
		fd, err := l.connectRFCOMM(mac, ch)
		if err == nil {
			return fd, ch, nil
		}
	}
	return 0, 0, fmt.Errorf("unable to connect on preferred or fallback RFCOMM channels")
}

func (l *LegacyAdapter) connectRFCOMM(mac string, channel int) (uintptr, error) {
	fd, _, err := procSocket.Call(afBTH, sockStream, bthProtoRFCOMM)
	if fd == ^uintptr(0) {
		return 0, fmt.Errorf("socket() failed: %v", err)
	}
	addr := buildSockaddrBTH(macToUint64(mac), uint32(channel))
	ret, _, err := procConnect.Call(fd, uintptr(unsafe.Pointer(&addr[0])), uintptr(sockaddrBthSize))
	if ret != 0 {
		closesocket(fd)
		return 0, fmt.Errorf("connect() failed on ch %d: %v", channel, err)
	}
	return fd, nil
}

func (l *LegacyAdapter) setRecvTimeout(fd uintptr, ms int) {
	timeout := uint32(ms)
	procSetsockopt.Call(fd, solSocket, soRcvTimeout, uintptr(unsafe.Pointer(&timeout)), 4)
}

func (l *LegacyAdapter) sendRaw(fd uintptr, data []byte, label string) {
	if len(data) == 0 {
		return
	}
	l.sendMu.Lock()
	defer l.sendMu.Unlock()
	if l.sink != nil {
		l.sink.OnLog(legacyLogEntry("tx", spacedHex(data), label))
	}
	procSend.Call(fd, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 0)
}

func (l *LegacyAdapter) recvBytes(fd uintptr, buf []byte) int {
	ret, _, err := procRecv.Call(fd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
	n := int(int32(ret))
	if n < 0 {
		errno, ok := err.(syscall.Errno)
		if ok && (errno == 10060 || errno == 10035) {
			return 0
		}
		return -1
	}
	return n
}

func (l *LegacyAdapter) readLoop(fd uintptr) {
	buf := make([]byte, 1024)
	for {
		n := l.recvBytes(fd, buf)
		if n < 0 {
			l.mu.Lock()
			wasConnected := l.connected && l.fd == fd
			if wasConnected {
				l.connected = false
				l.fd = 0
				l.channel = 0
			}
			l.mu.Unlock()
			if wasConnected && l.sink != nil {
				l.sink.OnConnection(model.ConnectionState{
					Connected: false,
					Device:    l.deviceName,
					Address:   l.deviceAddress,
					LastError: "connection lost",
					UpdatedAt: time.Now().Format(time.RFC3339Nano),
				})
			}
			return
		}
		if n > 0 {
			packet := append([]byte(nil), buf[:n]...)
			l.handleNotify(packet)
		}
	}
}

func (l *LegacyAdapter) doHandshake(fd uintptr) {
	l.sendRaw(fd, []byte{0xAA, 0x07, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00}, "HELLO")
	time.Sleep(500 * time.Millisecond)
	l.sendRaw(fd, []byte{0xAA, 0x07, 0x00, 0x00, 0x00, 0x02, 0x01, 0x00}, "SUBSCRIBE")
	time.Sleep(300 * time.Millisecond)
	l.sendRaw(fd, []byte{
		0xAA, 0x09, 0x00, 0x00, 0x02, 0x01, 0x02, 0x02, 0x00, 0xFF, 0xFF,
		0xAA, 0x07, 0x00, 0x00, 0x06, 0x01, 0x03, 0x00, 0x00,
		0xAA, 0x07, 0x00, 0x00, 0x0B, 0x01, 0x04, 0x00, 0x00,
		0xAA, 0x07, 0x00, 0x00, 0x03, 0x01, 0x05, 0x00, 0x00,
		0xAA, 0x09, 0x00, 0x00, 0x01, 0x01, 0x06, 0x02, 0x00, 0x00, 0x02,
		0xAA, 0x07, 0x00, 0x00, 0x14, 0x01, 0x07, 0x00, 0x00,
	}, "REGISTER")
	time.Sleep(500 * time.Millisecond)
	l.sendRaw(fd, []byte{
		0xAA, 0x07, 0x00, 0x00, 0x05, 0x01, 0x08, 0x00, 0x00,
		0xAA, 0x07, 0x00, 0x00, 0x07, 0x01, 0x09, 0x00, 0x00,
		0xAA, 0x0A, 0x00, 0x00, 0x08, 0x01, 0x0A, 0x03, 0x00, 0x02, 0x03, 0x01,
		0xAA, 0x09, 0x00, 0x00, 0x0C, 0x01, 0x0B, 0x02, 0x00, 0x02, 0x01,
		0xAA, 0x09, 0x00, 0x00, 0x0C, 0x01, 0x0C, 0x02, 0x00, 0x01, 0x01,
		0xAA, 0x09, 0x00, 0x00, 0x0C, 0x01, 0x0D, 0x02, 0x00, 0x03, 0x01,
		0xAA, 0x09, 0x00, 0x00, 0x0C, 0x01, 0x0E, 0x02, 0x00, 0x04, 0x01,
	}, "NOTIFY_SUBSCRIBE")
	time.Sleep(500 * time.Millisecond)
	l.sendRaw(fd, []byte{
		0xAA, 0x11, 0x00, 0x00, 0x05, 0x02, 0x1A, 0x0A,
		0x00, 0x09, 0xF1, 0xF2, 0xF3, 0x01, 0x02, 0x03, 0x04, 0x08, 0x0B,
	}, "GESTURE_REGISTER")
	// Give the device time to finish processing all handshake responses
	// before the caller fires RefreshBattery. CLI has this sleep; omitting
	// it causes QueryBattery to fire while the device is still busy.
	time.Sleep(300 * time.Millisecond)
}

func (l *LegacyAdapter) handleNotify(data []byte) {
	if l.sink != nil {
		l.sink.OnLog(logEntry("rx", spacedHex(data), "RFCOMM packet"))
	}
	for i := 0; i < len(data)-4; i++ {
		if data[i] != 0xAA {
			continue
		}
		frameLen := int(data[i+1])
		if i+frameLen+2 > len(data) || i+5 >= len(data) {
			break
		}
		cat, sub := data[i+4], data[i+5]
		switch {
		case cat == 0x04 && sub == 0x02 && i+12 < len(data) && i+9 < len(data) && data[i+9] == 0xF1:
			side := "left_bud"
			if data[i+10] == 0x02 {
				side = "right_bud"
			}
			switch data[i+12] {
			case 0x02:
				l.onGesture(side, model.GestureDoubleTap)
			case 0x03:
				l.onGesture(side, model.GestureTripleTap)
			case 0x04:
				l.onGesture(side, model.GestureLongPress)
			}
		case cat == 0x06 && sub == 0x81:
			status, ok := l.parseBatteryFrame(data[i:])
			if !ok {
				break
			}
			l.mu.Lock()
			l.lastBattery = status
			waiters := l.batteryWaiters
			l.batteryWaiters = nil
			l.mu.Unlock()
			for _, waiter := range waiters {
				select {
				case waiter <- status:
				default:
				}
			}
			if l.sink != nil {
				l.sink.OnBattery(status)
			}
		case cat == 0x04 && (sub == 0x84 || sub == 0x81):
			if l.sink != nil && l.debugMode {
				l.sink.OnLog(legacyLogEntry("system", "", fmt.Sprintf("ANC status frame cat=0x%02X sub=0x%02X", cat, sub)))
			}
		}
		i += frameLen + 1
	}
}

func (l *LegacyAdapter) parseBatteryFrame(frame []byte) (model.BatteryStatus, bool) {
	if len(frame) < 13 {
		return model.BatteryStatus{}, false
	}

	l.mu.RLock()
	status := l.lastBattery
	l.mu.RUnlock()
	status.UpdatedAt = time.Now().Format(time.RFC3339Nano)

	// Observed packets look like:
	// AA 0D 00 00 06 81 <seq> 06 00 00 02 01 64 02 64
	// byte 10 = number of device/value pairs
	// pairs begin at byte 11: [deviceID, percent]
	//   0x01 = left, 0x02 = right, 0x03 = case
	pairCountIndex := 10
	firstPairIndex := 11
	if len(frame) <= pairCountIndex {
		return model.BatteryStatus{}, false
	}

	pairCount := int(frame[pairCountIndex])
	if pairCount <= 0 {
		return model.BatteryStatus{}, false
	}

	parsedAny := false
	for j := 0; j < pairCount; j++ {
		base := firstPairIndex + (j * 2)
		if base+1 >= len(frame) {
			break
		}
		deviceID := frame[base]
		level := int(frame[base+1])
		if level < 0 || level > 100 {
			continue
		}
		switch deviceID {
		case 0x01:
			status.Left = level
			parsedAny = true
		case 0x02:
			status.Right = level
			parsedAny = true
		case 0x03:
			status.Case = level
			parsedAny = true
		}
	}

	return status, parsedAny
}

func (l *LegacyAdapter) onGesture(side string, gesture model.GestureType) {
	l.mu.RLock()
	action := l.gestureMap[gesture]
	l.mu.RUnlock()
	l.performAction(side, action)
	if l.sink != nil {
		l.sink.OnGesture(model.GestureEvent{
			Gesture:   gesture,
			Action:    string(action),
			Source:    side,
			Timestamp: time.Now().Format(time.RFC3339Nano),
		})
	}
}

func (l *LegacyAdapter) performAction(side string, action model.GestureAction) {
	switch action {
	case model.ActionMouseClick:
		mouseClick(side == "right_bud")
	case model.ActionScroll:
		if side == "right_bud" {
			for i := 0; i < 5; i++ {
				mouseScroll(-1)
				time.Sleep(20 * time.Millisecond)
			}
		} else {
			for i := 0; i < 5; i++ {
				mouseScroll(1)
				time.Sleep(20 * time.Millisecond)
			}
		}
	case model.ActionMediaNext:
		pressKey(vkMediaNextTrack)
	case model.ActionMediaPrevious:
		pressKey(vkMediaPrevTrack)
	case model.ActionVolumeToggle:
		pressKey(vkVolumeMute)
	default:
		pressKey(vkMediaPlayPause)
	}
}

func (l *LegacyAdapter) nextSeq() byte {
	return byte(atomic.AddUint32(&l.seqNum, 1))
}

func buildSockaddrBTH(btAddr uint64, channel uint32) [sockaddrBthSize]byte {
	var buf [sockaddrBthSize]byte
	binary.LittleEndian.PutUint16(buf[0:2], afBTH)
	binary.LittleEndian.PutUint64(buf[2:10], btAddr)
	binary.LittleEndian.PutUint32(buf[26:30], channel)
	return buf
}

func macToUint64(mac string) uint64 {
	var b [6]byte
	fmt.Sscanf(mac, "%02x:%02x:%02x:%02x:%02x:%02x", &b[5], &b[4], &b[3], &b[2], &b[1], &b[0])
	var addr uint64
	for i := 0; i < 6; i++ {
		addr |= uint64(b[i]) << (8 * i)
	}
	return addr
}

func wsaStartup() error {
	var data wsaData
	ret, _, _ := procWSAStartup.Call(uintptr(0x0202), uintptr(unsafe.Pointer(&data)))
	if ret != 0 {
		return fmt.Errorf("WSAStartup failed: %d", ret)
	}
	return nil
}

func wsaCleanup() {
	procWSACleanup.Call()
}

func closesocket(fd uintptr) {
	procClosesocket.Call(fd)
}

func pressKey(vk uint16) {
	var inputs [2]inputUnion
	inputs[0].Type = inputKeyboard
	binary.LittleEndian.PutUint16(inputs[0].Payload[0:2], vk)
	inputs[1].Type = inputKeyboard
	binary.LittleEndian.PutUint16(inputs[1].Payload[0:2], vk)
	binary.LittleEndian.PutUint32(inputs[1].Payload[4:8], keyeventfKeyup)
	procSendInput.Call(2, uintptr(unsafe.Pointer(&inputs[0])), uintptr(unsafe.Sizeof(inputs[0])))
}

func mouseClick(right bool) {
	var inputs [2]inputUnion
	down, up := uint32(mouseeventfLeftDown), uint32(mouseeventfLeftUp)
	if right {
		down, up = mouseeventfRightDown, mouseeventfRightUp
	}
	inputs[0].Type = inputMouse
	binary.LittleEndian.PutUint32(inputs[0].Payload[12:16], down)
	inputs[1].Type = inputMouse
	binary.LittleEndian.PutUint32(inputs[1].Payload[12:16], up)
	procSendInput.Call(2, uintptr(unsafe.Pointer(&inputs[0])), uintptr(unsafe.Sizeof(inputs[0])))
}

func mouseScroll(clicks int32) {
	var input inputUnion
	input.Type = inputMouse
	binary.LittleEndian.PutUint32(input.Payload[8:12], uint32(clicks*wheelDelta))
	binary.LittleEndian.PutUint32(input.Payload[12:16], mouseeventfWheel)
	procSendInput.Call(1, uintptr(unsafe.Pointer(&input)), uintptr(unsafe.Sizeof(input)))
}

func resolveDevice(device string) (string, string) {
	trimmed := strings.TrimSpace(device)
	if trimmed == "" {
		return defaultDeviceName, defaultDeviceAddress
	}
	if strings.Count(trimmed, ":") == 5 {
		return defaultDeviceName, strings.ToUpper(trimmed)
	}
	return trimmed, defaultDeviceAddress
}

func spacedHex(data []byte) string {
	parts := make([]string, 0, len(data))
	for _, value := range data {
		parts = append(parts, fmt.Sprintf("%02X", value))
	}
	return strings.Join(parts, " ")
}

func legacyLogEntry(direction, hexValue, summary string) model.LogEntry {
	return model.LogEntry{
		ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
		Direction: direction,
		Hex:       hexValue,
		Summary:   summary,
		Timestamp: time.Now().Format(time.RFC3339Nano),
	}
}

var batteryOutputPattern = regexp.MustCompile(`(?i)\[BATTERY\]\s*L:(\d+)%\s*R:(\d+)%\s*C(?:ase)?:(\d+)%`)

func (l *LegacyAdapter) queryBatteryViaCLI() (model.BatteryStatus, error) {
	exePath, err := findBatteryCLI()
	if err != nil {
		return model.BatteryStatus{}, err
	}
	cmd := exec.Command(exePath, "battery")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return model.BatteryStatus{}, fmt.Errorf("cli battery fallback failed: %w (%s)", err, strings.TrimSpace(string(output)))
	}
	matches := batteryOutputPattern.FindStringSubmatch(string(output))
	if len(matches) != 4 {
		return model.BatteryStatus{}, fmt.Errorf("cli battery output not recognized: %s", strings.TrimSpace(string(output)))
	}

	var left, right, casePct int
	fmt.Sscanf(matches[1], "%d", &left)
	fmt.Sscanf(matches[2], "%d", &right)
	fmt.Sscanf(matches[3], "%d", &casePct)

	return model.BatteryStatus{
		Left:      left,
		Right:     right,
		Case:      casePct,
		UpdatedAt: time.Now().Format(time.RFC3339Nano),
	}, nil
}

func findBatteryCLI() (string, error) {
	candidates := []string{
		filepath.Join("..", "cli.exe"),
		filepath.Join("..", "..", "cli.exe"),
		filepath.Join("..", "cli.exe"),
		filepath.Join("..", "..", "cli.exe"),
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			abs, absErr := filepath.Abs(candidate)
			if absErr == nil {
				return abs, nil
			}
			return candidate, nil
		}
	}
	return "", errors.New("battery CLI executable not found")
}

// enumBluetoothDevices calls the Windows Bluetooth Device Management API via
// bthprops.cpl to return all paired/remembered/connected BT devices.
// Returns an empty slice (not an error) when BT is off or no devices are found.
func enumBluetoothDevices() ([]model.DeviceOption, error) {
	const searchParamsSize = 40
	const deviceInfoSize = 560

	params := bluetoothDeviceSearchParams{
		dwSize:              searchParamsSize,
		returnAuthenticated: 1,
		returnRemembered:    1,
		returnUnknown:       1,
		returnConnected:     1,
		issueInquiry:        0, // don't block on scan
		timeoutMultiplier:   0,
		radio:               0, // all radios
	}

	var info bluetoothDeviceInfo
	info.dwSize = deviceInfoSize

	handle, _, _ := procBTFindFirstDevice.Call(
		uintptr(unsafe.Pointer(&params)),
		uintptr(unsafe.Pointer(&info)),
	)
	if handle == 0 {
		return nil, nil // no devices or BT off — not a hard error
	}
	defer procBTFindDeviceClose.Call(handle)

	var devices []model.DeviceOption
	for {
		name := utf16SliceToString(info.szName[:])
		mac := btAddrToMAC(info.address)
		if name == "" {
			name = mac
		}
		devices = append(devices, model.DeviceOption{Name: name, Address: mac})

		info.dwSize = deviceInfoSize
		ret, _, _ := procBTFindNextDevice.Call(handle, uintptr(unsafe.Pointer(&info)))
		if ret == 0 {
			break
		}
	}
	return devices, nil
}

// btAddrToMAC converts a BTH_ADDR (uint64, MSB in high bits) to "XX:XX:XX:XX:XX:XX".
func btAddrToMAC(addr uint64) string {
	return fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X",
		byte(addr>>40),
		byte(addr>>32),
		byte(addr>>24),
		byte(addr>>16),
		byte(addr>>8),
		byte(addr),
	)
}

// utf16SliceToString decodes a null-terminated UTF-16 slice.
func utf16SliceToString(buf []uint16) string {
	n := 0
	for n < len(buf) && buf[n] != 0 {
		n++
	}
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:n+1]) // +1 includes the null terminator for the stdlib
}
