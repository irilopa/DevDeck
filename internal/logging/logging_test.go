package logging

import (
	"bytes"
	"log/slog"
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
