// Package api conecta el backend (sysmon, config) con el frontend Svelte.
// No importa Wails: el transporte de eventos entra por la interfaz Emitter,
// lo que permite probar todo el ciclo de vida con -race y sin ventana.
package api

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/ivan/devdeck/internal/config"
	"github.com/ivan/devdeck/internal/sysmon"
)

const (
	EventSnapshot      = "snapshot"
	EventSnapshotError = "snapshot:error"
)

var tabs = []string{"dashboard", "docker", "network", "services", "alerts", "settings"}

// Emitter publica eventos al frontend.
type Emitter interface{ Emit(event string, data any) }

// Sampler lo implementa *sysmon.Monitor.
type Sampler interface {
	Sample(ctx context.Context) (sysmon.Snapshot, error)
	History() sysmon.History
	HasData() bool
}

// Saver lo implementa *config.Store.
type Saver interface{ Save(config.Config) error }

type Service struct {
	mon   Sampler
	ctl   sysmon.Controller
	cfg   *config.Holder
	store Saver
	emit  Emitter
	log   *slog.Logger

	version string
	// warmup y interval son campos para que los tests no esperen segundos.
	warmup   time.Duration
	interval func() time.Duration

	// starters asocia cada pestaña con el trabajo que necesita mientras es visible.
	starters map[string]func(context.Context)

	docker *dockerState
	net    *netState
	svc    *svcState
	alerts *alertState

	configPath string
	quit       func() // lo fija main: cierra de verdad la aplicación (no solo oculta la ventana)
	trayOK     bool

	mu         sync.Mutex
	root       context.Context
	rootCancel context.CancelFunc
	cancel     context.CancelFunc
	ctx        context.Context // contexto del muestreo activo
	active     string
	hidden     bool // ventana oculta o minimizada: no se muestrea nada salvo las alertas
	wg         sync.WaitGroup
}

func NewService(mon Sampler, ctl sysmon.Controller, cfg *config.Holder, store Saver, emit Emitter, log *slog.Logger, version string) *Service {
	s := &Service{
		mon: mon, ctl: ctl, cfg: cfg, store: store, emit: emit, log: log, version: version,
		// La primera lectura de CPU es un delta desde que se creó la fuente: sin
		// esta espera daría 0 %.
		warmup: 700 * time.Millisecond,
	}
	s.root, s.rootCancel = context.WithCancel(context.Background())
	s.interval = func() time.Duration { return time.Duration(s.cfg.Get().RefreshSeconds) * time.Second }
	s.starters = map[string]func(context.Context){"dashboard": s.dashboardLoop}
	return s
}

// Startup recibe el contexto de la aplicación; se cancela al cerrar.
func (s *Service) Startup(ctx context.Context) {
	s.mu.Lock()
	if s.rootCancel != nil {
		s.rootCancel()
	}
	s.root, s.rootCancel = context.WithCancel(ctx)
	root := s.root
	s.mu.Unlock()
	s.startAlerts(root)
}

// Shutdown cancela todo el trabajo en segundo plano (muestreo, descargas,
// operaciones de Compose, alertas…) y espera a que termine.
func (s *Service) Shutdown() {
	s.stop()
	s.mu.Lock()
	cancel := s.rootCancel
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	s.wg.Wait()
}

// SetQuit registra la función que cierra de verdad la aplicación.
func (s *Service) SetQuit(f func()) { s.quit = f }

// SetTrayAvailable indica si hay bandeja del sistema en esta sesión.
func (s *Service) SetTrayAvailable(ok bool) { s.mu.Lock(); s.trayOK = ok; s.mu.Unlock() }

// HideOnClose dice si cerrar la ventana debe ocultarla en lugar de salir.
func (s *Service) HideOnClose() bool {
	s.mu.Lock()
	ok := s.trayOK
	s.mu.Unlock()
	return ok && s.cfg.Get().MinimizeToTray
}

// stop cancela el muestreo activo sin esperar.
func (s *Service) stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cancelLocked()
	s.active = ""
}

// SaveWindow persiste el tamaño de la ventana.
func (s *Service) SaveWindow(w, h int) {
	c := s.cfg.Update(func(c *config.Config) { c.Window = config.Window{Width: float32(w), Height: float32(h)} })
	s.save(c)
}

