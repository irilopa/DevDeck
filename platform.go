package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/ivan/devdeck/internal/termx"
)

// wailsPlatform implementa api.Platform con diálogos y portapapeles de Wails.
type wailsPlatform struct {
	mu  sync.RWMutex
	ctx context.Context
}

func (p *wailsPlatform) setContext(ctx context.Context) {
	p.mu.Lock()
	p.ctx = ctx
	p.mu.Unlock()
}

func (p *wailsPlatform) context() context.Context {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.ctx
}

func (p *wailsPlatform) SaveText(suggestedName, content string) (string, error) {
	ctx := p.context()
	if ctx == nil {
		return "", errors.New("la ventana aún no está lista")
	}
	path, err := runtime.SaveFileDialog(ctx, runtime.SaveDialogOptions{
		Title:           "Guardar registro",
		DefaultFilename: suggestedName,
		Filters:         []runtime.FileFilter{{DisplayName: "Texto (*.log, *.txt)", Pattern: "*.log;*.txt"}},
	})
	if err != nil {
		return "", fmt.Errorf("diálogo de guardado: %w", err)
	}
	if path == "" { // el usuario canceló
		return "", nil
	}
	// 0600: los registros pueden contener datos sensibles.
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return "", fmt.Errorf("guardar %s: %w", path, err)
	}
	return path, nil
}

func (p *wailsPlatform) CopyText(text string) error {
	ctx := p.context()
	if ctx == nil {
		return errors.New("la ventana aún no está lista")
	}
	return runtime.ClipboardSetText(ctx, text)
}

func (p *wailsPlatform) OpenTerminal(argv []string) error { return termx.Open(argv) }

func (p *wailsPlatform) OpenDirTerminal(dir string) error { return termx.OpenInDir(dir) }

func (p *wailsPlatform) OpenFolder(dir string) error { return termx.OpenFolder(dir) }

func (p *wailsPlatform) OpenURL(rawURL string) error {
	ctx := p.context()
	if ctx == nil {
		return errors.New("la ventana aún no está lista")
	}
	runtime.BrowserOpenURL(ctx, rawURL)
	return nil
}
