// Package logging configura log/slog.
package logging

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// New crea un logger de texto. El nivel se toma de DEVDECK_LOG
// (debug|info|warn|error); por defecto info.
func New(w io.Writer, level string) *slog.Logger {
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: parseLevel(level)}))
}

func NewFromEnv() *slog.Logger { return New(os.Stderr, os.Getenv("DEVDECK_LOG")) }

func parseLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
