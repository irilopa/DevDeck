//go:build !windows

package devenv

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParseShellEnv(t *testing.T) {
	out := "Bienvenido\n__DEVDECK_ENV__ falso\n" + "\n" + shellMarker + "\n" + "A=1\x00MULTI=x\ny\x00_=/usr/bin/env\x00=raro\x00PATH=/bin\x00"
	env, err := parseShellEnv([]byte(out))
	if err != nil || !slices.Equal(env, []string{"A=1", "MULTI=x\ny", "PATH=/bin"}) {
		t.Fatalf("%q %v", env, err)
	}
	if _, err := parseShellEnv([]byte("sin marcador")); err == nil {
		t.Fatal("sin marcador debe fallar")
	}
}

// Arranca bash de verdad con un HOME de prueba: lo que añade ~/.bashrc debe
// aparecer, y lo que imprime no debe colarse en las variables.
func TestShellEnvReadsRcFiles(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("sin bash")
	}
	home := t.TempDir()
	rc := "echo 'hola desde bashrc'\nexport DEVDECK_TEST_VAR='con espacios'\nexport PATH=\"$HOME/bin:$PATH\"\n"
	if err := os.WriteFile(filepath.Join(home, ".bashrc"), []byte(rc), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".bash_profile"), []byte(". ~/.bashrc\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(home, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	tool := filepath.Join(home, "bin", "mitool")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\necho mitool 1.2.3\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)

	env, err := ShellEnv(context.Background(), bash)
	if err != nil {
		t.Fatal(err)
	}
	if v := lookup(env, "DEVDECK_TEST_VAR"); v != "con espacios" {
		t.Fatalf("DEVDECK_TEST_VAR = %q", v)
	}
	for _, kv := range env {
		if strings.Contains(kv, "hola desde bashrc") {
			t.Fatalf("la salida de .bashrc se coló: %q", kv)
		}
	}
	p := ProbeEnv(env)
	if path, err := p.LookPath("mitool"); err != nil || path != tool {
		t.Fatalf("LookPath con el PATH de la shell: %q %v", path, err)
	}
	if out, err := p.Run(context.Background(), "mitool"); err != nil || FirstLine(out) != "mitool 1.2.3" {
		t.Fatalf("Run: %q %v", out, err)
	}
}

func TestUserShellValidates(t *testing.T) {
	for _, bad := range []string{"", "bash", "/usr/bin/python3", "/no/existe/zsh"} {
		t.Setenv("SHELL", bad)
		if _, err := UserShell(); err == nil {
			t.Errorf("SHELL=%q debía rechazarse", bad)
		}
	}
	if bash, err := exec.LookPath("bash"); err == nil {
		t.Setenv("SHELL", bash)
		if sh, err := UserShell(); err != nil || sh != bash {
			t.Fatalf("%q %v", sh, err)
		}
	}
}

func TestLookPathInRejectsPaths(t *testing.T) {
	for _, bad := range []string{"", "../sh", "/bin/sh"} {
		if _, err := lookPathIn(bad, "/bin:/usr/bin"); err == nil {
			t.Errorf("%q debía rechazarse", bad)
		}
	}
	if _, err := lookPathIn("sh", "relativo:"); err == nil {
		t.Error("las rutas relativas del PATH se ignoran")
	}
}
