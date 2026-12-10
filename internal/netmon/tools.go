package netmon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// hostRe: etiquetas DNS de 1–63 caracteres separadas por puntos; nunca empieza por «-».
var hostRe = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?)*$`)

// ValidHost acepta un nombre de host o una IP (v4 o v6). Se usa antes de pasar
// el valor a ping, y así nunca puede interpretarse como opción ni contener metacaracteres.
func ValidHost(h string) bool {
	if h == "" || len(h) > 253 {
		return false
	}
	if _, err := netip.ParseAddr(h); err == nil {
		return true
	}
	return hostRe.MatchString(h)
}

func ValidPort(p int) bool { return p >= 1 && p <= 65535 }

// Resolver lo cumple *net.Resolver; en los tests se sustituye.
type Resolver interface {
	LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error)
	LookupMX(ctx context.Context, name string) ([]*net.MX, error)
	LookupNS(ctx context.Context, name string) ([]*net.NS, error)
	LookupTXT(ctx context.Context, name string) ([]string, error)
	LookupCNAME(ctx context.Context, host string) (string, error)
}

type Tools struct {
	run      func(ctx context.Context, name string, args ...string) ([]byte, error)
	resolver Resolver
	dial     func(ctx context.Context, network, addr string) (net.Conn, error)
	http     *http.Client
	ipURL    string
}

// PublicIPURL es el único servicio externo que consulta DevDeck, y solo si el
// usuario activa «mostrar IP pública». Devuelve la IP en texto plano.
const PublicIPURL = "https://api.ipify.org"

func NewTools() *Tools {
	d := &net.Dialer{}
	return &Tools{
		run: func(ctx context.Context, name string, args ...string) ([]byte, error) {
			return exec.CommandContext(ctx, name, args...).CombinedOutput()
		},
		resolver: net.DefaultResolver,
		dial:     d.DialContext,
		http:     &http.Client{Timeout: 6 * time.Second},
		ipURL:    PublicIPURL,
	}
}

// ---- ping ----

type PingResult struct {
	Sent, Received      int
	LossPct             float64
	MinMs, AvgMs, MaxMs float64
	Output              string // últimas líneas de la salida, para mostrarlas
}

var (
	pingSummary    = regexp.MustCompile(`(\d+) packets transmitted, (\d+) (?:packets )?received.*?([\d.]+)% packet loss`)
	pingRTT        = regexp.MustCompile(`= ([\d.]+)/([\d.]+)/([\d.]+)`)
	winPingSummary = regexp.MustCompile(`(?i)(?:Sent|enviados)\s*=\s*(\d+)\s*,\s*(?:Received|recibidos)\s*=\s*(\d+)\s*,\s*(?:Lost|perdidos)\s*=\s*\d+[\s\S]*?\(([\d.]+)\s*%`)
	winPingRTT     = regexp.MustCompile(`(?i)(?:Minimum|M(?:[íi]|.)nimo)\s*=\s*<?([\d.]+)\s*ms\s*,\s*(?:Maximum|M(?:[áa]|.)ximo)\s*=\s*<?([\d.]+)\s*ms\s*,\s*(?:Average|Media)\s*=\s*<?([\d.]+)\s*ms`)
)

// ParsePing interpreta la salida de iputils-ping (Linux) o ping.exe (Windows en inglés/español).
// ok es false si no hay resumen.
func ParsePing(out string) (r PingResult, ok bool) {
	r.Output = tailLines(out, 6)
	if m := pingSummary.FindStringSubmatch(out); m != nil {
		r.Sent, _ = strconv.Atoi(m[1])
		r.Received, _ = strconv.Atoi(m[2])
		r.LossPct, _ = strconv.ParseFloat(m[3], 64)
		if t := pingRTT.FindStringSubmatch(out); t != nil {
			r.MinMs, _ = strconv.ParseFloat(t[1], 64)
			r.AvgMs, _ = strconv.ParseFloat(t[2], 64)
			r.MaxMs, _ = strconv.ParseFloat(t[3], 64)
		}
		return r, true
	}
	if m := winPingSummary.FindStringSubmatch(out); m != nil {
		r.Sent, _ = strconv.Atoi(m[1])
		r.Received, _ = strconv.Atoi(m[2])
		r.LossPct, _ = strconv.ParseFloat(m[3], 64)
		if t := winPingRTT.FindStringSubmatch(out); t != nil {
			r.MinMs, _ = strconv.ParseFloat(t[1], 64)
			r.MaxMs, _ = strconv.ParseFloat(t[2], 64)
			r.AvgMs, _ = strconv.ParseFloat(t[3], 64)
		}
		return r, true
	}
	return r, false
}

func tailLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// PingArgs construye los argumentos según el sistema operativo: cada valor va como argumento propio.
func PingArgs(host string, count int) ([]string, error) {
	return pingArgsForOS(runtime.GOOS, host, count)
}

func pingArgsForOS(goos, host string, count int) ([]string, error) {
	if !ValidHost(host) {
		return nil, fmt.Errorf("host no válido: %q", host)
	}
	if count < 1 || count > 10 {
		return nil, fmt.Errorf("número de paquetes fuera de rango (1–10): %d", count)
	}
	if goos == "windows" {
		return []string{"-n", strconv.Itoa(count), "-w", "2000", host}, nil
	}
	return []string{"-n", "-c", strconv.Itoa(count), "-W", "2", host}, nil
}

func (t *Tools) Ping(ctx context.Context, host string, count int) (PingResult, error) {
	args, err := PingArgs(host, count)
	if err != nil {
		return PingResult{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(count*2+4)*time.Second)
	defer cancel()
	out, runErr := t.run(ctx, "ping", args...)
	if r, ok := ParsePing(string(out)); ok {
		return r, nil // 100 % de pérdida también es un resultado válido
	}
	if errors.Is(runErr, exec.ErrNotFound) {
		return PingResult{}, errors.New("no se encontró el comando «ping» (paquete iputils-ping)")
	}
	msg := strings.TrimSpace(tailLines(string(out), 2))
	if msg == "" && runErr != nil {
		msg = runErr.Error()
	}
	return PingResult{}, fmt.Errorf("ping falló: %s", msg)
}

// ---- DNS ----

type DNSResult struct {
	Type      string
	Records   []string
	ElapsedMs float64
}

var DNSTypes = map[string]bool{"A": true, "AAAA": true, "MX": true, "NS": true, "TXT": true, "CNAME": true}

func (t *Tools) Lookup(ctx context.Context, host, rtype string) (DNSResult, error) {
	rtype = strings.ToUpper(rtype)
	if !ValidHost(host) {
		return DNSResult{}, fmt.Errorf("nombre no válido: %q", host)
	}
	if !DNSTypes[rtype] {
		return DNSResult{}, fmt.Errorf("tipo de registro no admitido: %q", rtype)
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	start := time.Now()
	var recs []string
	var err error
	switch rtype {
	case "A", "AAAA":
		var ips []net.IPAddr
		if ips, err = t.resolver.LookupIPAddr(ctx, host); err == nil {
			for _, ip := range ips {
				is4 := ip.IP.To4() != nil
				if (rtype == "A") == is4 {
					recs = append(recs, ip.IP.String())
				}
			}
		}
	case "MX":
		var mx []*net.MX
		if mx, err = t.resolver.LookupMX(ctx, host); err == nil {
			for _, m := range mx {
				recs = append(recs, fmt.Sprintf("%d %s", m.Pref, m.Host))
			}
		}
	case "NS":
		var ns []*net.NS
		if ns, err = t.resolver.LookupNS(ctx, host); err == nil {
			for _, n := range ns {
				recs = append(recs, n.Host)
			}
		}
	case "TXT":
		recs, err = t.resolver.LookupTXT(ctx, host)
	case "CNAME":
		var c string
		if c, err = t.resolver.LookupCNAME(ctx, host); err == nil && c != "" {
			recs = []string{c}
		}
	}
	res := DNSResult{Type: rtype, Records: recs, ElapsedMs: float64(time.Since(start).Microseconds()) / 1000}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
		return res, nil // el nombre existe pero sin registros de ese tipo (o no existe): lista vacía
	}
	if err != nil {
		return res, fmt.Errorf("consulta DNS: %w", err)
	}
	return res, nil
}

// ---- puerto TCP ----

type PortResult struct {
	Open      bool
	Reason    string // open | refused | timeout | unreachable | dns | error
	LatencyMs float64
	Detail    string
}

func (t *Tools) CheckPort(ctx context.Context, host string, port int) (PortResult, error) {
	if !ValidHost(host) {
		return PortResult{}, fmt.Errorf("host no válido: %q", host)
	}
	if !ValidPort(port) {
		return PortResult{}, fmt.Errorf("puerto fuera de rango (1–65535): %d", port)
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	start := time.Now()
	conn, err := t.dial(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	ms := float64(time.Since(start).Microseconds()) / 1000
	if err == nil {
		_ = conn.Close()
		return PortResult{Open: true, Reason: "open", LatencyMs: ms}, nil
	}
	return PortResult{Reason: classifyDial(err), LatencyMs: ms, Detail: err.Error()}, nil
}

func classifyDial(err error) string {
	var dnsErr *net.DNSError
	var ne net.Error
	switch {
	case errors.As(err, &dnsErr):
		return "dns"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "refused"
	case errors.Is(err, syscall.ENETUNREACH), errors.Is(err, syscall.EHOSTUNREACH):
		return "unreachable"
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &ne) && ne.Timeout():
		return "timeout"
	}
	return "error"
}

// ---- IP ----

// LocalAddrs devuelve las direcciones de las interfaces activas que no son de
// loopback ni link-local, sin máscara.
func LocalAddrs(ifaces []Iface) []string {
	var out []string
	for _, i := range ifaces {
		if !i.Up || i.Loopback {
			continue
		}
		for _, a := range i.Addrs {
			p, err := netip.ParsePrefix(a)
			if err != nil {
				continue
			}
			ip := p.Addr()
			if ip.IsLinkLocalUnicast() || ip.IsLoopback() {
				continue
			}
			out = append(out, ip.String())
		}
	}
	return out
}

// PublicIP consulta el servicio externo. El llamador debe comprobar antes que
// el usuario lo haya activado: aquí no se manda nada del usuario, solo se lee.
func (t *Tools) PublicIP(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.ipURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "devdeck")
	resp, err := t.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("consultar IP pública: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("el servicio respondió %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 128))
	if err != nil {
		return "", err
	}
	ip, err := netip.ParseAddr(strings.TrimSpace(string(body)))
	if err != nil {
		return "", errors.New("respuesta inesperada del servicio de IP pública")
	}
	return ip.String(), nil
}
