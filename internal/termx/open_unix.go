//go:build !windows

package termx

import (
	"fmt"
	"os"
	"os/exec"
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
