// Package tray añade un icono en la bandeja del sistema mediante el protocolo
// StatusNotifierItem (D-Bus, sin GTK). Si la sesión no tiene bandeja, Available
// devuelve false y la aplicación se comporta como sin bandeja.
package tray

import (
	"fmt"
	"sync"

	"fyne.io/systray"
	"github.com/godbus/dbus/v5"
)

const watcherName = "org.kde.StatusNotifierWatcher"

// Available comprueba si hay un StatusNotifierWatcher en la sesión. En GNOME
// requiere la extensión AppIndicator (viene activada en Ubuntu).
func Available() bool {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return false
	}
	defer conn.Close()
	return hasOwner(func(name string) (bool, error) {
		var has bool
		err := conn.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, name).Store(&has)
		return has, err
	})
}

// hasOwner existe separado para poder probar la lógica sin D-Bus.
func hasOwner(nameHasOwner func(string) (bool, error)) bool {
	has, err := nameHasOwner(watcherName)
	return err == nil && has
}

type Handlers struct {
	Show   func()
	Toggle func()
	Quit   func()
}

type Tray struct {
	mu      sync.Mutex
	started bool
	end     func()
}

// Start crea el icono. Debe llamarse solo si Available() es true.
func (t *Tray) Start(icon []byte, tooltip string, h Handlers) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.started {
		return fmt.Errorf("la bandeja ya está iniciada")
	}
	start, end := systray.RunWithExternalLoop(func() {
		systray.SetIcon(icon)
		systray.SetTitle("DevDeck")
		systray.SetTooltip(tooltip)
		systray.SetOnTapped(h.Toggle)
		show := systray.AddMenuItem("Mostrar DevDeck", "")
		systray.AddSeparator()
		quit := systray.AddMenuItem("Salir", "")
		go func() {
			for {
				select {
				case _, ok := <-show.ClickedCh:
					if !ok {
						return
					}
					h.Show()
				case _, ok := <-quit.ClickedCh:
					if !ok {
						return
					}
					h.Quit()
				}
			}
		}()
	}, func() {})
	start()
	t.started, t.end = true, end
	return nil
}

func (t *Tray) Stop() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.started && t.end != nil {
		t.end()
	}
	t.started = false
}
