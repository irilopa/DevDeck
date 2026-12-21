package api

import (
	"github.com/ivan/devdeck/internal/sysmon"
)

// Los DTO fijan el contrato JSON con el frontend (frontend/src/lib/types.ts).
// Cambiar una etiqueta aquí exige cambiarla allí; dto_test.go lo vigila.

type MemDTO struct {
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Available   uint64  `json:"available"`
	Cached      uint64  `json:"cached"`
	UsedPercent float64 `json:"usedPercent"`
}

type SwapDTO struct {
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	UsedPercent float64 `json:"usedPercent"`
}

type DiskDTO struct {
	Device      string  `json:"device"`
	Mount       string  `json:"mount"`
	FSType      string  `json:"fsType"`
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	UsedPercent float64 `json:"usedPercent"`
}

type ProcDTO struct {
	PID        int32   `json:"pid"`
	Name       string  `json:"name"`
	Cmdline    string  `json:"cmdline,omitempty"`
	CPU        float64 `json:"cpu"`
	RSS        uint64  `json:"rss"`
	MemPercent float64 `json:"memPercent"`
}

type HistoryDTO struct {
	CPU  []float64 `json:"cpu"`
	Mem  []float64 `json:"mem"`
	Swap []float64 `json:"swap"`
}

type SnapshotDTO struct {
	At          int64      `json:"at"`
	CPUTotal    float64    `json:"cpuTotal"`
	CPUCores    []float64  `json:"cpuCores"`
	Mem         MemDTO     `json:"mem"`
	Swap        SwapDTO    `json:"swap"`
	Disks       []DiskDTO  `json:"disks"`
	Load        [3]float64 `json:"load"`
	UptimeSec   int64      `json:"uptimeSec"`
	TopCPU      []ProcDTO  `json:"topCpu"`
	TopMem      []ProcDTO  `json:"topMem"`
	History     HistoryDTO `json:"history"`
	HistoryLen  int        `json:"historyLen"`
	IntervalSec int        `json:"intervalSec"`
	Warning     string     `json:"warning,omitempty"`
}

type PinsDTO struct {
	Containers []string `json:"containers"`
	Compose    []string `json:"compose"`
	Services   []string `json:"services"`
}

// State es lo que el frontend necesita al arrancar.
type State struct {
	Theme           string  `json:"theme"`
	RefreshSeconds  int     `json:"refreshSeconds"`
	LastTab         string  `json:"lastTab"`
	Version         string  `json:"version"`
	ServicesEnabled bool    `json:"servicesEnabled"` // systemd disponible (solo Linux)
	PublicIPEnabled bool    `json:"publicIpEnabled"`
	Pins            PinsDTO `json:"pins"`
	ConfigWarning   string  `json:"configWarning,omitempty"`
}

// nonNil evita que Go serialice un slice nil como null, que el frontend
// tendría que tratar aparte de [].
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func toProcs(in []sysmon.Process) []ProcDTO {
	out := make([]ProcDTO, 0, len(in))
	for _, p := range in {
		out = append(out, ProcDTO{PID: p.PID, Name: p.Name, Cmdline: p.Cmdline, CPU: p.CPU, RSS: p.RSS, MemPercent: p.MemPercent})
	}
	return out
}

func ToSnapshotDTO(s sysmon.Snapshot, h sysmon.History, intervalSec int, warning string) SnapshotDTO {
	disks := make([]DiskDTO, 0, len(s.Disks))
	for _, d := range s.Disks {
		disks = append(disks, DiskDTO{Device: d.Device, Mount: d.Mount, FSType: d.FSType, Total: d.Total, Used: d.Used, UsedPercent: d.UsedPercent})
	}
	return SnapshotDTO{
		At:          s.At.UnixMilli(),
		CPUTotal:    s.CPUTotal,
		CPUCores:    nonNil(s.CPUCores),
		Mem:         MemDTO{Total: s.Mem.Total, Used: s.Mem.Used, Available: s.Mem.Available, Cached: s.Mem.Cached, UsedPercent: s.Mem.UsedPercent},
		Swap:        SwapDTO{Total: s.Swap.Total, Used: s.Swap.Used, UsedPercent: s.Swap.UsedPercent},
		Disks:       disks,
		Load:        [3]float64{s.Load.L1, s.Load.L5, s.Load.L15},
		UptimeSec:   int64(s.Uptime.Seconds()),
		TopCPU:      toProcs(s.TopCPU),
		TopMem:      toProcs(s.TopMem),
		History:     HistoryDTO{CPU: nonNil(h.CPU), Mem: nonNil(h.Mem), Swap: nonNil(h.Swap)},
		HistoryLen:  sysmon.HistoryLen,
		IntervalSec: intervalSec,
		Warning:     warning,
	}
}
