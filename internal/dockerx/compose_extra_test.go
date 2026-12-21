package dockerx

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestComposeArgsBuildAndPull(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "compose.yml")
	if err := os.WriteFile(f, []byte("services: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := ComposeProject{Name: "app", WorkingDir: dir, ConfigFiles: []string{f}}

	buildArgs, err := ComposeArgs(p, "build", 0)
	if err != nil {
		t.Fatalf("ComposeArgs build: %v", err)
	}
	if !slices.Contains(buildArgs, "--build") || !slices.Contains(buildArgs, "up") {
		t.Fatalf("buildArgs inesperados: %v", buildArgs)
	}

	pullArgs, err := ComposeArgs(p, "pull", 0)
	if err != nil {
		t.Fatalf("ComposeArgs pull: %v", err)
	}
	if pullArgs[len(pullArgs)-1] != "pull" {
		t.Fatalf("pullArgs inesperados: %v", pullArgs)
	}

	// Sin ficheros de compose, build y pull deben fallar.
	pNoFiles := ComposeProject{Name: "app", WorkingDir: dir}
	if _, err := ComposeArgs(pNoFiles, "build", 0); err == nil {
		t.Fatal("esperaba error para build sin ficheros")
	}
	if _, err := ComposeArgs(pNoFiles, "pull", 0); err == nil {
		t.Fatal("esperaba error para pull sin ficheros")
	}
}
