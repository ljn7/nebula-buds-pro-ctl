# Nebula Buds

Modern Wails + React desktop shell for a Go RFCOMM earbuds controller.

## Project structure

```text
app/
  backend/
    config/
    events/
    model/
    service/
    store/
    transport/
  frontend/
    src/
      components/
      hooks/
      lib/
      styles/
  app.go
  go.mod
  main.go
  wails.json
```

## Integrating the existing CLI code

1. Replace `transport.NewMockAdapter(cfg)` in [main.go](/C:/Users/John/Downloads/test/app/main.go) with `transport.NewLegacyAdapter()`.
2. Wrap the existing CLI RFCOMM/protocol functions inside [legacy_adapter.go](/C:/Users/John/Downloads/test/app/backend/transport/legacy_adapter.go).
3. Emit logs, battery updates, gesture events, and connection changes through the adapter sink callbacks.

## Build and run

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@latest
cd app/frontend
npm install
cd ..
go mod tidy
wails dev
```

The current workspace did not contain the original CLI source, so the app includes a mock transport for UI development and a prepared legacy adapter seam for your real Go logic.
