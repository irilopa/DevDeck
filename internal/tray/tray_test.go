package tray

import "testing"

func TestStopWithoutStartIsSafe(t *testing.T) {
	var tr Tray
	tr.Stop()
	tr.Stop()
}
