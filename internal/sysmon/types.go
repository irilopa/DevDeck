// Package sysmon recoge métricas del sistema (CPU, RAM, disco, procesos).
// La lógica de agregación vive en Monitor y se prueba con un Source falso;
// el acceso real a /proc queda aislado en GopsutilSource.
package sysmon

import (
	"context"
	"time"
)

type Memory struct {
	Total, Used, Available, Cached uint64
	UsedPercent                    float64
}

type Swap struct {
	Total, Used uint64
	UsedPercent float64
}

type Disk struct {
	Device, Mount, FSType string
	Total, Used           uint64
	UsedPercent           float64
}

type Load struct{ L1, L5, L15 float64 }

type Process struct {
	PID        int32
	Name       string
	Cmdline    string
	CPU        float64 // % de un núcleo, como top: puede superar 100
	RSS        uint64
	MemPercent float64
}

type Snapshot struct {
	At       time.Time
	CPUTotal float64
	CPUCores []float64
	Mem      Memory
	Swap     Swap
	Disks    []Disk
	Load     Load
	Uptime   time.Duration
	TopCPU   []Process
	TopMem   []Process
}

// Source abstrae el origen de las métricas para poder simularlo en tests.
type Source interface {
	CPU(ctx context.Context) (total float64, cores []float64, err error)
	Memory(ctx context.Context) (Memory, error)
	Swap(ctx context.Context) (Swap, error)
	Disks(ctx context.Context) ([]Disk, error)
	Load(ctx context.Context) (Load, error)
	Uptime(ctx context.Context) (time.Duration, error)
	Processes(ctx context.Context) ([]Process, error)
}
