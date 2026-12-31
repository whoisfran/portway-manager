package main

import (
	"context"
	"log"
	"os"
	"path/filepath"

	wails "github.com/wailsapp/wails/v3/pkg/application"

	"portway-manager/internal/application"
	"portway-manager/internal/domain"
	"portway-manager/models"
)

// App es el adaptador que Wails expone al frontend. No contiene
// logica de negocio: cada metodo traduce una llamada del frontend en
// una llamada al puerto correspondiente de application/domain.
type App struct {
	ctx context.Context

	tunnelService          application.TunnelService
	profileService         application.ProfileService
	profileTransferService application.ProfileTransferService
	profileExportGateway   domain.ProfileExportGateway
	prerequisitesChecker   domain.PrerequisitesChecker
	awsProfileLister       domain.AWSProfileLister
	instanceLister         domain.InstanceLister
	tunnelStrategies       domain.TunnelStrategyRegistry
	settingsRepository     domain.SettingsRepository
	updateChecker          domain.UpdateChecker
	logStore               domain.TunnelLogStore
}

func NewApp(
	tunnelService application.TunnelService,
	profileService application.ProfileService,
	profileTransferService application.ProfileTransferService,
	profileExportGateway domain.ProfileExportGateway,
	prerequisitesChecker domain.PrerequisitesChecker,
	awsProfileLister domain.AWSProfileLister,
	instanceLister domain.InstanceLister,
	tunnelStrategies domain.TunnelStrategyRegistry,
	settingsRepository domain.SettingsRepository,
	updateChecker domain.UpdateChecker,
	logStore domain.TunnelLogStore,
) *App {
	return &App{
		tunnelService:          tunnelService,
		profileService:         profileService,
		profileTransferService: profileTransferService,
		profileExportGateway:   profileExportGateway,
		prerequisitesChecker:   prerequisitesChecker,
		awsProfileLister:       awsProfileLister,
		instanceLister:         instanceLister,
		tunnelStrategies:       tunnelStrategies,
		settingsRepository:     settingsRepository,
		updateChecker:          updateChecker,
		logStore:               logStore,
	}
}

// ServiceStartup se ejecuta al arrancar Wails; el contexto vive hasta
// justo antes del apagado y lo usan las consultas a AWS.
func (a *App) ServiceStartup(ctx context.Context, _ wails.ServiceOptions) error {
	a.ctx = ctx
	return nil
}

// ServiceShutdown se ejecuta al cerrar la app: detiene los tuneles
// activos para no dejar procesos "aws ssm start-session" huerfanos.
func (a *App) ServiceShutdown() error {
	persistMainWindowState()
	err := a.tunnelService.StopAll()
	close(trayDone)
	return err
}

// HideToTray oculta la ventana principal en la bandeja del sistema en
// vez de cerrarla: el proceso sigue corriendo (los tuneles activos no
// se interrumpen) y la ventana se recupera dando clic en el icono de
// la bandeja o en "Abrir" de su menu (ver tray.go). La usa el boton
// de cerrar del header propio (ver AppHeader.vue).
func (a *App) HideToTray() {
	hideWindow()
}

func (a *App) CheckPrerequisites() models.Prerequisites {
	return a.prerequisitesChecker.Check()
}

// GetVersion expone la version de la app (ver main.go, sobreescrita en
// build time con -ldflags "-X main.version=..." por los workflows de
// release) para que el usuario la vea en Ajustes y la incluya al
// reportar un problema.
func (a *App) GetVersion() string {
	return version
}

// GetSettings expone los ajustes globales de la app (ver Ajustes en el
// frontend), como la reconexion automatica de tuneles.
func (a *App) GetSettings() (models.AppSettings, error) {
	return a.settingsRepository.Get()
}

func (a *App) SaveSettings(settings models.AppSettings) (models.AppSettings, error) {
	return a.settingsRepository.Save(settings)
}

