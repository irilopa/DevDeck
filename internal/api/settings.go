package api

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/ivan/devdeck/internal/config"
	"github.com/ivan/devdeck/internal/dockerx"
	"github.com/ivan/devdeck/internal/logging"
)

type SettingsDTO struct {
	Theme           string `json:"theme"`
	RefreshSeconds  int    `json:"refreshSeconds"`
	CPU             int    `json:"cpu"`
	RAM             int    `json:"ram"`
	Disk            int    `json:"disk"`
	MinimizeToTray  bool   `json:"minimizeToTray"`
	Notifications   bool   `json:"notifications"`
	ContainerAlerts bool   `json:"containerAlerts"`
	IgnoredMounts   string `json:"ignoredMounts"`
	PublicIPEnabled bool   `json:"publicIpEnabled"`
	// Solo lectura:
	TrayAvailable bool   `json:"trayAvailable"`
	ConfigPath    string `json:"configPath"`
	LogPath       string `json:"logPath"`
	Version       string `json:"version"`
}

func (s *Service) settings() SettingsDTO {
	c := s.cfg.Get()
	s.mu.Lock()
	tray := s.trayOK
	logPath := s.logPath
	s.mu.Unlock()
	return SettingsDTO{
		Theme: string(c.Theme), RefreshSeconds: c.RefreshSeconds, CPU: c.Thresholds.CPU, RAM: c.Thresholds.RAM, Disk: c.Thresholds.Disk,
		MinimizeToTray: c.MinimizeToTray, Notifications: c.Notifications, ContainerAlerts: c.ContainerAlerts, IgnoredMounts: c.IgnoredMounts,
		PublicIPEnabled: c.PublicIPEnabled,
		TrayAvailable:   tray, ConfigPath: s.configPath, LogPath: logPath, Version: s.version,
	}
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
	next := b.s.cfg.Get()
	next.Theme = config.Theme(in.Theme)
	next.RefreshSeconds = in.RefreshSeconds
	next.Thresholds = config.Thresholds{CPU: in.CPU, RAM: in.RAM, Disk: in.Disk}
	next.MinimizeToTray = in.MinimizeToTray
	next.Notifications = in.Notifications
	next.ContainerAlerts = in.ContainerAlerts
	next.IgnoredMounts = in.IgnoredMounts
	next.PublicIPEnabled = in.PublicIPEnabled
	next.Normalize()
	if err := b.s.saveErr(next); err != nil {
		return SettingsDTO{}, fmt.Errorf("guardar ajustes: %w", err)
	}
	b.s.cfg.Update(func(c *config.Config) { *c = next })
	return b.s.settings(), nil
}

// SetConfigPath guarda la ruta del fichero para mostrarla en Ajustes.
func (s *Service) SetConfigPath(p string) { s.configPath = p }

// ExportDiagnostics genera y ofrece guardar un informe técnico sin secretos ni variables de entorno.
func (b *Bridge) ExportDiagnostics() (string, error) {
	s := b.s
	if s.docker == nil || s.docker.plat == nil {
		return "", errDockerOff
	}
	cfg := b.GetSettings()
	var sb strings.Builder
	fmt.Fprintf(&sb, "DevDeck — Informe de diagnóstico\n")
	fmt.Fprintf(&sb, "Generado: %s\n", time.Now().UTC().Format(time.RFC3339))
	fmt.Fprintf(&sb, "Versión: %s\n", s.version)
	fmt.Fprintf(&sb, "Plataforma: %s/%s (%s)\n", runtime.GOOS, runtime.GOARCH, runtime.Version())
	fmt.Fprintf(&sb, "Bandeja disponible: %t (minimizar: %t)\n", cfg.TrayAvailable, cfg.MinimizeToTray)
	fmt.Fprintf(&sb, "Servicios systemd: %t\n", s.svc != nil && s.svc.mgr != nil)
	fmt.Fprintf(&sb, "Intervalo: %d s | Umbrales CPU/RAM/Disco: %d%% / %d%% / %d%%\n", cfg.RefreshSeconds, cfg.CPU, cfg.RAM, cfg.Disk)
	fmt.Fprintf(&sb, "Avisos escritorio: %t | Avisos contenedores: %t\n", cfg.Notifications, cfg.ContainerAlerts)
	if cfg.IgnoredMounts != "" {
		fmt.Fprintf(&sb, "Montajes excluidos: %s\n", cfg.IgnoredMounts)
	}
	fmt.Fprintf(&sb, "Configuración: %s\n", cfg.ConfigPath)
	if cfg.LogPath != "" {
		fmt.Fprintf(&sb, "Registro local: %s\n", cfg.LogPath)
	}

	if s.docker != nil {
		host := s.dockerHost()
		pctx, cancel := context.WithTimeout(s.rootCtx(), 2*time.Second)
		err := s.docker.client.Ping(pctx)
		cancel()
		st := dockerx.Classify(err)
		fmt.Fprintf(&sb, "\n--- Docker ---\n")
		fmt.Fprintf(&sb, "Host/Socket: %s\n", host)
		fmt.Fprintf(&sb, "Estado: %s\n", st.Code)
		if st.Detail != "" {
			fmt.Fprintf(&sb, "Detalle: %s\n", st.Detail)
		}
	}

	fmt.Fprintf(&sb, "\n--- Alertas recientes (%d) ---\n", len(b.AlertHistory()))
	for i, rec := range b.AlertHistory() {
		if i >= 10 {
			break
		}
		if rec.Threshold > 0 {
			fmt.Fprintf(&sb, "- [%s] %s: %.1f%% (umbral %.0f%%)\n", time.UnixMilli(rec.At).UTC().Format(time.RFC3339), rec.Label, rec.Value, rec.Threshold)
		} else {
			fmt.Fprintf(&sb, "- [%s] %s: %s\n", time.UnixMilli(rec.At).UTC().Format(time.RFC3339), rec.Label, rec.Detail)
		}
	}

	if tail := logging.TailFile(cfg.LogPath, 80); tail != "" {
		fmt.Fprintf(&sb, "\n--- Últimas líneas de registro ---\n%s\n", tail)
	}

	return s.docker.plat.SaveText("devdeck-diagnostico.txt", sb.String())
}
