package api

import (
	"context"
	"strings"
	"testing"

	"github.com/ivan/devdeck/internal/devenv"
	"github.com/ivan/devdeck/internal/dockerx"
	"github.com/ivan/devdeck/internal/sysmon"
)

type diagDocker struct {
	*fakeDocker
	diag dockerx.ContainerDiagnosis
}

func (d *diagDocker) Diagnose(context.Context, string) (dockerx.ContainerDiagnosis, error) {
	return d.diag, nil
}

func TestTogglePinPersistsAndToggles(t *testing.T) {
	svc, _, _ := newTestService(t, &fakeSampler{})
	b := svc.Bridge()

	pins, err := b.TogglePin("containers", "app-web-1")
	if err != nil {
		t.Fatalf("TogglePin add: %v", err)
	}
	if len(pins.Containers) != 1 || pins.Containers[0] != "app-web-1" {
		t.Fatalf("pins.Containers = %v", pins.Containers)
	}
	st := b.GetState()
	if len(st.Pins.Containers) != 1 || st.Pins.Containers[0] != "app-web-1" {
		t.Fatalf("GetState pins = %+v", st.Pins)
	}

	pins, err = b.TogglePin("compose", "app")
	if err != nil || len(pins.Compose) != 1 || pins.Compose[0] != "app" {
		t.Fatalf("TogglePin compose: %v %+v", err, pins)
	}
	pins, err = b.TogglePin("services", "docker.service")
	if err != nil || len(pins.Services) != 1 || pins.Services[0] != "docker.service" {
		t.Fatalf("TogglePin services: %v %+v", err, pins)
	}

	pins, err = b.TogglePin("containers", "app-web-1")
	if err != nil || len(pins.Containers) != 0 {
		t.Fatalf("TogglePin remove: %v %+v", err, pins)
	}

	if _, err := b.TogglePin("unknown", "x"); err == nil {
		t.Fatal("esperaba error con tipo desconocido")
	}
	if _, err := b.TogglePin("containers", "   "); err == nil {
		t.Fatal("esperaba error con id vacío")
	}
}

func TestOpenURLValidation(t *testing.T) {
	svc, _, _ := newTestService(t, &fakeSampler{})
	fp := &fakePlatform{}
	svc.EnableDocker(newFakeDocker(), fp)
	b := svc.Bridge()

	if err := b.OpenURL("http://localhost:3000"); err != nil {
		t.Fatalf("http localhost debe permitirse: %v", err)
	}
	if err := b.OpenURL("https://localhost:8443/app"); err != nil {
		t.Fatalf("https localhost debe permitirse: %v", err)
	}
	if len(fp.urls) != 2 {
		t.Fatalf("urls = %v", fp.urls)
	}
	for _, bad := range []string{"", "file:///etc/passwd", "javascript:alert(1)", "ftp://localhost", "http://", "http://localhost:3000/a b"} {
		if err := b.OpenURL(bad); err == nil {
			t.Errorf("esperaba rechazo para %q", bad)
		}
	}
}

func TestDiagnoseAndRevealContainerEnvHidesSecrets(t *testing.T) {
	placeholder := strings.Repeat("x", 10)
	dc := &diagDocker{
		fakeDocker: newFakeDocker(),
		diag: dockerx.ContainerDiagnosis{
			State: "running",
			Env: []devenv.EnvVar{
				{Name: "NODE_ENV", Value: "development", Secret: false},
				{Name: "APP_AUTH_KEY", Value: placeholder, Secret: true},
			},
		},
	}
	svc, _, _ := newTestService(t, &fakeSampler{})
	svc.EnableDocker(dc, &fakePlatform{})
	b := svc.Bridge()

	d, err := b.DiagnoseContainer("abc123def456")
	if err != nil {
		t.Fatalf("DiagnoseContainer: %v", err)
	}
	if len(d.Env) != 2 {
		t.Fatalf("esperaba 2 env vars, got %d", len(d.Env))
	}
	if d.Env[0].Name != "NODE_ENV" || d.Env[0].Value != "development" || d.Env[0].Secret {
		t.Fatalf("var pública incorrecta: %+v", d.Env[0])
	}
	if d.Env[1].Name != "APP_AUTH_KEY" || d.Env[1].Value != "" || !d.Env[1].Secret {
		t.Fatalf("secreto no debe viajar en claro: %+v", d.Env[1])
	}

	val, err := b.RevealContainerEnv("abc123def456", "APP_AUTH_KEY")
	if err != nil || val != placeholder {
		t.Fatalf("RevealContainerEnv = %q, %v", val, err)
	}
	if _, err := b.RevealContainerEnv("abc123def456", "NO_EXISTE"); err == nil {
		t.Fatal("esperaba error para variable inexistente")
	}
}

func TestOpenProjectFolderAndTerminal(t *testing.T) {
	dir := t.TempDir()
	dc := newFakeDocker()
	dc.setList([]dockerx.Container{
		{ID: "c1", Name: "app-web-1", Project: "app", Service: "web", WorkingDir: dir, State: "running"},
	}, nil)
	svc, _, _ := newTestService(t, &fakeSampler{})
	fp := &fakePlatform{}
	svc.EnableDocker(dc, fp)
	svc.EnableCompose(&fakeCompose{})
	b := svc.Bridge()

	if err := b.OpenProjectFolder("app"); err != nil {
		t.Fatalf("OpenProjectFolder: %v", err)
	}
	if len(fp.folders) != 1 || fp.folders[0] != dir {
		t.Fatalf("folders = %v", fp.folders)
	}
	if err := b.OpenProjectTerminal("app"); err != nil {
		t.Fatalf("OpenProjectTerminal: %v", err)
	}
	if len(fp.dirTerminal) != 1 || fp.dirTerminal[0] != dir {
		t.Fatalf("dirTerminal = %v", fp.dirTerminal)
	}
	cs, err := b.ListContainers()
	if err != nil || len(cs) != 1 || cs[0].Name != "app-web-1" {
		t.Fatalf("ListContainers = %+v, %v", cs, err)
	}
}

type fakeSearchMon struct {
	procs []sysmon.Process
}

func (m *fakeSearchMon) Sample(context.Context) (sysmon.Snapshot, error) {
	return sysmon.Snapshot{}, nil
}
func (m *fakeSearchMon) History() sysmon.History { return sysmon.History{} }
func (m *fakeSearchMon) HasData() bool           { return true }
func (m *fakeSearchMon) SearchProcesses(q string, limit int) []sysmon.Process {
	if q == "vite" {
		return m.procs[:1]
	}
	return nil
}

func TestSearchProcessesBridge(t *testing.T) {
	mon := &fakeSearchMon{
		procs: []sysmon.Process{{PID: 4242, Name: "node", Cmdline: "node ./node_modules/.bin/vite", CPU: 1.5, RSS: 100 << 20}},
	}
	svc, _, _ := newTestService(t, &fakeSampler{})
	svc.mon = mon
	res := svc.Bridge().SearchProcesses("vite")
	if len(res) != 1 || res[0].PID != 4242 || res[0].Cmdline != "node ./node_modules/.bin/vite" {
		t.Fatalf("SearchProcesses = %+v", res)
	}
}
