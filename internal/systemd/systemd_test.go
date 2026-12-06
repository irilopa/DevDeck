package systemd

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
)

const listUnits = `  accounts-daemon.service          loaded    active   running Accounts Service
● apparmor.service                 loaded    failed   failed  Load AppArmor profiles
  cups.service                     loaded    active   running CUPS Scheduler
  ghost.service                    not-found inactive dead    ghost.service
  ssh.service                      loaded    inactive dead    OpenBSD Secure Shell server
`

const unitFiles = `accounts-daemon.service  enabled  enabled
apparmor.service        enabled  enabled
cups.service            enabled  enabled
ssh.service             disabled enabled
getty@.service          enabled  enabled
rarely.service          disabled enabled
masked.service          masked   enabled
`

func TestParseListUnits(t *testing.T) {
	us := ParseListUnits(listUnits)
	if len(us) != 5 {
		t.Fatalf("%d unidades: %+v", len(us), us)
	}
	if us[1].Name != "apparmor.service" || us[1].Active != "failed" || us[1].Description != "Load AppArmor profiles" {
		t.Fatalf("la viñeta ● de las unidades fallidas debe ignorarse: %+v", us[1])
	}
	if us[0].Description != "Accounts Service" || us[4].Sub != "dead" {
		t.Fatalf("%+v", us)
	}
	if len(ParseListUnits("basura\n\n  x.timer loaded active waiting y\n")) != 0 {
		t.Fatal("solo servicios")
	}
}

func TestMergeUnits(t *testing.T) {
	merged := MergeUnits(ParseListUnits(listUnits), ParseUnitFiles(unitFiles))
	names := []string{}
	byName := map[string]Unit{}
	for _, u := range merged {
		names = append(names, u.Name)
		byName[u.Name] = u
	}
	want := []string{"accounts-daemon.service", "apparmor.service", "cups.service", "masked.service", "rarely.service", "ssh.service"}
	if !slices.Equal(names, want) {
		t.Fatalf("got %v\nwant %v (sin plantillas ni not-found, ordenado)", names, want)
	}
	if byName["ssh.service"].Enabled != "disabled" || byName["cups.service"].Enabled != "enabled" {
		t.Fatalf("%+v", byName)
	}
	if r := byName["rarely.service"]; r.Active != "inactive" || r.Sub != "dead" {
		t.Fatalf("los instalados sin cargar figuran como inactivos: %+v", r)
	}
	if len(MergeUnits(ParseListUnits(listUnits), nil)) != 4 {
		t.Fatal("sin list-unit-files se muestran solo los cargados")
	}
}

func TestValidUnit(t *testing.T) {
	for _, ok := range []string{"ssh.service", "docker.service", "user@1000.service", "systemd-resolved.service", `dev-disk-by\x2duuid.service`, "a.b_c.service"} {
		if !ValidUnit(ok) {
			t.Errorf("%q debería ser válido", ok)
		}
	}
	for _, bad := range []string{"", "ssh", "ssh.timer", "-x.service", "--version.service", "a b.service", "a;reboot.service", "$(id).service", "../x.service", "a/b.service", strings.Repeat("a", 250) + ".service"} {
		if ValidUnit(bad) {
			t.Errorf("%q no debería ser válido", bad)
		}
	}
}

type call struct {
	name string
	args []string
}

func fakeRunner(calls *[]call, outs map[string]string, errs map[string]error, stderr string) Runner {
	return func(_ context.Context, name string, args ...string) ([]byte, []byte, error) {
		*calls = append(*calls, call{name, args})
		key := ""
		for _, a := range args {
			if a == "list-units" || a == "list-unit-files" {
				key = a
			}
		}
		return []byte(outs[key]), []byte(stderr), errs[key]
	}
}

func TestListCallsSystemctlWithScope(t *testing.T) {
	var calls []call
	m := &Manager{run: fakeRunner(&calls, map[string]string{"list-units": listUnits, "list-unit-files": unitFiles}, nil, "")}
	us, err := m.List(context.Background(), User)
	if err != nil || len(us) != 6 {
		t.Fatalf("%d %v", len(us), err)
	}
	if calls[0].name != "systemctl" || !slices.Contains(calls[0].args, "--user") || !slices.Contains(calls[0].args, "list-units") {
		t.Fatalf("%+v", calls[0])
	}
	if _, err := m.List(context.Background(), "root"); err == nil {
		t.Fatal("ámbito inválido")
	}
	m.run = fakeRunner(&calls, map[string]string{"list-units": listUnits}, map[string]error{"list-unit-files": errors.New("boom")}, "")
	if us, err := m.List(context.Background(), System); err != nil || len(us) != 4 {
		t.Fatalf("si falla list-unit-files se sigue: %d %v", len(us), err)
	}
	m.run = fakeRunner(&calls, nil, map[string]error{"list-units": errors.New("exit 1")}, "Failed to connect to bus")
	if _, err := m.List(context.Background(), System); err == nil || !strings.Contains(err.Error(), "connect to bus") {
		t.Fatalf("%v", err)
	}
}

