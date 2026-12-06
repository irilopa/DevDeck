package sysmon

import (
	"errors"
	"fmt"
	"os"
)

var (
	ErrProtected  = errors.New("proceso protegido")
	ErrPermission = errors.New("sin permiso para señalar el proceso")
	ErrNotFound   = errors.New("el proceso ya no existe")
)

// Controller envía señales a procesos. Es una interfaz para poder simularlo
// en la UI.
type Controller interface {
	Terminate(pid int32) error // SIGTERM
	Kill(pid int32) error      // SIGKILL
	Alive(pid int32) bool
}

// SignalController envía señales a procesos (en Windows, mediante taskkill).
type SignalController struct{}

// validPID rechaza PID <= 1 (init y, con pid negativo/0, grupos de procesos
// enteros) y al propio DevDeck.
func validPID(pid int32) error {
	if pid <= 1 || int(pid) == os.Getpid() {
		return fmt.Errorf("pid %d: %w", pid, ErrProtected)
	}
	return nil
}
