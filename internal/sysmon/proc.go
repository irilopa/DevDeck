package sysmon

import (
	"errors"
	"fmt"
	"os"
	"syscall"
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

type SignalController struct{}

func (SignalController) Terminate(pid int32) error { return send(pid, syscall.SIGTERM) }
func (SignalController) Kill(pid int32) error      { return send(pid, syscall.SIGKILL) }

func (SignalController) Alive(pid int32) bool {
	err := syscall.Kill(int(pid), 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// send rechaza PID <= 1 (init y, con pid negativo/0, grupos de procesos
// enteros) y al propio DevDeck.
func send(pid int32, sig syscall.Signal) error {
	if pid <= 1 || int(pid) == os.Getpid() {
		return fmt.Errorf("pid %d: %w", pid, ErrProtected)
	}
	err := syscall.Kill(int(pid), sig)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, syscall.EPERM):
		return fmt.Errorf("pid %d: %w (pertenece a otro usuario)", pid, ErrPermission)
	case errors.Is(err, syscall.ESRCH):
		return fmt.Errorf("pid %d: %w", pid, ErrNotFound)
	default:
		return fmt.Errorf("pid %d: %w", pid, err)
	}
}
