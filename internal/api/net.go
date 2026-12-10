package api

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/ivan/devdeck/internal/config"
	"github.com/ivan/devdeck/internal/netmon"
)

const (
	EventNetSnapshot = "net:snapshot"
	EventNetSockets  = "net:sockets"
	EventNetError    = "net:error"
)

// NetSampler lo implementa *netmon.Monitor.
type NetSampler interface {
	Sample(ctx context.Context) (netmon.Snapshot, error)
	History() netmon.History
	Sockets(ctx context.Context) (netmon.SocketReport, error)
}

// NetTools lo implementa *netmon.Tools.
type NetTools interface {
	Ping(ctx context.Context, host string, count int) (netmon.PingResult, error)
	Lookup(ctx context.Context, host, rtype string) (netmon.DNSResult, error)
	CheckPort(ctx context.Context, host string, port int) (netmon.PortResult, error)
	PublicIP(ctx context.Context) (string, error)
}

type netState struct {
	mon         NetSampler
	tools       NetTools
	sockEvery   time.Duration
	refresh     chan struct{}
	sockRefresh chan struct{}

	mu  sync.Mutex
	sub string // vacío (todos), traffic, ports, conns, tools
}

// EnableNetwork habilita la pestaña Red.
func (s *Service) EnableNetwork(m NetSampler, t NetTools) {
	s.net = &netState{
		mon: m, tools: t, sockEvery: 3 * time.Second,
		refresh: make(chan struct{}, 1), sockRefresh: make(chan struct{}, 1),
	}
	s.starters["network"] = s.networkLoop
}

func (n *netState) needSockets() bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	// Si la UI no ha fijado subpestaña ("") o está en Puertos/Conexiones, muestrea sockets periódicamente.
	return n.sub == "" || n.sub == "ports" || n.sub == "conns"
}

// ---- DTO ----

type IfaceDTO struct {
	Name     string    `json:"name"`
	Up       bool      `json:"up"`
	Loopback bool      `json:"loopback"`
	Virtual  bool      `json:"virtual"`
	MAC      string    `json:"mac"`
	MTU      int       `json:"mtu"`
	Addrs    []string  `json:"addrs"`
	RxBytes  uint64    `json:"rxBytes"`
	TxBytes  uint64    `json:"txBytes"`
	RxRate   float64   `json:"rxRate"`
	TxRate   float64   `json:"txRate"`
	RxHist   []float64 `json:"rxHist"`
	TxHist   []float64 `json:"txHist"`
}

type NetSnapshotDTO struct {
	At          int64      `json:"at"`
	Ifaces      []IfaceDTO `json:"ifaces"`
	LocalIPs    []string   `json:"localIps"`
	HistoryLen  int        `json:"historyLen"`
	IntervalSec int        `json:"intervalSec"`
	Warning     string     `json:"warning,omitempty"`
}

type ListenPortDTO struct {
	Proto   string   `json:"proto"`
	Port    uint32   `json:"port"`
	Addrs   []string `json:"addrs"`
	PID     int32    `json:"pid"`
	Process string   `json:"process"`
	Exposed bool     `json:"exposed"`
}

type ConnDTO struct {
	Proto   string `json:"proto"`
	Local   string `json:"local"`
	Remote  string `json:"remote"`
	State   string `json:"state"`
	PID     int32  `json:"pid"`
	Process string `json:"process"`
}

type SocketsDTO struct {
	Listening []ListenPortDTO `json:"listening"`
	Conns     []ConnDTO       `json:"conns"`
	Truncated bool            `json:"truncated"`
}

type PingDTO struct {
	Sent     int     `json:"sent"`
	Received int     `json:"received"`
	LossPct  float64 `json:"lossPct"`
	MinMs    float64 `json:"minMs"`
	AvgMs    float64 `json:"avgMs"`
	MaxMs    float64 `json:"maxMs"`
	Output   string  `json:"output"`
}

type DNSDTO struct {
	Type      string   `json:"type"`
	Records   []string `json:"records"`
	ElapsedMs float64  `json:"elapsedMs"`
}

type PortCheckDTO struct {
	Open      bool    `json:"open"`
	Reason    string  `json:"reason"`
	LatencyMs float64 `json:"latencyMs"`
	Detail    string  `json:"detail"`
}

func toSnapshotDTO(snap netmon.Snapshot, h netmon.History, secs int, warning string) NetSnapshotDTO {
	out := NetSnapshotDTO{At: snap.At.UnixMilli(), Ifaces: make([]IfaceDTO, 0, len(snap.Ifaces)), HistoryLen: netmon.HistoryLen, IntervalSec: secs, Warning: warning}
	var all []netmon.Iface
	for _, i := range snap.Ifaces {
		all = append(all, i.Iface)
		out.Ifaces = append(out.Ifaces, IfaceDTO{Name: i.Name, Up: i.Up, Loopback: i.Loopback, Virtual: i.Virtual, MAC: i.MAC, MTU: i.MTU,
			Addrs: nonNil(i.Addrs), RxBytes: i.RxBytes, TxBytes: i.TxBytes, RxRate: i.RxRate, TxRate: i.TxRate,
			RxHist: nonNil(h.Rx[i.Name]), TxHist: nonNil(h.Tx[i.Name])})
	}
	out.LocalIPs = nonNil(netmon.LocalAddrs(all))
	return out
}