// CheckForUpdates consulta el ultimo release publicado en GitHub (ver
// domain.UpdateChecker); la llama tanto el chequeo automatico al
// iniciar (ver main.go) como el boton manual en Ajustes.
func (a *App) CheckForUpdates() (models.UpdateInfo, error) {
	return a.updateChecker.Check(version)
}

// OpenUpdateURL abre en el navegador del usuario la pagina del release
// de GitHub que CheckForUpdates encontro. Esta app no se autoactualiza
// -- el usuario baja e instala la version nueva el mismo.
func (a *App) OpenUpdateURL(url string) {
	openURL(url)
}

func openURL(url string) {
	if err := wails.Get().Browser.OpenURL(url); err != nil {
		log.Printf("no se pudo abrir %s en el navegador: %v", url, err)
	}
}

// ---------- Perfiles y regiones de AWS ----------

func (a *App) ListAwsProfiles() ([]string, error) {
	return a.awsProfileLister.ListProfiles()
}

func (a *App) ListAwsRegions() []string {
	return domain.SupportedRegions
}

// GetAwsDefaults permite al frontend preseleccionar el perfil/region
// de un formulario nuevo con lo que la AWS CLI usaria por defecto.
func (a *App) GetAwsDefaults() models.AWSDefaults {
	return a.awsProfileLister.Defaults()
}

// GetAwsAuthMethod describe como se autentica un perfil de AWS local
// (SSO, rol asumido, claves de acceso, etc.), solo informativo para
// el detalle de una conexion.
func (a *App) GetAwsAuthMethod(profile string) string {
	return a.awsProfileLister.AuthMethod(profile)
}

// ---------- Instancias EC2/SSM ----------

func (a *App) ListManagedInstances(profile, region string) ([]models.Instance, error) {
	return a.instanceLister.List(a.ctx, profile, region)
}

// ---------- Tuneles ----------

// StartTunnel arranca un tunel a partir de un perfil de conexion ya
// guardado: no existe una conexion "rapida" sin guardar antes, asi
// que el frontend solo manda el ID del perfil (ver ConnectionProfile
// en el frontend) y aqui se construye el TunnelRequest a partir de el
// -- el perfil guardado es la unica fuente de verdad para esos datos,
// en vez de que el frontend tenga que reenviarlos por su cuenta.
func (a *App) StartTunnel(favoriteID string) (*models.Tunnel, error) {
	favorite, err := a.profileService.Get(favoriteID)
	if err != nil {
		return nil, err
	}

	strategy, err := a.tunnelStrategies.Strategy(favorite.Type)
	if err != nil {
		return nil, err
	}

	return a.tunnelService.Start(strategy.BuildRequest(favorite))
}

func (a *App) StopTunnel(id string) error {
	return a.tunnelService.Stop(id)
}

// StopAllTunnels detiene todos los tuneles activos, sean SSM o SSH.
func (a *App) StopAllTunnels() error {
	return a.tunnelService.StopAll()
}

func (a *App) ListActiveTunnels() []*models.Tunnel {
	return a.tunnelService.List()
}

// CheckLocalPort permite al frontend validar un puerto mientras el
// usuario llena el formulario, antes de intentar iniciar el tunel.
// PortStatus.InUseBySameApp distingue si conviene solo un aviso (otro
// tunel de esta app ya usa el puerto, y el usuario podria detenerlo) o
// si hay que pedirle que elija otro puerto (lo ocupa el sistema).
func (a *App) CheckLocalPort(port int) models.PortStatus {
	return a.tunnelService.CheckPort(port)
}

// GetTunnelLogs returns the stored log of a connection, oldest first.
func (a *App) GetTunnelLogs(favoriteID string) ([]models.LogEntry, error) {
	return a.logStore.Read(favoriteID)
}

func (a *App) ClearTunnelLogs(favoriteID string) error {
	return a.logStore.Clear(favoriteID)
}

