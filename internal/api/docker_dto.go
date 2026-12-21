package api

import "github.com/ivan/devdeck/internal/dockerx"

// Contrato JSON con el frontend (frontend/src/lib/types.ts), vigilado por tests.

type ContainerDTO struct {
	ID      string   `json:"id"`
	ShortID string   `json:"shortId"`
	Name    string   `json:"name"`
	Image   string   `json:"image"`
	State   string   `json:"state"`
	Status  string   `json:"status"`
	Ports   []string `json:"ports"`
	Project string   `json:"project"`
	Created int64    `json:"created"`
}

type HealthCheckLogDTO struct {
	ExitCode int    `json:"exitCode"`
	Output   string `json:"output"`
}

type MountSummaryDTO struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Type        string `json:"type"`
	RW          bool   `json:"rw"`
}

type NetIPSummaryDTO struct {
	Network string `json:"network"`
	IPv4    string `json:"ipv4"`
	IPv6    string `json:"ipv6"`
}

type ContainerDiagnosisDTO struct {
	State        string              `json:"state"`
	Health       string              `json:"health"`
	ExitCode     *int                `json:"exitCode"`
	RestartCount int                 `json:"restartCount"`
	OOMKilled    bool                `json:"oomKilled"`
	Error        string              `json:"error"`
	StartedAt    string              `json:"startedAt"`
	FinishedAt   string              `json:"finishedAt"`
	Command      string              `json:"command"`
	HealthLog    []HealthCheckLogDTO `json:"healthLog"`
	Mounts       []MountSummaryDTO   `json:"mounts"`
	Networks     []NetIPSummaryDTO   `json:"networks"`
	Env          []EnvVarDTO         `json:"env"`
}

func toContainerDiagnosisDTO(d dockerx.ContainerDiagnosis) ContainerDiagnosisDTO {
	hlog := make([]HealthCheckLogDTO, 0, len(d.HealthLog))
	for _, h := range d.HealthLog {
		hlog = append(hlog, HealthCheckLogDTO{ExitCode: h.ExitCode, Output: h.Output})
	}
	mounts := make([]MountSummaryDTO, 0, len(d.Mounts))
	for _, m := range d.Mounts {
		mounts = append(mounts, MountSummaryDTO{Source: m.Source, Destination: m.Destination, Type: m.Type, RW: m.RW})
	}
	nets := make([]NetIPSummaryDTO, 0, len(d.Networks))
	for _, n := range d.Networks {
		nets = append(nets, NetIPSummaryDTO{Network: n.Network, IPv4: n.IPv4, IPv6: n.IPv6})
	}
	env := make([]EnvVarDTO, 0, len(d.Env))
	for _, v := range d.Env {
		val := v.Value
		if v.Secret {
			// Los secretos del contenedor tampoco viajan en claro sin petición explícita.
			val = ""
		}
		env = append(env, EnvVarDTO{Name: v.Name, Value: val, Secret: v.Secret})
	}
	return ContainerDiagnosisDTO{
		State: d.State, Health: d.Health, ExitCode: d.ExitCode, RestartCount: d.RestartCount,
		OOMKilled: d.OOMKilled, Error: d.Error, StartedAt: d.StartedAt, FinishedAt: d.FinishedAt,
		Command: d.Command, HealthLog: hlog, Mounts: mounts, Networks: nets, Env: env,
	}
}

type StatDTO struct {
	CPU        float64 `json:"cpu"`
	MemUsed    uint64  `json:"memUsed"`
	MemLimit   uint64  `json:"memLimit"`
	MemPercent float64 `json:"memPercent"`
	NetRx      uint64  `json:"netRx"`
	NetTx      uint64  `json:"netTx"`
}

// DockerStatusDTO describe la disponibilidad del daemon. El frontend elige el
// texto y la solución según Code; Detail es el mensaje técnico original.
type DockerStatusDTO struct {
	Code   string `json:"code"` // ok | no-daemon | permission | unknown
	Detail string `json:"detail"`
	Host   string `json:"host"`
}

type LogLineDTO struct {
	TS   string `json:"ts"`
	Err  bool   `json:"err"`
	Text string `json:"text"`
}

type LogBatchDTO struct {
	Stream string       `json:"stream"`
	Lines  []LogLineDTO `json:"lines"`
}

type LogEndDTO struct {
	Stream string `json:"stream"`
	Error  string `json:"error,omitempty"`
}

func toContainerDTOs(in []dockerx.Container) []ContainerDTO {
	out := make([]ContainerDTO, 0, len(in))
	for _, c := range in {
		short := c.ID
		if len(short) > 12 {
			short = short[:12]
		}
		out = append(out, ContainerDTO{
			ID: c.ID, ShortID: short, Name: c.Name, Image: c.Image, State: c.State, Status: c.Status,
			Ports: nonNil(c.Ports), Project: c.Project, Created: c.Created,
		})
	}
	return out
}

func toStatDTOs(in map[string]dockerx.Stat) map[string]StatDTO {
	out := make(map[string]StatDTO, len(in))
	for id, s := range in {
		out[id] = StatDTO{CPU: s.CPU, MemUsed: s.MemUsed, MemLimit: s.MemLimit, MemPercent: s.MemPercent, NetRx: s.NetRx, NetTx: s.NetTx}
	}
	return out
}
