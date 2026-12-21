package dockerx

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/ivan/devdeck/internal/devenv"
)

// ComposeProject se deduce de las etiquetas que Compose pone a sus contenedores.
type ComposeProject struct {
	Name        string
	WorkingDir  string
	ConfigFiles []string
	Services    []string // nombres, ordenados
	Running     int
	Total       int
}

// Projects agrupa los contenedores por proyecto de Compose.
func Projects(cs []Container) []ComposeProject {
	by := map[string]*ComposeProject{}
	svc := map[string]map[string]bool{}
	for _, c := range cs {
		if c.Project == "" {
			continue
		}
		p := by[c.Project]
		if p == nil {
			p = &ComposeProject{Name: c.Project}
			by[c.Project] = p
			svc[c.Project] = map[string]bool{}
		}
		if p.WorkingDir == "" {
			p.WorkingDir = c.WorkingDir
		}
		if len(p.ConfigFiles) == 0 {
			p.ConfigFiles = c.ConfigFiles
		}
		if c.Service != "" {
			svc[c.Project][c.Service] = true
		}
		p.Total++
		if c.State == "running" {
			p.Running++
		}
	}
	out := make([]ComposeProject, 0, len(by))
	for name, p := range by {
		for s := range svc[name] {
			p.Services = append(p.Services, s)
		}
		sort.Strings(p.Services)
		out = append(out, *p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Compose ejecuta `docker compose`. Se invoca la CLI (no hay API de Compose en el SDK).
type Compose interface {
	// Run ejecuta up, down, stop, start o restart y devuelve la salida combinada.
	Run(ctx context.Context, p ComposeProject, action string) (string, error)
	Logs(ctx context.Context, p ComposeProject, tail int) (LogReader, error)
}

var projectRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)

func ValidProject(n string) bool { return projectRe.MatchString(n) }

// ComposeActions son las únicas operaciones permitidas.
var ComposeActions = map[string]bool{
	"up": true, "build": true, "pull": true, "down": true, "stop": true, "start": true, "restart": true,
}

// validate comprueba el proyecto antes de ejecutar nada. up, build y pull necesitan los
// ficheros de configuración; el resto funciona con solo el nombre del proyecto.
func (p ComposeProject) validate(needFiles bool) error {
	if !ValidProject(p.Name) {
		return errBadID("nombre de proyecto", p.Name)
	}
	if p.WorkingDir != "" {
		if !filepath.IsAbs(p.WorkingDir) {
			return fmt.Errorf("directorio de trabajo no absoluto: %q", p.WorkingDir)
		}
		if st, err := os.Stat(p.WorkingDir); err != nil || !st.IsDir() {
			return fmt.Errorf("el directorio del proyecto %q ya no existe", p.WorkingDir)
		}
	}
	if needFiles && len(p.ConfigFiles) == 0 {
		return errors.New("no se conocen los ficheros compose de este proyecto")
	}
	for _, f := range p.ConfigFiles {
		if !filepath.IsAbs(f) {
			return fmt.Errorf("fichero compose no absoluto: %q", f)
		}
		if st, err := os.Stat(f); err != nil || !st.Mode().IsRegular() {
			if needFiles {
				return fmt.Errorf("no se encuentra el fichero compose %q", f)
			}
		}
	}
	return nil
}

// ComposeArgs construye los argumentos (sin shell: cada uno va por separado).
func ComposeArgs(p ComposeProject, action string, tail int) ([]string, error) {
	needFiles := action == "up" || action == "build" || action == "pull"
	if action != "logs" && !ComposeActions[action] {
		return nil, fmt.Errorf("acción de compose no permitida: %q", action)
	}
	if err := p.validate(needFiles); err != nil {
		return nil, err
	}
	args := []string{"compose", "--ansi", "never", "-p", p.Name}
	// Los ficheros solo se pasan si existen todos: si faltan, compose se apoya en las etiquetas.
	if filesExist(p.ConfigFiles) {
		for _, f := range p.ConfigFiles {
			args = append(args, "-f", f)
		}
	}
	switch action {
	case "up":
		args = append(args, "up", "-d")
	case "build":
		args = append(args, "up", "-d", "--build")
	case "logs":
		if tail <= 0 {
			tail = 300
		}
		args = append(args, "logs", "--no-color", "--timestamps", "--follow", "--tail", strconv.Itoa(min(tail, 5000)))
	default:
		args = append(args, action)
	}
	return args, nil
}

func filesExist(fs []string) bool {
	for _, f := range fs {
		if st, err := os.Stat(f); err != nil || !st.Mode().IsRegular() {
			return false
		}
	}
	return len(fs) > 0
}

// ExecCompose es la implementación real. command se puede sustituir en tests.
type ExecCompose struct {
	Bin     string
	command func(ctx context.Context, name string, args ...string) *exec.Cmd
}

func NewExecCompose() *ExecCompose { return &ExecCompose{Bin: "docker"} }

func (e *ExecCompose) cmd(ctx context.Context, p ComposeProject, args []string) (*exec.Cmd, error) {
	bin := e.Bin
	if bin == "" {
		bin = "docker"
	}
	mk := e.command
	if mk == nil {
		path, err := devenv.LookPath(bin)
		if err != nil {
			return nil, errors.New("no se encontró el comando «docker»: instala docker-ce-cli y el plugin docker-compose-plugin")
		}
		bin = path
		mk = exec.CommandContext
	}
	c := mk(ctx, bin, args...)
	if p.WorkingDir != "" {
		c.Dir = p.WorkingDir
	}
	return c, nil
}

const maxComposeOutput = 64 << 10

func (e *ExecCompose) Run(ctx context.Context, p ComposeProject, action string) (string, error) {
	args, err := ComposeArgs(p, action, 0)
	if err != nil {
		return "", err
	}
	c, err := e.cmd(ctx, p, args)
	if err != nil {
		return "", err
	}
	out := &tailBuffer{max: maxComposeOutput}
	c.Stdout, c.Stderr = out, out
	if err := c.Run(); err != nil {
		if ctx.Err() != nil {
			return out.String(), fmt.Errorf("compose %s cancelado", action)
		}
		return out.String(), fmt.Errorf("compose %s falló: %w", action, err)
	}
	return out.String(), nil
}

// tailBuffer conserva solo los últimos max bytes, que es donde están los errores.
type tailBuffer struct {
	mu  sync.Mutex
	buf []byte
	max int
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, p...)
	if len(t.buf) > t.max {
		t.buf = t.buf[len(t.buf)-t.max:]
	}
	return len(p), nil
}

func (t *tailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(bytes.ToValidUTF8(t.buf, nil))
}

func (e *ExecCompose) Logs(ctx context.Context, p ComposeProject, tail int) (LogReader, error) {
	args, err := ComposeArgs(p, "logs", tail)
	if err != nil {
		return nil, err
	}
	lctx, cancel := context.WithCancel(ctx)
	c, err := e.cmd(lctx, p, args)
	if err != nil {
		cancel()
		return nil, err
	}
	pr, pw := io.Pipe()
	c.Stdout, c.Stderr = pw, pw
	if err := c.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("compose logs: %w", err)
	}
	go func() { pw.CloseWithError(waitErr(c.Wait())) }()
	sc := bufio.NewScanner(pr)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	return &composeLogs{sc: sc, close: func() { cancel(); _ = pr.Close() }}, nil
}

func waitErr(err error) error {
	if err == nil {
		return io.EOF
	}
	return err
}

type composeLogs struct {
	sc    *bufio.Scanner
	close func()
}

func (l *composeLogs) Next() (LogLine, error) {
	if !l.sc.Scan() {
		if err := l.sc.Err(); err != nil {
			return LogLine{}, err
		}
		return LogLine{}, io.EOF
	}
	return ParseComposeLogLine(l.sc.Text()), nil
}

func (l *composeLogs) Close() error { l.close(); return nil }

// ParseComposeLogLine interpreta «servicio-1  | 2026-…Z texto».
func ParseComposeLogLine(raw string) LogLine {
	name, rest, ok := strings.Cut(raw, " | ")
	if !ok {
		return ParseLogLine(raw, false)
	}
	l := ParseLogLine(rest, false)
	l.Text = "[" + strings.TrimSpace(name) + "] " + l.Text
	return l
}
