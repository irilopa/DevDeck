package api

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ivan/devdeck/internal/netmon"
)

type fakeNet struct {
	samples, sockets atomic.Int32
	mu               sync.Mutex
	snap             netmon.Snapshot
	err              error
	report           netmon.SocketReport
	sockErr          error
}

func (f *fakeNet) Sample(context.Context) (netmon.Snapshot, error) {
	f.samples.Add(1)
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.snap, f.err
}
func (f *fakeNet) History() netmon.History {
	return netmon.History{Rx: map[string][]float64{"eth0": {1, 2}}, Tx: map[string][]float64{"eth0": {3, 4}}}
}
func (f *fakeNet) Sockets(context.Context) (netmon.SocketReport, error) {
	f.sockets.Add(1)
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.report, f.sockErr
}

type fakeTools struct {
	hosts []string
	ipErr error
	ipHit atomic.Int32
}

func (f *fakeTools) Ping(_ context.Context, host string, n int) (netmon.PingResult, error) {
	f.hosts = append(f.hosts, host)
	return netmon.PingResult{Sent: n, Received: n, AvgMs: 12}, nil
}
func (f *fakeTools) Lookup(_ context.Context, host, typ string) (netmon.DNSResult, error) {
	return netmon.DNSResult{Type: typ, Records: nil}, nil
}
func (f *fakeTools) CheckPort(_ context.Context, host string, port int) (netmon.PortResult, error) {
	return netmon.PortResult{Open: true, Reason: "open"}, nil
}
func (f *fakeTools) PublicIP(context.Context) (string, error) {
	f.ipHit.Add(1)
	return "203.0.113.7", f.ipErr
}

func newNetService(t *testing.T) (*Service, *recorder, *fakeNet, *fakeTools) {
	t.Helper()
	s, rec, _ := newTestService(t, &fakeSampler{})
	fn := &fakeNet{snap: netmon.Snapshot{At: time.Unix(10, 0), Ifaces: []netmon.IfaceStat{
		{Iface: netmon.Iface{Name: "eth0", Up: true, Addrs: []string{"192.168.1.5/24"}}, RxRate: 100, TxRate: 50},
	}}}
	ft := &fakeTools{}
	s.EnableNetwork(fn, ft)
	s.net.sockEvery = 10 * time.Millisecond
	return s, rec, fn, ft
}

func TestNetworkTabSamplesWhileVisible(t *testing.T) {
	s, rec, fn, _ := newNetService(t)
	fn.report = netmon.SocketReport{Listening: []netmon.ListenPort{{Proto: "tcp", Port: 80, PID: 5, Process: "nginx", Exposed: true}}}
	b := s.Bridge()
	b.SetActiveTab("network")
	waitFor(t, "snapshots y sockets", func() bool { return rec.count(EventNetSnapshot) >= 2 && rec.count(EventNetSockets) >= 2 })

	snap := rec.all(EventNetSnapshot)[0].data.(NetSnapshotDTO)
	if snap.Ifaces[0].Name != "eth0" || !slices.Equal(snap.Ifaces[0].RxHist, []float64{1, 2}) || !slices.Equal(snap.LocalIPs, []string{"192.168.1.5"}) || snap.HistoryLen != netmon.HistoryLen {
		t.Fatalf("%+v", snap)
	}
	if lp := rec.all(EventNetSockets)[0].data.(SocketsDTO).Listening[0]; lp.Port != 80 || lp.Process != "nginx" || !lp.Exposed {
		t.Fatalf("%+v", lp)
	}

	b.SetActiveTab("settings")
	done := make(chan struct{})
	go func() { s.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("al salir de Red debe parar el muestreo")
	}
	n := fn.samples.Load()
	time.Sleep(40 * time.Millisecond)
	if fn.samples.Load() != n {
		t.Fatal("sigue muestreando fuera de la pestaña")
	}
}

func TestNetworkErrorsAndPartialWarning(t *testing.T) {
	s, rec, fn, _ := newNetService(t)
	fn.err = errors.New("sin interfaces")
	fn.sockErr = errors.New("sin permisos")
	s.Bridge().SetActiveTab("network")
	waitFor(t, "aviso parcial", func() bool {
		evs := rec.all(EventNetSnapshot)
		return len(evs) > 0 && evs[0].data.(NetSnapshotDTO).Warning == "sin interfaces"
	})
	waitFor(t, "error de sockets", func() bool { return rec.count(EventNetError) >= 1 })

	s2, rec2, fn2, _ := newNetService(t)
	fn2.snap = netmon.Snapshot{}
	fn2.err = errors.New("todo roto")
	s2.Bridge().SetActiveTab("network")
	waitFor(t, "error total", func() bool { return rec2.count(EventNetError) >= 1 })
	if rec2.count(EventNetSnapshot) != 0 {
		t.Fatal("sin datos no se emite snapshot")
	}
}

