//go:build windows

package sysmon

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

// Windows no tiene SIGTERM: Terminate pide el cierre ordenado con taskkill
// (que solo llega a procesos con ventana) y Kill lo fuerza con /F.
func (SignalController) Terminate(pid int32) error { return taskkill(pid, false) }
func (SignalController) Kill(pid int32) error      { return taskkill(pid, true) }

func (SignalController) Alive(pid int32) bool {
	ok, err := process.PidExists(pid)
	return err == nil && ok
}

func taskkill(pid int32, force bool) error {
	if err := validPID(pid); err != nil {
		return err
	}
	args := []string{"/PID", strconv.Itoa(int(pid))}
	if force {
		args = append(args, "/F")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "taskkill", args...).CombinedOutput()
	if err == nil {
		return nil
	}
	msg := strings.ToLower(string(out))
	switch {
	case strings.Contains(msg, "not found") || strings.Contains(msg, "no se encuentra") || strings.Contains(msg, "no hay"):
		return fmt.Errorf("pid %d: %w", pid, ErrNotFound)
	case strings.Contains(msg, "access is denied") || strings.Contains(msg, "acceso denegado"):
		return fmt.Errorf("pid %d: %w", pid, ErrPermission)
	}
	return fmt.Errorf("pid %d: taskkill: %s", pid, strings.TrimSpace(string(out)))
}
