package netmon

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

type fakeSrc struct {
	mu       sync.Mutex
	counters []Counter
	ifaces   []Iface
	socks    []Socket
	cerr     error
	ierr     error
}

func (f *fakeSrc) set(c []Counter) { f.mu.Lock(); f.counters = c; f.mu.Unlock() }
func (f *fakeSrc) Counters(context.Context) ([]Counter, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.counters), f.cerr
}
func (f *fakeSrc) Interfaces() ([]Iface, error)              { return f.ifaces, f.ierr }
func (f *fakeSrc) Sockets(context.Context) ([]Socket, error) { return f.socks, nil }

func TestRate(t *testing.T) {
	tests := []struct {
		name      string
		prev, cur uint64
		dt        time.Duration
		want      float64
	}{
		{"normal", 1000, 3000, 2 * time.Second, 1000},
		{"sin cambios", 5, 5, time.Second, 0},
		{"contador reiniciado", 9000, 100, time.Second, 0},
		{"dt cero", 1, 99, 0, 0},
		{"dt negativo", 1, 99, -time.Second, 0},
		{"medio segundo", 0, 500, 500 * time.Millisecond, 1000},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Rate(tc.prev, tc.cur, tc.dt); got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestIsVirtual(t *testing.T) {
	for n, want := range map[string]bool{"eth0": false, "wlp3s0": false, "enp5s0": false, "lo": false, "docker0": true, "veth1a2b": true, "br-3f2a": true, "virbr0": true} {
		if IsVirtual(n) != want {
			t.Errorf("%s = %v", n, !want)
		}
	}
}

func TestMonitorRatesAndHistory(t *testing.T) {
	src := &fakeSrc{ifaces: []Iface{{Name: "eth0", Up: true}, {Name: "lo", Up: true, Loopback: true}, {Name: "docker0", Up: true}}}
	src.set([]Counter{{"eth0", 0, 0}, {"lo", 0, 0}, {"docker0", 0, 0}})
	m := NewMonitor(src)
	clock := time.Unix(1000, 0)
	m.now = func() time.Time { return clock }

	s1, err := m.Sample(context.Background())
	if err != nil || s1.Ifaces[0].RxRate != 0 {
		t.Fatalf("la primera muestra no tiene velocidad: %+v %v", s1, err)
	}
	clock = clock.Add(2 * time.Second)
	src.set([]Counter{{"eth0", 4000, 2000}, {"lo", 10, 10}, {"docker0", 0, 0}})
	s2, _ := m.Sample(context.Background())
	if s2.Ifaces[0].Name != "eth0" || s2.Ifaces[0].RxRate != 2000 || s2.Ifaces[0].TxRate != 1000 {
		t.Fatalf("%+v", s2.Ifaces[0])
	}
	if names := []string{s2.Ifaces[0].Name, s2.Ifaces[1].Name, s2.Ifaces[2].Name}; !slices.Equal(names, []string{"eth0", "docker0", "lo"}) {
		t.Fatalf("orden: reales, virtuales, loopback: %v", names)
	}
	if !s2.Ifaces[1].Virtual {
		t.Fatal("docker0 es virtual")
	}
	h := m.History()
	if !slices.Equal(h.Rx["eth0"], []float64{0, 2000}) || !slices.Equal(h.Tx["eth0"], []float64{0, 1000}) {
		t.Fatalf("%v", h)
	}
}

func TestMonitorHistoryIsBounded(t *testing.T) {
	src := &fakeSrc{}
	src.set([]Counter{{"eth0", 0, 0}})
	m := NewMonitor(src)
	for i := 0; i < HistoryLen+50; i++ {
		_, _ = m.Sample(context.Background())
	}
	if n := len(m.History().Rx["eth0"]); n != HistoryLen {
		t.Fatalf("len = %d", n)
	}
}

func TestMonitorPartialAndTotalFailure(t *testing.T) {
	src := &fakeSrc{ierr: errors.New("sin interfaces")}
	src.set([]Counter{{"eth0", 1, 1}})
	m := NewMonitor(src)
	snap, err := m.Sample(context.Background())
	if err == nil || len(snap.Ifaces) != 1 {
		t.Fatalf("un fallo parcial conserva los datos buenos: %+v %v", snap, err)
	}
	src.cerr = errors.New("sin contadores")
	if _, err := m.Sample(context.Background()); err == nil {
		t.Fatal("fallo total debe devolver error")
	}
}

func TestBuildReport(t *testing.T) {
	socks := []Socket{
		{Proto: "tcp", LocalAddr: "0.0.0.0", LocalPort: 8080, State: "LISTEN", PID: 10, Process: "node"},
		{Proto: "tcp", LocalAddr: "::", LocalPort: 8080, State: "LISTEN", PID: 10, Process: "node"},
		{Proto: "tcp", LocalAddr: "127.0.0.1", LocalPort: 5432, State: "LISTEN", PID: 20, Process: "postgres"},
		{Proto: "tcp", LocalAddr: "0.0.0.0", LocalPort: 22, State: "LISTEN"},
		{Proto: "udp", LocalAddr: "0.0.0.0", LocalPort: 5353, PID: 30, Process: "avahi"},
		{Proto: "tcp", LocalAddr: "192.168.1.5", LocalPort: 40000, RemoteAddr: "142.250.1.1", RemotePort: 443, State: "ESTABLISHED", PID: 40, Process: "brave"},
		{Proto: "tcp", LocalAddr: "192.168.1.5", LocalPort: 40001, RemoteAddr: "142.250.1.2", RemotePort: 443, State: "TIME_WAIT"},
		{Proto: "tcp", LocalAddr: "::1", LocalPort: 40002, RemoteAddr: "2001:db8::1", RemotePort: 443, State: "ESTABLISHED", PID: 40, Process: "brave"},
		{Proto: "udp", LocalAddr: "0.0.0.0", LocalPort: 0}, // sin puerto: se ignora
	}
	r := BuildReport(socks)
	ports := []uint32{}
	for _, l := range r.Listening {
		ports = append(ports, l.Port)
	}
	if !slices.Equal(ports, []uint32{22, 5353, 5432, 8080}) {
		t.Fatalf("puertos: %v", ports)
	}
	var web, pg, ssh ListenPort
	for _, l := range r.Listening {
		switch l.Port {
		case 8080:
			web = l
		case 5432:
			pg = l
		case 22:
			ssh = l
		}
	}
	if !slices.Equal(web.Addrs, []string{"0.0.0.0", "::"}) || !web.Exposed {
		t.Fatalf("IPv4 e IPv6 de la misma app se funden en una fila: %+v", web)
	}
	if pg.Exposed {
		t.Fatal("127.0.0.1 no está expuesto")
	}
	if ssh.PID != 0 || !ssh.Exposed {
		t.Fatalf("proceso desconocido: %+v", ssh)
	}
	if len(r.Conns) != 3 || r.Conns[0].State != "ESTABLISHED" || r.Conns[2].State != "TIME_WAIT" {
		t.Fatalf("conexiones: %+v", r.Conns)
	}
	if r.Conns[0].Remote != "142.250.1.1:443" && r.Conns[1].Remote != "142.250.1.1:443" {
		t.Fatalf("%+v", r.Conns)
	}
	if !slices.ContainsFunc(r.Conns, func(c Conn) bool { return c.Remote == "[2001:db8::1]:443" }) {
		t.Fatalf("IPv6 va entre corchetes: %+v", r.Conns)
	}
}

func TestBuildReportTruncates(t *testing.T) {
	var socks []Socket
	for i := 0; i < MaxConns+10; i++ {
		socks = append(socks, Socket{Proto: "tcp", LocalAddr: "10.0.0.1", LocalPort: uint32(1000 + i), RemoteAddr: "10.0.0.2", RemotePort: 80, State: "ESTABLISHED"})
	}
	r := BuildReport(socks)
	if len(r.Conns) != MaxConns || !r.Truncated {
		t.Fatalf("%d %v", len(r.Conns), r.Truncated)
	}
}

func TestValidHostAndPort(t *testing.T) {
	good := []string{"example.com", "a.b-c.d", "localhost", "192.168.1.1", "::1", "2001:db8::1", "x1", strings.Repeat("a", 63) + ".com"}
	bad := []string{"", "-v", "--help", "a b", "a;b", "$(id)", "a/b", "exa_mple.com", ".com", "a..b", "-a.com", "a-.com", "http://x", strings.Repeat("a", 64) + ".com", strings.Repeat("a.", 130)}
	for _, h := range good {
		if !ValidHost(h) {
			t.Errorf("%q debería ser válido", h)
		}
	}
	for _, h := range bad {
		if ValidHost(h) {
			t.Errorf("%q no debería ser válido", h)
		}
	}
	for p, want := range map[int]bool{0: false, 1: true, 80: true, 65535: true, 65536: false, -1: false} {
		if ValidPort(p) != want {
			t.Errorf("puerto %d", p)
		}
	}
}

func TestPingArgs(t *testing.T) {
	a, err := pingArgsForOS("linux", "example.com", 4)
	if err != nil || !slices.Equal(a, []string{"-n", "-c", "4", "-W", "2", "example.com"}) {
		t.Fatalf("linux: %q %v", a, err)
	}
	w, err := pingArgsForOS("windows", "example.com", 4)
	if err != nil || !slices.Equal(w, []string{"-n", "4", "-w", "2000", "example.com"}) {
		t.Fatalf("windows: %q %v", w, err)
	}
	cur, err := PingArgs("example.com", 4)
	if err != nil || cur[len(cur)-1] != "example.com" || (runtime.GOOS == "windows") != slices.Equal(cur, w) {
		t.Fatalf("actual (%s): %q %v", runtime.GOOS, cur, err)
	}
	for _, c := range []int{0, 11, -3} {
		if _, err := PingArgs("example.com", c); err == nil {
			t.Errorf("count %d", c)
		}
	}
	if _, err := PingArgs("-f", 3); err == nil {
		t.Error("un host con forma de opción debe rechazarse")
	}
}

const pingWinEN = `
Pinging example.com [93.184.216.34] with 32 bytes of data:
Reply from 93.184.216.34: bytes=32 time=11ms TTL=56

Ping statistics for 93.184.216.34:
    Packets: Sent = 4, Received = 3, Lost = 1 (25% loss),
Approximate round trip times in milli-seconds:
    Minimum = 11ms, Maximum = 14ms, Average = 12ms
`

const pingWinES = `
Haciendo ping a example.com [93.184.216.34] con 32 bytes de datos:
Respuesta desde 93.184.216.34: bytes=32 tiempo=11ms TTL=56

Estadísticas de ping para 93.184.216.34:
    Paquetes: enviados = 4, recibidos = 3, perdidos = 1
    (25% perdidos),
Tiempos aproximados de ida y vuelta en milisegundos:
    Mínimo = 11ms, Máximo = 14ms, Media = 12ms
`

const pingOK = `PING example.com (93.184.216.34) 56(84) bytes of data.
64 bytes from 93.184.216.34: icmp_seq=1 ttl=56 time=11.2 ms

--- example.com ping statistics ---
4 packets transmitted, 3 received, 25% packet loss, time 3004ms
rtt min/avg/max/mdev = 11.200/12.500/14.100/1.200 ms
`

func TestParsePing(t *testing.T) {
	r, ok := ParsePing(pingOK)
	if !ok || r.Sent != 4 || r.Received != 3 || r.LossPct != 25 || r.MinMs != 11.2 || r.AvgMs != 12.5 || r.MaxMs != 14.1 {
		t.Fatalf("%+v %v", r, ok)
	}
	lost, ok := ParsePing("--- x ping statistics ---\n3 packets transmitted, 0 received, +3 errors, 100% packet loss, time 2050ms\n")
	if !ok || lost.Received != 0 || lost.LossPct != 100 || lost.AvgMs != 0 {
		t.Fatalf("%+v %v", lost, ok)
	}
	if _, ok := ParsePing("ping: nombre.malo: Name or service not known"); ok {
		t.Fatal("sin resumen no hay resultado")
	}
	for name, sample := range map[string]string{"win-en": pingWinEN, "win-es": pingWinES} {
		wr, ok := ParsePing(sample)
		if !ok || wr.Sent != 4 || wr.Received != 3 || wr.LossPct != 25 || wr.MinMs != 11 || wr.MaxMs != 14 || wr.AvgMs != 12 {
			t.Fatalf("%s: %+v %v", name, wr, ok)
		}
	}
}

func TestToolsPing(t *testing.T) {
	tl := &Tools{}
	var gotName string
	var gotArgs []string
	tl.run = func(_ context.Context, name string, args ...string) ([]byte, error) {
		gotName, gotArgs = name, args
		return []byte(pingOK), nil
	}
	r, err := tl.Ping(context.Background(), "example.com", 4)
	if err != nil || r.Received != 3 || gotName != "ping" || gotArgs[len(gotArgs)-1] != "example.com" {
		t.Fatalf("%+v %v %s %v", r, err, gotName, gotArgs)
	}
	tl.run = func(context.Context, string, ...string) ([]byte, error) {
		return []byte("ping: foo.bad: Name or service not known\n"), errors.New("exit status 2")
	}
	if _, err := tl.Ping(context.Background(), "foo.bad", 2); err == nil || !strings.Contains(err.Error(), "Name or service") {
		t.Fatalf("el motivo del fallo debe llegar al usuario: %v", err)
	}
	called := false
	tl.run = func(context.Context, string, ...string) ([]byte, error) { called = true; return nil, nil }
	if _, err := tl.Ping(context.Background(), "a;reboot", 2); err == nil || called {
		t.Fatal("entrada inválida no debe ejecutar nada")
	}
}

type fakeResolver struct {
	ips []net.IPAddr
	err error
}

func (f fakeResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	return f.ips, f.err
}
func (f fakeResolver) LookupMX(context.Context, string) ([]*net.MX, error) {
	return []*net.MX{{Host: "mail.example.com.", Pref: 10}}, f.err
}
func (f fakeResolver) LookupNS(context.Context, string) ([]*net.NS, error) {
	return []*net.NS{{Host: "ns1.example.com."}}, f.err
}
func (f fakeResolver) LookupTXT(context.Context, string) ([]string, error) {
	return []string{"v=spf1 -all"}, f.err
}
func (f fakeResolver) LookupCNAME(context.Context, string) (string, error) {
	return "target.example.com.", f.err
}

func TestLookup(t *testing.T) {
	ips := []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}, {IP: net.ParseIP("2606:2800::1")}}
	tl := &Tools{resolver: fakeResolver{ips: ips}}
	tests := []struct {
		typ  string
		want []string
	}{
		{"A", []string{"93.184.216.34"}}, {"aaaa", []string{"2606:2800::1"}}, {"MX", []string{"10 mail.example.com."}},
		{"NS", []string{"ns1.example.com."}}, {"TXT", []string{"v=spf1 -all"}}, {"CNAME", []string{"target.example.com."}},
	}
	for _, tc := range tests {
		t.Run(tc.typ, func(t *testing.T) {
			r, err := tl.Lookup(context.Background(), "example.com", tc.typ)
			if err != nil || !slices.Equal(r.Records, tc.want) {
				t.Fatalf("%+v %v", r, err)
			}
		})
	}
	for _, bad := range [][2]string{{"example.com", "ANY"}, {"example.com", ""}, {"a b", "A"}, {"-x", "A"}} {
		if _, err := tl.Lookup(context.Background(), bad[0], bad[1]); err == nil {
			t.Errorf("%v debería rechazarse", bad)
		}
	}
	nx := &Tools{resolver: fakeResolver{err: &net.DNSError{IsNotFound: true, Name: "x"}}}
	if r, err := nx.Lookup(context.Background(), "nope.example", "A"); err != nil || len(r.Records) != 0 {
		t.Fatalf("un nombre inexistente da lista vacía, no error: %+v %v", r, err)
	}
	broken := &Tools{resolver: fakeResolver{err: errors.New("servfail")}}
	if _, err := broken.Lookup(context.Background(), "x.example", "A"); err == nil {
		t.Fatal("otros errores sí se informan")
	}
}

