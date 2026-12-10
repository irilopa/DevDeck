package api

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/ivan/devdeck/internal/devenv"
	"github.com/ivan/devdeck/internal/dockerx"
	"github.com/ivan/devdeck/internal/systemd"
)

// ServiceManager lo implementa *systemd.Manager.
type ServiceManager interface {
	List(ctx context.Context, scope systemd.Scope) ([]systemd.Unit, error)
	Do(ctx context.Context, scope systemd.Scope, unit, action string) error
	Logs(ctx context.Context, scope systemd.Scope, unit string, tail int) (systemd.LogReader, error)
}

type svcState struct {
	mgr     ServiceManager
	probe   devenv.Probe
	environ func() []string
	streams *streamSet
}

func (s *Service) svcInit() *svcState {
	if s.svc == nil {
		s.svc = &svcState{environ: os.Environ, streams: newStreamSet("svc-", 2)}
	}
	return s.svc
}

// EnableDevEnv habilita la vista de entorno y versiones de herramientas (todas las plataformas).
func (s *Service) EnableDevEnv(probe devenv.Probe) { s.svcInit().probe = probe }

// EnableServices habilita la gestión de servicios de systemd (solo Linux).
func (s *Service) EnableServices(m ServiceManager) { s.svcInit().mgr = m }

type UnitDTO struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Load        string `json:"load"`
	Active      string `json:"active"`
	Sub         string `json:"sub"`
	Enabled     string `json:"enabled"`
}

type EnvVarDTO struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Secret bool   `json:"secret"`
}

type ToolDTO struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Path    string `json:"path"`
	Found   bool   `json:"found"`
}

var errSvcOff = errors.New("los servicios de systemd no están disponibles")

// services devuelve el estado con gestor de systemd; devenv() el de entorno.
func (b *Bridge) services() (*svcState, error) {
	if b.s.svc == nil || b.s.svc.mgr == nil {
		return nil, errSvcOff
	}
	return b.s.svc, nil
}

func (b *Bridge) devenv() (*svcState, error) {
	if b.s.svc == nil || b.s.svc.probe.LookPath == nil {
		return nil, errors.New("la vista de entorno no está disponible")
	}
	return b.s.svc, nil
}

func (b *Bridge) ListServices(scope string) ([]UnitDTO, error) {
	sv, err := b.services()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(b.s.rootCtx(), 20*time.Second)
	defer cancel()
	units, err := sv.mgr.List(ctx, systemd.Scope(scope))
	if err != nil {
		return nil, err
	}
	out := make([]UnitDTO, 0, len(units))
	for _, u := range units {
		out = append(out, UnitDTO{Name: u.Name, Description: u.Description, Load: u.Load, Active: u.Active, Sub: u.Sub, Enabled: u.Enabled})
	}
	return out, nil
}

// ServiceAction ejecuta start, stop, restart, enable o disable. En servicios
// del sistema polkit pide la contraseña mediante el agente gráfico.
func (b *Bridge) ServiceAction(scope, unit, action string) error {
	sv, err := b.services()
	if err != nil {
		return err
	}
	return sv.mgr.Do(b.s.rootCtx(), systemd.Scope(scope), unit, action)
}

// StartServiceLogs sigue el registro de un servicio con journalctl -f.
func (b *Bridge) StartServiceLogs(scope, unit string, tail int) (string, error) {
	sv, err := b.services()
	if err != nil {
		return "", err
	}
	return sv.streams.start(b.s, tail, func(ctx context.Context, tail int) (dockerx.LogReader, error) {
		r, err := sv.mgr.Logs(ctx, systemd.Scope(scope), unit, tail)
		if err != nil {
			return nil, err
		}
		return unitLogs{r}, nil
	})
}

// unitLogs adapta el lector de journalctl al tipo común de flujos de líneas.
type unitLogs struct{ r systemd.LogReader }

func (u unitLogs) Next() (dockerx.LogLine, error) {
	l, err := u.r.Next()
	return dockerx.LogLine{TS: l.TS, Err: l.Err, Text: l.Text}, err
}
func (u unitLogs) Close() error { return u.r.Close() }

func (b *Bridge) ListEnv() ([]EnvVarDTO, error) {
	sv, err := b.devenv()
	if err != nil {
		return nil, err
	}
	vars := devenv.Env(sv.environ())
	out := make([]EnvVarDTO, 0, len(vars))
	for _, v := range vars {
		val := v.Value
		if v.Secret {
			// Las credenciales no viajan en claro al WebView salvo petición explícita con RevealEnv.
			val = ""
		}
		out = append(out, EnvVarDTO{Name: v.Name, Value: val, Secret: v.Secret})
	}
	return out, nil
}

// RevealEnv devuelve el valor real de una variable de entorno concreta bajo acción explícita del usuario.
func (b *Bridge) RevealEnv(name string) (string, error) {
	sv, err := b.devenv()
	if err != nil {
		return "", err
	}
	if name == "" {
		return "", errors.New("nombre de variable vacío")
	}
	for _, v := range devenv.Env(sv.environ()) {
		if v.Name == name {
			return v.Value, nil
		}
	}
	return "", fmt.Errorf("variable %q no encontrada", name)
}

func (b *Bridge) ToolVersions() ([]ToolDTO, error) {
	sv, err := b.devenv()
	if err != nil {
		return nil, err
	}
	vs := devenv.Versions(b.s.rootCtx(), sv.probe)
	out := make([]ToolDTO, 0, len(vs))
	for _, v := range vs {
		out = append(out, ToolDTO{Name: v.Name, Version: v.Version, Path: v.Path, Found: v.Found})
	}
	return out, nil
}
