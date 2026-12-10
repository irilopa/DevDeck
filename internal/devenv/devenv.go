// Package devenv muestra las variables de entorno del proceso y las versiones
// de las herramientas de desarrollo instaladas.
package devenv

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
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

var (
	secretRe      = regexp.MustCompile(`(?i)(token|secret|passw|pwd|api[_-]?key|private|credential|auth|cookie|session|^key$|_key$|dsn|connection_string)`)
	secretValueRe = regexp.MustCompile(`(?i)(^[a-z][a-z0-9+.-]*://[^/\s:@]+:[^@\s]+@|^(gh[pousr]_|github_pat_|sk-[a-z0-9_-]{12,}|AKIA[0-9A-Z]{16}|xox[baprs]-)|-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----|^eyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}$)`)
)

// IsSecretName decide si el nombre de una variable sugiere una credencial.
func IsSecretName(name string) bool { return secretRe.MatchString(name) }

// IsSecretValue detecta credenciales frecuentes dentro del propio valor
// (URLs con usuario:contraseña, tokens de API, claves PEM o JWT).
func IsSecretValue(value string) bool {
	v := strings.TrimSpace(value)
	return len(v) >= 12 && secretValueRe.MatchString(v)
}

// IsSecret combina la detección por nombre y por contenido del valor.
func IsSecret(name, value string) bool { return IsSecretName(name) || IsSecretValue(value) }

// Env convierte os.Environ() en una lista ordenada por nombre.
func Env(environ []string) []EnvVar {
	out := make([]EnvVar, 0, len(environ))
	for _, kv := range environ {
		name, value, ok := strings.Cut(kv, "=")
		if !ok || name == "" {
			continue
		}
		out = append(out, EnvVar{Name: name, Value: value, Secret: IsSecret(name, value)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// AugmentedPath añade al PATH actual los directorios habituales de herramientas
// de usuario (Go, Bun, Cargo, mise, asdf, nvm, ~/.local/bin, /snap/bin) que
// suelen faltar cuando DevDeck se abre desde el menú gráfico del escritorio.
func AugmentedPath(currentPath, home string) string {
	return augmentedPath(currentPath, home, os.Stat, os.ReadDir, runtime.GOOS)
}

func augmentedPath(
	currentPath, home string,
	stat func(string) (os.FileInfo, error),
	readDir func(string) ([]os.DirEntry, error),
	goos string,
) string {
	sep := string(os.PathListSeparator)
	if goos == "windows" {
		sep = ";"
	}
	existing := map[string]bool{}
	var parts []string
	for _, p := range strings.Split(currentPath, sep) {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		existing[filepath.Clean(p)] = true
		parts = append(parts, p)
	}
	var extra []string
	if home != "" {
		extra = append(extra,
			filepath.Join(home, ".local", "bin"),
			filepath.Join(home, "go", "bin"),
			filepath.Join(home, "sdk", "go", "bin"),
			filepath.Join(home, ".bun", "bin"),
			filepath.Join(home, ".cargo", "bin"),
			filepath.Join(home, ".local", "share", "mise", "shims"),
			filepath.Join(home, ".asdf", "shims"),
			filepath.Join(home, ".fnm", "current", "bin"),
		)
		// Si usa nvm sin shim fijo, toma la última versión instalada en ~/.nvm/versions/node.
		nvmNodes := filepath.Join(home, ".nvm", "versions", "node")
		if entries, err := readDir(nvmNodes); err == nil && len(entries) > 0 {
			for i := len(entries) - 1; i >= 0; i-- {
				if entries[i].IsDir() {
					extra = append(extra, filepath.Join(nvmNodes, entries[i].Name(), "bin"))
					break
				}
			}
		}
	}
	if goos != "windows" {
		extra = append(extra, "/usr/local/go/bin", "/usr/local/bin", "/snap/bin")
	}
	for _, dir := range extra {
		clean := filepath.Clean(dir)
		if existing[clean] {
			continue
		}
		if info, err := stat(dir); err == nil && info.IsDir() {
			existing[clean] = true
			parts = append(parts, dir)
		}
	}
	return strings.Join(parts, sep)
}

// LookPath busca un ejecutable respetando AugmentedPath además del PATH del proceso.
func LookPath(bin string) (string, error) {
	if p, err := exec.LookPath(bin); err == nil {
		return p, nil
	}
	home, _ := os.UserHomeDir()
	aug := AugmentedPath(os.Getenv("PATH"), home)
	for _, dir := range filepath.SplitList(aug) {
		cand := filepath.Join(dir, bin)
		if runtime.GOOS == "windows" && filepath.Ext(cand) == "" {
			cand += ".exe"
		}
		if st, err := os.Stat(cand); err == nil && !st.IsDir() && (runtime.GOOS == "windows" || st.Mode()&0o111 != 0) {
			return cand, nil
		}
	}
	return "", exec.ErrNotFound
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
		LookPath: LookPath,
		Run: func(ctx context.Context, bin string, args ...string) (string, error) {
			resolved, err := LookPath(bin)
			if err == nil {
				bin = resolved
			}
			cmd := exec.CommandContext(ctx, bin, args...)
			home, _ := os.UserHomeDir()
			cmd.Env = withPath(os.Environ(), AugmentedPath(os.Getenv("PATH"), home))
			out, err := cmd.CombinedOutput()
			return string(out), err
		},
	}
}

func withPath(environ []string, newPath string) []string {
	out := make([]string, 0, len(environ)+1)
	replaced := false
	for _, kv := range environ {
		k, _, ok := strings.Cut(kv, "=")
		if ok && strings.EqualFold(k, "PATH") {
			out = append(out, k+"="+newPath)
			replaced = true
			continue
		}
		out = append(out, kv)
	}
	if !replaced {
		out = append(out, "PATH="+newPath)
	}
	return out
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
