package api

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ivan/devdeck/internal/alerts"
	"github.com/ivan/devdeck/internal/config"
	"github.com/ivan/devdeck/internal/devenv"
	"github.com/ivan/devdeck/internal/dockerx"
	"github.com/ivan/devdeck/internal/sysmon"
	"github.com/ivan/devdeck/internal/systemd"
)

// ---- servicios ----

type fakeSvc struct {
	mu    sync.Mutex
	units []systemd.Unit
	did   []string
	doErr error
	logs  *fakeJournal
}

type fakeJournal struct {
	ch     chan systemd.LogLine
	closed chan struct{}
	once   sync.Once
}

func newJournal() *fakeJournal {
	return &fakeJournal{ch: make(chan systemd.LogLine, 8), closed: make(chan struct{})}
}
func (j *fakeJournal) Next() (systemd.LogLine, error) {
	select {
	case l, ok := <-j.ch:
		if !ok {
			return systemd.LogLine{}, io.EOF
		}
		return l, nil
	case <-j.closed:
		return systemd.LogLine{}, io.EOF
	}
}
func (j *fakeJournal) Close() error { j.once.Do(func() { close(j.closed) }); return nil }

func (f *fakeSvc) List(_ context.Context, sc systemd.Scope) ([]systemd.Unit, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !sc.Valid() {
		return nil, errors.New("ámbito no válido")
	}
	return slices.Clone(f.units), nil
}
func (f *fakeSvc) Do(_ context.Context, sc systemd.Scope, unit, action string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !systemd.Actions[action] || !systemd.ValidUnit(unit) {
		return errors.New("rechazado por el gestor")
	}
	f.did = append(f.did, string(sc)+":"+action+":"+unit)
	return f.doErr
}
func (f *fakeSvc) Logs(_ context.Context, sc systemd.Scope, unit string, tail int) (systemd.LogReader, error) {
	return f.logs, nil
}

func newSvcService(t *testing.T) (*Service, *recorder, *fakeSvc) {
	t.Helper()
	s, rec, _ := newTestService(t, &fakeSampler{})
	f := &fakeSvc{logs: newJournal(), units: []systemd.Unit{{Name: "ssh.service", Active: "active", Sub: "running", Enabled: "enabled", Description: "OpenBSD Secure Shell"}}}
	probe := devenv.Probe{
		LookPath: func(string) (string, error) { return "", errors.New("no") },
		Run:      func(context.Context, string, ...string) (string, error) { return "", nil },
	}
	s.EnableServices(f)
	s.EnableDevEnv(probe)
	s.svc.environ = func() []string { return []string{"B=2", "GITHUB_TOKEN=xyz", "A=1"} }
	return s, rec, f
}

func TestListServicesMapsUnits(t *testing.T) {
	s, _, _ := newSvcService(t)
	list, err := s.Bridge().ListServices("system")
	if err != nil || len(list) != 1 || list[0].Name != "ssh.service" || list[0].Enabled != "enabled" || list[0].Sub != "running" {
		t.Fatalf("%+v %v", list, err)
	}
	if _, err := s.Bridge().ListServices("root"); err == nil {
		t.Fatal("ámbito inválido")
	}
}

func TestServiceActionDelegatesAndPropagatesErrors(t *testing.T) {
	s, _, f := newSvcService(t)
	b := s.Bridge()
	if err := b.ServiceAction("system", "ssh.service", "restart"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.did, []string{"system:restart:ssh.service"}) {
		t.Fatal(f.did)
	}
	if err := b.ServiceAction("system", "ssh.service", "poweroff"); err == nil {
		t.Fatal("acción no permitida")
	}
	f.doErr = errors.New("autorización denegada: Access denied")
	if err := b.ServiceAction("system", "ssh.service", "stop"); err == nil || !strings.Contains(err.Error(), "denegada") {
		t.Fatalf("el motivo debe llegar a la interfaz: %v", err)
	}
}

