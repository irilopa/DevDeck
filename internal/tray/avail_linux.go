//go:build linux

package tray

import "github.com/godbus/dbus/v5"

const watcherName = "org.kde.StatusNotifierWatcher"

// Available comprueba si hay un StatusNotifierWatcher en la sesión. En GNOME
// requiere la extensión AppIndicator (viene activada en Ubuntu).
func Available() bool {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return false
	}
	defer func() { _ = conn.Close() }()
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
