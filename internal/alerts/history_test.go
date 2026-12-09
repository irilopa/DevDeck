package alerts

import (
	"path/filepath"
	"testing"
)

func TestHistoryKeepsRecentRecordsOnRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "alerts.json")
	h, err := OpenHistory(path)
	if err != nil || len(h.Records()) != 0 {
		t.Fatalf("historial nuevo: %v", err)
	}
	records := make([]Record, historyLimit+1)
	for i := range records {
		records[i] = Record{Key: "cpu", Label: "CPU", Value: 95, Threshold: 90, At: int64(i + 1)}
	}
	if err := h.Add(records[:2]...); err != nil {
		t.Fatal(err)
	}
	if err := h.Add(records[2:]...); err != nil {
		t.Fatal(err)
	}

	reopened, err := OpenHistory(path)
	if err != nil {
		t.Fatal(err)
	}
	got := reopened.Records()
	if len(got) != historyLimit || got[0] != records[historyLimit] || got[len(got)-1] != records[1] {
		t.Fatalf("se esperaban las %d entradas más recientes en orden descendente", historyLimit)
	}
}
