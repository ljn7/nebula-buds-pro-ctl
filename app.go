package main

import (
	"context"

	"github.com/ljn7/budctl-desktop/backend/events"
	"github.com/ljn7/budctl-desktop/backend/model"
	"github.com/ljn7/budctl-desktop/backend/service"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx     context.Context
	service *service.DeviceService
	bus     *events.Bus
	unsub   func()
}

func NewApp(svc *service.DeviceService, bus *events.Bus) *App {
	return &App{service: svc, bus: bus}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.service.AttachContext(ctx)

	// Forward every bus envelope to the WebView as a Wails event.
	// Must happen BEFORE Start() so the initial emitState() emission is caught.
	a.unsub = a.bus.Subscribe(func(env events.Envelope) {
		runtime.EventsEmit(a.ctx, env.Topic, env.Payload)
	})

	// Start background work: adapter initialisation + 20 s battery ticker.
	a.service.Start()
}

func (a *App) shutdown(context.Context) {
	if a.unsub != nil {
		a.unsub()
	}
	a.service.Stop()
}

// ── Getters (used for bootstrap / manual refresh) ─────────────────────────

func (a *App) GetBluetoothDevices() []model.DeviceOption { return a.service.EnumerateDevices() }
func (a *App) GetDevices() []model.DeviceOption          { return a.service.Snapshot().Devices }
func (a *App) GetConnectionState() model.ConnectionState { return a.service.Snapshot().Connection }
func (a *App) GetBatteryState() model.BatteryStatus      { return a.service.Snapshot().Battery }
func (a *App) GetANCMode() string                        { return string(a.service.Snapshot().ANCMode) }

// ── Actions ───────────────────────────────────────────────────────────────

func (a *App) Connect() error    { return a.service.Connect() }
func (a *App) Disconnect() error { return a.service.Disconnect() }

func (a *App) SetANCMode(mode string) error        { return a.service.SetANCMode(model.ANCMode(mode)) }
func (a *App) RefreshBattery() error               { return a.service.RefreshBattery() }
func (a *App) ScanChannels() ([]int, error)        { return a.service.ScanChannels() }
func (a *App) SendRawHex(input string) error       { return a.service.SendRawHex(input) }
func (a *App) SelectDevice(address string) error   { return a.service.SelectDevice(address) }
func (a *App) SetAutoConnect(enabled bool) error   { return a.service.SetAutoConnect(enabled) }
func (a *App) ToggleDebug(enabled bool) error      { return a.service.SetDebug(enabled) }
func (a *App) UpdateGestureMapping(gesture string, action string) error {
	return a.service.UpdateGestureMapping(model.GestureType(gesture), model.GestureAction(action))
}

// Bootstrap is kept for backward compat with the generated JS bindings.
func (a *App) Bootstrap() model.AppState { return a.service.Snapshot() }
