package dockerx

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
	"testing"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/pkg/stdcopy"
)

// ---- Relevant ----

func TestRelevant(t *testing.T) {
	tests := []struct {
		e    Event
		want bool
	}{
		{Event{Type: "container", Action: "start"}, true},
		{Event{Type: "container", Action: "die"}, true},
		{Event{Type: "container", Action: "health_status: healthy"}, true},
		{Event{Type: "image", Action: "pull"}, true},
		{Event{Type: "container", Action: "exec_create: sh"}, false},
		{Event{Type: "container", Action: "exec_die"}, false},
		{Event{Type: "container", Action: "attach"}, false},
		{Event{Type: "daemon", Action: "reload"}, false},
	}
	for _, tc := range tests {
		if got := Relevant(tc.e); got != tc.want {
			t.Errorf("Relevant(%+v) = %v, want %v", tc.e, got, tc.want)
		}
	}
}

// ---- cliente simulado ----

type fakeClient struct {
	mu       sync.Mutex
	statsFn  func(ctx context.Context, id string) (io.ReadCloser, error)
	eventsFn func(ctx context.Context) (<-chan Event, <-chan error)
	opened   map[string]int
	subs     atomic.Int32
}

func (f *fakeClient) Ping(context.Context) error                      { return nil }
func (f *fakeClient) Containers(context.Context) ([]Container, error) { return nil, nil }
func (f *fakeClient) Do(context.Context, string, Action) error        { return nil }
func (f *fakeClient) Logs(context.Context, string, int) (LogReader, error) {
	return nil, errors.New("no usado")
}
func (f *fakeClient) StatsStream(ctx context.Context, id string) (io.ReadCloser, error) {
	f.mu.Lock()
	if f.opened == nil {
		f.opened = map[string]int{}
	}
	f.opened[id]++
	f.mu.Unlock()
	return f.statsFn(ctx, id)
}
func (f *fakeClient) Events(ctx context.Context) (<-chan Event, <-chan error) {
	f.subs.Add(1)
	return f.eventsFn(ctx)
}
func (f *fakeClient) openedCount(id string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.opened[id]
}

// blockingStats emite una muestra y luego espera a que se cancele el contexto,
// como hace un flujo real de `docker stats`.
type blockingStats struct {
	ctx  context.Context
	data *bytes.Reader
}

func (b *blockingStats) Read(p []byte) (int, error) {
	if n, err := b.data.Read(p); n > 0 || err == nil {
		return n, nil
	}
	<-b.ctx.Done()
	return 0, io.EOF
}
func (b *blockingStats) Close() error { return nil }

