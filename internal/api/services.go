package api

import (
	"context"
	"errors"
	"os"
	"sync"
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

	// Entorno de la shell de inicio de sesión (nil si no se usa, p. ej. en
	// Windows). Se guarda un minuto: arrancar la shell cuesta ~0,5 s.
	loginEnv func(ctx context.Context) ([]string, string, error)
	probeEnv func(env []string) devenv.Probe
	envMu    sync.Mutex
	envAt    time.Time
	envVars  []string
	envShell string
	envErr   error
}

const loginEnvTTL = time.Minute

func (s *Service) svcInit() *svcState {
	if s.svc == nil {
		s.svc = &svcState{environ: os.Environ, streams: newStreamSet("svc-", 2)}
	}
	return s.svc
}

// EnableDevEnv habilita la vista de entorno y versiones de herramientas (todas las plataformas).
func (s *Service) EnableDevEnv(probe devenv.Probe) { s.svcInit().probe = probe }

// EnableLoginShell hace que la vista de entorno muestre las variables de la
// shell de inicio de sesión (como en una terminal nueva) y busque las
// herramientas con su PATH. Si la shell falla, se vuelve al entorno de DevDeck.
func (s *Service) EnableLoginShell(read func(ctx context.Context) ([]string, string, error), probe func(env []string) devenv.Probe) {
	sv := s.svcInit()
	sv.loginEnv, sv.probeEnv = read, probe
}

// sessionEnv devuelve el entorno de la shell, o el error que impidió leerlo.
func (sv *svcState) sessionEnv(ctx context.Context) ([]string, string, error) {
	if sv.loginEnv == nil {
		return nil, "", errNoLoginShell
	}
	sv.envMu.Lock()
	defer sv.envMu.Unlock()
	if !sv.envAt.IsZero() && time.Since(sv.envAt) < loginEnvTTL {
		return sv.envVars, sv.envShell, sv.envErr
	}
	sv.envVars, sv.envShell, sv.envErr = sv.loginEnv(ctx)
	sv.envAt = time.Now()
	return sv.envVars, sv.envShell, sv.envErr
}

var errNoLoginShell = errors.New("sin shell de inicio de sesión")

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

// EnvDTO lleva las variables y de dónde salen.
type EnvDTO struct {
	Source string      `json:"source"` // "shell": como en una terminal nueva; "process": las de DevDeck
	Shell  string      `json:"shell,omitempty"`
	Reason string      `json:"reason,omitempty"` // por qué no se pudo usar la shell
	Vars   []EnvVarDTO `json:"vars"`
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

func (b *Bridge) ListEnv() (EnvDTO, error) {
	sv, err := b.devenv()
	if err != nil {
		return EnvDTO{}, err
	}
	dto := EnvDTO{Source: "process"}
	environ, shell, err := sv.sessionEnv(b.s.rootCtx())
	switch {
	case err == nil:
		dto.Source, dto.Shell = "shell", shell
	case !errors.Is(err, errNoLoginShell):
		dto.Reason = err.Error()
		b.s.log.Warn("entorno de la shell", "err", err)
		fallthrough
	default:
		environ = sv.environ()
	}
	vars := devenv.Env(environ)
	dto.Vars = make([]EnvVarDTO, 0, len(vars))
	for _, v := range vars {
		dto.Vars = append(dto.Vars, EnvVarDTO{Name: v.Name, Value: v.Value, Secret: v.Secret})
	}
	return dto, nil
}

func (b *Bridge) ToolVersions() ([]ToolDTO, error) {
	sv, err := b.devenv()
	if err != nil {
		return nil, err
	}
	probe := sv.probe
	if env, _, err := sv.sessionEnv(b.s.rootCtx()); err == nil && sv.probeEnv != nil {
		probe = sv.probeEnv(env) // el PATH de la terminal encuentra nvm, ~/.local/bin…
	}
	vs := devenv.Versions(b.s.rootCtx(), probe)
	out := make([]ToolDTO, 0, len(vs))
	for _, v := range vs {
		out = append(out, ToolDTO{Name: v.Name, Version: v.Version, Path: v.Path, Found: v.Found})
	}
	return out, nil
}
