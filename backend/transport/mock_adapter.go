package transport

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/ljn7/budctl-desktop/backend/model"
)

type MockAdapter struct {
	mu           sync.Mutex
	sink         EventSink
	cfg          model.Config
	channel      int
	ancMode      model.ANCMode
	stopCh       chan struct{}
	backgroundWg sync.WaitGroup
}

func NewMockAdapter(cfg model.Config) *MockAdapter {
	return &MockAdapter{cfg: cfg, ancMode: model.ANCTransparency}
}

func (m *MockAdapter) Attach(sink EventSink)       { m.sink = sink }
func (m *MockAdapter) Start(context.Context) error { return nil }

func (m *MockAdapter) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stopCh != nil {
		close(m.stopCh)
		m.stopCh = nil
	}
	m.backgroundWg.Wait()
	return nil
}

func (m *MockAdapter) Connect(_ context.Context, device string, channels []int) (model.ConnectionState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(channels) == 0 {
		channels = []int{17}
	}
	m.channel = channels[0]
	state := model.ConnectionState{
		Connected: true,
		Device:    device,
		Address:   "54:AE:27:8A:10:C3",
		Channel:   m.channel,
		UpdatedAt: time.Now().Format(time.RFC3339Nano),
	}
	if m.sink != nil {
		m.sink.OnConnection(state)
		m.sink.OnLog(logEntry("tx", "48 45 4C 4C 4F", "HELLO handshake"))
		m.sink.OnLog(logEntry("rx", "4F 4B", "HELLO ack"))
	}
	m.startBackground(device)
	return state, nil
}

func (m *MockAdapter) Disconnect(_ context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stopCh != nil {
		close(m.stopCh)
		m.stopCh = nil
	}
	if m.sink != nil {
		m.sink.OnConnection(model.ConnectionState{
			Connected: false,
			Device:    m.cfg.SelectedDevice,
			Address:   "54:AE:27:8A:10:C3",
			Channel:   m.channel,
			UpdatedAt: time.Now().Format(time.RFC3339Nano),
		})
	}
	return nil
}

func (m *MockAdapter) SetANCMode(_ context.Context, mode model.ANCMode) error {
	m.mu.Lock()
	m.ancMode = mode
	m.mu.Unlock()
	if m.sink != nil {
		m.sink.OnANCMode(mode)
		m.sink.OnLog(logEntry("tx", ancHex(mode), fmt.Sprintf("ANC mode -> %s", mode)))
	}
	return nil
}

func (m *MockAdapter) QueryBattery(_ context.Context) (model.BatteryStatus, error) {
	status := model.BatteryStatus{
		Left:      82 + rand.Intn(4),
		Right:     77 + rand.Intn(5),
		Case:      61 + rand.Intn(5),
		UpdatedAt: time.Now().Format(time.RFC3339Nano),
	}
	if m.sink != nil {
		m.sink.OnBattery(status)
		m.sink.OnLog(logEntry("rx", "BA 74 74 65 72 79", "Battery response"))
	}
	return status, nil
}

func (m *MockAdapter) SendRawHex(_ context.Context, input string) error {
	if m.sink != nil {
		m.sink.OnLog(logEntry("tx", input, "Manual raw command"))
	}
	return nil
}

func (m *MockAdapter) ScanChannels(_ context.Context, _ string) ([]int, error) {
	if m.sink != nil {
		m.sink.OnLog(logEntry("tx", "53 43 41 4E", "RFCOMM channel scan"))
	}
	return []int{17, 19, 21, 23}, nil
}

func (m *MockAdapter) SetDebugMode(_ context.Context, enabled bool) error {
	if m.sink != nil {
		m.sink.OnLog(logEntry("rx", "44 42 47", fmt.Sprintf("Debug mode %t", enabled)))
	}
	return nil
}

func (m *MockAdapter) UpdateGestureMapping(_ context.Context, gesture model.GestureType, action model.GestureAction) error {
	if m.sink != nil {
		m.sink.OnLog(logEntry("tx", "4D 41 50", fmt.Sprintf("%s -> %s", gesture, action)))
	}
	return nil
}

func (m *MockAdapter) KnownDevices(context.Context) []model.DeviceOption {
	return []model.DeviceOption{
		{Name: "OnePlus Buds Pro 3", Address: "54:AE:27:8A:10:C3"},
		{Name: "OnePlus Buds Pro 3 (Office)", Address: "54:AE:27:8A:10:C4"},
	}
}

func (m *MockAdapter) startBackground(device string) {
	if m.stopCh != nil {
		close(m.stopCh)
	}
	m.stopCh = make(chan struct{})
	stopCh := m.stopCh
	m.backgroundWg.Add(1)
	go func() {
		defer m.backgroundWg.Done()
		batteryTicker := time.NewTicker(8 * time.Second)
		gestureTicker := time.NewTicker(11 * time.Second)
		defer batteryTicker.Stop()
		defer gestureTicker.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-batteryTicker.C:
				status := model.BatteryStatus{
					Left:      79 + rand.Intn(8),
					Right:     75 + rand.Intn(8),
					Case:      58 + rand.Intn(6),
					UpdatedAt: time.Now().Format(time.RFC3339Nano),
				}
				if m.sink != nil {
					m.sink.OnBattery(status)
					m.sink.OnLog(logEntry("rx", "0A B1 8C", fmt.Sprintf("Battery update for %s", device)))
				}
			case <-gestureTicker.C:
				if m.sink != nil {
					m.sink.OnGesture(model.GestureEvent{
						Gesture:   randomGesture(),
						Action:    "detected",
						Source:    "right_bud",
						Timestamp: time.Now().Format(time.RFC3339Nano),
					})
				}
			}
		}
	}()
}

func randomGesture() model.GestureType {
	values := []model.GestureType{model.GestureDoubleTap, model.GestureTripleTap, model.GestureLongPress}
	return values[rand.Intn(len(values))]
}

func logEntry(direction, hexValue, summary string) model.LogEntry {
	return model.LogEntry{
		ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
		Direction: direction,
		Hex:       hexValue,
		Summary:   summary,
		Timestamp: time.Now().Format(time.RFC3339Nano),
	}
}

func ancHex(mode model.ANCMode) string {
	switch mode {
	case model.ANCOn:
		return "A1 01 01"
	case model.ANCOff:
		return "A1 01 00"
	default:
		return "A1 01 02"
	}
}
