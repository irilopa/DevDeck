package sysmon

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/process"
)

// GopsutilSource implementa Source leyendo /proc mediante gopsutil.
type GopsutilSource struct {
	mu    sync.Mutex
	procs map[int32]*procEntry
}

type procEntry struct {
	p    *process.Process
	name string
	// Solo en Linux: tiempo de CPU acumulado (ticks) y momento de la lectura
	// anterior, para calcular el porcentaje sin gopsutil.
	ticks uint64
	at    time.Time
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
	return FilterDisks(out), nil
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
