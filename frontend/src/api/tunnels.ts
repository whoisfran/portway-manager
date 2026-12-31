import { App } from '@bindings/portway-manager';
import type { LogEntry, PortStatus, Tunnel } from '@/types/domain';

/** Adaptador sobre los bindings de Wails para el ciclo de vida de los tuneles. */
export const tunnelsApi = {
	list: async (): Promise<Tunnel[]> => ((await App.ListActiveTunnels()) ?? []).filter((t) => t !== null),
	/** No existe conexion rapida: un tunel siempre nace de un perfil ya guardado (ver favoriteId). */
	start: async (favoriteId: string): Promise<Tunnel> => (await App.StartTunnel(favoriteId)) as Tunnel,
	stop: (id: string): Promise<void> => App.StopTunnel(id),
	stopAll: (): Promise<void> => App.StopAllTunnels(),
	/** Solo lectura: no reserva el puerto, pensado para validar mientras se llena el formulario. */
	checkPort: (localPort: number): Promise<PortStatus> => App.CheckLocalPort(localPort),
	logs: async (favoriteId: string): Promise<LogEntry[]> => (await App.GetTunnelLogs(favoriteId)) ?? [],
	clearLogs: (favoriteId: string): Promise<void> => App.ClearTunnelLogs(favoriteId),
};
