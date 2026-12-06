package config

import "sync"

// Holder comparte la configuración entre la UI y las goroutines de
// monitorización sin data races.
type Holder struct {
	mu sync.RWMutex
	c  Config
}

func NewHolder(c Config) *Holder { return &Holder{c: c} }

func (h *Holder) Get() Config {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.c
}

// Update aplica fn, normaliza y devuelve la copia resultante.
func (h *Holder) Update(fn func(*Config)) Config {
	h.mu.Lock()
	defer h.mu.Unlock()
	fn(&h.c)
	h.c.Normalize()
	return h.c
}
