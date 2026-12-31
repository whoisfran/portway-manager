import { onTunnelLog, onTunnelStatusChanged } from '@/api/events';
import { tunnelsApi } from '@/api/tunnels';
import type { ConnectionProfile, LogEntry, PortStatus, Tunnel, TunnelLogLine } from '@/types/domain';
import { defineStore } from 'pinia';
import { computed, ref, shallowRef } from 'vue';

export const MAX_LOG_LINES = 5000;
const TERMINAL_STATUSES = new Set(['stopped', 'error']);

/**
 * Estado de los tuneles activos. Se mantiene en vivo suscribiendose a
 * los eventos "tunnel:status"/"tunnel:log" que emite el backend
 * (subscribe() es idempotente: puede llamarse desde varios componentes
 * sin duplicar la suscripcion). Cuando un tunel llega a un estado
 * terminal (detenido o con error) el backend ya lo retiro de su propio
 * registro, asi que aqui hacemos lo mismo; solo si termino con error
 * se deja constancia en `notice` para que la UI avise (p.ej. un toast).
 *
 * Logs are kept per profile (favoriteId), not per tunnel. The backend
 * persists them and they are only deleted when the user clears them;
 * here they are a cache of the connections opened so far (see loadLogs).
 */
export const useTunnelsStore = defineStore('tunnels', () => {
	const tunnels = ref<Record<string, Tunnel>>({});
	const logsByProfile = shallowRef<Record<string, LogEntry[]>>({});
	const loadedLogs = new Set<string>();
	// Live lines received while the history of a profile is being read.
	const loadingLogs = new Map<string, LogEntry[]>();
	const loading = ref(false);
	const error = ref<string | null>(null);
	const notice = ref<{ tunnel: Tunnel } | null>(null);

	const activeTunnels = computed(() =>
		Object.values(tunnels.value).sort((a, b) => (a.startedAt < b.startedAt ? 1 : -1)),
	);

	function setLogs(favoriteId: string, entries: LogEntry[]) {
		logsByProfile.value = { ...logsByProfile.value, [favoriteId]: entries.slice(-MAX_LOG_LINES) };
	}

	// Lines of profiles never loaded are dropped: they are already on disk.
	function appendLog({ favoriteId, ...entry }: TunnelLogLine) {
		const buffer = loadingLogs.get(favoriteId);
		if (buffer) {
			buffer.push(entry);
			return;
		}
		const entries = logsByProfile.value[favoriteId];
		if (entries) setLogs(favoriteId, [...entries, entry]);
	}

	async function loadLogs(favoriteId: string): Promise<void> {
		if (loadedLogs.has(favoriteId) || loadingLogs.has(favoriteId)) return;
		const buffer: LogEntry[] = [];
		loadingLogs.set(favoriteId, buffer);
		try {
			const history = await tunnelsApi.logs(favoriteId);
			const lastAt = history.at(-1)?.at ?? 0;
			setLogs(favoriteId, [...history, ...buffer.filter((e) => e.at > lastAt)]);
			loadedLogs.add(favoriteId);
		} catch (err) {
			setLogs(favoriteId, [...(logsByProfile.value[favoriteId] ?? []), ...buffer]);
			throw err;
		} finally {
			loadingLogs.delete(favoriteId);
		}
	}

	function handleStatus(tunnel: Tunnel) {
		if (TERMINAL_STATUSES.has(tunnel.status)) {
			const { [tunnel.id]: _removedTunnel, ...restTunnels } = tunnels.value;
			tunnels.value = restTunnels;
			if (tunnel.status === 'error') notice.value = { tunnel };
			return;
		}
		tunnels.value = { ...tunnels.value, [tunnel.id]: tunnel };
	}

	let stopListening: (() => void) | null = null;

	function subscribe() {
		if (stopListening) return;
		const offStatus = onTunnelStatusChanged(handleStatus);
		const offLog = onTunnelLog(appendLog);
		stopListening = () => {
			offStatus();
			offLog();
		};
	}

	async function fetchAll() {
		loading.value = true;
		error.value = null;
		try {
			const list = await tunnelsApi.list();
			tunnels.value = Object.fromEntries(list.map((t) => [t.id, t]));
		} catch (err) {
			error.value = (err as Error).message;
		} finally {
			loading.value = false;
		}
	}

	async function start(favoriteId: string): Promise<Tunnel> {
		const tunnel = await tunnelsApi.start(favoriteId);
		tunnels.value = { ...tunnels.value, [tunnel.id]: tunnel };
		return tunnel;
	}

	async function stop(id: string): Promise<void> {
		await tunnelsApi.stop(id);
	}

	async function stopAll(): Promise<void> {
		try {
			await tunnelsApi.stopAll();
		} finally {
			// Un evento "stopped" pudo llegar antes de que start() guardara el tunel.
			await fetchAll();
		}
	}

	function checkPort(localPort: number): Promise<PortStatus> {
		return tunnelsApi.checkPort(localPort);
	}

	async function clearLogs(favoriteId: string): Promise<void> {
		await tunnelsApi.clearLogs(favoriteId);
		setLogs(favoriteId, []);
		loadedLogs.add(favoriteId);
	}

	/** Drops the cached lines of a deleted profile. */
	function forgetLogs(favoriteId: string) {
		const { [favoriteId]: _removed, ...rest } = logsByProfile.value;
		logsByProfile.value = rest;
		loadedLogs.delete(favoriteId);
	}

	function findFor(profile: ConnectionProfile): Tunnel | undefined {
		return activeTunnels.value.find((t) => t.request.favoriteId === profile.id);
	}

	return {
		activeTunnels,
		logsByProfile,
		loading,
		error,
		notice,
		subscribe,
		fetchAll,
		start,
		stop,
		stopAll,
		checkPort,
		loadLogs,
		clearLogs,
		forgetLogs,
		findFor,
	};
});
