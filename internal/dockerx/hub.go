package dockerx

import (
	"context"
	"encoding/json"
	"maps"
	"sync"

	"github.com/docker/docker/api/types/container"
)

// Hub mantiene un flujo de estadísticas por contenedor en marcha y expone la
// última muestra de cada uno. Los flujos viven solo mientras el contenedor
// corre y mientras alguien (la pestaña Docker) está mirando.
type Hub struct {
	c  Client
	wg sync.WaitGroup

	mu      sync.Mutex
	stats   map[string]Stat
	workers map[string]*worker
}

type worker struct{ cancel context.CancelFunc }

func NewHub(c Client) *Hub {
	return &Hub{c: c, stats: map[string]Stat{}, workers: map[string]*worker{}}
}

// Reconcile arranca los flujos que faltan y detiene los de contenedores que
// ya no corren. Se llama tras cada cambio de la lista.
func (h *Hub) Reconcile(ctx context.Context, running []string) {
	want := make(map[string]struct{}, len(running))
	for _, id := range running {
		want[id] = struct{}{}
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	for id, w := range h.workers {
		if _, ok := want[id]; !ok {
			w.cancel()
			delete(h.workers, id)
			delete(h.stats, id)
		}
	}
	for id := range want {
		if _, ok := h.workers[id]; ok {
			continue
		}
		wctx, cancel := context.WithCancel(ctx)
		w := &worker{cancel: cancel}
		h.workers[id] = w
		h.wg.Add(1)
		go h.run(wctx, id, w)
	}
}

func (h *Hub) run(ctx context.Context, id string, w *worker) {
	defer h.wg.Done()
	defer func() {
		// Si el flujo muere por su cuenta (error de red, contenedor parado),
		// se retira para que el siguiente Reconcile lo vuelva a abrir.
		h.mu.Lock()
		if h.workers[id] == w {
			delete(h.workers, id)
			delete(h.stats, id)
		}
		h.mu.Unlock()
		w.cancel()
	}()

	rc, err := h.c.StatsStream(ctx, id)
	if err != nil {
		return
	}
	defer func() { _ = rc.Close() }()

	dec := json.NewDecoder(rc)
	for {
		var s container.StatsResponse
		if err := dec.Decode(&s); err != nil {
			return
		}
		h.mu.Lock()
		if h.workers[id] == w {
			h.stats[id] = StatFrom(s)
		}
		h.mu.Unlock()
	}
}

// Snapshot devuelve una copia de las últimas muestras.
func (h *Hub) Snapshot() map[string]Stat {
	h.mu.Lock()
	defer h.mu.Unlock()
	return maps.Clone(h.stats)
}

// Stop cancela todos los flujos y espera a que terminen.
func (h *Hub) Stop() {
	h.mu.Lock()
	for id, w := range h.workers {
		w.cancel()
		delete(h.workers, id)
	}
	h.stats = map[string]Stat{}
	h.mu.Unlock()
	h.wg.Wait()
}
