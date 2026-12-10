// Package config persiste los ajustes de DevDeck en ~/.config/devdeck (XDG).
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	MinRefresh = 1
	MaxRefresh = 10
	// MaxComposeFiles limita los proyectos de Compose abiertos a mano.
	MaxComposeFiles = 20
	// MaxFavorites limita los contenedores marcados como favoritos.
	MaxFavorites = 100
)

// ComposeFile es un proyecto de Compose que el usuario abrió desde su fichero,
// para poder levantarlo aunque todavía no tenga contenedores.
type ComposeFile struct {
	Project string `json:"project"`
	File    string `json:"file"`
}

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
	// DiskMounts guarda umbrales propios por punto de montaje; el resto usa
	// Disk. Los ficheros antiguos no lo traen y siguen valiendo tal cual.
	DiskMounts map[string]int `json:"disk_mounts,omitempty"`
}

// MaxDiskMounts limita los umbrales por punto de montaje.
const MaxDiskMounts = 50

// DiskFor devuelve el umbral de un punto de montaje.
func (t Thresholds) DiskFor(mount string) int {
	if v, ok := t.DiskMounts[mount]; ok {
		return v
	}
	return t.Disk
}

type Window struct {
	Width  float32 `json:"width"`
	Height float32 `json:"height"`
}

type Config struct {
	Version         int           `json:"version"`
	Theme           Theme         `json:"theme"`
	RefreshSeconds  int           `json:"refresh_seconds"`
	Thresholds      Thresholds    `json:"thresholds"`
	Window          Window        `json:"window"`
	LastTab         string        `json:"last_tab"`
	MinimizeToTray  bool          `json:"minimize_to_tray"`
	PublicIPEnabled bool          `json:"public_ip_enabled"`
	Notifications   bool          `json:"notifications"`
	ComposeFiles    []ComposeFile `json:"compose_files,omitempty"`
	// Favorites guarda nombres de contenedor, no ID: el ID cambia al recrearlo.
	Favorites []string `json:"favorites,omitempty"`
}

// Default devuelve la configuración inicial. El tema oscuro es el predeterminado.
func Default() Config {
	return Config{
		Version:        1,
		Theme:          ThemeDark,
		RefreshSeconds: 2,
		Thresholds:     Thresholds{CPU: 90, RAM: 90, Disk: 90},
		Window:         Window{Width: 1100, Height: 700},
		LastTab:        "dashboard",
		Notifications:  true,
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
	c.Thresholds.DiskMounts = normalizeMounts(c.Thresholds.DiskMounts, c.Thresholds.Disk)
	if c.Window.Width < 640 || c.Window.Height < 400 {
		c.Window = d.Window
	}
	if c.LastTab == "" {
		c.LastTab = d.LastTab
	}
	c.ComposeFiles = normalizeCompose(c.ComposeFiles)
	c.Favorites = normalizeFavorites(c.Favorites)
}

// normalizeMounts descarta umbrales fuera de rango o iguales al global y
// devuelve siempre un mapa nuevo (o nil), nunca el que recibió.
func normalizeMounts(in map[string]int, global int) map[string]int {
	var out map[string]int
	for m, v := range in {
		if m == "" || len(m) > 255 || v < 1 || v > 100 || v == global || len(out) == MaxDiskMounts {
			continue
		}
		if out == nil {
			out = map[string]int{}
		}
		out[m] = v
	}
	return out
}

// normalizeFavorites quita vacíos y repetidos y devuelve siempre una copia.
func normalizeFavorites(in []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, n := range in {
		if n == "" || len(n) > 255 || seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
		if len(out) == MaxFavorites {
			break
		}
	}
	return out
}

// normalizeCompose descarta entradas vacías, rutas relativas y proyectos
// repetidos (gana la primera), y devuelve siempre una copia.
func normalizeCompose(in []ComposeFile) []ComposeFile {
	var out []ComposeFile
	seen := map[string]bool{}
	for _, f := range in {
		if f.Project == "" || !filepath.IsAbs(f.File) || seen[f.Project] {
			continue
		}
		seen[f.Project] = true
		out = append(out, f)
		if len(out) == MaxComposeFiles {
			break
		}
	}
	return out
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
		return Default(), fmt.Errorf("fichero de configuración inválido %s: %w", s.path, err)
	}
	cfg.Normalize()
	return cfg, nil
}

// Save escribe de forma atómica (temporal + rename) para no dejar un JSON
// truncado si la aplicación muere a mitad de escritura.
func (s *Store) Save(cfg Config) error {
	cfg.Normalize()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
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