// ---------- Perfiles de conexion guardados ----------

func (a *App) ListFavorites() ([]models.Favorite, error) {
	return a.profileService.List()
}

func (a *App) SaveFavorite(fav models.Favorite) (models.Favorite, error) {
	return a.profileService.Save(fav)
}

func (a *App) DeleteFavorite(id string) error {
	return a.profileService.Delete(id)
}

// ExportFavorites deja que el usuario elija donde guardar sus
// perfiles de conexion, para compartirlos con alguien mas. El archivo
// nunca incluye el perfil de AWS local de cada uno (ver
// ProfileTransferService): quien lo importe debera elegir el suyo.
// Devuelve una ruta vacia (sin error) si el usuario cierra el dialogo
// sin elegir nada.
func (a *App) ExportFavorites() (string, error) {
	path, err := wails.Get().Dialog.SaveFileWithOptions(&wails.SaveFileDialogOptions{
		Title:    "Exportar perfiles de conexión",
		Filename: "portway-manager-perfiles.json",
		Filters: []wails.FileFilter{
			{DisplayName: "JSON (*.json)", Pattern: "*.json"},
		},
		Window: mainWindow,
	}).PromptForSingleSelection()
	if err != nil || path == "" {
		return "", err
	}

	export, err := a.profileTransferService.Export()
	if err != nil {
		return "", err
	}
	if err := a.profileExportGateway.Save(path, export); err != nil {
		return "", err
	}
	return path, nil
}

// ImportFavorites deja que el usuario elija un archivo exportado
// previamente y agrega esos perfiles a su lista (nunca la reemplaza).
// Devuelve un ImportResult vacio (sin error) si el usuario cierra el
// dialogo sin elegir nada.
func (a *App) ImportFavorites() (models.ImportResult, error) {
	path, err := wails.Get().Dialog.OpenFileWithOptions(&wails.OpenFileDialogOptions{
		Title: "Importar perfiles de conexión",
		Filters: []wails.FileFilter{
			{DisplayName: "JSON (*.json)", Pattern: "*.json"},
		},
		Window: mainWindow,
	}).PromptForSingleSelection()
	if err != nil || path == "" {
		return models.ImportResult{}, err
	}

	export, err := a.profileExportGateway.Load(path)
	if err != nil {
		return models.ImportResult{}, err
	}
	return a.profileTransferService.Import(export)
}

// ---------- Formulario de conexion SSH ----------

// PickPrivateKeyFile abre un dialogo nativo para elegir el archivo de
// la llave privada de una conexion SSH, en vez de que el usuario
// tenga que escribir la ruta a mano (y arriesgarse a un typo). Si
// existe ~/.ssh, el dialogo abre ahi de entrada -- es donde suelen
// vivir estas llaves. Devuelve una ruta vacia (sin error) si el
// usuario cierra el dialogo sin elegir nada.
func (a *App) PickPrivateKeyFile() (string, error) {
	options := &wails.OpenFileDialogOptions{
		Title: "Seleccionar llave privada SSH",
		// Muchos gestores de llaves (~/.ssh) son directorios ocultos;
		// sin esto el usuario no podria ni navegar hasta sus llaves.
		ShowHiddenFiles: true,
		Window:          mainWindow,
	}
	if home, err := os.UserHomeDir(); err == nil {
		if sshDir := filepath.Join(home, ".ssh"); dirExists(sshDir) {
			options.Directory = sshDir
		}
	}
	return wails.Get().Dialog.OpenFileWithOptions(options).PromptForSingleSelection()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// ---------- Documentacion ----------

// OpenAwsInstallDocs abre en el navegador del usuario la
// documentacion de instalacion de AWS CLI y del Session Manager
// Plugin, usadas cuando CheckPrerequisites reporta que falta alguno.
func (a *App) OpenAwsInstallDocs() {
	for _, url := range domain.PrerequisitesDocs {
		openURL(url)
	}
}
