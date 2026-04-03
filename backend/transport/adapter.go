package transport

import (
	"context"

	"github.com/ljn7/budctl-desktop/backend/model"
)

type EventSink interface {
	OnLog(model.LogEntry)
	OnBattery(model.BatteryStatus)
	OnGesture(model.GestureEvent)
	OnConnection(model.ConnectionState)
	OnANCMode(model.ANCMode)
}

type Adapter interface {
	Attach(EventSink)
	Start(context.Context) error
	Stop() error
	Connect(context.Context, string, []int) (model.ConnectionState, error)
	Disconnect(context.Context) error
	SetANCMode(context.Context, model.ANCMode) error
	QueryBattery(context.Context) (model.BatteryStatus, error)
	SendRawHex(context.Context, string) error
	ScanChannels(context.Context, string) ([]int, error)
	SetDebugMode(context.Context, bool) error
	UpdateGestureMapping(context.Context, model.GestureType, model.GestureAction) error
	KnownDevices(context.Context) []model.DeviceOption
}
