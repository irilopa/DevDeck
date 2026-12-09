// DevDeck: panel de control para desarrolladores (Docker + monitor del sistema).
// La interfaz es un frontend Svelte embebido; el backend Go la sirve con Wails.
package main

import (
	"context"
	"embed"
	_ "embed"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	runtime2 "runtime"
	"sync/atomic"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/ivan/devdeck/internal/alerts"
	"github.com/ivan/devdeck/internal/api"
	"github.com/ivan/devdeck/internal/config"
	"github.com/ivan/devdeck/internal/devenv"
	"github.com/ivan/devdeck/internal/dockerx"
	"github.com/ivan/devdeck/internal/logging"
	"github.com/ivan/devdeck/internal/netmon"
	"github.com/ivan/devdeck/internal/sysmon"
	"github.com/ivan/devdeck/internal/systemd"
	"github.com/ivan/devdeck/internal/tray"
)

//go:embed all:frontend/dist
var assets embed.FS

var version = "1.0.0"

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
	monitor := sysmon.NewMonitor(sysmon.NewGopsutilSource())
	svc := api.NewService(
		monitor,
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
		defer func() { _ = sdk.Close() }()
		dc = sdk
	}
	plat := &wailsPlatform{}
	svc.EnableDocker(dc, plat)
	svc.EnableCompose(dockerx.NewExecCompose())
	svc.EnableNetwork(netmon.NewMonitor(netmon.NewGopsutilSource()), netmon.NewTools())

	svc.SetConfigPath(path)
	svc.EnableDevEnv(devenv.RealProbe())
	if runtime2.GOOS != "windows" {
		svc.EnableLoginShell(devenv.LoginEnv, devenv.ProbeEnv)
	}
	if runtime2.GOOS == "linux" {
		svc.EnableServices(systemd.NewManager())
	}
	history, err := alerts.OpenHistory(filepath.Join(filepath.Dir(path), "alerts.json"))
	if err != nil {
		log.Warn("historial de alertas", "err", err)
	}
	svc.EnableAlerts(alerts.NewPlatformNotifier(), monitor, history)

	dist, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		return err
	}

	var quitting atomic.Bool

	return wails.Run(&options.App{
		Title:            "DevDeck",
		Width:            int(loaded.Window.Width),
		Height:           int(loaded.Window.Height),
		MinWidth:         640,
		MinHeight:        420,
		BackgroundColour: &options.RGBA{R: 16, G: 23, B: 32, A: 255}, // evita el destello blanco al abrir
		AssetServer:      &assetserver.Options{Assets: dist},
		Bind:             []any{svc.Bridge()},
		OnStartup: func(ctx context.Context) {
			em.ctx, plat.ctx = ctx, ctx
			svc.SetQuit(func() {
				quitting.Store(true)
				runtime.Quit(ctx)
			})
			startTray(ctx, svc, &quitting, log)
			svc.Startup(ctx)
		},
		OnBeforeClose: func(ctx context.Context) bool {
			w, h := runtime.WindowGetSize(ctx)
			svc.SaveWindow(w, h)
			// Con bandeja y «minimizar a la bandeja», cerrar la ventana solo la oculta.
			if !quitting.Load() && svc.HideOnClose() {
				runtime.WindowHide(ctx)
				svc.SetVisible(false)
				return true
			}
			svc.Shutdown()
			return false
		},
		Linux: &linux.Options{
			ProgramName:      "devdeck",
			WebviewGpuPolicy: linux.WebviewGpuPolicyOnDemand,
		},
	})
}

// startTray crea el icono de la bandeja si la sesión la soporta. Sin bandeja
// (p. ej. GNOME sin la extensión AppIndicator) la aplicación funciona igual,
// y cerrar la ventana sale en lugar de ocultarla.
func startTray(ctx context.Context, svc *api.Service, quitting *atomic.Bool, log *slog.Logger) {
	if !tray.Available() {
		log.Info("sin bandeja del sistema: se desactiva «minimizar a la bandeja»")
		return
	}
	t := &tray.Tray{}
	show := func() { runtime.WindowShow(ctx); runtime.WindowUnminimise(ctx); svc.SetVisible(true) }
	err := t.Start(trayIcon, "DevDeck", tray.Handlers{
		Show:   show,
		Toggle: show, // un clic en el icono siempre trae la ventana al frente
		Quit:   func() { quitting.Store(true); runtime.Quit(ctx) },
	})
	if err != nil {
		log.Warn("no se pudo crear la bandeja", "err", err)
		return
	}
	svc.SetTrayAvailable(true)
}