func TestDoValidatesAndBuildsArgs(t *testing.T) {
	var calls []call
	m := &Manager{run: fakeRunner(&calls, nil, nil, "")}
	if err := m.Do(context.Background(), System, "ssh.service", "restart"); err != nil {
		t.Fatal(err)
	}
	want := []string{"--no-pager", "restart", "ssh.service"}
	if calls[0].name != "systemctl" || !slices.Equal(calls[0].args, want) {
		t.Fatalf("%+v", calls[0])
	}
	if err := m.Do(context.Background(), User, "x.service", "stop"); err != nil || calls[1].args[0] != "--user" {
		t.Fatalf("%+v %v", calls, err)
	}
	n := len(calls)
	for _, bad := range []struct {
		scope Scope
		unit  string
		act   string
	}{
		{System, "ssh.service", "mask"}, {System, "ssh.service", "poweroff"}, {System, "ssh.service", ""}, {System, "ssh.service", "restart --force"},
		{System, "-x.service", "stop"}, {System, "a;b.service", "stop"}, {System, "ssh", "stop"}, {"root", "ssh.service", "stop"},
	} {
		if err := m.Do(context.Background(), bad.scope, bad.unit, bad.act); err == nil {
			t.Errorf("%+v debería rechazarse", bad)
		}
	}
	if len(calls) != n {
		t.Fatal("las entradas inválidas no deben ejecutar nada")
	}
}

func TestDoClassifiesAuthErrors(t *testing.T) {
	for _, msg := range []string{
		"Failed to restart ssh.service: Interactive authentication required.",
		"Failed to stop x.service: Access denied",
		"Failed to start y.service: Authentication is required",
	} {
		m := &Manager{run: func(context.Context, string, ...string) ([]byte, []byte, error) {
			return nil, []byte(msg), errors.New("exit status 1")
		}}
		if err := m.Do(context.Background(), System, "ssh.service", "restart"); !errors.Is(err, ErrAuth) {
			t.Errorf("%q → %v", msg, err)
		}
	}
	m := &Manager{run: func(context.Context, string, ...string) ([]byte, []byte, error) {
		return nil, []byte("Unit nope.service not found."), errors.New("exit status 5")
	}}
	err := m.Do(context.Background(), System, "nope.service", "start")
	if err == nil || errors.Is(err, ErrAuth) || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("%v", err)
	}
}

func TestLogsArgs(t *testing.T) {
	a, err := LogsArgs(User, "app.service", 99999)
	if err != nil {
		t.Fatal(err)
	}
	if a[0] != "--user" || !slices.Contains(a, "5000") || !slices.Contains(a, "json") || a[slices.Index(a, "-u")+1] != "app.service" {
		t.Fatalf("%q", a)
	}
	if a, _ := LogsArgs(System, "app.service", 0); !slices.Contains(a, "300") {
		t.Fatalf("tail por defecto: %q", a)
	}
	if _, err := LogsArgs(System, "--vacuum-size=1M.service", 1); err == nil {
		t.Fatal("unidad con forma de opción")
	}
}

func TestParseJournalLine(t *testing.T) {
	l, ok := ParseJournalLine([]byte(`{"__REALTIME_TIMESTAMP":"1796567000123456","MESSAGE":"Started OpenBSD Secure Shell server.","PRIORITY":"6"}`))
	if !ok || l.Text != "Started OpenBSD Secure Shell server." || l.Err || !strings.HasPrefix(l.TS, "2026-12-0") {
		t.Fatalf("%+v", l)
	}
	if e, _ := ParseJournalLine([]byte(`{"MESSAGE":"boom","PRIORITY":"3"}`)); !e.Err {
		t.Fatal("prioridad ≤ 3 es error")
	}
	if w, _ := ParseJournalLine([]byte(`{"MESSAGE":"warn","PRIORITY":"4"}`)); w.Err {
		t.Fatal("warning no es error")
	}
	if b, _ := ParseJournalLine([]byte(`{"MESSAGE":[104,105],"PRIORITY":"6"}`)); b.Text != "[mensaje binario]" {
		t.Fatalf("%+v", b)
	}
	if h, ok := ParseJournalLine([]byte("Hint: You are currently not seeing messages from other users")); !ok || !strings.HasPrefix(h.Text, "Hint") {
		t.Fatalf("%+v", h)
	}
	if _, ok := ParseJournalLine([]byte("   ")); ok {
		t.Fatal("línea vacía")
	}
	if r, ok := ParseJournalLine([]byte(`{roto`)); !ok || r.Text != "{roto" {
		t.Fatal("JSON roto se muestra tal cual")
	}
}

type rc struct {
	io.Reader
	closed *bool
}

func (r rc) Close() error { *r.closed = true; return nil }

func TestLogsReadsAndCloses(t *testing.T) {
	closed := false
	m := &Manager{start: func(_ context.Context, name string, args ...string) (io.ReadCloser, func() error, error) {
		if name != "journalctl" {
			t.Fatalf("name = %s", name)
		}
		body := `{"MESSAGE":"uno","PRIORITY":"6"}` + "\n\n" + `{"MESSAGE":"dos","PRIORITY":"3"}` + "\n"
		r := rc{strings.NewReader(body), &closed}
		return r, r.Close, nil
	}}
	r, err := m.Logs(context.Background(), System, "ssh.service", 10)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := r.Next()
	b, _ := r.Next()
	if a.Text != "uno" || b.Text != "dos" || !b.Err {
		t.Fatalf("%+v %+v", a, b)
	}
	if _, err := r.Next(); !errors.Is(err, io.EOF) {
		t.Fatalf("%v", err)
	}
	_ = r.Close()
	if !closed {
		t.Fatal("Close debe cerrar el flujo")
	}
	if _, err := m.Logs(context.Background(), System, "x;y.service", 1); err == nil {
		t.Fatal("unidad inválida")
	}
}

// Prueba real, solo lectura: systemctl del usuario existe en cualquier Ubuntu.
func TestRealSystemctlList(t *testing.T) {
	m := NewManager()
	us, err := m.List(context.Background(), System)
	if err != nil {
		t.Skipf("systemctl no disponible en este entorno: %v", err)
	}
	if len(us) == 0 {
		t.Fatal("el sistema debería tener servicios")
	}
	t.Logf("%d servicios del sistema; primero: %+v", len(us), us[0])
}
