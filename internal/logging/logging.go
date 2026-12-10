// Package logging configura log/slog con salida a stderr y fichero rotativo local.
package logging

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

const DefaultMaxBytes = 2 << 20 // 2 MiB por fichero (máximo 2 ficheros: actual + .1)

// New crea un logger de texto. El nivel se toma de level
// (debug|info|warn|error); por defecto info.
func New(w io.Writer, level string) *slog.Logger {
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: parseLevel(level)}))
}

func NewFromEnv() *slog.Logger { return New(os.Stderr, os.Getenv("DEVDECK_LOG")) }

// NewProduction escribe tanto en stderr como en un fichero local con rotación
// automática por tamaño (0600). Si el fichero no puede abrirse, continúa solo con stderr.
func NewProduction() (logger *slog.Logger, logPath string, closer io.Closer) {
	level := os.Getenv("DEVDECK_LOG")
	p, err := DefaultLogPath()
	if err != nil {
		return New(os.Stderr, level), "", nil
	}
	rf, err := NewRotatingFile(p, DefaultMaxBytes)
	if err != nil {
		return New(os.Stderr, level), "", nil
	}
	return New(io.MultiWriter(os.Stderr, rf), level), p, rf
}

// DefaultLogPath devuelve la ruta del registro de usuario según la plataforma.
func DefaultLogPath() (string, error) {
	if runtime.GOOS == "windows" {
		if dir := os.Getenv("LocalAppData"); dir != "" {
			return filepath.Join(dir, "devdeck", "logs", "devdeck.log"), nil
		}
		dir, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(dir, "devdeck", "logs", "devdeck.log"), nil
	}
	if xdg := os.Getenv("XDG_STATE_HOME"); xdg != "" {
		return filepath.Join(xdg, "devdeck", "devdeck.log"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state", "devdeck", "devdeck.log"), nil
}

// RotatingFile mantiene un fichero de registro acotado: cuando supera maxBytes,
// rota path a path.1 y abre uno nuevo con permisos 0600.
type RotatingFile struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	file     *os.File
	size     int64
}

func NewRotatingFile(path string, maxBytes int64) (*RotatingFile, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBytes
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("crear directorio de logs: %w", err)
	}
	rf := &RotatingFile{path: path, maxBytes: maxBytes}
	if err := rf.open(); err != nil {
		return nil, err
	}
	return rf, nil
}

func (r *RotatingFile) open() error {
	f, err := os.OpenFile(r.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("abrir registro %s: %w", r.path, err)
	}
	_ = f.Chmod(0o600)
	var size int64
	if st, err := f.Stat(); err == nil {
		size = st.Size()
	}
	r.file, r.size = f, size
	return nil
}

func (r *RotatingFile) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file == nil {
		return 0, os.ErrClosed
	}
	if r.size+int64(len(p)) > r.maxBytes && r.size > 0 {
		_ = r.file.Close()
		r.file = nil
		_ = os.Rename(r.path, r.path+".1")
		if err := r.open(); err != nil {
			return 0, err
		}
	}
	n, err := r.file.Write(p)
	r.size += int64(n)
	return n, err
}

func (r *RotatingFile) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file == nil {
		return nil
	}
	err := r.file.Close()
	r.file = nil
	return err
}

// TailFile lee las últimas maxLines líneas del fichero indicado (acotado a los últimos 64 KiB).
func TailFile(path string, maxLines int) string {
	if path == "" || maxLines <= 0 {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	const maxRead = 64 << 10
	if st, err := f.Stat(); err == nil && st.Size() > maxRead {
		_, _ = f.Seek(st.Size()-maxRead, io.SeekStart)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxRead))
	if err != nil || len(data) == 0 {
		return ""
	}
	lines := strings.Split(strings.TrimRight(string(data), "\r\n"), "\n")
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	return strings.Join(lines, "\n")
}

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
