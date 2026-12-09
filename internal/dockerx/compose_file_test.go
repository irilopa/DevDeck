package dockerx

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProjectFromFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Mi App.v2")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}

	p, err := ProjectFromFile(write("compose.yaml", "services:\n  web:\n    image: nginx\n    name: no-cuenta\n"))
	if err != nil || p.Name != "miappv2" || p.WorkingDir != dir || len(p.ConfigFiles) != 1 {
		t.Fatalf("por carpeta: %+v %v", p, err)
	}
	p, err = ProjectFromFile(write("docker-compose.yml", "# demo\nname: \"Tienda_Web\" # comentario\nservices: {}\n"))
	if err != nil || p.Name != "tienda_web" {
		t.Fatalf("por name: %+v %v", p, err)
	}
	p, err = ProjectFromFile(write("var.yml", "name: ${PROJECT}\nservices: {}\n"))
	if err != nil || p.Name != "miappv2" {
		t.Fatalf("name con variable: %+v %v", p, err)
	}

	for _, bad := range []string{"relativo/compose.yaml", write("notas.txt", "x"), filepath.Join(dir, "no-existe.yaml"), dir + ".yaml"} {
		if _, err := ProjectFromFile(bad); err == nil {
			t.Errorf("%s: se esperaba error", bad)
		}
	}
}

func TestNormalizeProjectName(t *testing.T) {
	for in, want := range map[string]string{"My.App": "myapp", "__x-1": "x-1", "ÁRBOL": "rbol", "...": ""} {
		if got := NormalizeProjectName(in); got != want {
			t.Errorf("%q = %q, want %q", in, got, want)
		}
	}
}

func TestPullNeedsFiles(t *testing.T) {
	if _, err := ComposeArgs(ComposeProject{Name: "x"}, "pull", 0); err == nil {
		t.Fatal("pull sin ficheros debe fallar")
	}
}
