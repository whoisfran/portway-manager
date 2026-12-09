package main

import (
	"fmt"
	"sort"
	"sync"
	"sync/atomic"

	wails "github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"portway-manager/models"
)

// maxTrayProfiles limita cuantas lineas de "perfiles activos" se
// muestran en el menu de la bandeja; si hay mas tuneles activos, el
// sobrante se resume en un ultimo item ("y N mas").
const maxTrayProfiles = 8

// windowHidden indica si la ventana principal esta oculta en la
// bandeja (por el boton de minimizar o por el hook de minimizado
// nativo). Se consulta antes de emitir una notificacion de sistema:
// solo tiene sentido avisar por ese canal cuando el usuario no esta ya
// viendo la ventana (y, por lo tanto, el aviso en pantalla del propio
// frontend).
var windowHidden atomic.Bool

// quitting is set by the tray Quit item. App.Quit closes every window,
// which fires WindowClosing; the hook must not cancel it in that case.
var quitting atomic.Bool

// mainWindow y systemTray se asignan en main antes de app.Run, es decir
// antes de que pueda dispararse cualquier callback que los use.
var (
	mainWindow *wails.WebviewWindow
	systemTray *wails.SystemTray
)

var (
	trayMenuMu sync.Mutex
	trayMenu   *wails.Menu
)

// trayState is the aggregate state of all tunnels shown by the tray icon
// (see applyTrayIcon in trayicon_*.go).
type trayState string

const (
	trayStateIdle      trayState = "idle"
	trayStateConnected trayState = "connected"
	trayStateRetrying  trayState = "retrying"
	trayStateError     trayState = "error"
)

// aggregateTrayState applies the priority retrying > connected > idle.
// Errors are not counted here: a failed tunnel is no longer in the
// service list (fail removes it), so trayErrored is tracked separately
// and persists until the user opens the window (see refreshTrayIcon).
func aggregateTrayState(tunnels []*models.Tunnel) trayState {
	state := trayStateIdle
	for _, t := range tunnels {
		switch t.Status {
		case "reconnecting":
			return trayStateRetrying
		case "running":
			state = trayStateConnected
		}
	}
	return state
}

// trayIconKey remembers the applied icon so it is not reloaded on every
// refresh.
var (
	trayCurrentState atomic.Value // trayState
	trayErrored      atomic.Bool
	trayIconMu       sync.Mutex
	trayIconKey      string
)

// refreshTrayIcon re-picks the tray icon; called when active tunnels
// change and when the system theme changes.
func refreshTrayIcon() {
	state, ok := trayCurrentState.Load().(trayState)
	if !ok {
		state = trayStateIdle
	}
	if trayErrored.Load() {
		state = trayStateError
	}
	applyTrayIcon(state)
}

// setTrayIcon aplica un icono solo si es distinto del actual.
func setTrayIcon(key string, apply func()) {
	trayIconMu.Lock()
	defer trayIconMu.Unlock()
	if key == trayIconKey {
		return
	}
	trayIconKey = key
	apply()
}

// trayDone se cierra al apagar la app para detener las goroutines de
// fondo (ver watchSystemTheme, watchTrayTheme y las notificaciones de
// Linux). No hay problema si el proceso termina sin llegar a cerrarlo.
var trayDone = make(chan struct{})

