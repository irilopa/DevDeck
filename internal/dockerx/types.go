// Package dockerx envuelve el SDK de Docker. La lógica (parseo, estadísticas,
// eventos, logs) trabaja contra la interfaz Client y se prueba con simulacros;
// solo SDK habla con el daemon real.
package dockerx

import (
	"context"
	"io"

	"github.com/ivan/devdeck/internal/devenv"
)

type Container struct {
	ID      string
	Name    string
	Image   string
	State   string // running, paused, exited, created, restarting, dead, removing
	Status  string // texto legible de Docker: "Up 2 hours (healthy)"
	Ports   []string
	Project string // proyecto de Docker Compose, si lo hay
	Created int64

	// Etiquetas de Compose: de dónde salió el contenedor.
	Service     string
	WorkingDir  string
	ConfigFiles []string
}

type HealthCheckLog struct {
	ExitCode int
	Output   string
}

type MountSummary struct {
	Source      string
	Destination string
	Type        string
	RW          bool
}

type NetIPSummary struct {
	Network string
	IPv4    string
	IPv6    string
}

type ContainerDiagnosis struct {
	State        string
	Health       string
	ExitCode     *int
	RestartCount int
	OOMKilled    bool
	Error        string
	StartedAt    string
	FinishedAt   string
	Command      string
	HealthLog    []HealthCheckLog
	Mounts       []MountSummary
	Networks     []NetIPSummary
	Env          []devenv.EnvVar
}

type Stat struct {
	CPU        float64 // % de un núcleo, como docker stats: puede superar 100
	MemUsed    uint64
	MemLimit   uint64
	MemPercent float64
	NetRx      uint64
	NetTx      uint64
}

type Action string

const (
	ActStart   Action = "start"
	ActStop    Action = "stop"
	ActRestart Action = "restart"
	ActPause   Action = "pause"
	ActUnpause Action = "unpause"
	ActRemove  Action = "remove"
)

func (a Action) Valid() bool {
	switch a {
	case ActStart, ActStop, ActRestart, ActPause, ActUnpause, ActRemove:
		return true
	}
	return false
}

type Event struct {
	Type       string // container, image, network, volume…
	Action     string // start, die, stop, destroy…
	ID         string
	Attributes map[string]string
}

type LogLine struct {
	TS   string // RFC3339Nano tal como lo emite Docker; vacío si no se pudo leer
	Err  bool   // true si procede de stderr
	Text string
}

// Client es lo que necesita el resto de la aplicación del daemon.
type Client interface {
	Ping(ctx context.Context) error
	Containers(ctx context.Context) ([]Container, error)
	Do(ctx context.Context, id string, a Action) error
	// StatsStream devuelve el flujo JSON de estadísticas (una muestra por segundo).
	StatsStream(ctx context.Context, id string) (io.ReadCloser, error)
	// Logs devuelve un flujo ya demultiplexado de líneas de texto (stdout y
	// stderr) más una marca de qué líneas son de stderr se resuelve en el lector.
	Logs(ctx context.Context, id string, tail int) (LogReader, error)
	// Events emite eventos del daemon hasta que ctx se cancele.
	Events(ctx context.Context) (<-chan Event, <-chan error)
}

// LogReader entrega los logs como líneas separadas por origen.
type LogReader interface {
	// Next bloquea hasta la siguiente línea; devuelve io.EOF al terminar.
	Next() (LogLine, error)
	Close() error
}

// Unavailable es un Client que siempre falla con el error dado. Se usa cuando
// ni siquiera se pudo crear el cliente real, para que la interfaz muestre la
// causa en lugar de quedarse en blanco.
func Unavailable(err error) Client { return unavailable{err} }

type unavailable struct{ err error }

func (u unavailable) Ping(context.Context) error                      { return u.err }
func (u unavailable) Containers(context.Context) ([]Container, error) { return nil, u.err }
func (u unavailable) Do(context.Context, string, Action) error        { return u.err }
func (u unavailable) Diagnose(context.Context, string) (ContainerDiagnosis, error) {
	return ContainerDiagnosis{}, u.err
}
func (u unavailable) StatsStream(context.Context, string) (io.ReadCloser, error) {
	return nil, u.err
}
func (u unavailable) Logs(context.Context, string, int) (LogReader, error) { return nil, u.err }
func (u unavailable) Events(context.Context) (<-chan Event, <-chan error) {
	ev, errs := make(chan Event), make(chan error, 1)
	errs <- u.err
	return ev, errs
}

func (u unavailable) Images(context.Context) ([]Image, error) { return nil, u.err }
func (u unavailable) PullImage(context.Context, string, func(PullEvent)) error {
	return u.err
}
func (u unavailable) RemoveImage(context.Context, string) error   { return u.err }
func (u unavailable) Volumes(context.Context) ([]Volume, error)   { return nil, u.err }
func (u unavailable) RemoveVolume(context.Context, string) error  { return u.err }
func (u unavailable) Networks(context.Context) ([]Network, error) { return nil, u.err }
func (u unavailable) RemoveNetwork(context.Context, string) error { return u.err }
func (u unavailable) InspectNetwork(context.Context, string) (NetworkDetail, error) {
	return NetworkDetail{}, u.err
}
