import { App } from '@bindings/portway-manager';
import { Window } from '@wailsio/runtime';

/** Adaptador sobre los controles de ventana nativos, para la barra de titulo personalizada (ventana sin marco). */
export const windowControlsApi = {
	toggleMaximise: (): void => void Window.ToggleMaximise(),
	isMaximised: (): Promise<boolean> => Window.IsMaximised(),
	// Cerrar tambien oculta a la bandeja: la app solo sale desde "Salir" en su menu.
	close: (): Promise<void> => App.HideToTray(),
};
