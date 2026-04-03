package config

import (
	"os"
	"path/filepath"

	"github.com/ljn7/budctl-desktop/backend/model"
)

func DefaultPath() string {
	base, err := os.UserConfigDir()
	if err != nil {
		return "nebula-buds.json"
	}
	return filepath.Join(base, "NebulaBuds", "settings.json")
}

func DefaultConfig() model.Config {
	return model.Config{
		AutoConnect: false,
		DebugMode:   true,
		// From btsnoop analysis: DLCI=30 → channel 15. Channel 12 opens but is dead.
		PreferredChannels: []int{15, 12},
		SelectedDevice: "OnePlus Buds Pro 3",
		GestureMappings: map[model.GestureType]model.GestureAction{
			model.GestureDoubleTap: model.ActionMediaPlayPause,
			model.GestureTripleTap: model.ActionMediaNext,
			model.GestureLongPress: model.ActionMouseClick,
		},
	}
}
