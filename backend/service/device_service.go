package service

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ljn7/budctl-desktop/backend/events"
	"github.com/ljn7/budctl-desktop/backend/model"
	"github.com/ljn7/budctl-desktop/backend/store"
	"github.com/ljn7/budctl-desktop/backend/transport"
)

const (
	TopicConnection = "device:connection"
	TopicBattery    = "device:battery"
	TopicANC        = "device:anc"
	TopicLogs       = "device:log"
	TopicGestures   = "device:gesture"
	TopicState      = "device:state"
	TopicNotify     = "device:notify"
	TopicChannels   = "device:channels"
)

type DeviceService struct {
	mu      sync.RWMutex
	ctx     context.Context
	cancel  context.CancelFunc
	adapter transport.Adapter
	store   *store.JSONStore
	bus     *events.Bus
	state   model.AppState
	ticker  *time.Ticker
	done    chan struct{}
}

func NewDeviceService(adapter transport.Adapter, cfgStore *store.JSONStore, bus *events.Bus, cfg model.Config) *DeviceService {
	s := &DeviceService{
		adapter: adapter,
		store:   cfgStore,
		bus:     bus,
		done:    make(chan struct{}),
		state: model.AppState{
			Connection:      model.ConnectionState{Connected: false, Device: cfg.SelectedDevice},
			Battery:         model.BatteryStatus{},
			ANCMode:         model.ANCTransparency,
			DebugMode:       cfg.DebugMode,
			AutoConnect:     cfg.AutoConnect,
			SelectedDevice:  cfg.SelectedDevice,
			GestureMappings: cfg.GestureMappings,
			Devices:         []model.DeviceOption{{Name: "OnePlus Buds Pro 3", Address: "40:72:18:BB:E4:70"}},
		},
	}
	adapter.Attach(s)
	return s
}

func (s *DeviceService) AttachContext(ctx context.Context) {
	s.ctx, s.cancel = context.WithCancel(ctx)
}

func (s *DeviceService) Start() {
	if s.ctx == nil {
		s.ctx, s.cancel = context.WithCancel(context.Background())
	}
	_ = s.adapter.Start(s.ctx)
	s.mu.Lock()
	if devices := s.adapter.KnownDevices(s.ctx); len(devices) > 0 {
		s.state.Devices = devices
	}
	s.mu.Unlock()
	s.ticker = time.NewTicker(20 * time.Second)
	go s.loop()
	s.emitState()
}

func (s *DeviceService) Stop() {
	if s.ticker != nil {
		s.ticker.Stop()
	}
	if s.cancel != nil {
		s.cancel()
	}
	select {
	case <-s.done:
	default:
		close(s.done)
	}
	_ = s.adapter.Stop()
}

func (s *DeviceService) loop() {
	for {
		select {
		case <-s.done:
			return
		case <-s.ctx.Done():
			return
		case <-s.ticker.C:
			if s.Snapshot().Connection.Connected {
				_ = s.RefreshBattery()
			}
		}
	}
}

func (s *DeviceService) Snapshot() model.AppState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

func (s *DeviceService) Connect() error {
	cfg := s.currentConfig()
	state, err := s.adapter.Connect(s.ctx, cfg.SelectedDevice, cfg.PreferredChannels)
	if err != nil {
		// Return the error; frontend shows the toast. Don't double-notify.
		return err
	}
	s.OnConnection(state)
	s.publishNotification("Connected", fmt.Sprintf("%s · RFCOMM %d", state.Device, state.Channel))
	return s.RefreshBattery()
}

func (s *DeviceService) Disconnect() error {
	if err := s.adapter.Disconnect(s.ctx); err != nil {
		return err
	}
	s.publishNotification("Disconnected", "Earbuds transport closed")
	return nil
}

func (s *DeviceService) SetANCMode(mode model.ANCMode) error {
	if err := s.adapter.SetANCMode(s.ctx, mode); err != nil {
		return err
	}
	s.OnANCMode(mode)
	return nil
}

func (s *DeviceService) RefreshBattery() error {
	status, err := s.adapter.QueryBattery(s.ctx)
	if err != nil {
		return err
	}
	// Don't push all-zero battery to the frontend — that means QueryBattery
	// timed out with no prior data. Keep whatever the frontend already shows.
	if status.Left == 0 && status.Right == 0 && status.Case == 0 {
		return errors.New("battery query timed out — device did not respond")
	}
	s.OnBattery(status)
	return nil
}

func (s *DeviceService) ScanChannels() ([]int, error) {
	state := s.Snapshot()
	channels, err := s.adapter.ScanChannels(s.ctx, state.SelectedDevice)
	if err == nil {
		s.bus.Publish(TopicChannels, channels)
	}
	return channels, err
}

func (s *DeviceService) SendRawHex(input string) error {
	normalized, err := normalizeHex(input)
	if err != nil {
		return err
	}
	return s.adapter.SendRawHex(s.ctx, normalized)
}

