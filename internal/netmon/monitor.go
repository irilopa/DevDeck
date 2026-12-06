package netmon

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ivan/devdeck/internal/sysmon"
)

// Rate calcula bytes/s entre dos lecturas de un contador. Si el contador
// retrocede (interfaz reiniciada o desbordamiento) devuelve 0, no un pico enorme.
func Rate(prev, cur uint64, dt time.Duration) float64 {
	if dt <= 0 || cur < prev {
		return 0
	}
	return float64(cur-prev) / dt.Seconds()
}

// IsVirtual marca las interfaces que crean Docker y los hipervisores.
func IsVirtual(name string) bool {
	for _, p := range []string{"veth", "docker", "br-", "virbr", "vnet", "vmnet", "lxc", "cni", "flannel"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

type Monitor struct {
	src Source
	now func() time.Time

	mu     sync.Mutex
	prev   map[string]Counter
	prevAt time.Time
	rx, tx map[string]*sysmon.Ring[float64]
}

func NewMonitor(src Source) *Monitor {
	return &Monitor{src: src, now: time.Now, rx: map[string]*sysmon.Ring[float64]{}, tx: map[string]*sysmon.Ring[float64]{}}
}

// Sample lee contadores e interfaces y calcula las velocidades. La primera
// muestra devuelve 0 B/s: no hay lectura anterior con la que comparar.
func (m *Monitor) Sample(ctx context.Context) (Snapshot, error) {
	counters, cerr := m.src.Counters(ctx)
	ifaces, ierr := m.src.Interfaces()
	if cerr != nil && ierr != nil {
		return Snapshot{}, errors.Join(cerr, ierr)
	}
	at := m.now()

	m.mu.Lock()
	defer m.mu.Unlock()
	dt := at.Sub(m.prevAt)
	byName := make(map[string]Iface, len(ifaces))
	for _, i := range ifaces {
		byName[i.Name] = i
	}
	cur := make(map[string]Counter, len(counters))
	out := make([]IfaceStat, 0, len(counters))
	for _, c := range counters {
		cur[c.Name] = c
		st := IfaceStat{Iface: byName[c.Name], Virtual: IsVirtual(c.Name), RxBytes: c.RxBytes, TxBytes: c.TxBytes}
		st.Name = c.Name
		if p, ok := m.prev[c.Name]; ok {
			st.RxRate, st.TxRate = Rate(p.RxBytes, c.RxBytes, dt), Rate(p.TxBytes, c.TxBytes, dt)
		}
		m.ring(m.rx, c.Name).Push(st.RxRate)
		m.ring(m.tx, c.Name).Push(st.TxRate)
		out = append(out, st)
	}
	m.prev, m.prevAt = cur, at
	sort.Slice(out, func(a, b int) bool {
		if out[a].Loopback != out[b].Loopback {
			return !out[a].Loopback
		}
		if out[a].Virtual != out[b].Virtual {
			return !out[a].Virtual
		}
		return out[a].Name < out[b].Name
	})
	// Un fallo parcial se informa pero no tira los datos buenos.
	return Snapshot{At: at, Ifaces: out}, errors.Join(cerr, ierr)
}

func (m *Monitor) ring(set map[string]*sysmon.Ring[float64], name string) *sysmon.Ring[float64] {
	r := set[name]
	if r == nil {
		r = sysmon.NewRing[float64](HistoryLen)
		set[name] = r
	}
	return r
}

func (m *Monitor) History() History {
	m.mu.Lock()
	defer m.mu.Unlock()
	h := History{Rx: map[string][]float64{}, Tx: map[string][]float64{}}
	for n, r := range m.rx {
		h.Rx[n] = r.Slice()
	}
	for n, r := range m.tx {
		h.Tx[n] = r.Slice()
	}
	return h
}

// Sockets devuelve puertos en escucha y conexiones ya procesados.
func (m *Monitor) Sockets(ctx context.Context) (SocketReport, error) {
	s, err := m.src.Sockets(ctx)
	if err != nil {
		return SocketReport{}, err
	}
	return BuildReport(s), nil
}
