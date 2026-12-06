//go:build windows

package alerts

import (
	"context"
	"os"
	"os/exec"
	"time"
)

// Los textos viajan en variables de entorno, nunca dentro del script, así no
// pueden inyectar código en PowerShell. El script los escapa para el XML del toast.
const toastScript = `
[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null
[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] | Out-Null
$t = [System.Security.SecurityElement]::Escape($env:DEVDECK_TITLE)
$b = [System.Security.SecurityElement]::Escape($env:DEVDECK_BODY)
$xml = New-Object Windows.Data.Xml.Dom.XmlDocument
$xml.LoadXml("<toast><visual><binding template='ToastGeneric'><text>$t</text><text>$b</text></binding></visual></toast>")
$toast = [Windows.UI.Notifications.ToastNotification]::new($xml)
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('DevDeck').Show($toast)
`

// NewPlatformNotifier devuelve el notificador nativo del sistema: toast de Windows.
func NewPlatformNotifier() Notifier { return windowsToast{} }

type windowsToast struct{}

func (windowsToast) Notify(ctx context.Context, title, body string, _ bool) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", toastScript)
	cmd.Env = append(os.Environ(), "DEVDECK_TITLE="+clean(title), "DEVDECK_BODY="+clean(body))
	return cmd.Run()
}
