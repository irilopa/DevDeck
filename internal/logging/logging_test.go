package logging

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestParseLevel(t *testing.T) {
	tests := map[string]slog.Level{
		"debug": slog.LevelDebug, "DEBUG": slog.LevelDebug, " warn ": slog.LevelWarn,
		"error": slog.LevelError, "": slog.LevelInfo, "basura": slog.LevelInfo,
	}
	for in, want := range tests {
		if got := parseLevel(in); got != want {
			t.Errorf("%q: got %v, want %v", in, got, want)
		}
	}
}

func TestNewFiltersByLevel(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, "warn")
	l.Info("oculto")
	l.Warn("visible")
	out := buf.String()
	if strings.Contains(out, "oculto") || !strings.Contains(out, "visible") {
		t.Fatalf("salida inesperada: %q", out)
	}
}

func TestRotatingFileRotatesAndPreservesPermissions(t *testing.T) {
	p := filepath.Join(t.TempDir(), "logs", "devdeck.log")
	rf, err := NewRotatingFile(p, 64)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rf.Close() })

	if _, err := rf.Write([]byte(strings.Repeat("a", 40) + "\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := rf.Write([]byte(strings.Repeat("b", 40) + "\n")); err != nil {
		t.Fatal(err)
	}
	_ = rf.Close()

	prev, err := os.ReadFile(p + ".1")
	if err != nil || !strings.Contains(string(prev), "aaaa") {
		t.Fatalf("rotación .1 fallida: %q %v", prev, err)
	}
	cur, err := os.ReadFile(p)
	if err != nil || !strings.Contains(string(cur), "bbbb") {
		t.Fatalf("fichero actual inesperado: %q %v", cur, err)
	}
	if runtime.GOOS != "windows" {
		st, err := os.Stat(p)
		if err != nil || st.Mode().Perm() != 0o600 {
			t.Fatalf("permisos inseguros: %v %v", st.Mode().Perm(), err)
		}
	}
}

func TestTailFileReturnsLastLines(t *testing.T) {
	p := filepath.Join(t.TempDir(), "devdeck.log")
	if err := os.WriteFile(p, []byte("uno\ndos\ntres\ncuatro\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := TailFile(p, 2)
	if got != "tres\ncuatro" {
		t.Fatalf("tail inesperado: %q", got)
	}
}
