//go:build windows

package main

import _ "embed"

// El área de notificación de Windows exige formato ICO.
//
//go:embed assets/icon.ico
var trayIcon []byte
