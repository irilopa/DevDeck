package dockerx

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

const (
	defaultUnixHost    = "unix:///var/run/docker.sock"
	defaultWindowsHost = "npipe:////./pipe/docker_engine"
)

// ResolveHost determina el endpoint del daemon de Docker respetando:
//  1. DOCKER_HOST en el entorno.
//  2. El contexto activo en ~/.docker/config.json (~/.docker/contexts/meta/*/meta.json).
//  3. En Linux/Unix, sockets sin root (Docker Rootless, Docker Desktop, Colima, Podman)
//     cuando /var/run/docker.sock no existe.
//  4. El socket estándar del sistema operativo.
func ResolveHost() string {
	home, _ := os.UserHomeDir()
	return resolveHost(os.Getenv, home, os.Stat, os.ReadDir, os.ReadFile, runtime.GOOS)
}

func resolveHost(
	getenv func(string) string,
	home string,
	stat func(string) (os.FileInfo, error),
	readDir func(string) ([]os.DirEntry, error),
	readFile func(string) ([]byte, error),
	goos string,
) string {
	if h := getenv("DOCKER_HOST"); h != "" {
		return h
	}
	if home != "" {
		if h := contextHost(home, readDir, readFile); h != "" {
			return h
		}
	}
	if goos == "windows" {
		return defaultWindowsHost
	}
	if _, err := stat("/var/run/docker.sock"); err == nil {
		return defaultUnixHost
	}
	var candidates []string
	if xdg := getenv("XDG_RUNTIME_DIR"); xdg != "" {
		candidates = append(candidates,
			filepath.Join(xdg, "docker.sock"),
			filepath.Join(xdg, "podman", "podman.sock"),
		)
	}
	if home != "" {
		candidates = append(candidates,
			filepath.Join(home, ".docker", "desktop", "docker.sock"),
			filepath.Join(home, ".docker", "run", "docker.sock"),
			filepath.Join(home, ".colima", "default", "docker.sock"),
		)
	}
	for _, sock := range candidates {
		if _, err := stat(sock); err == nil {
			return "unix://" + sock
		}
	}
	return defaultUnixHost
}

func contextHost(home string, readDir func(string) ([]os.DirEntry, error), readFile func(string) ([]byte, error)) string {
	cfgBytes, err := readFile(filepath.Join(home, ".docker", "config.json"))
	if err != nil {
		return ""
	}
	var cfg struct {
		CurrentContext string `json:"currentContext"`
	}
	if err := json.Unmarshal(cfgBytes, &cfg); err != nil || cfg.CurrentContext == "" || cfg.CurrentContext == "default" {
		return ""
	}
	metaRoot := filepath.Join(home, ".docker", "contexts", "meta")
	entries, err := readDir(metaRoot)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		metaBytes, err := readFile(filepath.Join(metaRoot, entry.Name(), "meta.json"))
		if err != nil {
			continue
		}
		var meta struct {
			Name      string `json:"Name"`
			Endpoints map[string]struct {
				Host string `json:"Host"`
			} `json:"Endpoints"`
		}
		if err := json.Unmarshal(metaBytes, &meta); err != nil {
			continue
		}
		if meta.Name == cfg.CurrentContext {
			if ep, ok := meta.Endpoints["docker"]; ok && ep.Host != "" {
				return ep.Host
			}
		}
	}
	return ""
}

// LazySDK envuelve la creación de *SDK para que, si falló al arrancar o si el
// usuario cambia de socket/contexto, vuelva a intentarlo sin reiniciar DevDeck.
type LazySDK struct {
	mu   sync.Mutex
	sdk  *SDK
	host string
}

func NewLazySDK() *LazySDK { return &LazySDK{} }

func (l *LazySDK) get() (*SDK, error) {
	host := ResolveHost()
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.sdk != nil && l.host == host {
		return l.sdk, nil
	}
	if l.sdk != nil {
		_ = l.sdk.Close()
		l.sdk = nil
	}
	sdk, err := NewSDKWithHost(host)
	if err != nil {
		return nil, err
	}
	l.sdk, l.host = sdk, host
	return sdk, nil
}

func (l *LazySDK) Host() string { return ResolveHost() }

func (l *LazySDK) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.sdk != nil {
		err := l.sdk.Close()
		l.sdk = nil
		return err
	}
	return nil
}

func (l *LazySDK) Ping(ctx context.Context) error {
	s, err := l.get()
	if err != nil {
		return err
	}
	return s.Ping(ctx)
}

func (l *LazySDK) Containers(ctx context.Context) ([]Container, error) {
	s, err := l.get()
	if err != nil {
		return nil, err
	}
	return s.Containers(ctx)
}

func (l *LazySDK) Diagnose(ctx context.Context, id string) (ContainerDiagnosis, error) {
	s, err := l.get()
	if err != nil {
		return ContainerDiagnosis{}, err
	}
	return s.Diagnose(ctx, id)
}

func (l *LazySDK) ProbeShell(ctx context.Context, id string) string {
	s, err := l.get()
	if err != nil {
		return "sh"
	}
	return s.ProbeShell(ctx, id)
}

func (l *LazySDK) Do(ctx context.Context, id string, a Action) error {
	s, err := l.get()
	if err != nil {
		return err
	}
	return s.Do(ctx, id, a)
}

func (l *LazySDK) StatsStream(ctx context.Context, id string) (io.ReadCloser, error) {
	s, err := l.get()
	if err != nil {
		return nil, err
	}
	return s.StatsStream(ctx, id)
}

func (l *LazySDK) Logs(ctx context.Context, id string, tail int) (LogReader, error) {
	s, err := l.get()
	if err != nil {
		return nil, err
	}
	return s.Logs(ctx, id, tail)
}

func (l *LazySDK) Events(ctx context.Context) (<-chan Event, <-chan error) {
	s, err := l.get()
	if err != nil {
		return Unavailable(err).Events(ctx)
	}
	return s.Events(ctx)
}

func (l *LazySDK) Images(ctx context.Context) ([]Image, error) {
	s, err := l.get()
	if err != nil {
		return nil, err
	}
	return s.Images(ctx)
}

func (l *LazySDK) PullImage(ctx context.Context, ref string, onEvent func(PullEvent)) error {
	s, err := l.get()
	if err != nil {
		return err
	}
	return s.PullImage(ctx, ref, onEvent)
}

func (l *LazySDK) RemoveImage(ctx context.Context, id string) error {
	s, err := l.get()
	if err != nil {
		return err
	}
	return s.RemoveImage(ctx, id)
}

func (l *LazySDK) Volumes(ctx context.Context) ([]Volume, error) {
	s, err := l.get()
	if err != nil {
		return nil, err
	}
	return s.Volumes(ctx)
}

func (l *LazySDK) RemoveVolume(ctx context.Context, name string) error {
	s, err := l.get()
	if err != nil {
		return err
	}
	return s.RemoveVolume(ctx, name)
}

func (l *LazySDK) Networks(ctx context.Context) ([]Network, error) {
	s, err := l.get()
	if err != nil {
		return nil, err
	}
	return s.Networks(ctx)
}

func (l *LazySDK) InspectNetwork(ctx context.Context, id string) (NetworkDetail, error) {
	s, err := l.get()
	if err != nil {
		return NetworkDetail{}, err
	}
	return s.InspectNetwork(ctx, id)
}

func (l *LazySDK) RemoveNetwork(ctx context.Context, id string) error {
	s, err := l.get()
	if err != nil {
		return err
	}
	return s.RemoveNetwork(ctx, id)
}
