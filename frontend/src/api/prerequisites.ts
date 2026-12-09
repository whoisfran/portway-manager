import { App } from '@bindings/portway-manager';
import type { Prerequisites } from '@/types/domain';

export const prerequisitesApi = {
	check: async (): Promise<Prerequisites> => {
		const result = await App.CheckPrerequisites();
		return { ...result, message: result.message ?? [] };
	},
	/** Abre la documentacion de instalacion en el navegador del sistema (no en un enlace <a> dentro del webview). */
	openInstallDocs: (): Promise<void> => App.OpenAwsInstallDocs(),
};
