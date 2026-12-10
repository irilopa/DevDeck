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
	"sync"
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

// wailsEmitter publica eventos al frontend de forma segura entre goroutines.
// El contexto no existe hasta OnStartup, de ahí que se asigne al arrancar.
type wailsEmitter struct {
	mu  sync.RWMutex
	ctx context.Context
}

func (e *wailsEmitter) setContext(ctx context.Context) {
	e.mu.Lock()
	e.ctx = ctx
	e.mu.Unlock()
}

func (e *wailsEmitter) Emit(name string, data any) {
	e.mu.RLock()
	ctx := e.ctx
	e.mu.RUnlock()
	if ctx != nil {
		runtime.EventsEmit(ctx, name, data)
	}
}

func main() {
	if err := run(); err != nil {
		slog.Error("devdeck", "err", err)
		os.Exit(1)
	}
}

func run() error {
	log, logPath, logCloser := logging.NewProduction()
	if logCloser != nil {
		defer func() { _ = logCloser.Close() }()
	}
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
	log.Info("arrancando", "version", version, "config", path, "log", logPath)

	em := &wailsEmitter{}
	monitor := sysmon.NewMonitor(sysmon.NewGopsutilSource())
	svc := api.NewService(
		monitor,
		sysmon.SignalController{},
		config.NewHolder(loaded), store, em, log, version,
	)
	svc.SetConfigPath(path)
	svc.SetLogPath(logPath)
	if cfgErr != nil {
		svc.SetConfigWarning(cfgErr.Error())
	}

	dc := dockerx.NewLazySDK()
	defer func() { _ = dc.Close() }()

	plat := &wailsPlatform{}
	svc.EnableDocker(dc, plat)
	svc.EnableCompose(dockerx.NewExecCompose())
	svc.EnableNetwork(netmon.NewMonitor(netmon.NewGopsutilSource()), netmon.NewTools())
	svc.EnableDevEnv(devenv.RealProbe())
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
	var sysTray *tray.Tray
	var appCtx atomic.Pointer[context.Context]

	showWindow := func() {
		p := appCtx.Load()
		if p == nil {
			return
		}
		ctx := *p
		svc.SetWindowVisible(true)
		runtime.WindowShow(ctx)
		runtime.WindowUnminimise(ctx)
	}

	return wails.Run(&options.App{
		Title:            "DevDeck",
		Width:            int(loaded.Window.Width),
		Height:           int(loaded.Window.Height),
		MinWidth:         640,
		MinHeight:        420,
		BackgroundColour: &options.RGBA{R: 16, G: 23, B: 32, A: 255}, // evita el destello blanco al abrir
		AssetServer:      &assetserver.Options{Assets: dist},
		Bind:             []any{svc.Bridge()},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "devdeck-9c4e2a1b-7f3d-4e8a-b5c1-2d6f8a0e3b9c",
			OnSecondInstanceLaunch: func(_ options.SecondInstanceData) {
				showWindow()
			},
		},
		OnStartup: func(ctx context.Context) {
			appCtx.Store(&ctx)
			em.setContext(ctx)
			plat.setContext(ctx)
			svc.SetQuit(func() {
				quitting.Store(true)
				runtime.Quit(ctx)
			})
			sysTray = startTray(showWindow, func() {
				quitting.Store(true)
				runtime.Quit(ctx)
			}, svc, log)
			svc.Startup(ctx)
		},
		OnBeforeClose: func(ctx context.Context) bool {
			w, h := runtime.WindowGetSize(ctx)
			svc.SaveWindow(w, h)
			// Con bandeja y «minimizar a la bandeja», cerrar la ventana la oculta y
			// suspende el muestreo de la pestaña activa dejando solo las alertas.
			if !quitting.Load() && svc.HideOnClose() {
				svc.SetWindowVisible(false)
				runtime.WindowHide(ctx)
				return true
			}
			svc.Shutdown()
			return false
		},
		OnShutdown: func(_ context.Context) {
			if sysTray != nil {
				sysTray.Stop()
			}
			svc.Shutdown()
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
func startTray(show, quit func(), svc *api.Service, log *slog.Logger) *tray.Tray {
	if !tray.Available() {
		log.Info("sin bandeja del sistema: se desactiva «minimizar a la bandeja»")
		return nil
	}
	t := &tray.Tray{}
	err := t.Start(trayIcon, "DevDeck", tray.Handlers{
		Show:   show,
		Toggle: show, // un clic en el icono siempre trae la ventana al frente
		Quit:   quit,
	})
	if err != nil {
		log.Warn("no se pudo crear la bandeja", "err", err)
		return nil
	}
	svc.SetTrayAvailable(true)
	return t
}
