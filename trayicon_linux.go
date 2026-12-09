//go:build linux

package main

import (
	_ "embed"
	"os"
	"strings"

	"github.com/energye/systray"
)

// Iconos de la bandeja en Linux: energye/systray decodifica estos
// bytes como PNG (a diferencia de Windows, que espera un .ico). Se usa
// la variante de 44px para que se vea nitida en pantallas HiDPI; el
// panel la escala al tamano que necesite.
var (
	//go:embed build/tray/linux/tray-idle-white-44.png
	trayIconIdleWhite []byte
	//go:embed build/tray/linux/tray-idle-black-44.png
	trayIconIdleBlack []byte
	//go:embed build/tray/linux/tray-connected-white-44.png
	trayIconConnectedWhite []byte
	//go:embed build/tray/linux/tray-connected-black-44.png
	trayIconConnectedBlack []byte
	//go:embed build/tray/linux/tray-retrying-white-44.png
	trayIconRetryingWhite []byte
	//go:embed build/tray/linux/tray-retrying-black-44.png
	trayIconRetryingBlack []byte
	//go:embed build/tray/linux/tray-error-white-44.png
	trayIconErrorWhite []byte
	//go:embed build/tray/linux/tray-error-black-44.png
	trayIconErrorBlack []byte
)

// trayIcons indexes the PNGs by state as [dark panel (white glyph),
// light panel (black glyph)].
var trayIcons = map[trayState][2][]byte{
	trayStateIdle:      {trayIconIdleWhite, trayIconIdleBlack},
	trayStateConnected: {trayIconConnectedWhite, trayIconConnectedBlack},
	trayStateRetrying:  {trayIconRetryingWhite, trayIconRetryingBlack},
	trayStateError:     {trayIconErrorWhite, trayIconErrorBlack},
}

// applyTrayIcon picks the icon for the aggregate state, in the variant
// that contrasts with the panel background.
func applyTrayIcon(state trayState) {
	variant, key := 1, "black"
	if trayPanelIsDark() {
		variant, key = 0, "white"
	}
	icon := trayIcons[state][variant]
	setTrayIcon(string(state)+"-"+key, func() { systray.SetIcon(icon) })
}

// trayPanelIsDark decide el fondo sobre el que se dibuja el icono. La
// barra superior de GNOME es oscura aun con el tema claro, asi que
// ahi siempre va el glifo blanco (el negro quedaria invisible); en el
// resto de escritorios (KDE, etc.) el panel sigue al tema del sistema.
func trayPanelIsDark() bool {
	if strings.Contains(strings.ToUpper(os.Getenv("XDG_CURRENT_DESKTOP")), "GNOME") {
		return true
	}
	return systemPrefersDark()
}

// watchTrayTheme no hace nada en Linux: watchSystemTheme (ver
// systemtheme_linux.go) ya detecta los cambios de tema en caliente y
// refresca el icono desde ahi.
func watchTrayTheme() {}
