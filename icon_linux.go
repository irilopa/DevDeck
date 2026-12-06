//go:build !windows

package main

import _ "embed"

//go:embed assets/icon-64.png
var trayIcon []byte
