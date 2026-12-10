package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/ivan/devdeck/internal/dockerx"
)

// ---- simulacros ----

type fakeDocker struct {
	mu        sync.Mutex
	pingErr   error
	listErr   error
	list      []dockerx.Container
	did       []string
	doErr     error
	events    chan dockerx.Event
	statsOpen atomic.Int32
	logsFn    func(ctx context.Context, id string, tail int) (dockerx.LogReader, error)
	logsTail  atomic.Int32
}

func newFakeDocker() *fakeDocker {
	return &fakeDocker{events: make(chan dockerx.Event, 16)}
}

func (f *fakeDocker) setPing(err error) { f.mu.Lock(); f.pingErr = err; f.mu.Unlock() }
func (f *fakeDocker) setList(l []dockerx.Container, err error) {
	f.mu.Lock()
	f.list, f.listErr = l, err
	f.mu.Unlock()
}
func (f *fakeDocker) Ping(context.Context) error { f.mu.Lock(); defer f.mu.Unlock(); return f.pingErr }
func (f *fakeDocker) Containers(context.Context) ([]dockerx.Container, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.list), f.listErr
}
func (f *fakeDocker) Do(_ context.Context, id string, a dockerx.Action) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.did = append(f.did, string(a)+":"+id)
	return f.doErr
}
func (f *fakeDocker) StatsStream(ctx context.Context, id string) (io.ReadCloser, error) {
	f.statsOpen.Add(1)
	var s container.StatsResponse
	s.CPUStats.CPUUsage.TotalUsage, s.PreCPUStats.CPUUsage.TotalUsage = 200, 100
	s.CPUStats.SystemUsage, s.PreCPUStats.SystemUsage = 1100, 1000
	s.CPUStats.OnlineCPUs = 1
	s.MemoryStats.Usage, s.MemoryStats.Limit = 500, 1000
	b, _ := json.Marshal(s)
	return &hang{ctx: ctx, r: bytes.NewReader(b)}, nil
}
func (f *fakeDocker) Events(ctx context.Context) (<-chan dockerx.Event, <-chan error) {
	return f.events, make(chan error)
}
func (f *fakeDocker) Logs(ctx context.Context, id string, tail int) (dockerx.LogReader, error) {
	f.logsTail.Store(int32(tail))
	return f.logsFn(ctx, id, tail)
}

type hang struct {
	ctx context.Context
	r   *bytes.Reader
}

func (h *hang) Read(p []byte) (int, error) {
	if n, _ := h.r.Read(p); n > 0 {
		return n, nil
	}
	<-h.ctx.Done()
	return 0, io.EOF
}
func (h *hang) Close() error { return nil }

type fakeLogs struct {
	ch     chan dockerx.LogLine
	closed chan struct{}
	once   sync.Once
}

func newFakeLogs() *fakeLogs {
	return &fakeLogs{ch: make(chan dockerx.LogLine, 16), closed: make(chan struct{})}
}
func (l *fakeLogs) Next() (dockerx.LogLine, error) {
	select {
	case x, ok := <-l.ch:
		if !ok {
			return dockerx.LogLine{}, io.EOF
		}
		return x, nil
	case <-l.closed:
		return dockerx.LogLine{}, io.EOF
	}
}
func (l *fakeLogs) Close() error { l.once.Do(func() { close(l.closed) }); return nil }

type fakePlatform struct {
	mu       sync.Mutex
	terminal [][]string
	copied   []string
	saved    []string
	urls     []string
	pick     string // respuesta del diálogo de abrir fichero
}

func (p *fakePlatform) OpenFile(title, filterName, pattern string) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.pick, nil
}

func (p *fakePlatform) OpenURL(u string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.urls = append(p.urls, u)
	return nil
}