func TestCheckPortClassification(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skip("sin loopback")
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	port := ln.Addr().(*net.TCPAddr).Port
	real := NewTools()
	r, err := real.CheckPort(context.Background(), "127.0.0.1", port)
	if err != nil || !r.Open || r.Reason != "open" {
		t.Fatalf("%+v %v", r, err)
	}
	ln.Close()
	r, err = real.CheckPort(context.Background(), "127.0.0.1", port)
	if err != nil || r.Open || r.Reason != "refused" {
		t.Fatalf("puerto cerrado: %+v %v", r, err)
	}
	if _, err := real.CheckPort(context.Background(), "127.0.0.1", 0); err == nil {
		t.Fatal("puerto 0")
	}
	if _, err := real.CheckPort(context.Background(), "-x", 80); err == nil {
		t.Fatal("host inválido")
	}
}

func TestClassifyDial(t *testing.T) {
	tests := []struct {
		err  error
		want string
	}{
		{&net.OpError{Err: syscall.ECONNREFUSED}, "refused"},
		{&net.OpError{Err: syscall.ENETUNREACH}, "unreachable"},
		{&net.OpError{Err: syscall.EHOSTUNREACH}, "unreachable"},
		{context.DeadlineExceeded, "timeout"},
		{&net.DNSError{Err: "no such host"}, "dns"},
		{errors.New("raro"), "error"},
	}
	for _, tc := range tests {
		if got := classifyDial(tc.err); got != tc.want {
			t.Errorf("%v → %s, want %s", tc.err, got, tc.want)
		}
	}
}

