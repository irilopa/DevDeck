//go:build !windows

package alerts

// NewPlatformNotifier devuelve el notificador nativo del sistema: notify-send.
func NewPlatformNotifier() Notifier { return NewNotifySend() }
