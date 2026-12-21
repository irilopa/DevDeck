// Package config persiste los ajustes de DevDeck en ~/.config/devdeck (XDG).
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	MinRefresh = 1
	MaxRefresh = 10
)

type Theme string

const (
	ThemeSystem Theme = "system"
	ThemeDark   Theme = "dark"
	ThemeLight  Theme = "light"
)

type Thresholds struct {
	CPU  int `json:"cpu"`
	RAM  int `json:"ram"`
	Disk int `json:"disk"`
}

type Window struct {
	Width  float32 `json:"width"`
	Height float32 `json:"height"`
}

type Config struct {
	Version          int        `json:"version"`
	Theme            Theme      `json:"theme"`
	RefreshSeconds   int        `json:"refresh_seconds"`
	Thresholds       Thresholds `json:"thresholds"`
	Window           Window     `json:"window"`
	LastTab          string     `json:"last_tab"`
	MinimizeToTray   bool       `json:"minimize_to_tray"`
	PublicIPEnabled  bool       `json:"public_ip_enabled"`
	Notifications    bool       `json:"notifications"`
	ContainerAlerts  bool       `json:"container_alerts"`
	IgnoredMounts    string     `json:"ignored_mounts,omitempty"`
	PinnedContainers []string   `json:"pinned_containers,omitempty"`
	PinnedCompose    []string   `json:"pinned_compose,omitempty"`
	PinnedServices   []string   `json:"pinned_services,omitempty"`
}

// Default devuelve la configuración inicial. El tema oscuro es el predeterminado.
func Default() Config {
	return Config{
		Version:         1,
		Theme:           ThemeDark,
		RefreshSeconds:  2,
		Thresholds:      Thresholds{CPU: 90, RAM: 90, Disk: 90},
		Window:          Window{Width: 1100, Height: 700},
		LastTab:         "dashboard",
		Notifications:   true,
		ContainerAlerts: true,
	}
}

// Normalize corrige valores fuera de rango en lugar de rechazar el fichero:
// un JSON editado a mano no debe impedir arrancar la aplicación.
func (c *Config) Normalize() {
	d := Default()
	switch c.Theme {
	case ThemeSystem, ThemeDark, ThemeLight:
	default:
		c.Theme = d.Theme
	}
	c.RefreshSeconds = clamp(c.RefreshSeconds, MinRefresh, MaxRefresh)
	c.Thresholds.CPU = pct(c.Thresholds.CPU, d.Thresholds.CPU)
	c.Thresholds.RAM = pct(c.Thresholds.RAM, d.Thresholds.RAM)
	c.Thresholds.Disk = pct(c.Thresholds.Disk, d.Thresholds.Disk)
	if c.Window.Width < 640 || c.Window.Height < 400 {
		c.Window = d.Window
	}
	if c.LastTab == "" {
		c.LastTab = d.LastTab
	}
	c.IgnoredMounts = normalizeMounts(c.IgnoredMounts)
	c.PinnedContainers = normalizePins(c.PinnedContainers)
	c.PinnedCompose = normalizePins(c.PinnedCompose)
	c.PinnedServices = normalizePins(c.PinnedServices)
}

func normalizePins(raw []string) []string {
	if len(raw) == 0 {
		return nil
	}
	out := make([]string, 0, len(raw))
	seen := make(map[string]bool, len(raw))
	for _, item := range raw {
		p := strings.TrimSpace(item)
		if p == "" || len(p) > 200 || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// IsMountIgnored indica si un punto de montaje está en la lista de exclusión de alertas.
func (c Config) IsMountIgnored(mount string) bool {
	if c.IgnoredMounts == "" || mount == "" {
		return false
	}
	cleanMount := filepath.Clean(mount)
	for _, item := range strings.Split(c.IgnoredMounts, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if filepath.Clean(item) == cleanMount {
			return true
		}
	}
	return false
}

func normalizeMounts(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	var out []string
	seen := map[string]bool{}
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == '\n' || r == ';' }) {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return strings.Join(out, ", ")
}

func clamp(v, lo, hi int) int { return min(max(v, lo), hi) }

func pct(v, def int) int {
	if v < 1 || v > 100 {
		return def
	}
	return v
}

// Store lee y escribe la configuración en un fichero concreto.
type Store struct{ path string }

func NewStore(path string) *Store { return &Store{path: path} }

// DefaultPath respeta XDG_CONFIG_HOME y recurre a ~/.config.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("localizar directorio de configuración: %w", err)
	}
	return filepath.Join(dir, "devdeck", "config.json"), nil
}

func (s *Store) Path() string { return s.path }

// Load devuelve los valores por defecto si el fichero no existe. Si está
// corrupto devuelve también los valores por defecto junto con el error,
// para que el llamador pueda avisar sin dejar de arrancar.
func (s *Store) Load() (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, fmt.Errorf("leer %s: %w", s.path, err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		bak := s.path + ".bak"
		_ = os.WriteFile(bak, data, 0o600)
		return Default(), fmt.Errorf("fichero de configuración inválido %s (copia guardada en %s): %w", s.path, bak, err)
	}
	cfg.Normalize()
	return cfg, nil
}

// Save escribe de forma atómica (temporal + rename) para no dejar un JSON
// truncado si la aplicación muere a mitad de escritura.
func (s *Store) Save(cfg Config) error {
	cfg.Normalize()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return fmt.Errorf("crear directorio de configuración: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("serializar configuración: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("crear temporal: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_ = tmp.Chmod(0o600)
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("escribir temporal: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("cerrar temporal: %w", err)
	}
	if err := os.Rename(tmp.Name(), s.path); err != nil {
		return fmt.Errorf("reemplazar %s: %w", s.path, err)
	}
	return nil
}
