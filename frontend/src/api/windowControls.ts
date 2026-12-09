import { App } from '@bindings/portway-manager';
import { Window } from '@wailsio/runtime';

/** Adaptador sobre los controles de ventana nativos, para la barra de titulo personalizada (ventana sin marco). */
export const windowControlsApi = {
	// La ventana no tiene marco nativo (Frameless), asi que minimizarla
	// de verdad la dejaria sin forma de recuperarse: en su lugar se
	// oculta a la bandeja del sistema (ver tray.go), de donde se
	// recupera con un clic en el icono o en "Abrir" de su menu.
	minimise: (): Promise<void> => App.HideToTray(),
	toggleMaximise: (): void => void Window.ToggleMaximise(),
	isMaximised: (): Promise<boolean> => Window.IsMaximised(),
	// Cerrar tambien oculta a la bandeja: la app solo sale desde "Salir" en su menu.
	close: (): Promise<void> => App.HideToTray(),
};
