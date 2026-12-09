import { App } from '@bindings/portway-manager';
import type { Favorite } from '@bindings/portway-manager/models';
import type { ConnectionProfile, ImportResult } from '@/types/domain';

// Los bindings tipan type/environment/authMethod como enums y las listas
// como nullable; ConnectionProfile los mantiene como string abierto.
/** Adaptador sobre los bindings de Wails para los perfiles de conexion guardados. */
export const profilesApi = {
	list: async (): Promise<ConnectionProfile[]> => (await App.ListFavorites()) ?? [],
	save: (profile: ConnectionProfile): Promise<ConnectionProfile> => App.SaveFavorite(profile as Favorite),
	remove: (id: string): Promise<void> => App.DeleteFavorite(id),
	/** Abre el dialogo nativo de guardado; devuelve la ruta elegida, o cadena vacia si el usuario cancelo. */
	export: (): Promise<string> => App.ExportFavorites(),
	/** Abre el dialogo nativo de apertura; importedCount es 0 si el usuario cancelo. */
	import: async (): Promise<ImportResult> => {
		const result = await App.ImportFavorites();
		return { ...result, failures: result.failures ?? [] };
	},
	/** Abre el dialogo nativo para elegir la llave privada SSH; cadena vacia si el usuario cancelo. */
	pickPrivateKeyFile: (): Promise<string> => App.PickPrivateKeyFile(),
};
