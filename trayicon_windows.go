//go:build windows

package main

import (
	_ "embed"
	"time"

	"github.com/energye/systray"
	"golang.org/x/sys/windows/registry"
)

// Iconos de la bandeja en Windows: deben ser .ico (energye/systray los
// escribe a un archivo temporal y los carga con LoadImage), a
// diferencia de Linux/macOS que esperan PNG. "light"/"dark" se refiere
// al fondo de la barra de tareas: glifo negro y blanco respectivamente.
var (
	//go:embed build/tray/windows/tray-idle-light.ico
	trayIconIdleLight []byte
	//go:embed build/tray/windows/tray-idle-dark.ico
	trayIconIdleDark []byte
	//go:embed build/tray/windows/tray-connected-light.ico
	trayIconConnectedLight []byte
	//go:embed build/tray/windows/tray-connected-dark.ico
	trayIconConnectedDark []byte
	//go:embed build/tray/windows/tray-retrying-light.ico
	trayIconRetryingLight []byte
	//go:embed build/tray/windows/tray-retrying-dark.ico
	trayIconRetryingDark []byte
	//go:embed build/tray/windows/tray-error-light.ico
	trayIconErrorLight []byte
	//go:embed build/tray/windows/tray-error-dark.ico
	trayIconErrorDark []byte
)

// trayIcons indexes the ICOs by state as [light taskbar (black glyph),
// dark taskbar (white glyph)].
var trayIcons = map[trayState][2][]byte{
	trayStateIdle:      {trayIconIdleLight, trayIconIdleDark},
	trayStateConnected: {trayIconConnectedLight, trayIconConnectedDark},
	trayStateRetrying:  {trayIconRetryingLight, trayIconRetryingDark},
	trayStateError:     {trayIconErrorLight, trayIconErrorDark},
}

// applyTrayIcon picks the icon for the aggregate state, in the variant
// that contrasts with the taskbar.
func applyTrayIcon(state trayState) {
	variant, key := 1, "dark"
	if taskbarUsesLightTheme() {
		variant, key = 0, "light"
	}
	icon := trayIcons[state][variant]
	setTrayIcon(string(state)+"-"+key, func() { systray.SetIcon(icon) })
}

// taskbarUsesLightTheme lee el tema de la barra de tareas
// (SystemUsesLightTheme), que es independiente del de las apps
// (AppsUseLightTheme). Sin el valor (Windows antiguos) se asume barra
// oscura, que es la de siempre.
func taskbarUsesLightTheme() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()

	v, _, err := k.GetIntegerValue("SystemUsesLightTheme")
	return err == nil && v == 1
}

// watchTrayTheme revisa periodicamente el tema de la barra de tareas
// para cambiar el icono en caliente; setTrayIcon evita recargarlo si
// no cambio nada.
func watchTrayTheme() {
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-trayDone:
				return
			case <-ticker.C:
				refreshTrayIcon()
			}
		}
	}()
}