func toSocketsDTO(r netmon.SocketReport) SocketsDTO {
	out := SocketsDTO{Listening: make([]ListenPortDTO, 0, len(r.Listening)), Conns: make([]ConnDTO, 0, len(r.Conns)), Truncated: r.Truncated}
	for _, l := range r.Listening {
		out.Listening = append(out.Listening, ListenPortDTO{Proto: l.Proto, Port: l.Port, Addrs: nonNil(l.Addrs), PID: l.PID, Process: l.Process, Exposed: l.Exposed})
	}
	for _, c := range r.Conns {
		out.Conns = append(out.Conns, ConnDTO{Proto: c.Proto, Local: c.Local, Remote: c.Remote, State: c.State, PID: c.PID, Process: c.Process})
	}
	return out
}

// ---- bucle ----

func (s *Service) networkLoop(ctx context.Context) {
	n := s.net
	sample := func() {
		snap, err := n.mon.Sample(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			s.log.Warn("muestreo de red", "err", err)
		}
		if len(snap.Ifaces) == 0 {
			msg := "sin datos"
			if err != nil {
				msg = err.Error()
			}
			s.emit.Emit(EventNetError, msg)
			return
		}
		warn := ""
		if err != nil {
			warn = err.Error()
		}
		s.emit.Emit(EventNetSnapshot, toSnapshotDTO(snap, n.mon.History(), int(s.interval()/time.Second), warn))
	}
	sockets := func() {
		rep, err := n.mon.Sockets(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			s.log.Warn("sockets", "err", err)
			s.emit.Emit(EventNetError, err.Error())
			return
		}
		s.emit.Emit(EventNetSockets, toSocketsDTO(rep))
	}

	sample()
	sockets()
	timer := time.NewTimer(s.interval())
	defer timer.Stop()
	tick := time.NewTicker(n.sockEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			sample()
			timer.Reset(s.interval())
		case <-tick.C:
			if n.needSockets() {
				sockets()
			}
		case <-n.sockRefresh:
			sockets()
		case <-n.refresh:
			sample()
			sockets()
		}
	}
}

// ---- métodos expuestos a JavaScript ----

var errNetOff = errors.New("la pestaña Red no está activa")

// NetworkRefresh (F5) fuerza una lectura inmediata.
func (b *Bridge) NetworkRefresh() {
	if n := b.s.net; n != nil {
		select {
		case n.refresh <- struct{}{}:
		default:
		}
	}
}

// SetNetworkSub informa qué subpestaña de Red está visible para no escanear
// miles de sockets cada 3 s mientras el usuario solo mira gráficas de Tráfico.
func (b *Bridge) SetNetworkSub(sub string) {
	n := b.s.net
	if n == nil {
		return
	}
	switch sub {
	case "traffic", "ports", "conns", "tools":
	default:
		return
	}
	n.mu.Lock()
	changed := n.sub != sub
	n.sub = sub
	n.mu.Unlock()
	if changed && (sub == "ports" || sub == "conns") {
		select {
		case n.sockRefresh <- struct{}{}:
		default:
		}
	}
}

func (b *Bridge) netTools() (NetTools, error) {
	if b.s.net == nil {
		return nil, errNetOff
	}
	return b.s.net.tools, nil
}

func (b *Bridge) PingHost(host string, count int) (PingDTO, error) {
	t, err := b.netTools()
	if err != nil {
		return PingDTO{}, err
	}
	r, err := t.Ping(b.s.rootCtx(), host, count)
	if err != nil {
		return PingDTO{}, err
	}
	return PingDTO{Sent: r.Sent, Received: r.Received, LossPct: r.LossPct, MinMs: r.MinMs, AvgMs: r.AvgMs, MaxMs: r.MaxMs, Output: r.Output}, nil
}

func (b *Bridge) LookupDNS(host, rtype string) (DNSDTO, error) {
	t, err := b.netTools()
	if err != nil {
		return DNSDTO{}, err
	}
	r, err := t.Lookup(b.s.rootCtx(), host, rtype)
	if err != nil {
		return DNSDTO{}, err
	}
	return DNSDTO{Type: r.Type, Records: nonNil(r.Records), ElapsedMs: r.ElapsedMs}, nil
}

func (b *Bridge) CheckPort(host string, port int) (PortCheckDTO, error) {
	t, err := b.netTools()
	if err != nil {
		return PortCheckDTO{}, err
	}
	r, err := t.CheckPort(b.s.rootCtx(), host, port)
	if err != nil {
		return PortCheckDTO{}, err
	}
	return PortCheckDTO{Open: r.Open, Reason: r.Reason, LatencyMs: r.LatencyMs, Detail: r.Detail}, nil
}

// PublicIP consulta un servicio externo, pero solo si el usuario lo activó.
func (b *Bridge) PublicIP() (string, error) {
	t, err := b.netTools()
	if err != nil {
		return "", err
	}
	if !b.s.cfg.Get().PublicIPEnabled {
		return "", errors.New("la consulta de IP pública está desactivada")
	}
	return t.PublicIP(b.s.rootCtx())
}

// SetPublicIPEnabled activa o desactiva (por defecto desactivada) la consulta de IP pública.
func (b *Bridge) SetPublicIPEnabled(on bool) {
	b.s.save(b.s.cfg.Update(func(c *config.Config) { c.PublicIPEnabled = on }))
}