func (p *fakePlatform) SaveText(name, content string) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.saved = append(p.saved, name+"|"+content)
	return "/tmp/" + name, nil
}
func (p *fakePlatform) CopyText(t string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.copied = append(p.copied, t)
	return nil
}
func (p *fakePlatform) OpenTerminal(argv []string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.terminal = append(p.terminal, argv)
	return nil
}

func (r *recorder) all(name string) []event {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []event
	for _, e := range r.ev {
		if e.name == name {
			out = append(out, e)
		}
	}
	return out
}

func toMap(t *testing.T, v any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func newDockerService(t *testing.T) (*Service, *recorder, *fakeDocker, *fakePlatform) {
	t.Helper()
	s, rec, _ := newTestService(t, &fakeSampler{})
	fd, fp := newFakeDocker(), &fakePlatform{}
	s.EnableDocker(fd, fp)
	s.docker.watchCfg = dockerx.WatchConfig{Debounce: 5 * time.Millisecond, Reconnect: 5 * time.Millisecond}
	s.docker.statsEvery = 10 * time.Millisecond
	s.docker.pingRetry = 15 * time.Millisecond
	return s, rec, fd, fp
}

func ctr(id, name, state string) dockerx.Container {
	return dockerx.Container{ID: id, Name: name, Image: "img", State: state, Status: state}
}

func lastStatus(rec *recorder) string {
	evs := rec.all(EventDockerStatus)
	if len(evs) == 0 {
		return ""
	}
	return evs[len(evs)-1].data.(DockerStatusDTO).Code
}

// ---- tests ----

func TestDockerPublishesStatusListAndStats(t *testing.T) {
	s, rec, fd, _ := newDockerService(t)
	fd.setList([]dockerx.Container{ctr("aaaaaaaaaaaaaaaa", "web", "running"), ctr("bbbbbbbbbbbbbbbb", "db", "exited")}, nil)

	s.Bridge().SetActiveTab("docker")
	waitFor(t, "estado ok", func() bool { return lastStatus(rec) == "ok" })
	waitFor(t, "lista", func() bool { return len(rec.all(EventDockerContainers)) >= 1 })
	waitFor(t, "estadísticas", func() bool { return len(rec.all(EventDockerStats)) >= 1 })

	list := rec.all(EventDockerContainers)[0].data.([]ContainerDTO)
	if len(list) != 2 || list[0].ShortID != "aaaaaaaaaaaa" || list[0].Name != "web" {
		t.Fatalf("lista: %+v", list)
	}
	stats := rec.all(EventDockerStats)[0].data.(map[string]StatDTO)
	if _, ok := stats["bbbbbbbbbbbbbbbb"]; ok {
		t.Fatal("solo los contenedores en marcha tienen estadísticas")
	}
	if st := stats["aaaaaaaaaaaaaaaa"]; st.CPU != 100 || st.MemPercent != 50 {
		t.Fatalf("stat: %+v", st)
	}
	if fd.statsOpen.Load() != 1 {
		t.Fatalf("flujos de estadísticas abiertos = %d, want 1", fd.statsOpen.Load())
	}
}

func TestDockerEventRefreshesListWithoutPolling(t *testing.T) {
	s, rec, fd, _ := newDockerService(t)
	fd.setList([]dockerx.Container{ctr("a", "web", "running")}, nil)
	s.Bridge().SetActiveTab("docker")
	waitFor(t, "lista inicial", func() bool { return len(rec.all(EventDockerContainers)) >= 1 })
	time.Sleep(60 * time.Millisecond)
	before := len(rec.all(EventDockerContainers))
	if before != 1 {
		t.Fatalf("sin eventos no debe haber relecturas: %d", before)
	}

	fd.setList([]dockerx.Container{ctr("a", "web", "exited")}, nil)
	fd.events <- dockerx.Event{Type: "container", Action: "die", ID: "a"}
	waitFor(t, "relectura tras el evento", func() bool { return len(rec.all(EventDockerContainers)) > before })
	last := rec.all(EventDockerContainers)
	if got := last[len(last)-1].data.([]ContainerDTO)[0].State; got != "exited" {
		t.Fatalf("estado = %q", got)
	}
}

func TestDockerStatusClassification(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"sin permiso sobre el socket", syscall.EACCES, "permission"},
		{"daemon parado", syscall.ENOENT, "no-daemon"},
		{"desconocido", errors.New("boom"), "unknown"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, rec, fd, _ := newDockerService(t)
			fd.setPing(tc.err)
			s.Bridge().SetActiveTab("docker")
			waitFor(t, "estado", func() bool { return lastStatus(rec) == tc.want })
			if len(rec.all(EventDockerContainers)) != 0 {
				t.Fatal("sin daemon no debe haber lista")
			}
		})
	}
}

