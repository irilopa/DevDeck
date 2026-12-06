package tray

import (
	"errors"
	"testing"
)

func TestHasOwner(t *testing.T) {
	tests := []struct {
		name string
		has  bool
		err  error
		want bool
	}{
		{"hay bandeja", true, nil, true},
		{"sin watcher", false, nil, false},
		{"error de D-Bus", true, errors.New("sin bus"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var asked string
			got := hasOwner(func(n string) (bool, error) { asked = n; return tc.has, tc.err })
			if got != tc.want || asked != "org.kde.StatusNotifierWatcher" {
				t.Fatalf("got %v asked %q", got, asked)
			}
		})
	}
}

func TestStopWithoutStartIsSafe(t *testing.T) {
	var tr Tray
	tr.Stop()
	tr.Stop()
}
