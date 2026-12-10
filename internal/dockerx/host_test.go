package dockerx

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveHostPrecedence(t *testing.T) {
	home := t.TempDir()
	xdg := filepath.Join(t.TempDir(), "run-user")
	if err := os.MkdirAll(xdg, 0o700); err != nil {
		t.Fatal(err)
	}

	// 1. DOCKER_HOST manda siempre.
	got := resolveHost(
		func(k string) string {
			if k == "DOCKER_HOST" {
				return "tcp://10.0.0.2:2375"
			}
			return ""
		},
		home, os.Stat, os.ReadDir, os.ReadFile, "linux",
	)
	if got != "tcp://10.0.0.2:2375" {
		t.Fatalf("DOCKER_HOST: got %q", got)
	}

	// 2. Contexto activo en ~/.docker/config.json.
	metaDir := filepath.Join(home, ".docker", "contexts", "meta", "abc123")
	if err := os.MkdirAll(metaDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".docker", "config.json"), []byte(`{"currentContext":"desktop-linux"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(metaDir, "meta.json"), []byte(`{"Name":"desktop-linux","Endpoints":{"docker":{"Host":"unix:///home/user/.docker/desktop/docker.sock"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got = resolveHost(func(string) string { return "" }, home, os.Stat, os.ReadDir, os.ReadFile, "linux")
	if got != "unix:///home/user/.docker/desktop/docker.sock" {
		t.Fatalf("contexto: got %q", got)
	}

	// 3. Sin contexto: fallback a socket rootless si /var/run/docker.sock no existe.
	_ = os.Remove(filepath.Join(home, ".docker", "config.json"))
	rootlessSock := filepath.Join(xdg, "docker.sock")
	if err := os.WriteFile(rootlessSock, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	noVarRun := func(p string) (os.FileInfo, error) {
		if p == "/var/run/docker.sock" {
			return nil, os.ErrNotExist
		}
		return os.Stat(p)
	}
	got = resolveHost(func(k string) string {
		if k == "XDG_RUNTIME_DIR" {
			return xdg
		}
		return ""
	}, home, noVarRun, os.ReadDir, os.ReadFile, "linux")
	if got != "unix://"+rootlessSock {
		t.Fatalf("rootless: got %q", got)
	}

	// 4. Windows sin DOCKER_HOST ni contexto usa named pipe estándar.
	got = resolveHost(func(string) string { return "" }, home, noVarRun, os.ReadDir, os.ReadFile, "windows")
	if got != defaultWindowsHost {
		t.Fatalf("windows: got %q", got)
	}
}
