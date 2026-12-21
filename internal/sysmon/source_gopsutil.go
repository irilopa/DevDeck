package sysmon

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/process"
)

const diskCacheTTL = 10 * time.Second

// GopsutilSource implementa Source leyendo /proc mediante gopsutil.
type GopsutilSource struct {
	mu      sync.Mutex
	procs   map[int32]*procEntry
	disks   []Disk
	disksAt time.Time
}

type procEntry struct {
	p       *process.Process
	name    string
	cmdline string
}

func NewGopsutilSource() *GopsutilSource {
	// Con intervalo 0 gopsutil compara con la llamada anterior; esta primera
	// lectura fija la referencia para que la siguiente tenga sentido.
	_, _ = cpu.Percent(0, true)
	return &GopsutilSource{procs: map[int32]*procEntry{}}
}

func (g *GopsutilSource) CPU(ctx context.Context) (float64, []float64, error) {
	cores, err := cpu.PercentWithContext(ctx, 0, true)
	if err != nil {
		return 0, nil, err
	}
	if len(cores) == 0 {
		return 0, nil, fmt.Errorf("sin datos de CPU")
	}
	var sum float64
	for _, c := range cores {
		sum += c
	}
	return sum / float64(len(cores)), cores, nil
}

func (g *GopsutilSource) Memory(ctx context.Context) (Memory, error) {
	v, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return Memory{}, err
	}
	// Available es lo que el kernel puede ceder sin swap; "usada" = total - disponible
	// refleja la presión real, a diferencia de Used que excluye la caché.
	used := v.Total - min(v.Available, v.Total)
	var pct float64
	if v.Total > 0 {
		pct = float64(used) / float64(v.Total) * 100
	}
	return Memory{Total: v.Total, Used: used, Available: v.Available, Cached: v.Cached, UsedPercent: pct}, nil
}

func (g *GopsutilSource) Swap(ctx context.Context) (Swap, error) {
	s, err := mem.SwapMemoryWithContext(ctx)
	if err != nil {
		return Swap{}, err
	}
	return Swap{Total: s.Total, Used: s.Used, UsedPercent: s.UsedPercent}, nil
}

func (g *GopsutilSource) Disks(ctx context.Context) ([]Disk, error) {
	g.mu.Lock()
	if !g.disksAt.IsZero() && time.Since(g.disksAt) < diskCacheTTL {
		cached := make([]Disk, len(g.disks))
		copy(cached, g.disks)
		g.mu.Unlock()
		return cached, nil
	}
	g.mu.Unlock()

	parts, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		return nil, err
	}
	var out []Disk
	for _, p := range parts {
		u, err := disk.UsageWithContext(ctx, p.Mountpoint)
		if err != nil {
			continue // montajes sin permiso o desaparecidos: no son un fallo global
		}
		out = append(out, Disk{Device: p.Device, Mount: p.Mountpoint, FSType: p.Fstype,
			Total: u.Total, Used: u.Used, UsedPercent: u.UsedPercent})
	}
	filtered := FilterDisks(out)
	g.mu.Lock()
	g.disks = filtered
	g.disksAt = time.Now()
	g.mu.Unlock()
	return filtered, nil
}

func (g *GopsutilSource) Load(ctx context.Context) (Load, error) {
	a, err := load.AvgWithContext(ctx)
	if err != nil {
		return Load{}, err
	}
	return Load{L1: a.Load1, L5: a.Load5, L15: a.Load15}, nil
}

func (g *GopsutilSource) Uptime(ctx context.Context) (time.Duration, error) {
	s, err := host.UptimeWithContext(ctx)
	if err != nil {
		return 0, err
	}
	return time.Duration(s) * time.Second, nil
}

// Processes conserva los *process.Process entre llamadas: el porcentaje de
// CPU es un delta contra la lectura anterior de cada proceso.
func (g *GopsutilSource) Processes(ctx context.Context) ([]Process, error) {
	pids, err := process.PidsWithContext(ctx)
	if err != nil {
		return nil, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()

	alive := make(map[int32]struct{}, len(pids))
	out := make([]Process, 0, len(pids))
	for _, pid := range pids {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		alive[pid] = struct{}{}
		e := g.procs[pid]
		if e == nil {
			p, err := process.NewProcessWithContext(ctx, pid)
			if err != nil {
				continue
			}
			name, _ := p.NameWithContext(ctx)
			cmd, _ := p.CmdlineWithContext(ctx)
			e = &procEntry{p: p, name: name, cmdline: SanitizeCmdline(cmd)}
			g.procs[pid] = e
		}
		cpuPct, err := e.p.PercentWithContext(ctx, 0)
		if err != nil {
			continue // el proceso terminó entre listar y leer
		}
		mi, err := e.p.MemoryInfoWithContext(ctx)
		if err != nil || mi == nil {
			continue
		}
		out = append(out, Process{PID: pid, Name: e.name, Cmdline: e.cmdline, CPU: cpuPct, RSS: mi.RSS})
	}
	for pid := range g.procs {
		if _, ok := alive[pid]; !ok {
			delete(g.procs, pid)
		}
	}
	return out, nil
}

var (
	cmdFlagSecretRe = regexp.MustCompile(`(?i)((?:--?)(?:pass(?:word)?|pwd|token|secret|api[_-]?key|auth|bearer)[=:])([^\s]+)`)
	cmdURLSecretRe  = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://[^/\s:@]+:)([^@\s]+)(@)`)
)

// SanitizeCmdline recorta la línea de comando y oculta credenciales obvias en flags o URLs.
func SanitizeCmdline(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = cmdFlagSecretRe.ReplaceAllString(s, "${1}••••")
	s = cmdURLSecretRe.ReplaceAllString(s, "${1}••••${3}")
	runes := []rune(s)
	if len(runes) > 240 {
		return string(runes[:240]) + "…"
	}
	return s
}
