package sysmon

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
)

const (
	HistoryLen = 120
	TopN       = 10
	// minGap evita que dos consumidores (dashboard y alertas) muestreen a la
	// vez: los contadores de CPU son deltas desde la última lectura y una
	// segunda lectura inmediata daría porcentajes sin sentido.
	minGap = 500 * time.Millisecond
	// procGap espacia la lectura de procesos, la más cara de la muestra (recorre
	// todo /proc) y la que más redibuja la interfaz. Con el intervalo por
	// defecto de 2 s se actualizan cada dos muestras, como el «top» de 3 s.
	procGap = 3500 * time.Millisecond
)

type History struct {
	CPU, Mem, Swap []float64
}

// AlertMetrics distingue las lecturas válidas de los fallos parciales.
type AlertMetrics struct {
	CPUTotal float64
	CPUCores []float64
	CPUOK    bool
	Mem      Memory
	MemOK    bool
	Disks    []Disk
	DisksOK  bool
}

type Monitor struct {
	src Source
	now func() time.Time

	mu         sync.Mutex
	last       Snapshot
	has        bool
	metrics    AlertMetrics
	metricsAt  time.Time
	metricsErr error
	procsAt    time.Time
	cpuH       *Ring[float64]
	memH       *Ring[float64]
	swapH      *Ring[float64]
}

// SampleAlerts lee solo las métricas que tienen umbrales, sin tocar el historial
// del dashboard. Ambos consumidores comparten la lectura cuando coinciden.
func (m *Monitor) SampleAlerts(ctx context.Context) (AlertMetrics, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sampleAlertMetrics(ctx, m.now())
}

func (m *Monitor) sampleAlertMetrics(ctx context.Context, at time.Time) (AlertMetrics, error) {
	if !m.metricsAt.IsZero() && at.Sub(m.metricsAt) < minGap {
		return m.metrics, m.metricsErr
	}
	var errs []error
	var metrics AlertMetrics
	total, cores, err := m.src.CPU(ctx)
	if err != nil {
		errs = append(errs, fmt.Errorf("cpu: %w", err))
	} else {
		metrics.CPUTotal, metrics.CPUCores, metrics.CPUOK = total, cores, true
	}
	mem, err := m.src.Memory(ctx)
	if err != nil {
		errs = append(errs, fmt.Errorf("memoria: %w", err))
	} else {
		metrics.Mem, metrics.MemOK = mem, true
	}
	disks, err := m.src.Disks(ctx)
	if err != nil {
		errs = append(errs, fmt.Errorf("discos: %w", err))
	} else {
		metrics.Disks, metrics.DisksOK = disks, true
	}
	metricsErr := errors.Join(errs...)
	if ctx.Err() == nil {
		m.metrics, m.metricsAt, m.metricsErr = metrics, at, metricsErr
	}
	return metrics, metricsErr
}

func NewMonitor(src Source) *Monitor { return newMonitor(src, time.Now) }

func newMonitor(src Source, now func() time.Time) *Monitor {
	return &Monitor{
		src: src, now: now,
		cpuH: NewRing[float64](HistoryLen), memH: NewRing[float64](HistoryLen), swapH: NewRing[float64](HistoryLen),
	}
}

// HasData indica si ya se ha tomado alguna muestra.
func (m *Monitor) HasData() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.has
}

// Sample toma una muestra. Si alguna métrica falla devuelve igualmente las
// demás junto con un error que las describe; solo es un fallo total si
// ninguna funcionó. Dentro de minGap devuelve la muestra anterior.
func (m *Monitor) Sample(ctx context.Context) (Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.has && m.now().Sub(m.last.At) < minGap {
		return m.last, nil
	}

	snap := Snapshot{At: m.now()}
	metrics, metricsErr := m.sampleAlertMetrics(ctx, snap.At)
	var errs []error
	if metricsErr != nil {
		errs = append(errs, metricsErr)
	}
	ok := 0
	note := func(what string, err error) bool {
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", what, err))
			return false
		}
		ok++
		return true
	}

	if metrics.CPUOK {
		snap.CPUTotal, snap.CPUCores = metrics.CPUTotal, metrics.CPUCores
		m.cpuH.Push(metrics.CPUTotal)
		ok++
	}
	if metrics.MemOK {
		snap.Mem = metrics.Mem
		m.memH.Push(metrics.Mem.UsedPercent)
		ok++
	}
	if metrics.DisksOK {
		snap.Disks = metrics.Disks
		ok++
	}
	sw, err := m.src.Swap(ctx)
	if note("swap", err) {
		snap.Swap = sw
		m.swapH.Push(sw.UsedPercent)
	}
	ld, err := m.src.Load(ctx)
	if note("carga", err) {
		snap.Load = ld
	}
	up, err := m.src.Uptime(ctx)
	if note("uptime", err) {
		snap.Uptime = up
	}
	if m.procsAt.IsZero() || snap.At.Sub(m.procsAt) >= procGap {
		procs, err := m.src.Processes(ctx)
		if note("procesos", err) {
			snap.TopCPU, snap.TopMem = rank(procs, snap.Mem.Total, TopN)
			m.procsAt = snap.At
		}
	} else {
		snap.TopCPU, snap.TopMem = m.last.TopCPU, m.last.TopMem
		ok++
	}

	if ok == 0 {
		return Snapshot{}, errors.Join(errs...)
	}
	m.last, m.has = snap, true
	return snap, errors.Join(errs...)
}

func (m *Monitor) History() History {
	m.mu.Lock()
	defer m.mu.Unlock()
	return History{CPU: m.cpuH.Slice(), Mem: m.memH.Slice(), Swap: m.swapH.Slice()}
}

// rank devuelve los n procesos con más CPU y los n con más RAM.
// Desempata por PID para que el orden sea estable entre refrescos.
func rank(procs []Process, totalMem uint64, n int) (byCPU, byMem []Process) {
	all := slices.Clone(procs)
	if totalMem > 0 {
		for i := range all {
			all[i].MemPercent = float64(all[i].RSS) / float64(totalMem) * 100
		}
	}
	slices.SortFunc(all, func(a, b Process) int {
		if a.CPU != b.CPU {
			if a.CPU > b.CPU {
				return -1
			}
			return 1
		}
		return int(a.PID - b.PID)
	})
	byCPU = slices.Clone(all[:min(n, len(all))])
	slices.SortFunc(all, func(a, b Process) int {
		if a.RSS != b.RSS {
			if a.RSS > b.RSS {
				return -1
			}
			return 1
		}
		return int(a.PID - b.PID)
	})
	byMem = slices.Clone(all[:min(n, len(all))])
	return byCPU, byMem
}
