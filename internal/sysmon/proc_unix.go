//go:build !windows

package sysmon

import (
	"errors"
	"fmt"
	"syscall"
)

func (SignalController) Terminate(pid int32) error { return send(pid, syscall.SIGTERM) }
func (SignalController) Kill(pid int32) error      { return send(pid, syscall.SIGKILL) }

func (SignalController) Alive(pid int32) bool {
	err := syscall.Kill(int(pid), 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

func send(pid int32, sig syscall.Signal) error {
	if err := validPID(pid); err != nil {
		return err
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
