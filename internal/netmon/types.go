// Package netmon mide el tráfico por interfaz, lista puertos y conexiones y
// ofrece herramientas de diagnóstico (ping, DNS, puerto TCP, IP pública).
package netmon

import (
	"context"
	"time"
)

// HistoryLen es el número de muestras de tráfico que se conservan por interfaz.
const HistoryLen = 120

type Counter struct {
	Name             string
	RxBytes, TxBytes uint64
}

type Iface struct {
	Name     string
	Up       bool
	Loopback bool
	MAC      string
	MTU      int
	Addrs    []string
}

// Socket es un socket abierto tal como lo informa el kernel.
type Socket struct {
	Proto      string // tcp | udp
	LocalAddr  string
	LocalPort  uint32
	RemoteAddr string
	RemotePort uint32
	State      string // LISTEN, ESTABLISHED… (vacío en UDP sin conexión)
	PID        int32  // 0 si no se pudo determinar (proceso de otro usuario)
	Process    string
}

// Source abstrae el sistema para poder probar el monitor sin red real.
type Source interface {
	Counters(ctx context.Context) ([]Counter, error)
	Interfaces() ([]Iface, error)
	Sockets(ctx context.Context) ([]Socket, error)
}

type IfaceStat struct {
	Iface
	Virtual          bool // veth, docker0, br-…: ruido para quien mira el tráfico real
	RxBytes, TxBytes uint64
	RxRate, TxRate   float64 // bytes por segundo
}

type Snapshot struct {
	At     time.Time
	Ifaces []IfaceStat
}

// History guarda la serie de velocidades de cada interfaz, de la más antigua a la más reciente.
type History struct {
	Rx, Tx map[string][]float64
}
