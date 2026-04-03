package main

import (
	"embed"
	"log"

	"github.com/ljn7/budctl-desktop/backend/config"
	"github.com/ljn7/budctl-desktop/backend/events"
	"github.com/ljn7/budctl-desktop/backend/service"
	"github.com/ljn7/budctl-desktop/backend/store"
	"github.com/ljn7/budctl-desktop/backend/transport"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	cfgStore := store.NewJSONStore(config.DefaultPath())
	cfg, err := cfgStore.Load()
	if err != nil {
		log.Printf("config load failed: %v", err)
		cfg = config.DefaultConfig()
	}

	bus := events.NewBus()
	adapter := transport.NewLegacyAdapter(cfg)
	desktopService := service.NewDeviceService(adapter, cfgStore, bus, cfg)
	app := NewApp(desktopService, bus)

	err = wails.Run(&options.App{
		Title:            "Nebula Buds",
		Width:            1420,
		Height:           960,
		MinWidth:         1180,
		MinHeight:        760,
		BackgroundColour: &options.RGBA{R: 11, G: 16, B: 32, A: 1},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:  app.startup,
		OnShutdown: app.shutdown,
		Bind: []any{
			app,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
