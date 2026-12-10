package config

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		name string
		in   Config
		want func(Config) bool
	}{
		{"refresco bajo", Config{RefreshSeconds: 0, Theme: ThemeDark, Window: Default().Window}, func(c Config) bool { return c.RefreshSeconds == MinRefresh }},
		{"refresco alto", Config{RefreshSeconds: 99, Theme: ThemeDark, Window: Default().Window}, func(c Config) bool { return c.RefreshSeconds == MaxRefresh }},
		{"tema inválido", Config{RefreshSeconds: 2, Theme: "neon", Window: Default().Window}, func(c Config) bool { return c.Theme == ThemeDark }},
		{"umbral inválido", Config{RefreshSeconds: 2, Theme: ThemeDark, Thresholds: Thresholds{CPU: 150, RAM: 0, Disk: 80}, Window: Default().Window},
			func(c Config) bool {
				return c.Thresholds.CPU == 90 && c.Thresholds.RAM == 90 && c.Thresholds.Disk == 80
			}},
		{"ventana diminuta", Config{RefreshSeconds: 2, Theme: ThemeDark, Window: Window{Width: 10, Height: 10}}, func(c Config) bool { return c.Window == Default().Window }},
		{"pestaña vacía", Config{RefreshSeconds: 2, Theme: ThemeDark, Window: Default().Window}, func(c Config) bool { return c.LastTab == "dashboard" }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.in
			c.Normalize()
			if !tc.want(c) {
				t.Fatalf("resultado inesperado: %+v", c)
			}
		})
	}
}

func TestStoreRoundTrip(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "sub", "config.json"))
	cfg := Default()
	cfg.Theme = ThemeLight
	cfg.RefreshSeconds = 5
	cfg.LastTab = "docker"
	if err := s.Save(cfg); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, cfg) {
		t.Fatalf("got %+v, want %+v", got, cfg)
	}
}

func TestLoadMissingReturnsDefault(t *testing.T) {
	got, err := NewStore(filepath.Join(t.TempDir(), "nope.json")).Load()
	if err != nil || !reflect.DeepEqual(got, Default()) {
		t.Fatalf("got %+v, err %v", got, err)
	}
}

func TestLoadCorruptReturnsDefaultAndError(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte("{no es json"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := NewStore(p).Load()
	if err == nil {
		t.Fatal("se esperaba error")
	}
	if !reflect.DeepEqual(got, Default()) {
		t.Fatalf("debe devolver valores por defecto, got %+v", got)
	}
}

func TestDefaultPathHonorsXDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg-test")
	p, err := DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	if want := "/tmp/xdg-test/devdeck/config.json"; p != want {
		t.Fatalf("got %s, want %s", p, want)
	}
}

func TestNormalizeComposeFiles(t *testing.T) {
	c := Default()
	c.ComposeFiles = []ComposeFile{
		{Project: "web", File: "/srv/web/compose.yaml"},
		{Project: "", File: "/srv/x/compose.yaml"},
		{Project: "rel", File: "compose.yaml"},
		{Project: "web", File: "/otra/compose.yaml"},
	}
	for i := range MaxComposeFiles + 5 {
		c.ComposeFiles = append(c.ComposeFiles, ComposeFile{Project: fmt.Sprintf("p%d", i), File: "/p/compose.yaml"})
	}
	c.Normalize()
	if len(c.ComposeFiles) != MaxComposeFiles || c.ComposeFiles[0].File != "/srv/web/compose.yaml" || c.ComposeFiles[1].Project != "p0" {
		t.Fatalf("compose_files = %+v", c.ComposeFiles)
	}
}

func TestNormalizeDiskMounts(t *testing.T) {
	c := Default()
	in := map[string]int{"/": 95, "/home": 90, "/boot": 0, "": 50, "/data": 101}
	c.Thresholds.DiskMounts = in
	c.Normalize()
	if !reflect.DeepEqual(c.Thresholds.DiskMounts, map[string]int{"/": 95}) {
		t.Fatalf("%v", c.Thresholds.DiskMounts)
	}
	in["/"] = 1
	if c.Thresholds.DiskMounts["/"] != 95 {
		t.Fatal("Normalize debe copiar el mapa")
	}
	if c.Thresholds.DiskFor("/") != 95 || c.Thresholds.DiskFor("/home") != 90 {
		t.Fatal("DiskFor")
	}
}