func TestDockerRecoversWhenDaemonStarts(t *testing.T) {
	s, rec, fd, _ := newDockerService(t)
	fd.setPing(syscall.ENOENT)
	fd.setList([]dockerx.Container{ctr("a", "web", "running")}, nil)
	s.Bridge().SetActiveTab("docker")
	waitFor(t, "no-daemon", func() bool { return lastStatus(rec) == "no-daemon" })

	fd.setPing(nil) // el usuario arranca Docker
	waitFor(t, "recuperado", func() bool { return lastStatus(rec) == "ok" })
	waitFor(t, "lista", func() bool { return len(rec.all(EventDockerContainers)) >= 1 })
}

func TestDockerDaemonDiesDuringSession(t *testing.T) {
	s, rec, fd, _ := newDockerService(t)
	fd.setList([]dockerx.Container{ctr("a", "web", "running")}, nil)
	s.Bridge().SetActiveTab("docker")
	waitFor(t, "lista", func() bool { return len(rec.all(EventDockerContainers)) >= 1 })

	fd.setPing(syscall.ECONNREFUSED)
	fd.setList(nil, syscall.ECONNREFUSED)
	fd.events <- dockerx.Event{Type: "container", Action: "die"}
	waitFor(t, "aviso de daemon caído", func() bool { return lastStatus(rec) == "no-daemon" })
}

func TestLeavingDockerStopsEverything(t *testing.T) {
	s, rec, fd, _ := newDockerService(t)
	fd.setList([]dockerx.Container{ctr("a", "web", "running")}, nil)
	fl := newFakeLogs()
	fd.logsFn = func(context.Context, string, int) (dockerx.LogReader, error) { return fl, nil }
	b := s.Bridge()
	b.SetActiveTab("docker")
	waitFor(t, "estadísticas", func() bool { return len(rec.all(EventDockerStats)) >= 1 })
	if _, err := b.StartLogs("a", 10); err != nil {
		t.Fatal(err)
	}

	b.SetActiveTab("settings") // sin trabajo en segundo plano: todo lo de Docker debe terminar
	done := make(chan struct{})
	go func() { s.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("al salir de Docker deben terminar sesión, flujos de estadísticas y logs")
	}
	select {
	case <-fl.closed:
	default:
		t.Fatal("el lector de logs debe cerrarse")
	}
	if _, err := b.StartLogs("a", 10); err == nil {
		t.Fatal("sin la pestaña Docker activa no se pueden abrir logs")
	}
}

