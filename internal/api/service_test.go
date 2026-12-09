package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ivan/devdeck/internal/config"
	"github.com/ivan/devdeck/internal/sysmon"
)

type event struct {
	name string
	data any
}

type recorder struct {
	mu sync.Mutex
	ev []event
}

func (r *recorder) Emit(name string, data any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ev = append(r.ev, event{name, data})
}

func (r *recorder) count(name string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, e := range r.ev {
		if e.name == name {
			n++
		}
	}
	return n
}

func (r *recorder) first(name string) (event, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range r.ev {
		if e.name == name {
			return e, true
		}
	}
	return event{}, false
}

type fakeSampler struct {
	calls atomic.Int32
	err   error
	data  atomic.Bool
}

func (f *fakeSampler) Sample(context.Context) (sysmon.Snapshot, error) {
	f.calls.Add(1)
	if f.err != nil && !f.data.Load() {
		return sysmon.Snapshot{}, f.err
	}
	f.data.Store(true)
	return sysmon.Snapshot{
		At: time.Unix(100, 0), CPUTotal: 42, CPUCores: []float64{40, 44},
		Mem: sysmon.Memory{Total: 1000, Used: 400, UsedPercent: 40},
	}, f.err
}
func (f *fakeSampler) History() sysmon.History { return sysmon.History{CPU: []float64{1, 2}} }
func (f *fakeSampler) HasData() bool           { return f.data.Load() }

type fakeStore struct {
	mu    sync.Mutex
	saved []config.Config
	err   error
}

func (f *fakeStore) Save(c config.Config) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.saved = append(f.saved, c)
	return f.err
}
func (f *fakeStore) last() config.Config {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.saved[len(f.saved)-1]
}

type fakeCtl struct {
	terminated, killed []int32
	err                error
	alive              bool
}

func (f *fakeCtl) Terminate(pid int32) error { f.terminated = append(f.terminated, pid); return f.err }
func (f *fakeCtl) Kill(pid int32) error      { f.killed = append(f.killed, pid); return f.err }
func (f *fakeCtl) Alive(int32) bool          { return f.alive }

