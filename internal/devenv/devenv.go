// Package devenv muestra las variables de entorno del proceso y las versiones
// de las herramientas de desarrollo instaladas.
package devenv

import (
	"context"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type EnvVar struct {
	Name   string
	Value  string
	Secret bool // el valor probablemente es una credencial: la interfaz lo oculta
}

var secretRe = regexp.MustCompile(`(?i)(token|secret|passw|pwd|api[_-]?key|private|credential|auth|cookie|session|^key$|_key$|dsn|connection_string)`)

// IsSecretName decide si una variable debe ocultarse por defecto.
func IsSecretName(name string) bool { return secretRe.MatchString(name) }

// Env convierte os.Environ() en una lista ordenada por nombre.
func Env(environ []string) []EnvVar {
	out := make([]EnvVar, 0, len(environ))
	for _, kv := range environ {
		name, value, ok := strings.Cut(kv, "=")
		if !ok || name == "" {
			continue
		}
		out = append(out, EnvVar{Name: name, Value: value, Secret: IsSecretName(name)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

type ToolVersion struct {
	Name    string
	Version string // primera línea de la salida de --version
	Path    string
	Found   bool
}

type spec struct {
	Name string
	Bin  string
	Args []string
}

// Lista fija: nunca se ejecuta nada que venga de la interfaz.
var tools = []spec{
	{"Git", "git", []string{"--version"}},
	{"Go", "go", []string{"version"}},
	{"Node.js", "node", []string{"--version"}},
	{"npm", "npm", []string{"--version"}},
	{"Bun", "bun", []string{"--version"}},
	{"Python", "python3", []string{"--version"}},
	{"Java", "java", []string{"-version"}},
	{"Rust", "rustc", []string{"--version"}},
	{"Cargo", "cargo", []string{"--version"}},
	{"GCC", "gcc", []string{"--version"}},
	{"Make", "make", []string{"--version"}},
	{"Docker", "docker", []string{"--version"}},
	{"Docker Compose", "docker", []string{"compose", "version"}},
	{"kubectl", "kubectl", []string{"version", "--client"}},
	{"PostgreSQL (psql)", "psql", []string{"--version"}},
}

// Probe abstrae la ejecución para los tests.
type Probe struct {
	LookPath func(string) (string, error)
	Run      func(ctx context.Context, bin string, args ...string) (string, error)
}

func RealProbe() Probe {
	return Probe{
		LookPath: exec.LookPath,
		Run: func(ctx context.Context, bin string, args ...string) (string, error) {
			out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
			return string(out), err
		},
	}
}

// FirstLine devuelve la primera línea no vacía, recortada.
func FirstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			if len(l) > 120 {
				l = l[:120] + "…"
			}
			return l
		}
	}
	return ""
}

// Versions consulta todas las herramientas en paralelo, cada una con 3 s de margen.
func Versions(ctx context.Context, p Probe) []ToolVersion {
	out := make([]ToolVersion, len(tools))
	var wg sync.WaitGroup
	for i, t := range tools {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tv := ToolVersion{Name: t.Name}
			path, err := p.LookPath(t.Bin)
			if err != nil {
				out[i] = tv
				return
			}
			tv.Path, tv.Found = path, true
			cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			text, runErr := p.Run(cctx, t.Bin, t.Args...)
			tv.Version = FirstLine(text)
			if tv.Version == "" && runErr != nil {
				tv.Version = "?"
			}
			out[i] = tv
		}()
	}
	wg.Wait()
	return out
}
