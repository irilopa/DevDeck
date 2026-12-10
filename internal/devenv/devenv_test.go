package devenv

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsSecretName(t *testing.T) {
	for n, want := range map[string]bool{
		"PATH": false, "HOME": false, "LANG": false, "EDITOR": false, "XDG_SESSION_TYPE": true,
		"GITHUB_TOKEN": true, "AWS_SECRET_ACCESS_KEY": true, "DB_PASSWORD": true, "OPENAI_API_KEY": true, "api-key": true,
		"SSH_AUTH_SOCK": true, "DATABASE_URL": false, "SENTRY_DSN": true, "KEY": true, "MONKEY": false, "COOKIE_JAR": true,
	} {
		if IsSecretName(n) != want {
			t.Errorf("%s = %v", n, !want)
		}
	}
}

func TestEnv(t *testing.T) {
	vars := Env([]string{"ZED=1", "PATH=/usr/bin:/bin", "TOKEN=abc=def", "=sinnombre", "sinigual", "EMPTY="})
	names := []string{}
	for _, v := range vars {
		names = append(names, v.Name)
	}
	if strings.Join(names, ",") != "EMPTY,PATH,TOKEN,ZED" {
		t.Fatalf("%v", names)
	}
	for _, v := range vars {
		if v.Name == "TOKEN" && (v.Value != "abc=def" || !v.Secret) {
			t.Fatalf("el valor conserva los «=» y se marca secreto: %+v", v)
		}
		if v.Name == "PATH" && v.Secret {
			t.Fatal("PATH no es secreto")
		}
	}
}

func TestFirstLine(t *testing.T) {
	if FirstLine("\n\n  go version go1.27 linux/amd64 \nmás") != "go version go1.27 linux/amd64" {
		t.Fatal("recorte")
	}
	if FirstLine("") != "" {
		t.Fatal("vacío")
	}
	if l := FirstLine(strings.Repeat("x", 500)); len([]rune(l)) != 121 {
		t.Fatalf("%d", len([]rune(l)))
	}
}

func TestVersions(t *testing.T) {
	p := Probe{
		LookPath: func(b string) (string, error) {
			if b == "git" || b == "java" || b == "bun" {
				return "/usr/bin/" + b, nil
			}
			return "", errors.New("not found")
		},
		Run: func(_ context.Context, bin string, args ...string) (string, error) {
			switch bin {
			case "git":
				return "git version 2.50.1\n", nil
			case "java":
				return "openjdk version \"21.0.8\" 2025-07-15\nOpenJDK Runtime...", nil // Java escribe en stderr; CombinedOutput lo recoge
			}
			return "", errors.New("exit 1") // bun falla sin salida
		},
	}
	vs := Versions(context.Background(), p)
	if len(vs) != len(tools) {
		t.Fatalf("%d", len(vs))
	}
	by := map[string]ToolVersion{}
	for _, v := range vs {
		by[v.Name] = v
	}
	if g := by["Git"]; !g.Found || g.Version != "git version 2.50.1" || g.Path != "/usr/bin/git" {
		t.Fatalf("%+v", g)
	}
	if j := by["Java"]; !strings.HasPrefix(j.Version, "openjdk version") {
		t.Fatalf("%+v", j)
	}
	if b := by["Bun"]; !b.Found || b.Version != "?" {
		t.Fatalf("instalado pero sin versión legible: %+v", b)
	}
	if n := by["Node.js"]; n.Found || n.Version != "" {
		t.Fatalf("%+v", n)
	}
	if vs[0].Name != "Git" {
		t.Fatal("el orden es el de la lista, no el de llegada")
	}
}

func TestIsSecretValueAndAugmentedPath(t *testing.T) {
	secrets := []string{
		"postgres://app:s3cr3tPass@localhost:5432/db",
		"ghp_1234567890abcdef1234567890",
		"sk-proj-1234567890abcdef",
		"AKIAIOSFODNN7EXAMPLE",
		"-----BEGIN OPENSSH PRIVATE KEY-----",
		"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c",
	}
	for _, s := range secrets {
		if !IsSecret("DATABASE_URL", s) {
			t.Errorf("debería detectarse como secreto por su valor: %q", s)
		}
	}
	if IsSecret("DATABASE_URL", "postgres://localhost:5432/db") {
		t.Error("una URL sin credenciales no debe marcarse como secreto")
	}

	home := t.TempDir()
	goBin := filepath.Join(home, "go", "bin")
	bunBin := filepath.Join(home, ".bun", "bin")
	nvmBin := filepath.Join(home, ".nvm", "versions", "node", "v22.14.0", "bin")
	for _, d := range []string{goBin, bunBin, nvmBin} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	aug := augmentedPath("/usr/bin:/bin", home, os.Stat, os.ReadDir, "linux")
	for _, want := range []string{goBin, bunBin, nvmBin} {
		if !strings.Contains(aug, want) {
			t.Errorf("falta %q en %q", want, aug)
		}
	}
}
