package dockerx

import (
	"context"
	"strings"
	"time"
)

// Relevant descarta eventos que no cambian lo que se ve en pantalla: cada
// `docker exec` genera varios y haría refrescar la lista sin motivo.
func Relevant(e Event) bool {
	switch e.Type {
	case "container", "image", "volume", "network":
	default:
		return false
	}
	if strings.HasPrefix(e.Action, "exec_") {
		return false
	}
	switch e.Action {
	case "attach", "resize", "top", "export", "archive-path", "extract-to-dir":
		return false
	}
	return true
}

// WatchConfig agrupa tiempos para poder acortarlos en tests.
type WatchConfig struct {
	Debounce  time.Duration // agrupa ráfagas (p. ej. `compose up`) en una sola señal
	Reconnect time.Duration // espera antes de volver a suscribirse tras un corte
}

var DefaultWatch = WatchConfig{Debounce: 250 * time.Millisecond, Reconnect: 2 * time.Second}

// Watch escucha los eventos del daemon y emite una señal por cada ráfaga
// relevante; el consumidor vuelve a leer el estado. Si el flujo se corta (el
// daemon se reinició) se reconecta y emite una señal para resincronizar. El
// canal se cierra cuando ctx se cancela.
func Watch(ctx context.Context, c Client, cfg WatchConfig) <-chan struct{} {
	out := make(chan struct{}, 1)
	signal := func() {
		select {
		case out <- struct{}{}:
		default: // ya hay una señal pendiente: se fusionan
		}
	}

	go func() {
		defer close(out)
		first := true
		for ctx.Err() == nil {
			sctx, cancel := context.WithCancel(ctx)
			events, errs := c.Events(sctx)
			if !first {
				signal() // resincroniza tras la reconexión
			}
			first = false
			pump(sctx, events, errs, cfg.Debounce, signal)
			cancel()

			select {
			case <-ctx.Done():
				return
			case <-time.After(cfg.Reconnect):
			}
		}
	}()
	return out
}

// pump consume eventos hasta que el flujo falle o se cierre.
func pump(ctx context.Context, events <-chan Event, errs <-chan error, debounce time.Duration, signal func()) {
	var timer *time.Timer
	var fire <-chan time.Time
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-errs:
			if ok || errs == nil {
				// Un error cierra el flujo; si el canal se cerró sin error, también.
			}
			return
		case e, ok := <-events:
			if !ok {
				return
			}
			if !Relevant(e) {
				continue
			}
			if timer == nil {
				timer = time.NewTimer(debounce)
				fire = timer.C
			}
		case <-fire:
			timer, fire = nil, nil
			signal()
		}
	}
}
