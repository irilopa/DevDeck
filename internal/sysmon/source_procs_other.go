//go:build !linux

package sysmon

import (
	"context"

	"github.com/shirou/gopsutil/v4/process"
)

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
			e = &procEntry{p: p, name: name}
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
		out = append(out, Process{PID: pid, Name: e.name, CPU: cpuPct, RSS: mi.RSS})
	}
	for pid := range g.procs {
		if _, ok := alive[pid]; !ok {
			delete(g.procs, pid)
		}
	}
	return out, nil
}