func TestServiceLogsStreamAndStop(t *testing.T) {
	s, rec, f := newSvcService(t)
	b := s.Bridge()
	id, err := b.StartServiceLogs("system", "ssh.service", 50)
	if err != nil || !strings.HasPrefix(id, "svc-") {
		t.Fatalf("%q %v", id, err)
	}
	f.logs.ch <- systemd.LogLine{TS: "2026-12-06T10:00:00Z", Text: "Started ssh", Err: false}
	f.logs.ch <- systemd.LogLine{Text: "fatal", Err: true}
	waitFor(t, "líneas", func() bool {
		n := 0
		for _, e := range rec.all(EventDockerLogs) {
			if bt := e.data.(LogBatchDTO); bt.Stream == id {
				n += len(bt.Lines)
			}
		}
		return n == 2
	})
	b.StopLogs(id) // el mismo StopLogs que Docker enruta al conjunto de servicios
	select {
	case <-f.logs.closed:
	case <-time.After(time.Second):
		t.Fatal("StopLogs debe cerrar el lector de journalctl")
	}
}

func TestServiceLogsLimitAndShutdownStopsThem(t *testing.T) {
	s, _, f := newSvcService(t)
	b := s.Bridge()
	if _, err := b.StartServiceLogs("system", "a.service", 1); err != nil {
		t.Fatal(err)
	}
	f.logs = newJournal()
	if _, err := b.StartServiceLogs("user", "b.service", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := b.StartServiceLogs("user", "c.service", 1); err == nil {
		t.Fatal("máximo 2 registros de servicios a la vez")
	}
	done := make(chan struct{})
	go func() { s.Shutdown(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Shutdown no debe quedarse esperando a flujos abiertos")
	}
}

func TestEnvAndToolsMasking(t *testing.T) {
	s, _, _ := newSvcService(t)
	b := s.Bridge()
	env, err := b.ListEnv()
	if err != nil || len(env) != 3 {
		t.Fatalf("%+v %v", env, err)
	}
	names := []string{}
	for _, e := range env {
		names = append(names, e.Name)
		if e.Name == "GITHUB_TOKEN" {
			if !e.Secret || e.Value != "" {
				t.Fatalf("el token debe marcarse secreto y no viajar en claro: %+v", e)
			}
		}
	}
	if !slices.Equal(names, []string{"A", "B", "GITHUB_TOKEN"}) {
		t.Fatalf("%v", names)
	}
	val, err := b.RevealEnv("GITHUB_TOKEN")
	if err != nil || val != "xyz" {
		t.Fatalf("RevealEnv: %q %v", val, err)
	}
	if _, err := b.RevealEnv("NO_EXISTE"); err == nil {
		t.Fatal("RevealEnv de variable inexistente debe fallar")
	}
	tools, err := b.ToolVersions()
	if err != nil || len(tools) == 0 || tools[0].Found {
		t.Fatalf("%+v %v", tools, err)
	}
}

func TestLeavingServicesStopsLogStreams(t *testing.T) {
	s, _, f := newSvcService(t)
	b := s.Bridge()
	b.SetActiveTab("services")
	if _, err := b.StartServiceLogs("system", "ssh.service", 10); err != nil {
		t.Fatal(err)
	}
	b.SetActiveTab("settings")
	select {
	case <-f.logs.closed:
	case <-time.After(time.Second):
		t.Fatal("al salir de Servicios deben cerrarse los flujos de journalctl")
	}
}

func TestServicesDisabled(t *testing.T) {
	s, _, _ := newTestService(t, &fakeSampler{})
	b := s.Bridge()
	if _, err := b.ListServices("system"); err == nil {
		t.Fatal("sin EnableServices")
	}
	if _, err := b.ListEnv(); err == nil {
		t.Fatal("env")
	}
	b.StopLogs("svc-1") // no debe fallar
}

// ---- ajustes ----

func goodSettings() SettingsDTO {
	return SettingsDTO{Theme: "light", RefreshSeconds: 5, CPU: 80, RAM: 70, Disk: 95, MinimizeToTray: true, Notifications: false, PublicIPEnabled: true}
}

func TestSaveSettingsPersistsAndAppliesLive(t *testing.T) {
	s, _, st := newTestService(t, &fakeSampler{})
	b := s.Bridge()
	got, err := b.SaveSettings(goodSettings())
	if err != nil {
		t.Fatal(err)
	}
	if got.Theme != "light" || got.RefreshSeconds != 5 || got.CPU != 80 || !got.MinimizeToTray || got.Notifications {
		t.Fatalf("%+v", got)
	}
	c := s.cfg.Get()
	if c.Theme != config.ThemeLight || c.Thresholds.RAM != 70 || !c.PublicIPEnabled || c.Notifications {
		t.Fatalf("%+v", c)
	}
	if len(st.saved) == 0 || st.saved[len(st.saved)-1].RefreshSeconds != 5 {
		t.Fatal("debe guardarse en disco")
	}
	if st := b.GetState(); st.Theme != "light" || st.RefreshSeconds != 5 || !st.PublicIPEnabled {
		t.Fatalf("GetState refleja los ajustes: %+v", st)
	}
	if b.GetSettings().Disk != 95 {
		t.Fatal("GetSettings")
	}
}

func TestSaveSettingsRejectsInvalid(t *testing.T) {
	s, _, st := newTestService(t, &fakeSampler{})
	b := s.Bridge()
	before := s.cfg.Get()
	mut := func(f func(*SettingsDTO)) SettingsDTO { d := goodSettings(); f(&d); return d }
	for name, in := range map[string]SettingsDTO{
		"tema":         mut(func(d *SettingsDTO) { d.Theme = "neon" }),
		"intervalo 0":  mut(func(d *SettingsDTO) { d.RefreshSeconds = 0 }),
		"intervalo 11": mut(func(d *SettingsDTO) { d.RefreshSeconds = 11 }),
		"cpu 0":        mut(func(d *SettingsDTO) { d.CPU = 0 }),
		"ram 101":      mut(func(d *SettingsDTO) { d.RAM = 101 }),
		"disco -5":     mut(func(d *SettingsDTO) { d.Disk = -5 }),
	} {
		if _, err := b.SaveSettings(in); err == nil {
			t.Errorf("%s debería rechazarse", name)
		}
	}
	if !reflect.DeepEqual(s.cfg.Get(), before) || len(st.saved) != 0 {
		t.Fatal("un ajuste inválido no cambia nada")
	}
}

func TestSaveSettingsPropagatesStoreErrorAndKeepsMemoryConsistent(t *testing.T) {
	s, _, st := newTestService(t, &fakeSampler{})
	before := s.cfg.Get()
	st.err = errors.New("disco de solo lectura")
	if _, err := s.Bridge().SaveSettings(goodSettings()); err == nil {
		t.Fatal("un fallo de escritura en disco debe propagarse a la interfaz")
	}
	if !reflect.DeepEqual(s.cfg.Get(), before) {
		t.Fatal("si falla el guardado en disco no debe desincronizarse la memoria")
	}
}

func TestHideOnCloseNeedsTrayAndSetting(t *testing.T) {
	s, _, _ := newTestService(t, &fakeSampler{})
	b := s.Bridge()
	in := goodSettings()
	in.MinimizeToTray = true
	_, _ = b.SaveSettings(in)
	if s.HideOnClose() {
		t.Fatal("sin bandeja disponible, cerrar la ventana sale")
	}
	s.SetTrayAvailable(true)
	if !s.HideOnClose() || !b.GetSettings().TrayAvailable {
		t.Fatal("con bandeja y ajuste, se oculta")
	}
	in.MinimizeToTray = false
	_, _ = b.SaveSettings(in)
	if s.HideOnClose() {
		t.Fatal("ajuste desactivado")
	}
}

func TestQuitCallsRegisteredFunc(t *testing.T) {
	s, _, _ := newTestService(t, &fakeSampler{})
	s.Bridge().Quit() // sin función: no entra en pánico
	var called atomic.Bool
	s.SetQuit(func() { called.Store(true) })
	s.Bridge().Quit()
	if !called.Load() {
		t.Fatal("Quit debe invocar la función de main")
	}
}

// ---- alertas ----

type fakeLoad struct {
	mu   sync.Mutex
	snap sysmon.Snapshot
}

func (f *fakeLoad) set(cpu, mem float64, disk float64) {
	f.mu.Lock()
	f.snap = sysmon.Snapshot{At: time.Now(), CPUTotal: cpu, Mem: sysmon.Memory{UsedPercent: mem},
		Disks: []sysmon.Disk{{Mount: "/", UsedPercent: disk}, {Mount: "/home", UsedPercent: 10}}}
	f.mu.Unlock()
}
func (f *fakeLoad) Sample(context.Context) (sysmon.Snapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.snap, nil
}
func (f *fakeLoad) History() sysmon.History { return sysmon.History{} }
func (f *fakeLoad) HasData() bool           { return true }
func (f *fakeLoad) SampleAlerts(ctx context.Context) (sysmon.AlertMetrics, error) {
	snap, err := f.Sample(ctx)
	return sysmon.AlertMetrics{CPUTotal: snap.CPUTotal, CPUOK: true, Mem: snap.Mem, MemOK: true, Disks: snap.Disks, DisksOK: true}, err
}

type fakeNotifier struct {
	mu  sync.Mutex
	got []string
	urg []bool
	err error
}

func (n *fakeNotifier) Notify(_ context.Context, title, body string, urgent bool) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.got = append(n.got, title+" | "+body)
	n.urg = append(n.urg, urgent)
	return n.err
}
func (n *fakeNotifier) count() int { n.mu.Lock(); defer n.mu.Unlock(); return len(n.got) }

func newAlertService(t *testing.T, notifier alerts.Notifier) (*Service, *recorder, *fakeLoad) {
	t.Helper()
	load := &fakeLoad{}
	load.set(10, 10, 10)
	rec := &recorder{}
	s := NewService(load, &fakeCtl{}, config.NewHolder(config.Default()), &fakeStore{}, rec, discardLogger(), "test")
	s.interval = func() time.Duration { return time.Millisecond }
	s.EnableAlerts(notifier, load, &alerts.History{})
	s.alerts.first = time.Millisecond
	s.alerts.every = func() time.Duration { return 2 * time.Millisecond }
	s.alerts.eval = alerts.NewEvaluator(3, time.Hour, 5)
	t.Cleanup(s.Shutdown)
	s.Startup(context.Background())
	return s, rec, load
}

func TestAlertsFireOnceAfterThreeSamplesWithoutAnyTab(t *testing.T) {
	n := &fakeNotifier{}
	s, rec, load := newAlertService(t, n)
	load.set(97, 10, 10) // CPU ≥ 90 (umbral por defecto) de forma sostenida
	waitFor(t, "alerta de CPU", func() bool { return n.count() >= 1 })
	time.Sleep(40 * time.Millisecond)
	if n.count() != 1 || rec.count(EventAlert) != 1 {
		t.Fatalf("un solo aviso por episodio: notif=%d eventos=%d", n.count(), rec.count(EventAlert))
	}
	a := rec.all(EventAlert)[0].data.(AlertDTO)
	if a.Key != "cpu" || a.Value != 97 || a.Threshold != 90 || !strings.Contains(a.Title, "CPU") {
		t.Fatalf("%+v", a)
	}
	if !n.urg[0] {
		t.Fatal("≥95 % es urgente")
	}
	history := s.Bridge().AlertHistory()
	if len(history) != 1 || history[0].Key != a.Key || history[0].Value != a.Value || history[0].Threshold != a.Threshold || history[0].At <= 0 {
		t.Fatalf("historial: %+v", history)
	}
}

func TestAlertsCoverRAMAndEachDisk(t *testing.T) {
	n := &fakeNotifier{}
	s, rec, load := newAlertService(t, n)
	load.set(10, 93, 96)
	waitFor(t, "ram y disco", func() bool { return rec.count(EventAlert) >= 2 })
	keys := []string{}
	for _, e := range rec.all(EventAlert) {
		a := e.data.(AlertDTO)
		keys = append(keys, a.Key)
		if a.Critical != (a.Key == "disk:/") {
			t.Errorf("gravedad incorrecta para %s: %t", a.Key, a.Critical)
		}
	}
	slices.Sort(keys)
	if !slices.Equal(keys, []string{"disk:/", "ram"}) {
		t.Fatalf("%v (/home al 10 %% no avisa)", keys)
	}
	for _, entry := range s.Bridge().AlertHistory() {
		if entry.Critical != (entry.Key == "disk:/") {
			t.Errorf("gravedad incorrecta en historial para %s: %t", entry.Key, entry.Critical)
		}
	}
}

func TestAlertsRespectNotificationsSetting(t *testing.T) {
	n := &fakeNotifier{}
	s, rec, load := newAlertService(t, n)
	s.cfg.Update(func(c *config.Config) { c.Notifications = false })
	load.set(99, 99, 99)
	time.Sleep(60 * time.Millisecond)
	if n.count() != 0 || rec.count(EventAlert) != 0 {
		t.Fatal("con las notificaciones desactivadas no se avisa")
	}
}

func TestAlertsUseConfiguredThresholds(t *testing.T) {
	n := &fakeNotifier{}
	s, rec, load := newAlertService(t, n)
	s.cfg.Update(func(c *config.Config) { c.Thresholds.CPU = 30 })
	load.set(35, 10, 10)
	waitFor(t, "umbral 30", func() bool { return rec.count(EventAlert) >= 1 })
	if a := rec.all(EventAlert)[0].data.(AlertDTO); a.Threshold != 30 {
		t.Fatalf("%+v", a)
	}
}

func TestAlertsSurviveNotifierFailureAndStillEmitEvent(t *testing.T) {
	n := &fakeNotifier{err: alerts.ErrUnavailable}
	_, rec, load := newAlertService(t, n)
	load.set(99, 10, 10)
	waitFor(t, "evento en la app aunque no haya notify-send", func() bool { return rec.count(EventAlert) >= 1 })
}

func TestAlertsStopOnShutdown(t *testing.T) {
	n := &fakeNotifier{}
	s, _, _ := newAlertService(t, n)
	done := make(chan struct{})
	go func() { s.Shutdown(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("el bucle de alertas debe terminar con Shutdown")
	}
}

func TestClearAlertHistoryAndIgnoredMounts(t *testing.T) {
	n := &fakeNotifier{}
	s, rec, load := newAlertService(t, n)
	s.cfg.Update(func(c *config.Config) { c.IgnoredMounts = "/, /boot/efi" })
	load.set(10, 10, 99) // "/" está ignorado: no debe disparar alerta
	time.Sleep(40 * time.Millisecond)
	if rec.count(EventAlert) != 0 {
		t.Fatal("un punto de montaje excluido no debe emitir alertas")
	}

	s.cfg.Update(func(c *config.Config) { c.IgnoredMounts = "" })
	waitFor(t, "alerta de disco /", func() bool { return len(s.Bridge().AlertHistory()) == 1 })
	if err := s.Bridge().ClearAlertHistory(); err != nil {
		t.Fatal(err)
	}
	if len(s.Bridge().AlertHistory()) != 0 {
		t.Fatal("ClearAlertHistory debe vaciar el historial")
	}
}

func TestContainerCrashAlertsAndUserStopSuppression(t *testing.T) {
	load := &fakeLoad{}
	load.set(10, 10, 10)
	rec := &recorder{}
	n := &fakeNotifier{}
	s := NewService(load, &fakeCtl{}, config.NewHolder(config.Default()), &fakeStore{}, rec, discardLogger(), "1.2.3")
	fd, fp := newFakeDocker(), &fakePlatform{}
	s.EnableDocker(fd, fp)
	s.EnableAlerts(n, load, &alerts.History{})
	s.alerts.first = time.Hour
	s.alerts.retry = 5 * time.Millisecond
	t.Cleanup(s.Shutdown)
	s.Startup(context.Background())

	// 1. Parada manual por el usuario: no debe disparar alerta aunque salga con 143.
	_ = s.Bridge().ContainerAction("user-stopped", "stop")
	fd.events <- dockerx.Event{Type: "container", Action: "die", ID: "user-stopped", Attributes: map[string]string{"name": "app-manual", "exitCode": "143"}}
	// 2. Salida limpia (código 0): tampoco avisa.
	fd.events <- dockerx.Event{Type: "container", Action: "die", ID: "clean", Attributes: map[string]string{"name": "job-ok", "exitCode": "0"}}
	// 3. Caída real con código 1 + OOM en otro contenedor.
	fd.events <- dockerx.Event{Type: "container", Action: "die", ID: "crash1", Attributes: map[string]string{"name": "api-1", "exitCode": "1"}}
	fd.events <- dockerx.Event{Type: "container", Action: "oom", ID: "oom1", Attributes: map[string]string{"name": "worker-1"}}

	waitFor(t, "2 alertas de contenedor", func() bool { return rec.count(EventAlert) >= 2 })
	hist := s.Bridge().AlertHistory()
	if len(hist) != 2 {
		t.Fatalf("historial inesperado: %+v", hist)
	}

	// ExportDiagnostics no debe exponer variables de entorno y sí incluir versión y estado de Docker.
	s.EnableDevEnv(devenv.Probe{
		LookPath: func(string) (string, error) { return "", errors.New("no") },
		Run:      func(context.Context, string, ...string) (string, error) { return "", nil },
	})
	s.svc.environ = func() []string { return []string{"SUPER_SECRET_TOKEN=topsecret12345"} }
	p, err := s.Bridge().ExportDiagnostics()
	if err != nil || p == "" || len(fp.saved) != 1 {
		t.Fatalf("ExportDiagnostics: %q %v", p, err)
	}
	if strings.Contains(fp.saved[0], "topsecret12345") || !strings.Contains(fp.saved[0], "Versión: 1.2.3") {
		t.Fatalf("contenido de diagnóstico inválido: %s", fp.saved[0])
	}
}

func TestSettingsAndServicesJSONContract(t *testing.T) {
	check := func(name string, v any, keys ...string) {
		t.Helper()
		m := toMap(t, v)
		for _, k := range keys {
			if _, ok := m[k]; !ok {
				t.Errorf("%s: falta %q", name, k)
			}
		}
	}
	check("settings", SettingsDTO{}, "theme", "refreshSeconds", "cpu", "ram", "disk", "minimizeToTray", "notifications", "containerAlerts", "ignoredMounts", "publicIpEnabled", "trayAvailable", "configPath", "logPath", "version")
	check("unit", UnitDTO{}, "name", "description", "load", "active", "sub", "enabled")
	check("env", EnvVarDTO{}, "name", "value", "secret")
	check("tool", ToolDTO{}, "name", "version", "path", "found")
	check("alert", AlertDTO{}, "key", "label", "value", "threshold", "title", "body", "critical")
	check("alert history", AlertRecordDTO{}, "key", "label", "value", "threshold", "at", "critical")
}

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }
