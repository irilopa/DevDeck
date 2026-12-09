//go:build linux

package sysmon

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/shirou/gopsutil/v4/process"
	"github.com/tklauser/go-sysconf"
)

var (
	clockTicks = func() float64 {
		if t, err := sysconf.Sysconf(sysconf.SC_CLK_TCK); err == nil && t > 0 {
			return float64(t)
		}
		return 100
	}()
	pageSize = uint64(os.Getpagesize())
)

// Processes lee /proc/<pid>/stat una sola vez por proceso: ahí están el tiempo
// de CPU y la memoria residente. gopsutil abriría dos o tres ficheros por
// proceso en cada muestra y asignaría bastante más memoria. El nombre (que
// puede necesitar /proc/<pid>/cmdline) solo se pide la primera vez.
func (g *GopsutilSource) Processes(ctx context.Context) ([]Process, error) {
	dir, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()

	now := time.Now()
	alive := make(map[int32]struct{}, len(dir))
	out := make([]Process, 0, len(dir))
	buf := make([]byte, 0, 1024)
	for _, d := range dir {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		n, err := strconv.ParseInt(d.Name(), 10, 32)
		if err != nil || !d.IsDir() {
			continue
		}
		pid := int32(n)
		buf, err = readFile(buf[:0], "/proc/"+d.Name()+"/stat")
		if err != nil {
			continue // el proceso terminó entre listar y leer
		}
		ticks, rss, err := parseStat(buf)
		if err != nil {
			continue
		}
		alive[pid] = struct{}{}
		e := g.procs[pid]
		if e == nil {
			p, err := process.NewProcessWithContext(ctx, pid)
			if err != nil {
				continue
			}
			name, _ := p.NameWithContext(ctx)
			// Sin lectura anterior no hay delta: 0 %, igual que gopsutil.
			e = &procEntry{name: name, ticks: ticks, at: now}
			g.procs[pid] = e
		}
		var pct float64
		if dt := now.Sub(e.at).Seconds(); dt > 0 && ticks >= e.ticks {
			pct = float64(ticks-e.ticks) / clockTicks / dt * 100
		}
		e.ticks, e.at = ticks, now
		out = append(out, Process{PID: pid, Name: e.name, CPU: pct, RSS: rss * pageSize})
	}
	for pid := range g.procs {
		if _, ok := alive[pid]; !ok {
			delete(g.procs, pid)
		}
	}
	return out, nil
}

func readFile(buf []byte, path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return buf, err
	}
	defer f.Close()
	for {
		if len(buf) == cap(buf) {
			buf = slices.Grow(buf, 512)
		}
		n, err := f.Read(buf[len(buf):cap(buf)])
		buf = buf[:len(buf)+n]
		if err == io.EOF {
			return buf, nil
		}
		if err != nil {
			return buf, err
		}
	}
}

var errStat = errors.New("formato de /proc/<pid>/stat inesperado")

// parseStat extrae utime+stime (en ticks) y rss (en páginas) de
// /proc/<pid>/stat. El nombre va entre paréntesis y puede contener espacios
// o paréntesis, así que se corta por el último ')'.
func parseStat(b []byte) (ticks, rss uint64, err error) {
	i := bytes.LastIndexByte(b, ')')
	if i < 0 || i+2 > len(b) {
		return 0, 0, errStat
	}
	// Tras ") " los campos empiezan en el 3 (estado): utime es el 14, stime
	// el 15 y rss el 24 de proc(5); aquí, los índices 11, 12 y 21.
	var utime, stime uint64
	field := 0
	for f := range bytes.FieldsSeq(b[i+2:]) {
		switch field {
		case 11:
			utime, err = strconv.ParseUint(string(f), 10, 64)
		case 12:
			stime, err = strconv.ParseUint(string(f), 10, 64)
		case 21:
			rss, err = strconv.ParseUint(string(f), 10, 64)
			if err != nil {
				return 0, 0, errStat
			}
			return utime + stime, rss, nil
		}
		if err != nil {
			return 0, 0, errStat
		}
		field++
	}
	return 0, 0, errStat
}
