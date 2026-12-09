import { useProfilesStore } from '@/stores/profiles';
import { useTunnelsStore } from '@/stores/tunnels';
import type { ConnectionProfile } from '@/types/domain';
import { useToast } from '@nuxt/ui/composables';
import { ref } from 'vue';

const busy = ref<Record<string, boolean>>({});

export function useTunnelActions() {
	const tunnelsStore = useTunnelsStore();
	const profilesStore = useProfilesStore();
	const toast = useToast();

	async function run(profile: ConnectionProfile, action: () => Promise<void>, errorTitle: string) {
		busy.value = { ...busy.value, [profile.id]: true };
		try {
			await action();
		} catch (err) {
			toast.add({ title: errorTitle, description: (err as Error).message, color: 'error' });
		} finally {
			busy.value = { ...busy.value, [profile.id]: false };
		}
	}

	function start(profile: ConnectionProfile) {
		return run(
			profile,
			async () => {
				await tunnelsStore.start(profile.id);
				await profilesStore.markConnected(profile.id);
			},
			'No se pudo iniciar el túnel',
		);
	}

	function stop(profile: ConnectionProfile) {
		const tunnel = tunnelsStore.findFor(profile);
		if (!tunnel) return Promise.resolve();
		return run(profile, () => tunnelsStore.stop(tunnel.id), 'No se pudo detener el túnel');
	}

	const isBusy = (profile: ConnectionProfile) => Boolean(busy.value[profile.id]);

	return { start, stop, isBusy };
}
