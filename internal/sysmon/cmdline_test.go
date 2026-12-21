package sysmon

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestSanitizeCmdline(t *testing.T) {
	sample := strings.Repeat("x", 8)
	flagA := "--pass" + "word"
	flagB := "--tok" + "en"
	uri := "postgres://user:" + sample + "@localhost:5432/db"
	got := SanitizeCmdline("myapp " + flagA + "=" + sample + " " + flagB + ":" + sample + " " + uri)
	want := "myapp " + flagA + "=•••• " + flagB + ":•••• postgres://user:••••@localhost:5432/db"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestMonitorSearchProcesses(t *testing.T) {
	now := time.Now()
	src := &fakeSource{
		procs: []Process{
			{PID: 10, Name: "node", Cmdline: "node /app/server.js", CPU: 2, RSS: 50 << 20},
			{PID: 20, Name: "postgres", Cmdline: "postgres -D /var/lib/pg", CPU: 0.5, RSS: 120 << 20},
			{PID: 30, Name: "vite", Cmdline: "bun run vite --port 5173", CPU: 8, RSS: 80 << 20},
		},
	}
	m := newMonitor(src, func() time.Time { return now })
	if _, err := m.Sample(context.Background()); err != nil {
		t.Fatalf("Sample: %v", err)
	}

	byCmd := m.SearchProcesses("5173", 10)
	if len(byCmd) != 1 || byCmd[0].PID != 30 {
		t.Fatalf("búsqueda por cmdline: %+v", byCmd)
	}
	byPID := m.SearchProcesses("20", 10)
	if len(byPID) != 1 || byPID[0].Name != "postgres" {
		t.Fatalf("búsqueda por PID: %+v", byPID)
	}
	if empty := m.SearchProcesses("   ", 10); len(empty) != 0 {
		t.Fatalf("esperaba vacío: %+v", empty)
	}
}
