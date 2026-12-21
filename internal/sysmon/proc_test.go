package sysmon

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

func TestSendRefusesProtected(t *testing.T) {
	c := SignalController{}
	for _, pid := range []int32{-1, 0, 1, int32(os.Getpid())} {
		if err := c.Terminate(pid); !errors.Is(err, ErrProtected) {
			t.Errorf("pid %d: got %v", pid, err)
		}
		if err := c.Kill(pid); !errors.Is(err, ErrProtected) {
			t.Errorf("kill pid %d: got %v", pid, err)
		}
	}
}

func TestTerminateAndKillRealProcess(t *testing.T) {
	c := SignalController{}
	for name, stop := range map[string]func(int32) error{"term": c.Terminate, "kill": c.Kill} {
		t.Run(name, func(t *testing.T) {
			if runtime.GOOS == "windows" && name == "term" {
				t.Skip("en Windows taskkill sin /F solo cierra procesos con ventana")
			}
			cmd := exec.Command("sleep", "60")
			if err := cmd.Start(); err != nil {
				t.Skip("sleep no disponible:", err)
			}
			pid := int32(cmd.Process.Pid)
			if !c.Alive(pid) {
				t.Fatal("debería estar vivo")
			}
			if err := stop(pid); err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			go func() { cmd.Wait(); close(done) }()
			select {
			case <-done:
			case <-time.After(3 * time.Second):
				t.Fatal("el proceso no terminó")
			}
			if c.Alive(pid) {
				t.Fatal("no debería seguir vivo")
			}
			if err := stop(pid); !errors.Is(err, ErrNotFound) {
				t.Fatalf("got %v", err)
			}
		})
	}
}
