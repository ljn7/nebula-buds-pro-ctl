package model

type ANCMode string

const (
	ANCOn           ANCMode = "anc_on"
	ANCTransparency ANCMode = "transparency"
	ANCOff          ANCMode = "anc_off"
)

type GestureType string

const (
	GestureDoubleTap GestureType = "double_tap"
	GestureTripleTap GestureType = "triple_tap"
	GestureLongPress GestureType = "long_press"
)

type GestureAction string

const (
	ActionMouseClick     GestureAction = "mouse_click"
	ActionScroll         GestureAction = "scroll"
	ActionMediaPlayPause GestureAction = "media_play_pause"
	ActionMediaNext      GestureAction = "media_next"
	ActionMediaPrevious  GestureAction = "media_previous"
	ActionVolumeToggle   GestureAction = "volume_toggle"
)

type ConnectionState struct {
	Connected bool   `json:"connected"`
	Device    string `json:"device"`
	Address   string `json:"address"`
	Channel   int    `json:"channel"`
	LastError string `json:"lastError"`
	UpdatedAt string `json:"updatedAt"`
}

type BatteryStatus struct {
	Left      int    `json:"left"`
	Right     int    `json:"right"`
	Case      int    `json:"case"`
	UpdatedAt string `json:"updatedAt"`
}

type GestureEvent struct {
	Gesture   GestureType `json:"gesture"`
	Action    string      `json:"action"`
	Source    string      `json:"source"`
	Timestamp string      `json:"timestamp"`
}

type LogEntry struct {
	ID        string `json:"id"`
	Direction string `json:"direction"`
	Hex       string `json:"hex"`
	Summary   string `json:"summary"`
	Timestamp string `json:"timestamp"`
}

type DeviceOption struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type Config struct {
	AutoConnect       bool                          `json:"autoConnect"`
	DebugMode         bool                          `json:"debugMode"`
	SelectedDevice    string                        `json:"selectedDevice"`
	PreferredChannels []int                         `json:"preferredChannels"`
	GestureMappings   map[GestureType]GestureAction `json:"gestureMappings"`
}

type AppState struct {
	Connection      ConnectionState               `json:"connection"`
	Battery         BatteryStatus                 `json:"battery"`
	ANCMode         ANCMode                       `json:"ancMode"`
	DebugMode       bool                          `json:"debugMode"`
	AutoConnect     bool                          `json:"autoConnect"`
	SelectedDevice  string                        `json:"selectedDevice"`
	Devices         []DeviceOption                `json:"devices"`
	GestureMappings map[GestureType]GestureAction `json:"gestureMappings"`
	Logs            []LogEntry                    `json:"logs"`
	RecentGestures  []GestureEvent                `json:"recentGestures"`
}
