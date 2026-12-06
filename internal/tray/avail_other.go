//go:build !linux

package tray

// Available: Windows siempre tiene área de notificación.
func Available() bool { return true }