func oneSample(cpu uint64) []byte {
	var s container.StatsResponse
	s.CPUStats.CPUUsage.TotalUsage = 200 + cpu
	s.PreCPUStats.CPUUsage.TotalUsage = 100
	s.CPUStats.SystemUsage, s.PreCPUStats.SystemUsage = 1100, 1000
	s.CPUStats.OnlineCPUs = 1
	s.MemoryStats.Usage, s.MemoryStats.Limit = 500, 1000
	b, _ := json.Marshal(s)
	return b
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timeout: %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// ---- Hub ----

func TestHubReconcileStartsAndStopsWorkers(t *testing.T) {
	fc := &fakeClient{statsFn: func(ctx context.Context, id string) (io.ReadCloser, error) {
		return &blockingStats{ctx: ctx, data: bytes.NewReader(oneSample(0))}, nil
	}}
	h := NewHub(fc)
	ctx := context.Background()
	t.Cleanup(h.Stop)

	h.Reconcile(ctx, []string{"a", "b"})
	waitFor(t, "estadísticas de a y b", func() bool { s := h.Snapshot(); return len(s) == 2 })
	if st := h.Snapshot()["a"]; st.CPU != 100 || st.MemPercent != 50 {
		t.Fatalf("stat: %+v", st)
	}

	h.Reconcile(ctx, []string{"b"}) // a deja de correr
	waitFor(t, "a retirado", func() bool { _, ok := h.Snapshot()["a"]; return !ok })
	if _, ok := h.Snapshot()["b"]; !ok {
		t.Fatal("b debe seguir")
	}
	h.Reconcile(ctx, []string{"b"}) // idempotente: no reabre el flujo
	if fc.openedCount("b") != 1 {
		t.Fatalf("b abierto %d veces, want 1", fc.openedCount("b"))
	}
}

func TestHubReopensDeadStream(t *testing.T) {
	var calls atomic.Int32
	fc := &fakeClient{statsFn: func(ctx context.Context, id string) (io.ReadCloser, error) {
		if calls.Add(1) == 1 {
			return nil, errors.New("conexión perdida")
		}
		return &blockingStats{ctx: ctx, data: bytes.NewReader(oneSample(0))}, nil
	}}
	h := NewHub(fc)
	t.Cleanup(h.Stop)
	h.Reconcile(context.Background(), []string{"a"})
	waitFor(t, "primer flujo muerto", func() bool { return calls.Load() >= 1 && fc.openedCount("a") == 1 })
	time.Sleep(20 * time.Millisecond)
	h.Reconcile(context.Background(), []string{"a"}) // el siguiente refresco lo reabre
	waitFor(t, "flujo reabierto", func() bool { return len(h.Snapshot()) == 1 })
}

func TestHubStopWaitsForWorkers(t *testing.T) {
	fc := &fakeClient{statsFn: func(ctx context.Context, id string) (io.ReadCloser, error) {
		return &blockingStats{ctx: ctx, data: bytes.NewReader(oneSample(0))}, nil
	}}
	h := NewHub(fc)
	h.Reconcile(context.Background(), []string{"a", "b", "c"})
	waitFor(t, "3 flujos", func() bool { return len(h.Snapshot()) == 3 })
	done := make(chan struct{})
	go func() { h.Stop(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Stop no terminó: fuga de goroutines")
	}
	if len(h.Snapshot()) != 0 {
		t.Fatal("Stop debe vaciar las muestras")
	}
}

func TestHubCancelledParentContextStopsWorkers(t *testing.T) {
	fc := &fakeClient{statsFn: func(ctx context.Context, id string) (io.ReadCloser, error) {
		return &blockingStats{ctx: ctx, data: bytes.NewReader(oneSample(0))}, nil
	}}
	h := NewHub(fc)
	ctx, cancel := context.WithCancel(context.Background())
	h.Reconcile(ctx, []string{"a"})
	waitFor(t, "flujo", func() bool { return len(h.Snapshot()) == 1 })
	cancel()
	done := make(chan struct{})
	go func() { h.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("cancelar el contexto debe terminar los flujos")
	}
}

// ---- Watch ----

func newEventsClient() (*fakeClient, chan Event, chan error) {
	ev, errs := make(chan Event, 16), make(chan error, 1)
	fc := &fakeClient{eventsFn: func(ctx context.Context) (<-chan Event, <-chan error) { return ev, errs }}
	return fc, ev, errs
}

func TestWatchCoalescesBurst(t *testing.T) {
	fc, ev, _ := newEventsClient()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sig := Watch(ctx, fc, WatchConfig{Debounce: 30 * time.Millisecond, Reconnect: time.Hour})

	for i := 0; i < 10; i++ {
		ev <- Event{Type: "container", Action: "start"}
	}
	select {
	case <-sig:
	case <-time.After(time.Second):
		t.Fatal("no llegó la señal")
	}
	select {
	case <-sig:
		t.Fatal("la ráfaga debía fusionarse en una sola señal")
	case <-time.After(80 * time.Millisecond):
	}
}

func TestWatchIgnoresNoise(t *testing.T) {
	fc, ev, _ := newEventsClient()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sig := Watch(ctx, fc, WatchConfig{Debounce: 20 * time.Millisecond, Reconnect: time.Hour})
	ev <- Event{Type: "container", Action: "exec_create: sh"}
	ev <- Event{Type: "container", Action: "exec_start: sh"}
	select {
	case <-sig:
		t.Fatal("los eventos exec no deben refrescar")
	case <-time.After(80 * time.Millisecond):
	}
}

func TestWatchReconnectsAndResyncs(t *testing.T) {
	fc, _, errs := newEventsClient()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sig := Watch(ctx, fc, WatchConfig{Debounce: 10 * time.Millisecond, Reconnect: 10 * time.Millisecond})
	waitFor(t, "primera suscripción", func() bool { return fc.subs.Load() == 1 })

	errs <- errors.New("daemon reiniciado")
	waitFor(t, "resuscripción", func() bool { return fc.subs.Load() >= 2 })
	select {
	case <-sig:
	case <-time.After(time.Second):
		t.Fatal("tras reconectar debe emitir una señal para resincronizar")
	}
}

func TestWatchStopsOnCancel(t *testing.T) {
	fc, _, _ := newEventsClient()
	ctx, cancel := context.WithCancel(context.Background())
	sig := Watch(ctx, fc, WatchConfig{Debounce: time.Millisecond, Reconnect: time.Millisecond})
	waitFor(t, "suscrito", func() bool { return fc.subs.Load() >= 1 })
	cancel()
	select {
	case _, ok := <-sig:
		if ok {
			// una señal pendiente es válida; el siguiente recibo debe ver el cierre
			<-sig
		}
	case <-time.After(time.Second):
		t.Fatal("el canal debe cerrarse al cancelar")
	}
}

// ---- lectura de logs ----

func TestLineWriter(t *testing.T) {
	var got []string
	w := &lineWriter{emit: func(s string) { got = append(got, s) }}
	w.Write([]byte("uno\ndo"))
	w.Write([]byte("s\r\ntres"))
	if !slices.Equal(got, []string{"uno", "dos"}) {
		t.Fatalf("antes de flush: %v", got)
	}
	w.Flush()
	if !slices.Equal(got, []string{"uno", "dos", "tres"}) {
		t.Fatalf("tras flush: %v", got)
	}
}

func TestLineWriterBoundsHugeLine(t *testing.T) {
	var n int
	w := &lineWriter{emit: func(string) { n++ }}
	w.Write([]byte(strings.Repeat("x", maxLine+10)))
	if n != 1 {
		t.Fatalf("una línea gigante sin salto debe cortarse en %d bytes; emitidas=%d", maxLine, n)
	}
}

func muxFrame(buf *bytes.Buffer, stream stdcopy.StdType, text string) {
	w := stdcopy.NewStdWriter(buf, stream)
	w.Write([]byte(text))
}

func TestLogReaderDemuxesStdoutAndStderr(t *testing.T) {
	var buf bytes.Buffer
	muxFrame(&buf, stdcopy.Stdout, "2026-12-06T14:00:00Z salida normal\n")
	muxFrame(&buf, stdcopy.Stderr, "2026-12-06T14:00:01Z fallo\n")
	r := newLogReader(io.NopCloser(&buf), false)
	defer r.Close()

	a, err := r.Next()
	if err != nil || a.Err || a.Text != "salida normal" || a.TS == "" {
		t.Fatalf("a=%+v err=%v", a, err)
	}
	b, _ := r.Next()
	if !b.Err || b.Text != "fallo" {
		t.Fatalf("b=%+v", b)
	}
	if _, err := r.Next(); !errors.Is(err, io.EOF) {
		t.Fatalf("se esperaba EOF, got %v", err)
	}
}

func TestLogReaderTTYIsRawText(t *testing.T) {
	r := newLogReader(io.NopCloser(strings.NewReader("2026-12-06T14:00:00Z hola\n2026-12-06T14:00:01Z adiós\n")), true)
	defer r.Close()
	a, _ := r.Next()
	b, _ := r.Next()
	if a.Text != "hola" || b.Text != "adiós" || a.Err || b.Err {
		t.Fatalf("a=%+v b=%+v", a, b)
	}
}
