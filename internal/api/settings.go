package api

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/ivan/devdeck/internal/config"
)

type SettingsDTO struct {
	Theme          string `json:"theme"`
	RefreshSeconds int    `json:"refreshSeconds"`
	CPU            int    `json:"cpu"`
	RAM            int    `json:"ram"`
	Disk           int    `json:"disk"`
	// Umbral propio de algunos puntos de montaje; los demás usan Disk.
	DiskMounts      map[string]int `json:"diskMounts"`
	MinimizeToTray  bool           `json:"minimizeToTray"`
	Notifications   bool           `json:"notifications"`
	PublicIPEnabled bool           `json:"publicIpEnabled"`
	// Solo lectura:
	TrayAvailable bool     `json:"trayAvailable"`
	ConfigPath    string   `json:"configPath"`
	Mounts        []string `json:"mounts"` // puntos de montaje detectados ahora
}

func (s *Service) settings() SettingsDTO {
	c := s.cfg.Get()
	s.mu.Lock()
	tray := s.trayOK
	s.mu.Unlock()
	return SettingsDTO{
		Theme: string(c.Theme), RefreshSeconds: c.RefreshSeconds, CPU: c.Thresholds.CPU, RAM: c.Thresholds.RAM, Disk: c.Thresholds.Disk,
		MinimizeToTray: c.MinimizeToTray, Notifications: c.Notifications, PublicIPEnabled: c.PublicIPEnabled,
		TrayAvailable: tray, ConfigPath: s.configPath,
		DiskMounts: diskMounts(c.Thresholds.DiskMounts), Mounts: s.mounts(),
	}
}

func diskMounts(m map[string]int) map[string]int {
	out := make(map[string]int, len(m))
	maps.Copy(out, m)
	return out
}

// mounts lista los puntos de montaje que vigilan las alertas, para poder
// darles un umbral propio. Los que tienen umbral guardado aparecen aunque
// ahora no estén montados.
func (s *Service) mounts() []string {
	set := map[string]bool{}
	if a := s.alerts; a != nil && a.sampler != nil {
		ctx, cancel := context.WithTimeout(s.rootCtx(), 5*time.Second)
		defer cancel()
		if m, err := a.sampler.SampleAlerts(ctx); err == nil || m.DisksOK {
			for _, d := range m.Disks {
				set[d.Mount] = true
			}
		}
	}
	for m := range s.cfg.Get().Thresholds.DiskMounts {
		set[m] = true
	}
	return slices.Sorted(maps.Keys(set))
}

func (b *Bridge) GetSettings() SettingsDTO { return b.s.settings() }

// SaveSettings valida y guarda los ajustes. Un valor fuera de rango se rechaza
// con un mensaje, en lugar de corregirlo en silencio. Devuelve lo guardado.
func (b *Bridge) SaveSettings(in SettingsDTO) (SettingsDTO, error) {
	switch config.Theme(in.Theme) {
	case config.ThemeSystem, config.ThemeDark, config.ThemeLight:
	default:
		return SettingsDTO{}, fmt.Errorf("tema no válido: %q", in.Theme)
	}
	if in.RefreshSeconds < config.MinRefresh || in.RefreshSeconds > config.MaxRefresh {
		return SettingsDTO{}, fmt.Errorf("el intervalo debe estar entre %d y %d segundos", config.MinRefresh, config.MaxRefresh)
	}
	for name, v := range map[string]int{"CPU": in.CPU, "RAM": in.RAM, "disco": in.Disk} {
		if v < 1 || v > 100 {
			return SettingsDTO{}, fmt.Errorf("el umbral de %s debe estar entre 1 y 100", name)
		}
	}
	if len(in.DiskMounts) > config.MaxDiskMounts {
		return SettingsDTO{}, fmt.Errorf("como mucho %d umbrales por punto de montaje", config.MaxDiskMounts)
	}
	for m, v := range in.DiskMounts {
		if m == "" || len(m) > 255 {
			return SettingsDTO{}, fmt.Errorf("punto de montaje no válido: %q", m)
		}
		if v < 1 || v > 100 {
			return SettingsDTO{}, fmt.Errorf("el umbral de %s debe estar entre 1 y 100", m)
		}
	}
	b.s.save(b.s.cfg.Update(func(c *config.Config) {
		c.Theme = config.Theme(in.Theme)
		c.RefreshSeconds = in.RefreshSeconds
		c.Thresholds = config.Thresholds{CPU: in.CPU, RAM: in.RAM, Disk: in.Disk, DiskMounts: diskMounts(in.DiskMounts)}
		c.MinimizeToTray = in.MinimizeToTray
		c.Notifications = in.Notifications
		c.PublicIPEnabled = in.PublicIPEnabled
	}))
	return b.s.settings(), nil
}

// SetConfigPath guarda la ruta del fichero para mostrarla en Ajustes.
func (s *Service) SetConfigPath(p string) { s.configPath = p }
