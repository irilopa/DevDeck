package alerts

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

// ErrUnavailable indica que el sistema no tiene notify-send (paquete libnotify-bin).
var ErrUnavailable = errors.New("notify-send no está instalado (paquete libnotify-bin)")

// Notifier envía una notificación de escritorio.
type Notifier interface {
	Notify(ctx context.Context, title, body string, urgent bool) error
}

// NotifySend usa la CLI de libnotify. Los textos van como argumentos, sin shell.
type NotifySend struct {
	lookPath func(string) (string, error)
	run      func(ctx context.Context, name string, args ...string) error
}

func NewNotifySend() *NotifySend {
	return &NotifySend{
		lookPath: exec.LookPath,
		run: func(ctx context.Context, name string, args ...string) error {
			return exec.CommandContext(ctx, name, args...).Run()
		},
	}
}

// clean elimina caracteres de control: los textos incluyen datos del sistema (puntos de montaje).
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, s)
}

func (n *NotifySend) Notify(ctx context.Context, title, body string, urgent bool) error {
	path, err := n.lookPath("notify-send")
	if err != nil {
		return ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	urgency := "normal"
	if urgent {
		urgency = "critical"
	}
	return n.run(ctx, path, "-a", "DevDeck", "-u", urgency, "-i", "dialog-warning", "-t", "10000", "--", clean(title), clean(body))
}
