// DevDeck: panel de control para desarrolladores (Docker + monitor del sistema).
// La interfaz es un frontend Svelte embebido; el backend Go la sirve con Wails.
package main

import (
	"context"
	"embed"
	"io/fs"
	"log/slog"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/ivan/devdeck/internal/api"
	"github.com/ivan/devdeck/internal/config"
	"github.com/ivan/devdeck/internal/dockerx"
	"github.com/ivan/devdeck/internal/logging"
	"github.com/ivan/devdeck/internal/netmon"
	"github.com/ivan/devdeck/internal/sysmon"
)

//go:embed all:frontend/dist
var assets embed.FS

var version = "0.2.0"

// wailsEmitter publica eventos al frontend. El contexto no existe hasta
// OnStartup, de ahí que se asigne después de construir el servicio.
type wailsEmitter struct{ ctx context.Context }

func (e *wailsEmitter) Emit(name string, data any) {
	if e.ctx != nil {
		runtime.EventsEmit(e.ctx, name, data)
	}
}

func main() {
	if err := run(); err != nil {
		slog.Error("devdeck", "err", err)
		os.Exit(1)
	}
}

func run() error {
	log := logging.NewFromEnv()
	slog.SetDefault(log)

	path, err := config.DefaultPath()
	if err != nil {
		return err
	}
	store := config.NewStore(path)
	loaded, cfgErr := store.Load()
	if cfgErr != nil {
		log.Warn("configuración inválida, se usan los valores por defecto", "err", cfgErr)
	}
	log.Info("arrancando", "config", path)

	em := &wailsEmitter{}
	svc := api.NewService(
		sysmon.NewMonitor(sysmon.NewGopsutilSource()),
		sysmon.SignalController{},
		config.NewHolder(loaded), store, em, log, version,
	)

	// Si el cliente no se puede crear, la pestaña Docker muestra la causa en
	// lugar de quedarse vacía.
	var dc dockerx.Client
	if sdk, err := dockerx.NewSDK(); err != nil {
		log.Warn("cliente de Docker", "err", err)
		dc = dockerx.Unavailable(err)
	} else {
		defer sdk.Close()
		dc = sdk
	}
	plat := &wailsPlatform{}
	svc.EnableDocker(dc, plat)
	svc.EnableCompose(dockerx.NewExecCompose())
	svc.EnableNetwork(netmon.NewMonitor(netmon.NewGopsutilSource()), netmon.NewTools())

	dist, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		return err
	}

	return wails.Run(&options.App{
		Title:            "DevDeck",
		Width:            int(loaded.Window.Width),
		Height:           int(loaded.Window.Height),
		MinWidth:         640,
		MinHeight:        420,
		BackgroundColour: &options.RGBA{R: 10, G: 13, B: 18, A: 255}, // evita el destello blanco al abrir
		AssetServer:      &assetserver.Options{Assets: dist},
		Bind:             []any{svc.Bridge()},
		OnStartup: func(ctx context.Context) {
			em.ctx, plat.ctx = ctx, ctx
			svc.Startup(ctx)
		},
		OnBeforeClose: func(ctx context.Context) bool {
			w, h := runtime.WindowGetSize(ctx)
			svc.SaveWindow(w, h)
			svc.Shutdown()
			return false
		},
		Linux: &linux.Options{
			ProgramName:      "devdeck",
			WebviewGpuPolicy: linux.WebviewGpuPolicyOnDemand,
		},
	})
}