// setupTray arma el icono y el menu de la bandeja del sistema y engancha
// el minimizado nativo de la ventana. Se invoca antes de app.Run, por
// lo que mainWindow ya debe estar asignada.
func setupTray(wailsApp *wails.App, app *App) {
	systemTray = wailsApp.SystemTray.New()
	trayMenu = wails.NewMenu()
	systemTray.SetMenu(trayMenu)
	systemTray.SetTooltip("Portway Manager")
	refreshTrayIcon()
	watchTrayTheme()

	// En Windows y macOS el clic izquierdo no muestra el menu por
	// defecto (a diferencia del clic derecho), asi que se usa para
	// reabrir la ventana. En Linux depende de que el entorno de
	// escritorio soporte el metodo "Activate" del protocolo
	// StatusNotifierItem; donde no lo soporte, "Abrir" en el menu
	// sigue funcionando.
	systemTray.OnClick(showWindow)

	// Complementa al boton de minimizar del header propio (ver
	// App.HideToTray): la ventana no tiene marco nativo, pero el
	// sistema operativo/gestor de ventanas igual puede minimizarla por
	// otras vias (atajo de teclado, boton derecho sobre la barra de
	// tareas, etc). Para que "minimizar" ocurra siempre por la bandeja
	// sin importar como se disparo, se reemplaza por un ocultamiento.
	mainWindow.OnWindowEvent(events.Common.WindowMinimise, func(_ *wails.WindowEvent) {
		hideWindow()
	})

	// Closing the window (Alt+F4, window manager) only hides it; the app
	// exits solely through the tray Quit item.
	mainWindow.RegisterHook(events.Common.WindowClosing, func(e *wails.WindowEvent) {
		if quitting.Load() {
			return
		}
		e.Cancel()
		hideWindow()
	})

	refreshTrayProfiles(wailsApp, app)
}

// showWindow restaura la ventana principal desde la bandeja: la marca
// como visible y limpia cualquier estado de minimizado nativo que
// pudiera tener.
func showWindow() {
	if mainWindow == nil {
		return
	}
	windowHidden.Store(false)
	if trayErrored.Swap(false) {
		refreshTrayIcon()
	}
	mainWindow.Show()
	mainWindow.UnMinimise()
	mainWindow.Focus()
}

// hideWindow oculta la ventana principal sin cerrar la app: los
// tuneles activos siguen corriendo y la app se recupera desde el
// icono de la bandeja.
func hideWindow() {
	if mainWindow == nil {
		return
	}
	windowHidden.Store(true)
	mainWindow.Hide()
}

// watchTunnelStatus mantiene el resumen de perfiles activos de la
// bandeja al dia y, cuando la ventana esta oculta, refleja alli mismo
// los avisos de fallo que el frontend ya muestra como toast (ver
// frontend/src/stores/tunnels.ts) con una notificacion de sistema. Una
// desconexion manual ("stopped") no avisa: el usuario ya sabe que la
// pidio.
//
// Wails entrega a los listeners de Go los eventos emitidos desde Go
// con su payload original, de ahi que Data sea un *models.Tunnel.
func watchTunnelStatus(wailsApp *wails.App, app *App) {
	wailsApp.Event.On("tunnel:status", func(event *wails.CustomEvent) {
		tunnel, _ := event.Data.(*models.Tunnel)
		failedWhileHidden := tunnel != nil && tunnel.Status == "error" && windowHidden.Load()
		if failedWhileHidden {
			trayErrored.Store(true)
		}
		refreshTrayProfiles(wailsApp, app)

		if !failedWhileHidden {
			return
		}
		notifyTunnelEnded(app, tunnel)
	})
}

// openFromNotification reabre la ventana al hacer clic en la
// notificacion de un tunel con error y selecciona su perfil. Wails no
// reabre la ventana por su cuenta, hay que pedirselo explicitamente.
func openFromNotification(favoriteID string) {
	showWindow()
	if favoriteID != "" {
		wails.Get().Event.Emit("profile:select-requested", favoriteID)
	}
}

func notifyTunnelEnded(app *App, tunnel *models.Tunnel) {
	label := tunnelDisplayLabel(favoritesByID(app), tunnel)

	title := "Conexion interrumpida"
	body := label
	if tunnel.Message != "" {
		body = fmt.Sprintf("%s: %s", label, tunnel.Message)
	}

	sendNotification(tunnel.ID, title, body, tunnel.Request.FavoriteID)
}

