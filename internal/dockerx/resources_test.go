package dockerx

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/docker/docker/api/types/container"
)

func TestValidators(t *testing.T) {
	tests := []struct {
		name string
		fn   func(string) bool
		in   string
		want bool
	}{
		{"ref simple", ValidRef, "nginx:1.27", true},
		{"ref registro", ValidRef, "ghcr.io/org/app:v1@sha256:abc", true},
		{"ref opción", ValidRef, "--all", false},
		{"ref espacio", ValidRef, "nginx latest", false},
		{"ref shell", ValidRef, "nginx;reboot", false},
		{"ref vacía", ValidRef, "", false},
		{"imagen id corto", ValidImageID, "0123456789ab", true},
		{"imagen id sha", ValidImageID, "sha256:" + strings.Repeat("a", 64), true},
		{"imagen nombre", ValidImageID, "nginx", false},
		{"imagen mayúsculas", ValidImageID, "ABCDEF012345", false},
		{"volumen ok", ValidVolume, "app_db-data.1", true},
		{"volumen ruta", ValidVolume, "/etc", false},
		{"volumen punto", ValidVolume, "../x", false},
		{"proyecto ok", ValidProject, "my-app_1", true},
		{"proyecto mayúscula", ValidProject, "MyApp", false},
		{"proyecto opción", ValidProject, "-f", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.fn(tc.in); got != tc.want {
				t.Fatalf("%q = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestShortID(t *testing.T) {
	if got := ShortID("sha256:" + strings.Repeat("ab", 32)); got != "abababababab" {
		t.Fatal(got)
	}
	if ShortID("abc") != "abc" {
		t.Fatal("corto")
	}
}

func TestPullTracker(t *testing.T) {
	tr := NewPullTracker()
	if tr.Percent() != 0 {
		t.Fatal("vacío")
	}
	tr.Update(PullEvent{ID: "a", Status: "Pulling fs layer"})
	tr.Update(PullEvent{ID: "a", Status: "Downloading", Current: 25, Total: 100})
	tr.Update(PullEvent{ID: "b", Status: "Downloading", Current: 75, Total: 100})
	if got := tr.Percent(); got != 50 {
		t.Fatalf("percent = %v", got)
	}
	tr.Update(PullEvent{ID: "a", Status: "Download complete", Current: 100, Total: 100})
	if got := tr.Percent(); got != 87.5 {
		t.Fatalf("percent = %v", got)
	}
	tr.Update(PullEvent{ID: "b", Current: 500, Total: 100}) // nunca pasa de 100
	if got := tr.Percent(); got != 100 {
		t.Fatalf("percent = %v", got)
	}
	if tr.Status == "" {
		t.Fatal("estado")
	}
}

func TestReadPull(t *testing.T) {
	stream := `{"status":"Pulling from library/nginx","id":"latest"}
{"status":"Downloading","id":"abc","progressDetail":{"current":10,"total":40}}
{"status":"Digest: sha256:x"}
`
	var got []PullEvent
	if err := readPull(strings.NewReader(stream), func(e PullEvent) { got = append(got, e) }); err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[1].Current != 10 || got[1].Total != 40 {
		t.Fatalf("%+v", got)
	}
	bad := `{"status":"x"}` + "\n" + `{"error":"pull access denied","errorDetail":{"message":"pull access denied"}}`
	if err := readPull(strings.NewReader(bad), func(PullEvent) {}); err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("el error del daemon debe propagarse: %v", err)
	}
	if err := readPull(strings.NewReader("{roto"), func(PullEvent) {}); err == nil {
		t.Fatal("JSON roto")
	}
}

func TestUnusedSelection(t *testing.T) {
	imgs := []Image{
		{ID: "sha256:aaaaaaaaaaaaaaaa", Size: 100},                        // huérfana, sin uso → sí
		{ID: "sha256:bbbbbbbbbbbbbbbb", Size: 200, InUse: 1},              // huérfana pero en uso → no
		{ID: "sha256:cccccccccccccccc", Size: 300, Tags: []string{"x:1"}}, // con etiqueta → no
	}
	got := UnusedImages(imgs)
	if len(got) != 1 || got[0].Label != "aaaaaaaaaaaa" {
		t.Fatalf("%+v", got)
	}

	vols := []Volume{{Name: "u", Size: 10}, {Name: "used", InUse: 2, Size: 5}, {Name: "unknown", InUse: -1, Size: -1}, {Name: "nosize", Size: -1}}
	vu := UnusedVolumes(vols)
	names := []string{}
	for _, p := range vu {
		names = append(names, p.ID)
	}
	if !slices.Equal(names, []string{"u", "nosize"}) {
		t.Fatalf("volúmenes: %v", names)
	}
	total, exact := TotalSize(vu)
	if total != 10 || exact {
		t.Fatalf("total=%d exact=%v", total, exact)
	}

	nets := []Network{{ID: "1", Name: "bridge"}, {ID: "2", Name: "host"}, {ID: "3", Name: "none"}, {ID: "4", Name: "app_default"}, {ID: "5", Name: "busy", Containers: 1}}
	nu := UnusedNetworks(nets)
	if len(nu) != 1 || nu[0].Label != "app_default" {
		t.Fatalf("redes: %+v", nu)
	}
}

func TestPickOnlyIntersects(t *testing.T) {
	avail := []Prunable{{ID: "a"}, {ID: "b"}}
	got := Pick(avail, []string{"b", "c", "b"})
	if len(got) != 1 || got[0].ID != "b" {
		t.Fatalf("lo que no está disponible (ya en uso) nunca se borra: %+v", got)
	}
	if len(Pick(avail, nil)) != 0 {
		t.Fatal("sin ids no se borra nada")
	}
}

func TestSortImages(t *testing.T) {
	in := []Image{{ID: "old", Created: 1}, {ID: "new", Created: 9}, {ID: "used", Created: 2, InUse: 1}}
	SortImages(in)
	if in[0].ID != "used" || in[1].ID != "new" {
		t.Fatalf("%+v", in)
	}
}

func TestContainerFromComposeLabels(t *testing.T) {
	c := ContainerFrom(container.Summary{ID: "abcdef0123456789", Names: []string{"/web-1"}, Labels: map[string]string{
		"com.docker.compose.project":              "app",
		"com.docker.compose.service":              "web",
		"com.docker.compose.project.working_dir":  "/srv/app",
		"com.docker.compose.project.config_files": "/srv/app/compose.yml, /srv/app/override.yml",
	}})
	if c.Service != "web" || c.WorkingDir != "/srv/app" || !slices.Equal(c.ConfigFiles, []string{"/srv/app/compose.yml", "/srv/app/override.yml"}) {
		t.Fatalf("%+v", c)
	}
}

func TestProjects(t *testing.T) {
	cs := []Container{
		{Name: "a", Project: "zeta", Service: "web", State: "running", WorkingDir: "/z", ConfigFiles: []string{"/z/c.yml"}},
		{Name: "b", Project: "zeta", Service: "db", State: "exited"},
		{Name: "c", Project: "alfa", Service: "web", State: "running"},
		{Name: "suelto"},
	}
	ps := Projects(cs)
	if len(ps) != 2 || ps[0].Name != "alfa" || ps[1].Name != "zeta" {
		t.Fatalf("%+v", ps)
	}
	z := ps[1]
	if z.Running != 1 || z.Total != 2 || z.WorkingDir != "/z" || !slices.Equal(z.Services, []string{"db", "web"}) {
		t.Fatalf("%+v", z)
	}
}

func TestComposeArgs(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "compose.yml")
	if err := os.WriteFile(f, []byte("services: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := ComposeProject{Name: "app", WorkingDir: dir, ConfigFiles: []string{f}}

	up, err := ComposeArgs(p, "up", 0)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"compose", "--ansi", "never", "-p", "app", "-f", f, "up", "-d"}
	if !slices.Equal(up, want) {
		t.Fatalf("up = %q", up)
	}
	down, _ := ComposeArgs(p, "down", 0)
	if down[len(down)-1] != "down" || slices.Contains(down, "-v") {
		t.Fatalf("down nunca debe borrar volúmenes: %q", down)
	}
	logs, _ := ComposeArgs(p, "logs", 99999)
	if logs[len(logs)-1] != "5000" || !slices.Contains(logs, "--follow") {
		t.Fatalf("logs = %q", logs)
	}

	for _, bad := range []string{"", "exec", "rm", "down -v", "up --build"} {
		if _, err := ComposeArgs(p, bad, 0); err == nil {
			t.Errorf("acción %q debería rechazarse", bad)
		}
	}
	if _, err := ComposeArgs(ComposeProject{Name: "-f", WorkingDir: dir}, "down", 0); err == nil {
		t.Error("el nombre de proyecto no puede parecer una opción")
	}
	if _, err := ComposeArgs(ComposeProject{Name: "app", WorkingDir: "relativo"}, "down", 0); err == nil {
		t.Error("directorio relativo")
	}
	if _, err := ComposeArgs(ComposeProject{Name: "app", WorkingDir: filepath.Join(dir, "nada")}, "down", 0); err == nil {
		t.Error("directorio inexistente")
	}
	if _, err := ComposeArgs(ComposeProject{Name: "app", WorkingDir: dir}, "up", 0); err == nil {
		t.Error("up sin ficheros")
	}
	if _, err := ComposeArgs(ComposeProject{Name: "app", WorkingDir: dir, ConfigFiles: []string{filepath.Join(dir, "no.yml")}}, "up", 0); err == nil {
		t.Error("up con fichero inexistente")
	}
	// down con fichero desaparecido: se apoya en el nombre del proyecto y no pasa -f.
	gone, err := ComposeArgs(ComposeProject{Name: "app", WorkingDir: dir, ConfigFiles: []string{filepath.Join(dir, "no.yml")}}, "down", 0)
	if err != nil || slices.Contains(gone, "-f") {
		t.Fatalf("down sin fichero: %q %v", gone, err)
	}
}

func TestParseComposeLogLine(t *testing.T) {
	l := ParseComposeLogLine("web-1  | 2026-12-06T14:00:00.5Z GET / 200")
	if l.TS != "2026-12-06T14:00:00.5Z" || l.Text != "[web-1] GET / 200" {
		t.Fatalf("%+v", l)
	}
	if l := ParseComposeLogLine("sin separador"); l.Text != "sin separador" {
		t.Fatalf("%+v", l)
	}
}

func TestTailBufferKeepsEnd(t *testing.T) {
	b := &tailBuffer{max: 5}
	_, _ = b.Write([]byte("abcdefgh"))
	_, _ = b.Write([]byte("ij"))
	if b.String() != "fghij" {
		t.Fatal(b.String())
	}
}
