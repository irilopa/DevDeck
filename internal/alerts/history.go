package alerts

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

const historyLimit = 100

type Record struct {
	Key           string  `json:"key"`
	Label         string  `json:"label"`
	Value         float64 `json:"value"`
	Threshold     float64 `json:"threshold"`
	At            int64   `json:"at"`
	Detail        string  `json:"detail,omitempty"`
	ForceCritical bool    `json:"forceCritical,omitempty"`
}

// History conserva las últimas alertas de esta instalación.
type History struct {
	mu      sync.Mutex
	path    string
	records []Record // de más antigua a más reciente
}

func OpenHistory(path string) (*History, error) {
	h := &History{path: path}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return h, nil
	}
	if err != nil {
		return h, fmt.Errorf("leer historial de alertas: %w", err)
	}
	var records []Record
	if err := json.Unmarshal(data, &records); err != nil {
		return h, fmt.Errorf("leer historial de alertas: %w", err)
	}
	h.records = slices.Clone(records[max(0, len(records)-historyLimit):])
	return h, nil
}

func (h *History) Records() []Record {
	h.mu.Lock()
	defer h.mu.Unlock()
	records := append(make([]Record, 0, len(h.records)), h.records...)
	slices.Reverse(records)
	return records
}

func (h *History) Add(records ...Record) error {
	if len(records) == 0 {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.records = append(h.records, records...)
	h.records = slices.Delete(h.records, 0, max(0, len(h.records)-historyLimit))
	if h.path == "" {
		return nil
	}
	if err := h.save(); err != nil {
		return fmt.Errorf("guardar historial de alertas: %w", err)
	}
	return nil
}

// Clear vacía el historial de alertas en memoria y en disco.
func (h *History) Clear() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.records = []Record{}
	if h.path == "" {
		return nil
	}
	if err := h.save(); err != nil {
		return fmt.Errorf("limpiar historial de alertas: %w", err)
	}
	return nil
}

func (h *History) save() error {
	dir := filepath.Dir(h.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".alerts-*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	defer func() { _ = tmp.Close() }()
	_ = tmp.Chmod(0o600)
	if err := json.NewEncoder(tmp).Encode(h.records); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), h.path)
}