func (s *Service) save(c config.Config) {
	if err := s.store.Save(c); err != nil {
		s.log.Error("guardar configuración", "err", err)
	}
}

// Bridge devuelve el objeto que se expone a JavaScript. Es un tipo aparte
// porque Wails enlaza todos los métodos exportados de lo que se le pasa, y
// Startup/Shutdown no deben ser invocables desde la página.
func (s *Service) Bridge() *Bridge { return &Bridge{s: s} }

type Bridge struct{ s *Service }

func (b *Bridge) GetState() State {
	c := b.s.cfg.Get()
	return State{Theme: string(c.Theme), RefreshSeconds: c.RefreshSeconds, LastTab: c.LastTab, Version: b.s.version, PublicIPEnabled: c.PublicIPEnabled, ServicesEnabled: b.s.svc != nil && b.s.svc.mgr != nil}
}

// SetActiveTab arranca el muestreo solo cuando la pestaña lo necesita.
func (b *Bridge) SetActiveTab(id string) {
	s := b.s
	if !slices.Contains(tabs, id) {
		s.log.Warn("pestaña desconocida", "id", id)
		return
	}
	s.mu.Lock()
	if s.active == id {
		s.mu.Unlock()
		return
	}
	s.cancelLocked()
	s.active = id
	if !s.hidden {
		s.startLocked()
	}
	s.mu.Unlock()

	s.save(s.cfg.Update(func(c *config.Config) { c.LastTab = id }))
}

// SetVisible pausa el muestreo de la pestaña activa mientras la ventana no se
// ve (oculta en la bandeja o minimizada) y lo reanuda al volver. Las alertas
// siguen funcionando porque tienen su propio bucle.
func (b *Bridge) SetVisible(visible bool) { b.s.SetVisible(visible) }

func (s *Service) SetVisible(visible bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hidden == !visible {
		return
	}
	s.hidden = !visible
	if s.hidden {
		s.cancelLocked()
	} else {
		s.startLocked()
	}
}

func (s *Service) cancelLocked() {
	if s.cancel != nil {
		s.cancel()
		s.cancel, s.ctx = nil, nil
	}
}

// startLocked arranca el trabajo de la pestaña activa, si lo tiene.
func (s *Service) startLocked() {
	start, ok := s.starters[s.active]
	if !ok {
		return
	}
	ctx, cancel := context.WithCancel(s.root)
	s.cancel, s.ctx = cancel, ctx
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		start(ctx)
	}()
}

// Refresh (F5) fuerza una lectura inmediata si el dashboard está activo.
func (b *Bridge) Refresh() {
	s := b.s
	s.mu.Lock()
	active, ctx := s.active, s.ctx
	s.mu.Unlock()
	if active != "dashboard" || ctx == nil {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.sample(ctx)
	}()
}

// Quit cierra la aplicación aunque esté activa la opción de minimizar a la bandeja.
func (b *Bridge) Quit() {
	if b.s.quit != nil {
		b.s.quit()
	}
}

func (b *Bridge) Terminate(pid int32) error { return b.s.ctl.Terminate(pid) }
func (b *Bridge) Kill(pid int32) error      { return b.s.ctl.Kill(pid) }
func (b *Bridge) Alive(pid int32) bool      { return b.s.ctl.Alive(pid) }

func (s *Service) dashboardLoop(ctx context.Context) {
	if !s.mon.HasData() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(s.warmup):
		}
	}
	s.sample(ctx)
	timer := time.NewTimer(s.interval())
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			s.sample(ctx)
			timer.Reset(s.interval())
		}
	}
}

func (s *Service) sample(ctx context.Context) {
	snap, err := s.mon.Sample(ctx)
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		s.log.Warn("muestreo de sistema", "err", err)
	}
	if !s.mon.HasData() {
		msg := "sin datos"
		if err != nil {
			msg = err.Error()
		}
		s.emit.Emit(EventSnapshotError, msg)
		return
	}
	warning := ""
	if err != nil {
		warning = err.Error()
	}
	secs := int(s.interval() / time.Second)
	s.emit.Emit(EventSnapshot, ToSnapshotDTO(snap, s.mon.History(), secs, warning))
}