func TestLocalAddrs(t *testing.T) {
	got := LocalAddrs([]Iface{
		{Name: "lo", Up: true, Loopback: true, Addrs: []string{"127.0.0.1/8"}},
		{Name: "eth0", Up: true, Addrs: []string{"192.168.1.5/24", "fe80::1/64", "2001:db8::5/64"}},
		{Name: "down0", Up: false, Addrs: []string{"10.9.9.9/24"}},
		{Name: "bad", Up: true, Addrs: []string{"no-es-ip"}},
	})
	if !slices.Equal(got, []string{"192.168.1.5", "2001:db8::5"}) {
		t.Fatalf("%v", got)
	}
}

func TestPublicIP(t *testing.T) {
	var ua string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte("203.0.113.7\n"))
	}))
	defer srv.Close()
	tl := NewTools()
	tl.ipURL = srv.URL
	ip, err := tl.PublicIP(context.Background())
	if err != nil || ip != "203.0.113.7" {
		t.Fatalf("%q %v", ip, err)
	}
	if ua != "devdeck" {
		t.Fatalf("el User-Agent no debe llevar datos personales: %q", ua)
	}

	for name, h := range map[string]http.HandlerFunc{
		"500":    func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) },
		"basura": func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>hola</html>")) },
		"enorme": func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(strings.Repeat("1", 5000))) },
	} {
		s := httptest.NewServer(h)
		tl.ipURL = s.URL
		if _, err := tl.PublicIP(context.Background()); err == nil {
			t.Errorf("%s debería fallar", name)
		}
		s.Close()
	}
}

