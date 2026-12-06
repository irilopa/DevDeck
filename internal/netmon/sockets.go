package netmon

import (
	"net/netip"
	"sort"
	"strconv"
)

// MaxConns limita las conexiones que se envían a la interfaz.
const MaxConns = 500

type ListenPort struct {
	Proto   string
	Port    uint32
	Addrs   []string // 0.0.0.0, ::, 127.0.0.1…
	PID     int32
	Process string
	Exposed bool // escucha en alguna dirección que no es de loopback
}

type Conn struct {
	Proto   string
	Local   string
	Remote  string
	State   string
	PID     int32
	Process string
}

type SocketReport struct {
	Listening []ListenPort
	Conns     []Conn
	Truncated bool
}

func isLoopback(addr string) bool {
	a, err := netip.ParseAddr(addr)
	return err == nil && a.IsLoopback()
}

func hostPort(addr string, port uint32) string {
	if addr == "" {
		addr = "*"
	}
	a, err := netip.ParseAddr(addr)
	if err == nil && a.Is6() {
		addr = "[" + addr + "]"
	}
	return addr + ":" + strconv.FormatUint(uint64(port), 10)
}

// BuildReport separa los sockets en escucha de las conexiones. Una misma
// aplicación que escucha en IPv4 e IPv6 aparece como una sola fila.
func BuildReport(socks []Socket) SocketReport {
	type key struct {
		proto string
		port  uint32
		pid   int32
	}
	listen := map[key]*ListenPort{}
	var conns []Conn
	for _, s := range socks {
		isListen := (s.Proto == "tcp" && s.State == "LISTEN") || (s.Proto == "udp" && s.RemotePort == 0)
		if isListen {
			if s.LocalPort == 0 {
				continue
			}
			k := key{s.Proto, s.LocalPort, s.PID}
			lp := listen[k]
			if lp == nil {
				lp = &ListenPort{Proto: s.Proto, Port: s.LocalPort, PID: s.PID, Process: s.Process}
				listen[k] = lp
			}
			if !contains(lp.Addrs, s.LocalAddr) {
				lp.Addrs = append(lp.Addrs, s.LocalAddr)
			}
			if !isLoopback(s.LocalAddr) {
				lp.Exposed = true
			}
			continue
		}
		if s.Proto == "tcp" && s.RemotePort > 0 {
			conns = append(conns, Conn{Proto: s.Proto, Local: hostPort(s.LocalAddr, s.LocalPort), Remote: hostPort(s.RemoteAddr, s.RemotePort), State: s.State, PID: s.PID, Process: s.Process})
		}
	}
	rep := SocketReport{}
	for _, lp := range listen {
		sort.Strings(lp.Addrs)
		rep.Listening = append(rep.Listening, *lp)
	}
	sort.Slice(rep.Listening, func(a, b int) bool {
		x, y := rep.Listening[a], rep.Listening[b]
		if x.Port != y.Port {
			return x.Port < y.Port
		}
		if x.Proto != y.Proto {
			return x.Proto < y.Proto
		}
		return x.PID < y.PID
	})
	sort.SliceStable(conns, func(a, b int) bool {
		if (conns[a].State == "ESTABLISHED") != (conns[b].State == "ESTABLISHED") {
			return conns[a].State == "ESTABLISHED"
		}
		if conns[a].Process != conns[b].Process {
			return conns[a].Process < conns[b].Process
		}
		return conns[a].Remote < conns[b].Remote
	})
	if len(conns) > MaxConns {
		conns, rep.Truncated = conns[:MaxConns], true
	}
	rep.Conns = conns
	return rep
}

func contains(l []string, v string) bool {
	for _, x := range l {
		if x == v {
			return true
		}
	}
	return false
}