func newTestService(t *testing.T, mon *fakeSampler) (*Service, *recorder, *fakeStore) {
	t.Helper()
	rec, st := &recorder{}, &fakeStore{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := NewService(mon, &fakeCtl{}, config.NewHolder(config.Default()), st, rec, log, "test")
	s.warmup = 0
	s.interval = func() time.Duration { return 5 * time.Millisecond }
	t.Cleanup(s.Shutdown)
	return s, rec, st
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timeout esperando: %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func TestDashboardEmitsSnapshots(t *testing.T) {
	s, rec, _ := newTestService(t, &fakeSampler{})
	s.Bridge().SetActiveTab("dashboard")
	waitFor(t, "3 snapshots", func() bool { return rec.count(EventSnapshot) >= 3 })

	e, _ := rec.first(EventSnapshot)
	dto, ok := e.data.(SnapshotDTO)
	if !ok {
		t.Fatalf("tipo inesperado %T", e.data)
	}
	if dto.CPUTotal != 42 || dto.Mem.UsedPercent != 40 || dto.HistoryLen != sysmon.HistoryLen {
		t.Fatalf("dto: %+v", dto)
	}
}

func TestLeavingDashboardStopsSampling(t *testing.T) {
	mon := &fakeSampler{}
	s, rec, _ := newTestService(t, mon)
	b := s.Bridge()
	b.SetActiveTab("dashboard")
	waitFor(t, "primer snapshot", func() bool { return rec.count(EventSnapshot) >= 1 })

	b.SetActiveTab("docker")
	s.wg.Wait() // la goroutine debe terminar: si hay fuga, el test se cuelga
	calls := mon.calls.Load()
	time.Sleep(40 * time.Millisecond)
	if mon.calls.Load() != calls {
		t.Fatal("sigue muestreando fuera del dashboard")
	}

	b.SetActiveTab("dashboard")
	waitFor(t, "reanuda", func() bool { return mon.calls.Load() > calls })
}

func TestSetActiveTabSameTabDoesNotRestart(t *testing.T) {
	s, _, st := newTestService(t, &fakeSampler{})
	b := s.Bridge()
	b.SetActiveTab("dashboard")
	b.SetActiveTab("dashboard")
	if n := len(st.saved); n != 1 {
		t.Fatalf("guardados = %d, want 1", n)
	}
}

func TestSetActiveTabUnknownIgnoredAndLastTabPersisted(t *testing.T) {
	s, _, st := newTestService(t, &fakeSampler{})
	b := s.Bridge()
	b.SetActiveTab("no-existe")
	if len(st.saved) != 0 || b.GetState().LastTab != "dashboard" {
		t.Fatal("una pestaña desconocida no debe cambiar nada")
	}
	b.SetActiveTab("network")
	if st.last().LastTab != "network" || b.GetState().LastTab != "network" {
		t.Fatalf("LastTab no persistido: %+v", st.last())
	}
}

func TestRefreshOnlyWhenDashboardActive(t *testing.T) {
	mon := &fakeSampler{}
	s, _, _ := newTestService(t, mon)
	s.interval = func() time.Duration { return time.Hour } // solo cuenta el refresco manual
	b := s.Bridge()

	b.Refresh()
	s.wg.Wait()
	if mon.calls.Load() != 0 {
		t.Fatal("Refresh sin dashboard no debe muestrear")
	}
	b.SetActiveTab("dashboard")
	waitFor(t, "muestra inicial", func() bool { return mon.calls.Load() == 1 })
	b.Refresh()
	waitFor(t, "muestra por F5", func() bool { return mon.calls.Load() == 2 })
}

func TestTotalFailureEmitsErrorEvent(t *testing.T) {
	s, rec, _ := newTestService(t, &fakeSampler{err: errors.New("boom")})
	s.Bridge().SetActiveTab("dashboard")
	waitFor(t, "evento de error", func() bool { return rec.count(EventSnapshotError) >= 1 })
	if rec.count(EventSnapshot) != 0 {
		t.Fatal("no debe emitir snapshot sin datos")
	}
	e, _ := rec.first(EventSnapshotError)
	if e.data != "boom" {
		t.Fatalf("mensaje: %v", e.data)
	}
}

func TestPartialFailureCarriesWarning(t *testing.T) {
	mon := &fakeSampler{err: errors.New("disco: sin permiso")}
	mon.data.Store(true) // ya hay datos: el fallo es parcial
	s, rec, _ := newTestService(t, mon)
	s.Bridge().SetActiveTab("dashboard")
	waitFor(t, "snapshot", func() bool { return rec.count(EventSnapshot) >= 1 })
	e, _ := rec.first(EventSnapshot)
	if w := e.data.(SnapshotDTO).Warning; w != "disco: sin permiso" {
		t.Fatalf("warning = %q", w)
	}
}

func TestShutdownCancelsParentContext(t *testing.T) {
	mon := &fakeSampler{}
	s, _, _ := newTestService(t, mon)
	ctx, cancel := context.WithCancel(context.Background())
	s.Startup(ctx)
	s.Bridge().SetActiveTab("dashboard")
	cancel() // cierre de la aplicación
	done := make(chan struct{})
	go func() { s.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("la goroutine no terminó al cancelar el contexto de la app")
	}
}

func TestSaveWindow(t *testing.T) {
	s, _, st := newTestService(t, &fakeSampler{})
	s.SaveWindow(1400, 900)
	if w := st.last().Window; w.Width != 1400 || w.Height != 900 {
		t.Fatalf("window: %+v", w)
	}
	s.SaveWindow(10, 10) // diminuta: Normalize restaura el tamaño por defecto
	if w := st.last().Window; w != config.Default().Window {
		t.Fatalf("window: %+v", w)
	}
}

func TestSaveErrorDoesNotPanic(t *testing.T) {
	s, _, st := newTestService(t, &fakeSampler{})
	st.err = errors.New("disco lleno")
	s.Bridge().SetActiveTab("docker")
}

func TestProcessActionsDelegate(t *testing.T) {
	ctl := &fakeCtl{alive: true, err: errors.New("denegado")}
	s := NewService(&fakeSampler{}, ctl, config.NewHolder(config.Default()), &fakeStore{}, &recorder{}, slog.New(slog.NewTextHandler(io.Discard, nil)), "t")
	b := s.Bridge()
	if err := b.Terminate(7); err == nil || !slices.Equal(ctl.terminated, []int32{7}) {
		t.Fatalf("terminate: %v %v", err, ctl.terminated)
	}
	if err := b.Kill(8); err == nil || !slices.Equal(ctl.killed, []int32{8}) {
		t.Fatalf("kill: %v %v", err, ctl.killed)
	}
	if !b.Alive(9) {
		t.Fatal("alive")
	}
}

func TestGetState(t *testing.T) {
	s, _, _ := newTestService(t, &fakeSampler{})
	st := s.Bridge().GetState()
	if st.Theme != "dark" || st.RefreshSeconds != 2 || st.Version != "test" {
		t.Fatalf("state: %+v", st)
	}
}

// El frontend (types.ts) depende de estas claves exactas.
func TestSnapshotJSONContract(t *testing.T) {
	snap := sysmon.Snapshot{
		At: time.Unix(1, 0), CPUCores: nil,
		Disks:  []sysmon.Disk{{Mount: "/"}},
		TopCPU: []sysmon.Process{{PID: 1, Name: "x"}},
	}
	raw, err := json.Marshal(ToSnapshotDTO(snap, sysmon.History{}, 2, ""))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	_ = json.Unmarshal(raw, &m)

	want := []string{"at", "cpuTotal", "cpuCores", "mem", "swap", "disks", "load", "uptimeSec", "topCpu", "topMem", "history", "historyLen", "intervalSec"}
	for _, k := range want {
		if _, ok := m[k]; !ok {
			t.Errorf("falta la clave %q", k)
		}
	}
	if _, ok := m["warning"]; ok {
		t.Error("warning vacío debe omitirse")
	}
	// Nunca null: el frontend itera estos campos directamente.
	for _, k := range []string{"cpuCores", "disks", "topCpu", "topMem"} {
		if _, isNil := m[k].(map[string]any); isNil || m[k] == nil {
			t.Errorf("%s no debe ser null", k)
		}
	}
	h := m["history"].(map[string]any)
	for _, k := range []string{"cpu", "mem", "swap"} {
		if h[k] == nil {
			t.Errorf("history.%s no debe ser null", k)
		}
	}
	mem := m["mem"].(map[string]any)
	for _, k := range []string{"total", "used", "available", "cached", "usedPercent"} {
		if _, ok := mem[k]; !ok {
			t.Errorf("mem.%s ausente", k)
		}
	}
	p := m["topCpu"].([]any)[0].(map[string]any)
	for _, k := range []string{"pid", "name", "cpu", "rss", "memPercent"} {
		if _, ok := p[k]; !ok {
			t.Errorf("proc.%s ausente", k)
		}
	}
}

func TestHiddenWindowPausesSampling(t *testing.T) {
	mon := &fakeSampler{}
	s, rec, _ := newTestService(t, mon)
	b := s.Bridge()
	b.SetActiveTab("dashboard")
	waitFor(t, "primer snapshot", func() bool { return rec.count(EventSnapshot) >= 1 })

	b.SetVisible(false)
	s.wg.Wait() // el bucle debe terminar al ocultar la ventana
	calls := mon.calls.Load()
	time.Sleep(40 * time.Millisecond)
	if mon.calls.Load() != calls {
		t.Fatal("sigue muestreando con la ventana oculta")
	}
	b.Refresh()
	s.wg.Wait()
	if mon.calls.Load() != calls {
		t.Fatal("F5 con la ventana oculta no debe muestrear")
	}

	b.SetVisible(true)
	waitFor(t, "reanuda al mostrarse", func() bool { return mon.calls.Load() > calls })
}

func TestTabChangeWhileHiddenStartsOnShow(t *testing.T) {
	mon := &fakeSampler{}
	s, _, st := newTestService(t, mon)
	b := s.Bridge()
	b.SetVisible(false)
	b.SetVisible(false) // repetido: sin efecto
	b.SetActiveTab("dashboard")
	s.wg.Wait()
	if mon.calls.Load() != 0 {
		t.Fatal("no debe muestrear mientras la ventana está oculta")
	}
	if st.last().LastTab != "dashboard" {
		t.Fatal("la pestaña debe recordarse aunque la ventana esté oculta")
	}
	b.SetVisible(true)
	b.SetVisible(true)
	waitFor(t, "arranca al mostrarse", func() bool { return mon.calls.Load() >= 1 })
}
