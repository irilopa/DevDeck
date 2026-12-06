// Package systemd lista y controla servicios con systemctl y lee su registro
// con journalctl. No eleva privilegios: las acciones sobre servicios del
// sistema las autoriza polkit mediante el agente de la sesión gráfica.
package systemd

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Scope string

const (
	System Scope = "system"
	User   Scope = "user"
)

func (s Scope) Valid() bool { return s == System || s == User }

type Unit struct {
	Name        string
	Description string
	Load        string // loaded, not-found, masked…
	Active      string // active, inactive, failed, activating…
	Sub         string // running, exited, dead, failed…
	Enabled     string // enabled, disabled, static, masked… (vacío si se desconoce)
}

type LogLine struct {
	TS   string // RFC 3339
	Err  bool
	Text string
}

type LogReader interface {
	Next() (LogLine, error)
	Close() error
}

var Actions = map[string]bool{"start": true, "stop": true, "restart": true, "enable": true, "disable": true}

var unitRe = regexp.MustCompile(`^[A-Za-z0-9:_.@\\][A-Za-z0-9:_.@\\-]{0,200}\.service$`)

// ValidUnit acepta solo nombres de servicio; nunca puede empezar por «-».
func ValidUnit(n string) bool { return unitRe.MatchString(n) }

// ErrAuth indica que polkit denegó la acción o no hay agente para pedir la contraseña.
var ErrAuth = errors.New("autorización denegada")

// Runner ejecuta un comando y devuelve stdout y stderr por separado.
type Runner func(ctx context.Context, name string, args ...string) (stdout, stderr []byte, err error)

func execRunner(ctx context.Context, name string, args ...string) ([]byte, []byte, error) {
	var out, errb bytes.Buffer
	c := exec.CommandContext(ctx, name, args...)
	c.Stdout, c.Stderr = &out, &errb
	err := c.Run()
	return out.Bytes(), errb.Bytes(), err
}

type Manager struct {
	run Runner
	// start permite probar Logs sin lanzar procesos.
	start func(ctx context.Context, name string, args ...string) (io.ReadCloser, func() error, error)
}

func NewManager() *Manager { return &Manager{run: execRunner, start: execStart} }

func scopeArgs(s Scope) []string {
	if s == User {
		return []string{"--user"}
	}
	return nil
}

// ---- listado ----

func (m *Manager) List(ctx context.Context, scope Scope) ([]Unit, error) {
	if !scope.Valid() {
		return nil, fmt.Errorf("ámbito no válido: %q", scope)
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	base := append(scopeArgs(scope), "--no-pager", "--plain", "--no-legend", "--type=service")
	out, stderr, err := m.run(ctx, "systemctl", append([]string{"list-units", "--all"}, base...)...)
	if err != nil {
		return nil, fmt.Errorf("systemctl list-units: %s", firstNonEmpty(string(stderr), err.Error()))
	}
	units := ParseListUnits(string(out))
	// Los servicios instalados pero nunca cargados no salen en list-units; su
	// estado de arranque sí se obtiene de list-unit-files. Si falla, se sigue sin él.
	var files map[string]string
	if fo, _, ferr := m.run(ctx, "systemctl", append([]string{"list-unit-files"}, base...)...); ferr == nil {
		files = ParseUnitFiles(string(fo))
	}
	return MergeUnits(units, files), nil
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}

// ParseListUnits lee `systemctl list-units --plain --no-legend`: UNIT LOAD ACTIVE SUB DESCRIPCIÓN…
func ParseListUnits(out string) []Unit {
	var units []Unit
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimLeft(strings.TrimSpace(line), "●* ")
		f := strings.Fields(line)
		if len(f) < 4 || !strings.HasSuffix(f[0], ".service") {
			continue
		}
		u := Unit{Name: f[0], Load: f[1], Active: f[2], Sub: f[3]}
		if len(f) > 4 {
			u.Description = strings.Join(f[4:], " ")
		}
		units = append(units, u)
	}
	return units
}

// ParseUnitFiles lee `systemctl list-unit-files`: UNIT ESTADO [PRESET]. Descarta plantillas (foo@.service).
func ParseUnitFiles(out string) map[string]string {
	m := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || !strings.HasSuffix(f[0], ".service") || strings.HasSuffix(f[0], "@.service") {
			continue
		}
		m[f[0]] = f[1]
	}
	return m
}

