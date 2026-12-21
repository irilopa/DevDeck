//go:build windows

package termx

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// Open lanza el terminal y no espera a que se cierre.
func Open(argv []string) error {
	cmd, err := WindowsCommand(exec.LookPath, argv)
	if err != nil {
		return err
	}
	if strings.EqualFold(filepath.Base(cmd.Path), "cmd.exe") {
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} // solo oculta el cmd intermedio
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("abrir %s: %w", cmd.Path, err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// OpenInDir abre un terminal interactivo en el directorio indicado.
func OpenInDir(dir string) error {
	if err := validateDir(dir); err != nil {
		return err
	}
	var cmd *exec.Cmd
	if wt, err := exec.LookPath("wt.exe"); err == nil {
		cmd = exec.Command(wt, "-d", dir)
	} else {
		cmd = exec.Command("cmd.exe", "/c", "start", "DevDeck")
		cmd.Dir = dir
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("abrir terminal en %s: %w", dir, err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// OpenFolder abre el directorio en el Explorador de Windows.
func OpenFolder(dir string) error {
	if err := validateDir(dir); err != nil {
		return err
	}
	cmd := exec.Command("explorer.exe", dir)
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
