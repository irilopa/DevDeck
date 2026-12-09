package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/ivan/devdeck/internal/termx"
)

// wailsPlatform implementa api.Platform con diálogos y portapapeles de Wails.
type wailsPlatform struct{ ctx context.Context }

func (p *wailsPlatform) SaveText(suggestedName, content string) (string, error) {
	if p.ctx == nil {
		return "", errors.New("la ventana aún no está lista")
	}
	path, err := runtime.SaveFileDialog(p.ctx, runtime.SaveDialogOptions{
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
	if p.ctx == nil {
		return errors.New("la ventana aún no está lista")
	}
	return runtime.ClipboardSetText(p.ctx, text)
}

func (p *wailsPlatform) OpenTerminal(argv []string) error { return termx.Open(argv) }

func (p *wailsPlatform) OpenFile(title, filterName, pattern string) (string, error) {
	if p.ctx == nil {
		return "", errors.New("la ventana aún no está lista")
	}
	path, err := runtime.OpenFileDialog(p.ctx, runtime.OpenDialogOptions{
		Title:   title,
		Filters: []runtime.FileFilter{{DisplayName: filterName, Pattern: pattern}},
	})
	if err != nil {
		return "", fmt.Errorf("diálogo de abrir: %w", err)
	}
	return path, nil
}

func (p *wailsPlatform) OpenURL(url string) error {
	runtime.BrowserOpenURL(p.ctx, url)
	return nil
}
