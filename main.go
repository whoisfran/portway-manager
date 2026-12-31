package main

import (
	"embed"
	"log"
	"sync"
	"time"

	wails "github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"portway-manager/internal/application"
	"portway-manager/internal/infrastructure"
	"portway-manager/internal/infrastructure/ssh"
	"portway-manager/internal/infrastructure/ssm"
)

//go:embed all:frontend/dist
var assets embed.FS

// version se sobreescribe en tiempo de build (-ldflags "-X main.version=v1.2.3")
// desde los workflows de release; en desarrollo queda como "dev".
var version = "dev"

// githubRepo identifica, como "owner/repo", el repositorio de GitHub
// cuyos Releases se consultan para avisar de actualizaciones (ver
// internal/infrastructure/github_update_checker.go). Igual que
// version, se puede sobreescribir en build time (-ldflags
// "-X main.githubRepo=otro-owner/otro-repo") sin tocar este archivo --
// por si este codigo se reusa en un fork bajo otro owner/repo.
var githubRepo = "whoisfran/portway-manager"

func main() {
	log.Printf("Portway Manager %s", version)

	// Composition root: aqui, y solo aqui, se conectan los adaptadores
	// de infraestructura con los casos de uso de application. Nada
	// mas en el proyecto conoce estos tipos concretos.
	profileStore, err := infrastructure.NewJSONProfileStore()
	if err != nil {
		log.Fatalf("no se pudo inicializar el almacen de perfiles: %v", err)
	}

	settingsStore, err := infrastructure.NewJSONSettingsStore()
	if err != nil {
		log.Fatalf("no se pudo inicializar los ajustes de la app: %v", err)
	}

	logStore, err := infrastructure.NewJSONLLogStore()
	if err != nil {
		log.Fatalf("no se pudo inicializar el almacen de logs: %v", err)
	}

	tunnelStrategies := infrastructure.NewTunnelStrategyRegistry(
		ssm.NewTunnelStrategy(),
		ssh.NewTunnelStrategy(),
	)

	eventPublisher := infrastructure.NewWailsEventPublisher()
	portChecker := infrastructure.NewTCPPortAvailabilityChecker()
	instanceLister := ssm.NewAWSInstanceLister()
	prerequisitesChecker := ssm.NewPrerequisitesChecker()
	awsProfileLister := infrastructure.NewLocalAWSProfileLister()
	profileExportGateway := infrastructure.NewJSONProfileExportGateway()
	secretStore := infrastructure.NewOSKeyringSecretStore()
	updateChecker := infrastructure.NewGitHubUpdateChecker(githubRepo)

	profileService := application.NewProfileService(profileStore, tunnelStrategies, secretStore, logStore)

	portway := NewApp(
		application.NewTunnelService(tunnelStrategies, eventPublisher, portChecker, settingsStore, logStore),
		profileService,
		application.NewProfileTransferService(profileService),
		profileExportGateway,
		prerequisitesChecker,
		awsProfileLister,
		instanceLister,
		tunnelStrategies,
		settingsStore,
		updateChecker,
		logStore,
	)

	wailsApp := wails.New(wails.Options{
		Name:        "Portway Manager",
		Description: "Cliente de escritorio para gestionar perfiles de conexion y abrir tuneles de port-forwarding via AWS Systems Manager (SSM) o SSH",
		Services: append(
			[]wails.Service{wails.NewService(portway)},
			notificationServices()...,
		),
		Assets: wails.AssetOptions{
			Handler: wails.AssetFileServerFS(assets),
		},
		// Red de seguridad para cuando el icono de la bandeja no logra
		// registrarse (p.ej. GNOME sin la extension "AppIndicator and
		// KStatusNotifierItem Support": ahi el registro falla en
		// silencio, sin ninguna forma de detectarlo desde el codigo, y
		// la ventana oculta se queda sin nadie que la reabra). Si el
		// usuario intenta abrir la app de nuevo mientras ya hay una
		// instancia corriendo, en vez de una segunda ventana se
		// muestra la que ya estaba oculta.
		SingleInstance: &wails.SingleInstanceOptions{
			UniqueID: "portway-manager-3f2504e0-4f89-11d3-9a0c-0305e82c3301",
			OnSecondInstanceLaunch: func(_ wails.SecondInstanceData) {
				showWindow()
			},
		},
		Linux: wails.LinuxOptions{
			// Debe coincidir con el nombre del .desktop y StartupWMClass; el
			// ProgramName (app_id de Wayland / WM_CLASS) hereda este valor.
			ApplicationID: "io.github.whoisfran.PortwayManager",
		},
	})

	initialState := defaultWindowState()
	if path, err := windowStatePath(); err == nil {
		initialState = loadWindowState(path)
	}

	mainWindow = wailsApp.Window.NewWithOptions(wails.WebviewWindowOptions{
		Name:      "main",
		Title:     "Portway Manager",
		Width:     initialState.Width,
		Height:    initialState.Height,
		MinWidth:  minWindowWidth,
		MinHeight: minWindowHeight,
		// Sin marco nativo: la barra de titulo (icono, titulo, maximizar/
		// cerrar) la dibuja el frontend (ver AppHeader.vue).
		Frameless: true,
		// Starts hidden and is shown on app:ready, so the webview's blank
		// first paint is never visible.
		Hidden:          true,
		InitialPosition: wails.WindowCentered,
		URL:             "/",
		// Ventana completamente transparente: las esquinas redondeadas las
		// dibuja el CSS (ver #app en main.css), no el sistema operativo.
		// macOS y Windows 11 redondean solos las ventanas normales, pero
		// eso depende de cada OS/version -- Linux no lo hace nunca. Al
		// pintar el redondeado nosotros mismos se ve igual en los tres,
		// sin depender de lo que cada uno decida hacer por su cuenta.
		BackgroundType:   wails.BackgroundTypeTransparent,
		BackgroundColour: wails.NewRGBA(0, 0, 0, 0),
		Linux: wails.LinuxWindow{
			WindowIsTranslucent: true,
		},
	})

	trackMainWindowState(mainWindow)
	setupTray(wailsApp, portway)
	watchTunnelStatus(wailsApp, portway)
	initNotifications()

	var showOnce sync.Once
	showWhenReady := func() {
		showOnce.Do(func() {
			if initialState.Maximised {
				mainWindow.Maximise()
			}
			showWindow()
		})
	}
	wailsApp.Event.On("app:ready", func(_ *wails.CustomEvent) { showWhenReady() })

	wailsApp.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(_ *wails.ApplicationEvent) {
		// Fallback so a frontend failure never leaves an invisible app.
		time.AfterFunc(3*time.Second, showWhenReady)
		go watchSystemTheme()
		go checkForUpdatesOnStartup(portway)
	})

	if err := wailsApp.Run(); err != nil {
		log.Fatalf("Error: %v", err)
	}
}