func (s *DeviceService) UpdateGestureMapping(gesture model.GestureType, action model.GestureAction) error {
	s.mu.Lock()
	s.state.GestureMappings[gesture] = action
	err := s.persistLocked()
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.adapter.UpdateGestureMapping(s.ctx, gesture, action)
}

func (s *DeviceService) SetDebug(enabled bool) error {
	s.mu.Lock()
	s.state.DebugMode = enabled
	err := s.persistLocked()
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.adapter.SetDebugMode(s.ctx, enabled)
}

func (s *DeviceService) SelectDevice(address string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	trimmed := strings.TrimSpace(address)
	// Empty address = deselect (connect will fall back to defaults)
	if trimmed == "" {
		s.state.SelectedDevice = ""
		return s.persistLocked()
	}
	// Must look like a Bluetooth MAC address
	if strings.Count(trimmed, ":") != 5 {
		return fmt.Errorf("invalid device address: %q", address)
	}
	// Store the MAC address so resolveDevice uses it for Connect()
	s.state.SelectedDevice = strings.ToUpper(trimmed)
	return s.persistLocked()
}

// EnumerateDevices does a live query of the adapter for known BT devices,
// updates state.Devices, and returns the list.
func (s *DeviceService) EnumerateDevices() []model.DeviceOption {
	ctx := s.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	devices := s.adapter.KnownDevices(ctx)
	s.mu.Lock()
	if len(devices) > 0 {
		s.state.Devices = devices
	}
	out := s.state.Devices
	s.mu.Unlock()
	return out
}

func (s *DeviceService) SetAutoConnect(enabled bool) error {
	s.mu.Lock()
	s.state.AutoConnect = enabled
	err := s.persistLocked()
	s.mu.Unlock()
	return err
}

func (s *DeviceService) OnLog(entry model.LogEntry) {
	s.mu.Lock()
	s.state.Logs = append([]model.LogEntry{entry}, s.state.Logs...)
	if len(s.state.Logs) > 120 {
		s.state.Logs = s.state.Logs[:120]
	}
	s.mu.Unlock()
	// Publish only the single entry — frontend appends it to the list.
	s.bus.Publish(TopicLogs, entry)
}

func (s *DeviceService) OnBattery(status model.BatteryStatus) {
	s.mu.Lock()
	s.state.Battery = status
	s.mu.Unlock()
	s.bus.Publish(TopicBattery, status)
}

func (s *DeviceService) OnGesture(evt model.GestureEvent) {
	s.mu.Lock()
	s.state.RecentGestures = append([]model.GestureEvent{evt}, s.state.RecentGestures...)
	if len(s.state.RecentGestures) > 12 {
		s.state.RecentGestures = s.state.RecentGestures[:12]
	}
	s.mu.Unlock()
	s.bus.Publish(TopicGestures, evt)
	s.publishNotification("Gesture detected", fmt.Sprintf("%s · %s", evt.Gesture, evt.Source))
}

func (s *DeviceService) OnConnection(state model.ConnectionState) {
	s.mu.Lock()
	s.state.Connection = state
	s.mu.Unlock()
	s.bus.Publish(TopicConnection, state)
}

func (s *DeviceService) OnANCMode(mode model.ANCMode) {
	s.mu.Lock()
	s.state.ANCMode = mode
	s.mu.Unlock()
	s.bus.Publish(TopicANC, mode)
}

// emitState pushes the full snapshot — only used on startup to prime the frontend.
func (s *DeviceService) emitState() {
	s.bus.Publish(TopicState, s.Snapshot())
}

func (s *DeviceService) publishNotification(title, body string) {
	s.bus.Publish(TopicNotify, map[string]string{"title": title, "body": body})
}

func (s *DeviceService) currentConfig() model.Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return model.Config{
		AutoConnect:       s.state.AutoConnect,
		DebugMode:         s.state.DebugMode,
		SelectedDevice:    s.state.SelectedDevice,
		PreferredChannels: []int{15, 12},
		GestureMappings:   s.state.GestureMappings,
	}
}

func (s *DeviceService) persistLocked() error {
	return s.store.Save(model.Config{
		AutoConnect:       s.state.AutoConnect,
		DebugMode:         s.state.DebugMode,
		SelectedDevice:    s.state.SelectedDevice,
		PreferredChannels: []int{15, 12},
		GestureMappings:   s.state.GestureMappings,
	})
}

func normalizeHex(input string) (string, error) {
	cleaned := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(input), " ", ""))
	if cleaned == "" {
		return "", errors.New("hex input is empty")
	}
	if len(cleaned)%2 != 0 {
		return "", errors.New("hex input must have an even number of characters")
	}
	if _, err := hex.DecodeString(cleaned); err != nil {
		return "", err
	}
	var parts []string
	for i := 0; i < len(cleaned); i += 2 {
		parts = append(parts, cleaned[i:i+2])
	}
	return strings.Join(parts, " "), nil
}
