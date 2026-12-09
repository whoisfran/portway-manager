import { App } from '@bindings/portway-manager';
import type { AwsDefaults, ManagedInstance } from '@/types/domain';

/**
 * Adaptador sobre los bindings de Wails para el entorno de AWS local:
 * los perfiles configurados en ~/.aws, las regiones disponibles y las
 * instancias administradas por SSM para un perfil/region dado.
 */
export const awsEnvironmentApi = {
	listProfiles: async (): Promise<string[]> => (await App.ListAwsProfiles()) ?? [],
	listRegions: async (): Promise<string[]> => (await App.ListAwsRegions()) ?? [],
	listInstances: async (profile: string, region: string): Promise<ManagedInstance[]> =>
		(await App.ListManagedInstances(profile, region)) ?? [],
	getDefaults: (): Promise<AwsDefaults> => App.GetAwsDefaults(),
	/** Solo informativo (SSO / rol asumido / claves de acceso); no afecta como se inicia el tunel. */
	getAuthMethod: (profile: string): Promise<string> => App.GetAwsAuthMethod(profile),
};
