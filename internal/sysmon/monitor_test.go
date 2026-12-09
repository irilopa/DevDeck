package sysmon

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

type fakeSource struct {
	cpu          float64
	cpuErr       error
	procs        []Process
	procErr      error
	memTot       uint64
	calls        int
	processCalls int
}

func (f *fakeSource) CPU(context.Context) (float64, []float64, error) {
	f.calls++
	return f.cpu, []float64{f.cpu, f.cpu}, f.cpuErr
}
func (f *fakeSource) Memory(context.Context) (Memory, error) {
	return Memory{Total: f.memTot, Used: f.memTot / 2, UsedPercent: 50}, nil
}
func (f *fakeSource) Swap(context.Context) (Swap, error)            { return Swap{}, nil }
func (f *fakeSource) Disks(context.Context) ([]Disk, error)         { return nil, nil }
func (f *fakeSource) Load(context.Context) (Load, error)            { return Load{L1: 1}, nil }
func (f *fakeSource) Uptime(context.Context) (time.Duration, error) { return time.Hour, nil }
func (f *fakeSource) Processes(context.Context) ([]Process, error) {
	f.processCalls++
	return f.procs, f.procErr
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func TestRank(t *testing.T) {
	procs := []Process{
		{PID: 1, Name: "a", CPU: 5, RSS: 100},
		{PID: 2, Name: "b", CPU: 50, RSS: 10},
		{PID: 3, Name: "c", CPU: 5, RSS: 900},
		{PID: 4, Name: "d", CPU: 0, RSS: 500},
	}
	tests := []struct {
		name         string
		n            int
		wantCPU, mem []int32
	}{
		{"top 2", 2, []int32{2, 1}, []int32{3, 4}},
		{"n mayor que procesos", 10, []int32{2, 1, 3, 4}, []int32{3, 4, 1, 2}},
		{"n cero", 0, nil, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, m := rank(procs, 1000, tc.n)
			ids := func(ps []Process) []int32 {
				var out []int32
				for _, p := range ps {
					out = append(out, p.PID)
				}
				return out
			}
			if !slices.Equal(ids(c), tc.wantCPU) || !slices.Equal(ids(m), tc.mem) {
				t.Fatalf("cpu=%v mem=%v", ids(c), ids(m))
			}
		})
	}
}

func TestRankComputesMemPercentAndDoesNotMutateInput(t *testing.T) {
	in := []Process{{PID: 1, RSS: 250}}
	_, m := rank(in, 1000, 1)
	if m[0].MemPercent != 25 {
		t.Fatalf("got %v", m[0].MemPercent)
	}
	if in[0].MemPercent != 0 {
		t.Fatal("rank no debe modificar la entrada")
	}
}

func TestSamplePartialFailure(t *testing.T) {
	src := &fakeSource{cpuErr: errors.New("boom"), memTot: 1000}
	m := newMonitor(src, (&clock{t: time.Unix(100, 0)}).now)
	snap, err := m.Sample(context.Background())
	if err == nil || !strings.Contains(err.Error(), "cpu") {
		t.Fatalf("se esperaba error de cpu, got %v", err)
	}
	if snap.Mem.UsedPercent != 50 {
		t.Fatal("las métricas sanas deben devolverse igualmente")
	}
	if h := m.History(); len(h.CPU) != 0 || len(h.Mem) != 1 {
		t.Fatalf("historial: %+v", h)
	}
}

func TestSampleAlertsSkipsDashboardWork(t *testing.T) {
	src := &fakeSource{cpu: 37, memTot: 1000, procs: []Process{{PID: 1}}}
	m := newMonitor(src, (&clock{t: time.Unix(100, 0)}).now)
	metrics, err := m.SampleAlerts(t.Context())
	if err != nil || !metrics.CPUOK || metrics.CPUTotal != 37 || !metrics.MemOK || !metrics.DisksOK {
		t.Fatalf("métricas para alertas: %+v, error: %v", metrics, err)
	}
	if src.processCalls != 0 || m.HasData() || len(m.History().CPU) != 0 {
		t.Fatal("las alertas no deben recorrer procesos ni actualizar el historial del dashboard")
	}
	snap, err := m.Sample(t.Context())
	if err != nil || len(snap.TopCPU) != 1 || src.calls != 1 || src.processCalls != 1 {
		t.Fatalf("el dashboard debe reutilizar las métricas y muestrear procesos: %+v, error: %v", snap, err)
	}
}