// Prueba de humo contra el sistema real: solo lectura.
func TestGopsutilSourceSmoke(t *testing.T) {
	src := NewGopsutilSource()
	ctx := context.Background()
	c, err := src.Counters(ctx)
	if errors.Is(err, os.ErrPermission) {
		t.Skipf("entorno restringido sin acceso a /proc/net: %v", err)
	}
	if err != nil || len(c) == 0 {
		t.Fatalf("contadores: %v %v", c, err)
	}
	ifs, err := src.Interfaces()
	if err != nil || len(ifs) == 0 {
		t.Fatalf("interfaces: %v %v", ifs, err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skip("sin loopback")
	}
	defer ln.Close()
	port := uint32(ln.Addr().(*net.TCPAddr).Port)
	rep, err := NewMonitor(src).Sockets(ctx)
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			t.Skipf("entorno restringido sin acceso a sockets en /proc: %v", err)
		}
		t.Fatal(err)
	}
	for _, l := range rep.Listening {
		if l.Port == port && l.Proto == "tcp" && !l.Exposed && l.PID != 0 {
			t.Logf("encontrado el puerto de prueba %d en proceso %q (pid %d)", port, l.Process, l.PID)
			return
		}
	}
	t.Fatalf("el puerto %d abierto por este test debe aparecer como en escucha, no expuesto, con su PID", port)
}
