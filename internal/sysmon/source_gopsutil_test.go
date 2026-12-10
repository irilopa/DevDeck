package sysmon

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

// Prueba de humo contra /proc real: valida que el adaptador devuelve datos
// plausibles en el equipo que ejecuta los tests.
func TestGopsutilSourceSmoke(t *testing.T) {
	m := NewMonitor(NewGopsutilSource())
	ctx := context.Background()
	if _, err := m.Sample(ctx); err != nil {
		if errors.Is(err, os.ErrPermission) {
			t.Skipf("entorno restringido sin acceso completo a /proc: %v", err)
		}
		t.Fatalf("primera muestra: %v", err)
	}
	time.Sleep(700 * time.Millisecond)
	s, err := m.Sample(ctx)
	if err != nil {
		t.Fatalf("segunda muestra: %v", err)
	}
	if s.Mem.Total == 0 || s.Mem.UsedPercent <= 0 || s.Mem.UsedPercent > 100 {
		t.Errorf("memoria implausible: %+v", s.Mem)
	}
	if len(s.CPUCores) == 0 || s.CPUTotal < 0 || s.CPUTotal > 100 {
		t.Errorf("cpu implausible: %v %v", s.CPUTotal, s.CPUCores)
	}
	if s.Uptime <= 0 {
		t.Error("uptime <= 0")
	}
	if len(s.Disks) == 0 {
		t.Error("sin discos")
	}
	if len(s.TopMem) == 0 || s.TopMem[0].Name == "" {
		t.Errorf("procesos: %+v", s.TopMem)
	}
	t.Logf("cpu=%.1f%% mem=%.1f%% cores=%d disks=%d top=%s", s.CPUTotal, s.Mem.UsedPercent, len(s.CPUCores), len(s.Disks), s.TopMem[0].Name)
}
