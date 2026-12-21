//go:build !windows

package termx

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Open lanza el terminal y no espera a que se cierre.
func Open(argv []string) error {
	cmd, err := Command(exec.LookPath, os.Getenv, argv)
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("abrir %s: %w", cmd.Path, err)
	}
	go func() { _ = cmd.Wait() }() // recoge el proceso para no dejar zombis
	return nil
}

// OpenInDir abre un emulador de terminal con el shell del usuario en dir.
func OpenInDir(dir string) error {
	if err := validateDir(dir); err != nil {
		return err
	}
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	cmd, err := Command(exec.LookPath, os.Getenv, []string{shell})
	if err != nil {
		return err
	}
	cmd.Dir = dir
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("abrir %s: %w", cmd.Path, err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// OpenFolder abre el directorio en el gestor de archivos del sistema.
func OpenFolder(dir string) error {
	if err := validateDir(dir); err != nil {
		return err
	}
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	bin, err := exec.LookPath(opener)
	if err != nil {
		return fmt.Errorf("no se encontró %s para abrir la carpeta", opener)
	}
	cmd := exec.Command(bin, dir)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("abrir carpeta %s: %w", dir, err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func validateDir(dir string) error {
	if dir == "" || !filepath.IsAbs(dir) {
		return errors.New("ruta de directorio no válida")
	}
	st, err := os.Stat(dir)
	if err != nil || !st.IsDir() {
		return fmt.Errorf("el directorio %q no existe", dir)
	}
	return nil
}
