//go:build linux

package sysmon

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestParseStat(t *testing.T) {
	// Nombre con espacios y paréntesis: hay que cortar por el último ')'.
	line := "1234 (my (odd) proc) S 1 1234 1234 0 -1 4194560 500 0 0 0 " +
		"150 50 0 0 20 0 4 0 12345 1000000 321 18446744073709551615 1 1 0 0 0 0 0 0 0 0 0 0 17 2 0 0 0 0 0\n"
	ticks, rss, err := parseStat([]byte(line))
	if err != nil || ticks != 200 || rss != 321 {
		t.Fatalf("ticks=%d rss=%d err=%v", ticks, rss, err)
	}
	for _, bad := range []string{"", "1 (x", "1 (x) S 1 2 3", "1 (x) S 1 1 1 0 -1 0 0 0 0 0 nan 0 0 0 0 0 0 0 0 0 0 0"} {
		if _, _, err := parseStat([]byte(bad)); err == nil {
			t.Errorf("%q: se esperaba error", bad)
		}
	}
}

func TestProcessesMeasuresOwnCPU(t *testing.T) {
	s := NewGopsutilSource()
	ctx := context.Background()
	if _, err := s.Processes(ctx); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(300 * time.Millisecond); time.Now().Before(end); {
	} // trabajo de CPU para que el delta no sea 0
	procs, err := s.Processes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range procs {
		if int(p.PID) == os.Getpid() {
			if p.CPU < 20 || p.RSS == 0 || p.Name == "" {
				t.Fatalf("lectura propia sospechosa: %+v", p)
			}
			return
		}
	}
	t.Fatal("no aparece el propio proceso")
}
