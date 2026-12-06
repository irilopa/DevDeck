//go:build windows

package termx

import (
	"fmt"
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