func TestSampleDebounce(t *testing.T) {
	src := &fakeSource{cpu: 10, memTot: 1000}
	clk := &clock{t: time.Unix(100, 0)}
	m := newMonitor(src, clk.now)
	m.Sample(context.Background())
	clk.t = clk.t.Add(100 * time.Millisecond)
	m.Sample(context.Background())
	if src.calls != 1 {
		t.Fatalf("dentro de minGap no debe volver a leer, calls=%d", src.calls)
	}
	clk.t = clk.t.Add(time.Second)
	src.cpu = 20
	snap, _ := m.Sample(context.Background())
	if src.calls != 2 || snap.CPUTotal != 20 {
		t.Fatalf("calls=%d cpu=%v", src.calls, snap.CPUTotal)
	}
}

func TestSampleHistoryBounded(t *testing.T) {
	src := &fakeSource{memTot: 1000}
	clk := &clock{t: time.Unix(0, 0)}
	m := newMonitor(src, clk.now)
	for i := 0; i < HistoryLen+30; i++ {
		clk.t = clk.t.Add(time.Second)
		m.Sample(context.Background())
	}
	if n := len(m.History().CPU); n != HistoryLen {
		t.Fatalf("len=%d, want %d", n, HistoryLen)
	}
}

func TestSampleAllFail(t *testing.T) {
	src := &failingSource{}
	m := newMonitor(src, time.Now)
	if _, err := m.Sample(context.Background()); err == nil {
		t.Fatal("se esperaba error total")
	}
	if m.HasData() {
		t.Fatal("no debe marcar datos")
	}
}

type failingSource struct{}

var errX = errors.New("x")

func (failingSource) CPU(context.Context) (float64, []float64, error) { return 0, nil, errX }
func (failingSource) Memory(context.Context) (Memory, error)          { return Memory{}, errX }
func (failingSource) Swap(context.Context) (Swap, error)              { return Swap{}, errX }
func (failingSource) Disks(context.Context) ([]Disk, error)           { return nil, errX }
func (failingSource) Load(context.Context) (Load, error)              { return Load{}, errX }
func (failingSource) Uptime(context.Context) (time.Duration, error)   { return 0, errX }
func (failingSource) Processes(context.Context) ([]Process, error)    { return nil, errX }

func TestSampleConcurrentRace(t *testing.T) {
	src := &fakeSource{memTot: 1000}
	m := NewMonitor(src)
	done := make(chan struct{})
	for i := 0; i < 4; i++ {
		go func() {
			for j := 0; j < 50; j++ {
				m.Sample(context.Background())
				m.History()
			}
			done <- struct{}{}
		}()
	}
	for i := 0; i < 4; i++ {
		<-done
	}
}

func TestSampleSpacesProcessReads(t *testing.T) {
	src := &fakeSource{cpu: 10, memTot: 1000, procs: []Process{{PID: 7, Name: "x", CPU: 3, RSS: 10}}}
	clk := &clock{t: time.Unix(100, 0)}
	m := newMonitor(src, clk.now)
	ctx := context.Background()
	m.Sample(ctx)
	clk.t = clk.t.Add(2 * time.Second)
	snap, _ := m.Sample(ctx)
	if src.processCalls != 1 {
		t.Fatalf("a los 2 s no debe releer procesos, lecturas=%d", src.processCalls)
	}
	if len(snap.TopCPU) != 1 || snap.TopCPU[0].PID != 7 {
		t.Fatalf("debe conservar el top anterior: %+v", snap.TopCPU)
	}
	clk.t = clk.t.Add(2 * time.Second)
	m.Sample(ctx)
	if src.processCalls != 2 {
		t.Fatalf("a los 4 s debe releer procesos, lecturas=%d", src.processCalls)
	}
}

func TestProcessFailureRetriesNextSample(t *testing.T) {
	src := &fakeSource{cpu: 10, memTot: 1000, procErr: errors.New("boom")}
	clk := &clock{t: time.Unix(100, 0)}
	m := newMonitor(src, clk.now)
	m.Sample(context.Background())
	src.procErr = nil
	clk.t = clk.t.Add(time.Second)
	m.Sample(context.Background())
	if src.processCalls != 2 {
		t.Fatalf("tras un fallo debe reintentar en la siguiente muestra, lecturas=%d", src.processCalls)
	}
}