// refreshTrayProfiles reconstruye el menu de la bandeja, incluido el
// resumen de "perfiles activos", a partir de los tuneles que sigue el
// TunnelService. Se ordenan por inicio para que la lista no cambie de
// orden en cada refresco (el mapa interno del servicio no garantiza
// ningun orden).
func refreshTrayProfiles(wailsApp *wails.App, app *App) {
	tunnels := app.tunnelService.List()
	sort.Slice(tunnels, func(i, j int) bool {
		return tunnels[i].StartedAt.Before(tunnels[j].StartedAt)
	})

	trayCurrentState.Store(aggregateTrayState(tunnels))
	refreshTrayIcon()

	favorites := favoritesByID(app)

	trayMenuMu.Lock()
	defer trayMenuMu.Unlock()

	trayMenu.Clear()
	trayMenu.Add("Abrir").
		SetTooltip("Mostrar la ventana de Portway Manager").
		OnClick(func(_ *wails.Context) { showWindow() })
	trayMenu.AddSeparator()

	if len(tunnels) == 0 {
		trayMenu.Add("Sin conexiones activas").SetEnabled(false)
	} else {
		trayMenu.Add(fmt.Sprintf("Perfiles activos (%d)", len(tunnels))).SetEnabled(false)
	}
	for i, t := range tunnels {
		if i >= maxTrayProfiles {
			break
		}
		trayMenu.Add(fmt.Sprintf("%s -> %d", tunnelDisplayLabel(favorites, t), t.Request.LocalPort)).SetEnabled(false)
	}
	if extra := len(tunnels) - maxTrayProfiles; extra > 0 {
		trayMenu.Add(fmt.Sprintf("y %d mas...", extra)).SetEnabled(false)
	}

	trayMenu.AddSeparator()
	trayMenu.Add("Salir").
		SetTooltip("Cerrar Portway Manager por completo (detiene los tuneles activos)").
		OnClick(func(_ *wails.Context) {
			quitting.Store(true)
			wailsApp.Quit()
		})

	systemTray.SetMenu(trayMenu)
}

// favoritesByID trae los perfiles guardados indexados por ID, para
// resolver el nombre real (Label) del perfil que origino cada tunel
// activo (ver TunnelRequest.FavoriteID). Un error al leer el almacen
// de perfiles no debe romper la bandeja: se degrada al nombre por
// instancia/perfil de AWS (ver tunnelLabel).
func favoritesByID(app *App) map[string]models.Favorite {
	favorites, err := app.profileService.List()
	if err != nil {
		return nil
	}
	byID := make(map[string]models.Favorite, len(favorites))
	for _, f := range favorites {
		byID[f.ID] = f
	}
	return byID
}

// tunnelLabel resuelve el nombre a mostrar para un tunel: el Label del
// perfil guardado que lo origino (lo que el usuario realmente le puso
// al perfil, p.ej. "Develop DB"). Si el perfil ya no existe (se borro
// mientras el tunel seguia activo) cae al nombre de la instancia, al
// host SSH o al perfil de AWS, para no dejar la bandeja con un
// renglon en blanco.
func tunnelLabel(favorites map[string]models.Favorite, t *models.Tunnel) string {
	if fav, ok := favorites[t.Request.FavoriteID]; ok && fav.Label != "" {
		return fav.Label
	}
	return t.Request.TargetLabel()
}

// tunnelTypeLabel es el prefijo corto que distingue de un vistazo, en
// el menu de la bandeja y en las notificaciones, si un tunel es una
// sesion SSM o una conexion SSH.
func tunnelTypeLabel(t models.FavoriteType) string {
	if t == models.FavoriteTypeSSH {
		return "SSH"
	}
	return "SSM"
}

// tunnelDisplayLabel combina el tipo de tunel con su nombre, p.ej.
// "SSM Database" o "SSH Bastion".
func tunnelDisplayLabel(favorites map[string]models.Favorite, t *models.Tunnel) string {
	return fmt.Sprintf("%s %s", tunnelTypeLabel(t.Request.Type), tunnelLabel(favorites, t))
}