func TestNetworkRefreshForcesReading(t *testing.T) {
	s, _, fn, _ := newNetService(t)
	s.interval = func() time.Duration { return time.Hour }
	s.net.sockEvery = time.Hour
	b := s.Bridge()
	b.SetActiveTab("network")
	waitFor(t, "primera lectura", func() bool { return fn.samples.Load() == 1 && fn.sockets.Load() == 1 })
	b.NetworkRefresh()
	waitFor(t, "F5", func() bool { return fn.samples.Load() == 2 && fn.sockets.Load() == 2 })
}

func TestSetNetworkSubSkipsPeriodicSocketScansOnTraffic(t *testing.T) {
	s, _, fn, _ := newNetService(t)
	b := s.Bridge()
	b.SetNetworkSub("traffic")
	b.SetActiveTab("network")
	waitFor(t, "varios snapshots de tráfico", func() bool { return fn.samples.Load() >= 3 })
	// En Tráfico solo se lee sockets en la carga inicial (1 vez), no cada tick.
	if got := fn.sockets.Load(); got != 1 {
		t.Fatalf("en Tráfico no debe reescanear sockets periódicamente: got %d, want 1", got)
	}
	b.SetNetworkSub("ports")
	waitFor(t, "escaneo de sockets al abrir Puertos", func() bool { return fn.sockets.Load() >= 3 })
}

func TestNetToolsDelegate(t *testing.T) {
	s, _, _, ft := newNetService(t)
	b := s.Bridge()
	p, err := b.PingHost("example.com", 3)
	if err != nil || p.Sent != 3 || p.AvgMs != 12 || ft.hosts[0] != "example.com" {
		t.Fatalf("%+v %v", p, err)
	}
	d, _ := b.LookupDNS("example.com", "MX")
	if d.Type != "MX" || d.Records == nil {
		t.Fatalf("%+v", d)
	}
	if c, _ := b.CheckPort("example.com", 443); !c.Open {
		t.Fatal("port")
	}
}

func TestPublicIPIsOptIn(t *testing.T) {
	s, _, st, ft := newNetService(t)
	_ = st
	b := s.Bridge()
	if b.GetState().PublicIPEnabled {
		t.Fatal("por defecto desactivada")
	}
	if _, err := b.PublicIP(); err == nil || ft.ipHit.Load() != 0 {
		t.Fatalf("sin activarla no se contacta con nadie: %v hits=%d", err, ft.ipHit.Load())
	}
	b.SetPublicIPEnabled(true)
	if !b.GetState().PublicIPEnabled {
		t.Fatal("debe persistir en el estado")
	}
	ip, err := b.PublicIP()
	if err != nil || ip != "203.0.113.7" || ft.ipHit.Load() != 1 {
		t.Fatalf("%q %v", ip, err)
	}
	b.SetPublicIPEnabled(false)
	if _, err := b.PublicIP(); err == nil || ft.ipHit.Load() != 1 {
		t.Fatal("al desactivarla vuelve a bloquearse")
	}
}

func TestNetDisabled(t *testing.T) {
	s, _, _ := newTestService(t, &fakeSampler{})
	b := s.Bridge()
	if _, err := b.PingHost("example.com", 1); err == nil {
		t.Fatal("sin EnableNetwork")
	}
	if _, err := b.PublicIP(); err == nil {
		t.Fatal("ip")
	}
	b.NetworkRefresh()
	b.SetActiveTab("network") // sin starter: no debe fallar
}

func TestNetJSONContract(t *testing.T) {
	check := func(name string, v any, keys ...string) {
		t.Helper()
		m := toMap(t, v)
		for _, k := range keys {
			if _, ok := m[k]; !ok {
				t.Errorf("%s: falta %q", name, k)
			}
		}
	}
	check("snapshot", NetSnapshotDTO{}, "at", "ifaces", "localIps", "historyLen", "intervalSec")
	check("iface", IfaceDTO{}, "name", "up", "loopback", "virtual", "mac", "mtu", "addrs", "rxBytes", "txBytes", "rxRate", "txRate", "rxHist", "txHist")
	check("sockets", SocketsDTO{}, "listening", "conns", "truncated")
	check("listen", ListenPortDTO{}, "proto", "port", "addrs", "pid", "process", "exposed")
	check("conn", ConnDTO{}, "proto", "local", "remote", "state", "pid", "process")
	check("ping", PingDTO{}, "sent", "received", "lossPct", "minMs", "avgMs", "maxMs", "output")
	check("dns", DNSDTO{}, "type", "records", "elapsedMs")
	check("port", PortCheckDTO{}, "open", "reason", "latencyMs", "detail")
	check("state", State{}, "publicIpEnabled")
}