func TestContainerActionValidatesAndDelegates(t *testing.T) {
	s, _, fd, _ := newDockerService(t)
	b := s.Bridge()

	if err := b.ContainerAction("web-1", "restart"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(fd.did, []string{"restart:web-1"}) {
		t.Fatalf("did = %v", fd.did)
	}
	for _, bad := range []struct{ id, act string }{
		{"web-1", "exec"}, {"web-1", ""}, {"web-1", "remove --force"},
		{"a;rm -rf /", "start"}, {"", "start"}, {"$(id)", "stop"}, {"-rf", "remove"},
	} {
		if err := b.ContainerAction(bad.id, bad.act); err == nil {
			t.Errorf("(%q, %q) debería rechazarse", bad.id, bad.act)
		}
	}
	if len(fd.did) != 1 {
		t.Fatalf("las entradas inválidas no deben llegar al daemon: %v", fd.did)
	}

	fd.doErr = errors.New("conflict: container is running")
	if err := b.ContainerAction("web-1", "remove"); err == nil || !strings.Contains(err.Error(), "conflict") {
		t.Fatalf("el error del daemon debe llegar a la interfaz: %v", err)
	}
}

func TestContainerActionRefreshesList(t *testing.T) {
	s, rec, fd, _ := newDockerService(t)
	fd.setList([]dockerx.Container{ctr("a", "web", "running")}, nil)
	b := s.Bridge()
	b.SetActiveTab("docker")
	waitFor(t, "lista", func() bool { return len(rec.all(EventDockerContainers)) >= 1 })
	n := len(rec.all(EventDockerContainers))
	if err := b.ContainerAction("a", "stop"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "relectura tras la acción", func() bool { return len(rec.all(EventDockerContainers)) > n })
}

func TestOpenTerminalBuildsSeparateArgs(t *testing.T) {
	s, _, _, fp := newDockerService(t)
	b := s.Bridge()
	if err := b.OpenTerminal("superset-1"); err != nil {
		t.Fatal(err)
	}
	argv := fp.terminal[0]
	if !slices.Equal(argv[:5], []string{"docker", "exec", "-it", "superset-1", "sh"}) || argv[5] != "-c" {
		t.Fatalf("argv = %q", argv)
	}
	for _, bad := range []string{"x; reboot", "a b", "$(id)", "", "../x"} {
		if err := b.OpenTerminal(bad); err == nil {
			t.Errorf("%q debería rechazarse", bad)
		}
	}
	if len(fp.terminal) != 1 {
		t.Fatal("un ID inválido no debe abrir terminal")
	}
}

func TestLogsStreamInBatchesAndEnd(t *testing.T) {
	s, rec, fd, _ := newDockerService(t)
	fl := newFakeLogs()
	fd.logsFn = func(context.Context, string, int) (dockerx.LogReader, error) { return fl, nil }
	b := s.Bridge()
	b.SetActiveTab("docker")
	waitFor(t, "sesión", func() bool { return lastStatus(rec) == "ok" })

	stream, err := b.StartLogs("web", 0)
	if err != nil || stream == "" {
		t.Fatalf("stream=%q err=%v", stream, err)
	}
	if fd.logsTail.Load() != defaultTail {
		t.Fatalf("tail por defecto = %d", fd.logsTail.Load())
	}
	for i := 0; i < 5; i++ {
		fl.ch <- dockerx.LogLine{TS: "2026-12-06T14:00:00Z", Text: "línea", Err: i == 4}
	}
	waitFor(t, "5 líneas", func() bool {
		n := 0
		for _, e := range rec.all(EventDockerLogs) {
			n += len(e.data.(LogBatchDTO).Lines)
		}
		return n == 5
	})
	batches := rec.all(EventDockerLogs)
	if len(batches) > 2 {
		t.Fatalf("las líneas deben agruparse, hubo %d lotes", len(batches))
	}
	if b0 := batches[0].data.(LogBatchDTO); b0.Stream != stream {
		t.Fatalf("stream = %q", b0.Stream)
	}

	close(fl.ch)
	waitFor(t, "fin del flujo", func() bool { return len(rec.all(EventDockerLogsEnd)) == 1 })
	if end := rec.all(EventDockerLogsEnd)[0].data.(LogEndDTO); end.Stream != stream || end.Error != "" {
		t.Fatalf("end: %+v", end)
	}
}

func TestLogsTailIsClampedAndStopLogsClosesReader(t *testing.T) {
	s, rec, fd, _ := newDockerService(t)
	fl := newFakeLogs()
	fd.logsFn = func(context.Context, string, int) (dockerx.LogReader, error) { return fl, nil }
	b := s.Bridge()
	b.SetActiveTab("docker")
	waitFor(t, "sesión", func() bool { return lastStatus(rec) == "ok" })

	stream, err := b.StartLogs("web", 10_000_000)
	if err != nil {
		t.Fatal(err)
	}
	if fd.logsTail.Load() != maxLogTail {
		t.Fatalf("tail = %d, want %d", fd.logsTail.Load(), maxLogTail)
	}
	b.StopLogs(stream)
	select {
	case <-fl.closed:
	case <-time.After(time.Second):
		t.Fatal("StopLogs debe cerrar el lector")
	}
	b.StopLogs("no-existe") // no debe fallar
}

func TestLogsLimitConcurrentStreams(t *testing.T) {
	s, rec, fd, _ := newDockerService(t)
	fd.logsFn = func(context.Context, string, int) (dockerx.LogReader, error) { return newFakeLogs(), nil }
	b := s.Bridge()
	b.SetActiveTab("docker")
	waitFor(t, "sesión", func() bool { return lastStatus(rec) == "ok" })
	for i := 0; i < maxLogStreams; i++ {
		if _, err := b.StartLogs("web", 1); err != nil {
			t.Fatalf("flujo %d: %v", i, err)
		}
	}
	if _, err := b.StartLogs("web", 1); err == nil {
		t.Fatal("el flujo número 5 debe rechazarse")
	}
}

func TestLogsRejectInvalidID(t *testing.T) {
	s, rec, fd, _ := newDockerService(t)
	fd.logsFn = func(context.Context, string, int) (dockerx.LogReader, error) { return newFakeLogs(), nil }
	b := s.Bridge()
	b.SetActiveTab("docker")
	waitFor(t, "sesión", func() bool { return lastStatus(rec) == "ok" })
	if _, err := b.StartLogs("a;b", 10); err == nil {
		t.Fatal("ID inválido")
	}
}

func TestPlatformPassThrough(t *testing.T) {
	s, _, _, fp := newDockerService(t)
	b := s.Bridge()
	if err := b.CopyText("abc123"); err != nil || fp.copied[0] != "abc123" {
		t.Fatalf("copy: %v %v", err, fp.copied)
	}
	path, err := b.SaveText("web.log", "contenido")
	if err != nil || path != "/tmp/web.log" || fp.saved[0] != "web.log|contenido" {
		t.Fatalf("save: %q %v %v", path, err, fp.saved)
	}
}

func TestDockerDisabledReturnsErrors(t *testing.T) {
	s, _, _ := newTestService(t, &fakeSampler{}) // sin EnableDocker
	b := s.Bridge()
	if err := b.ContainerAction("a", "start"); err == nil {
		t.Fatal("sin Docker habilitado debe fallar")
	}
	if _, err := b.StartLogs("a", 1); err == nil {
		t.Fatal("logs")
	}
	if err := b.OpenTerminal("a"); err == nil {
		t.Fatal("terminal")
	}
	b.DockerRefresh() // no debe entrar en pánico
	b.SetActiveTab("docker")
}

func TestUnavailableClientReportsCause(t *testing.T) {
	s, rec, _ := newTestService(t, &fakeSampler{})
	s.EnableDocker(dockerx.Unavailable(errors.New("fallo al crear el cliente")), &fakePlatform{})
	s.docker.pingRetry = time.Hour
	s.Bridge().SetActiveTab("docker")
	waitFor(t, "estado", func() bool { return lastStatus(rec) == "unknown" })
	st := rec.all(EventDockerStatus)[0].data.(DockerStatusDTO)
	if !strings.Contains(st.Detail, "fallo al crear el cliente") {
		t.Fatalf("detail: %q", st.Detail)
	}
}

// El frontend (types.ts) depende de estas claves exactas.
func TestDockerJSONContract(t *testing.T) {
	check := func(name string, v any, keys ...string) {
		t.Helper()
		raw, _ := json.Marshal(v)
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, k := range keys {
			if _, ok := m[k]; !ok {
				t.Errorf("%s: falta %q", name, k)
			}
		}
	}
	list := toContainerDTOs([]dockerx.Container{{ID: "0123456789abcdef", Name: "x"}})
	if list[0].ShortID != "0123456789ab" || list[0].Ports == nil {
		t.Fatalf("dto: %+v", list[0])
	}
	check("container", list[0], "id", "shortId", "name", "image", "state", "status", "ports", "project", "created")
	check("stat", StatDTO{}, "cpu", "memUsed", "memLimit", "memPercent", "netRx", "netTx")
	check("status", DockerStatusDTO{}, "code", "detail", "host")
	check("logbatch", LogBatchDTO{Lines: []LogLineDTO{{}}}, "stream", "lines")
	check("logline", LogLineDTO{}, "ts", "err", "text")
	check("logend", LogEndDTO{}, "stream")
}

func TestOpenPortBuildsLoopbackURL(t *testing.T) {
	s, _, _, fp := newDockerService(t)
	b := s.Bridge()
	ok := map[string]int{"localhost": 8080, "0.0.0.0": 3000, "::": 3001, "127.0.0.1": 5432, "::1": 9000, "192.168.1.5": 80}
	want := []string{"http://localhost:8080/", "http://localhost:3000/", "http://localhost:3001/", "http://127.0.0.1:5432/", "http://[::1]:9000/", "http://192.168.1.5:80/"}
	for _, h := range []string{"localhost", "0.0.0.0", "::", "127.0.0.1", "::1", "192.168.1.5"} {
		if err := b.OpenPort(h, ok[h]); err != nil {
			t.Fatalf("%s: %v", h, err)
		}
	}
	if !slices.Equal(fp.urls, want) {
		t.Fatalf("urls = %v", fp.urls)
	}
	for _, bad := range []struct {
		host string
		port int
	}{{"example.com", 80}, {"localhost/evil", 80}, {"127.0.0.1@evil.com", 80}, {"", 80}, {"localhost", 0}, {"localhost", 70000}} {
		if err := b.OpenPort(bad.host, bad.port); err == nil {
			t.Errorf("%q:%d debía rechazarse", bad.host, bad.port)
		}
	}
	if len(fp.urls) != len(want) {
		t.Fatal("no debe abrir nada inválido")
	}
}

func TestFavoritesPersistByName(t *testing.T) {
	s, _, _, _ := newDockerService(t)
	b := s.Bridge()
	if got := b.Favorites(); got == nil || len(got) != 0 {
		t.Fatalf("vacío debe ser [] y no nil: %#v", got)
	}
	if _, err := b.SetFavorite("web", true); err != nil {
		t.Fatal(err)
	}
	if _, err := b.SetFavorite("db", true); err != nil {
		t.Fatal(err)
	}
	b.SetFavorite("web", true) // repetido: no duplica
	got, err := b.SetFavorite("web", false)
	if err != nil || !slices.Equal(got, []string{"db"}) || !slices.Equal(s.cfg.Get().Favorites, []string{"db"}) {
		t.Fatalf("%v %v", got, err)
	}
	for _, bad := range []string{"", "../x", "a b", "-rf"} {
		if _, err := b.SetFavorite(bad, true); err == nil {
			t.Errorf("%q debía rechazarse", bad)
		}
	}
}

func TestListContainersOnDemand(t *testing.T) {
	s, _, fd, _ := newDockerService(t)
	fd.setList([]dockerx.Container{{ID: strings.Repeat("a", 64), Name: "web", State: "running"}}, nil)
	got, err := s.Bridge().ListContainers()
	if err != nil || len(got) != 1 || got[0].Name != "web" {
		t.Fatalf("%+v %v", got, err)
	}
}
