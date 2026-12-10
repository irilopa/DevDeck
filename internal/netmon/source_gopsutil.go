package netmon

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"syscall"

	gnet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

// GopsutilSource lee de /proc y del kernel mediante gopsutil.
type GopsutilSource struct {
	mu    sync.Mutex
	names map[int32]string
}

func NewGopsutilSource() *GopsutilSource { return &GopsutilSource{names: map[int32]string{}} }

func (*GopsutilSource) Counters(ctx context.Context) ([]Counter, error) {
	st, err := gnet.IOCountersWithContext(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("contadores de red: %w", err)
	}
	out := make([]Counter, 0, len(st))
	for _, s := range st {
		out = append(out, Counter{Name: s.Name, RxBytes: s.BytesRecv, TxBytes: s.BytesSent})
	}
	return out, nil
}

func (*GopsutilSource) Interfaces() ([]Iface, error) {
	list, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("listar interfaces: %w", err)
	}
	out := make([]Iface, 0, len(list))
	for _, i := range list {
		it := Iface{Name: i.Name, Up: i.Flags&net.FlagUp != 0, Loopback: i.Flags&net.FlagLoopback != 0, MAC: i.HardwareAddr.String(), MTU: i.MTU}
		if addrs, err := i.Addrs(); err == nil {
			for _, a := range addrs {
				it.Addrs = append(it.Addrs, a.String())
			}
		}
		out = append(out, it)
	}
	return out, nil
}

func (g *GopsutilSource) Sockets(ctx context.Context) ([]Socket, error) {
	conns, err := gnet.ConnectionsWithContext(ctx, "inet")
	if err != nil {
		return nil, fmt.Errorf("listar sockets: %w", err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.names == nil {
		g.names = map[int32]string{}
	}
	seen := make(map[int32]struct{}, 64)
	name := func(pid int32) string {
		if pid <= 0 {
			return ""
		}
		seen[pid] = struct{}{}
		if n, ok := g.names[pid]; ok && n != "" {
			return n
		}
		n := ""
		if p, err := process.NewProcessWithContext(ctx, pid); err == nil {
			n, _ = p.NameWithContext(ctx)
		}
		if n != "" {
			g.names[pid] = n
		}
		return n
	}
	out := make([]Socket, 0, len(conns))
	for _, c := range conns {
		proto := ""
		switch c.Type {
		case syscall.SOCK_STREAM:
			proto = "tcp"
		case syscall.SOCK_DGRAM:
			proto = "udp"
		default:
			continue
		}
		state := strings.ToUpper(c.Status)
		if state == "NONE" {
			state = ""
		}
		out = append(out, Socket{Proto: proto, LocalAddr: c.Laddr.IP, LocalPort: c.Laddr.Port, RemoteAddr: c.Raddr.IP, RemotePort: c.Raddr.Port,
			State: state, PID: c.Pid, Process: name(c.Pid)})
	}
	for pid := range g.names {
		if _, ok := seen[pid]; !ok {
			delete(g.names, pid)
		}
	}
	return out, nil
}
