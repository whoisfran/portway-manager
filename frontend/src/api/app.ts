import { App } from '@bindings/portway-manager';
import type { AppSettings, UpdateInfo } from '@/types/domain';

export const appApi = {
	/** Version de la app (ver main.go: "dev" fuera de un build de release). */
	getVersion: (): Promise<string> => App.GetVersion(),
	getSettings: (): Promise<AppSettings> => App.GetSettings(),
	saveSettings: (settings: AppSettings): Promise<AppSettings> => App.SaveSettings(settings),
	/** Consulta el ultimo release publicado en GitHub; no descarga ni instala nada. */
	checkForUpdates: (): Promise<UpdateInfo> => App.CheckForUpdates(),
	/** Abre la pagina del release en el navegador del sistema. */
	openUpdateUrl: (url: string): Promise<void> => App.OpenUpdateURL(url),
};