// MergeUnits combina unidades cargadas con el estado de arranque de los ficheros
// de unidad y añade los servicios instalados que no están cargados.
func MergeUnits(loaded []Unit, files map[string]string) []Unit {
	seen := make(map[string]bool, len(loaded))
	out := make([]Unit, 0, len(loaded)+len(files))
	for _, u := range loaded {
		// not-found: referencias colgantes (dependencias de paquetes ausentes), solo ruido.
		if u.Load == "not-found" {
			continue
		}
		seen[u.Name] = true
		u.Enabled = files[u.Name]
		out = append(out, u)
	}
	for name, state := range files {
		if !seen[name] {
			out = append(out, Unit{Name: name, Load: "loaded", Active: "inactive", Sub: "dead", Enabled: state})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// ---- acciones ----

// Do ejecuta start, stop, restart, enable o disable. En el ámbito del sistema
// systemctl pide autorización a polkit; la contraseña la gestiona el agente
// gráfico, nunca esta aplicación.
func (m *Manager) Do(ctx context.Context, scope Scope, unit, action string) error {
	if !scope.Valid() {
		return fmt.Errorf("ámbito no válido: %q", scope)
	}
	if !Actions[action] {
		return fmt.Errorf("acción no permitida: %q", action)
	}
	if !ValidUnit(unit) {
		return fmt.Errorf("nombre de servicio no válido: %q", unit)
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second) // incluye el tiempo de escribir la contraseña
	defer cancel()
	args := append(scopeArgs(scope), "--no-pager", action, unit)
	_, stderr, err := m.run(ctx, "systemctl", args...)
	if err == nil {
		return nil
	}
	msg := firstNonEmpty(string(stderr), err.Error())
	low := strings.ToLower(msg)
	if strings.Contains(low, "authentication") || strings.Contains(low, "access denied") || strings.Contains(low, "not authorized") {
		return fmt.Errorf("%w: %s", ErrAuth, msg)
	}
	return fmt.Errorf("%s %s: %s", action, unit, msg)
}

// ---- registro ----

// LogsArgs construye los argumentos de journalctl para seguir un servicio.
func LogsArgs(scope Scope, unit string, tail int) ([]string, error) {
	if !scope.Valid() {
		return nil, fmt.Errorf("ámbito no válido: %q", scope)
	}
	if !ValidUnit(unit) {
		return nil, fmt.Errorf("nombre de servicio no válido: %q", unit)
	}
	if tail <= 0 {
		tail = 300
	}
	tail = min(tail, 5000)
	return append(scopeArgs(scope), "-u", unit, "-n", strconv.Itoa(tail), "-f", "-o", "json", "--no-pager"), nil
}

func execStart(ctx context.Context, name string, args ...string) (io.ReadCloser, func() error, error) {
	c := exec.CommandContext(ctx, name, args...)
	pr, pw := io.Pipe()
	c.Stdout, c.Stderr = pw, pw
	if err := c.Start(); err != nil {
		return nil, nil, err
	}
	go func() {
		err := c.Wait()
		if err == nil {
			err = io.EOF
		}
		pw.CloseWithError(err)
	}()
	return pr, pr.Close, nil
}

func (m *Manager) Logs(ctx context.Context, scope Scope, unit string, tail int) (LogReader, error) {
	args, err := LogsArgs(scope, unit, tail)
	if err != nil {
		return nil, err
	}
	lctx, cancel := context.WithCancel(ctx)
	rc, closeFn, err := m.start(lctx, "journalctl", args...)
	if err != nil {
		cancel()
		if errors.Is(err, exec.ErrNotFound) {
			return nil, errors.New("no se encontró «journalctl»")
		}
		return nil, fmt.Errorf("journalctl: %w", err)
	}
	sc := bufio.NewScanner(rc)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	return &journalReader{sc: sc, close: func() { cancel(); _ = closeFn() }}, nil
}

type journalReader struct {
	sc    *bufio.Scanner
	close func()
}

func (j *journalReader) Next() (LogLine, error) {
	for j.sc.Scan() {
		if l, ok := ParseJournalLine(j.sc.Bytes()); ok {
			return l, nil
		}
	}
	if err := j.sc.Err(); err != nil {
		return LogLine{}, err
	}
	return LogLine{}, io.EOF
}

func (j *journalReader) Close() error { j.close(); return nil }

// ParseJournalLine interpreta una línea de `journalctl -o json`. Una línea que
// no es JSON (p. ej. el aviso de permisos de journalctl) se muestra tal cual.
func ParseJournalLine(b []byte) (LogLine, bool) {
	b = bytes.TrimSpace(b)
	if len(b) == 0 {
		return LogLine{}, false
	}
	if b[0] != '{' {
		return LogLine{Text: string(b)}, true
	}
	var e struct {
		TS       string          `json:"__REALTIME_TIMESTAMP"`
		Message  json.RawMessage `json:"MESSAGE"`
		Priority string          `json:"PRIORITY"`
	}
	if err := json.Unmarshal(b, &e); err != nil {
		return LogLine{Text: string(b)}, true
	}
	l := LogLine{}
	if us, err := strconv.ParseInt(e.TS, 10, 64); err == nil {
		l.TS = time.UnixMicro(us).UTC().Format(time.RFC3339Nano)
	}
	var msg string
	if json.Unmarshal(e.Message, &msg) == nil {
		l.Text = msg
	} else {
		l.Text = "[mensaje binario]" // journald codifica los mensajes no UTF-8 como lista de bytes
	}
	if p, err := strconv.Atoi(e.Priority); err == nil && p <= 3 { // emerg…err
		l.Err = true
	}
	return l, true
}
