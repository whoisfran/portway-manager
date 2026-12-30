import { onProfileSelectRequested } from '@/api/events';
import { useProfilesStore } from '@/stores/profiles';
import type { ConnectionProfile } from '@/types/domain';
import { defineStore } from 'pinia';
import { computed, ref, watch } from 'vue';

/** 'group:' with an empty name is the "no group" view. */
export type ConnectionsView = 'all' | 'env:prod' | 'env:dev' | `group:${string}`;
export type StatusFilter = 'all' | 'active' | 'stopped';

/**
 * Estado de interfaz del feature de perfiles: cual esta seleccionado
 * (vista maestro-detalle) y que modal esta abierto (crear/editar/
 * duplicar). Deliberadamente separado de useProfilesStore -- ese es
 * el estado de dominio (la lista, CRUD contra el backend); esto es
 * solo vista, y lo necesitan componentes que ya no comparten un padre
 * comun (el toolbar vive en Layout; la lista, el detalle y el modal
 * viven en otro lado), asi que ya no hay a quien pasarle esto por
 * props/emit.
 */
export const useProfileUiStore = defineStore('profileUi', () => {
	const profilesStore = useProfilesStore();

	const selectedProfileId = ref<string | null>(null);
	const formOpen = ref(false);
	const editingProfile = ref<ConnectionProfile | null>(null);

	const search = ref('');
	const view = ref<ConnectionsView>('all');
	const statusFilter = ref<StatusFilter>('all');
	const deletingProfile = ref<ConnectionProfile | null>(null);
	// Separate from deletingProfile: the modal closes before it emits "confirm".
	const deleteOpen = ref(false);

	watch(
		() =>
			view.value.startsWith('group:') &&
			!profilesStore.profiles.some((p) => `group:${p.group?.trim() ?? ''}` === view.value),
		(groupGone) => {
			if (groupGone) view.value = 'all';
		},
	);

	const selectedProfile = computed(
		() => profilesStore.profiles.find((p) => p.id === selectedProfileId.value) ?? null,
	);

	// Si el perfil seleccionado deja de existir se cierra el detalle.
	watch(
		() => profilesStore.profiles,
		(list) => {
			if (!list.some((p) => p.id === selectedProfileId.value)) selectedProfileId.value = null;
		},
	);

	function selectProfile(id: string | null) {
		selectedProfileId.value = id;
	}

	function resetFilters() {
		view.value = 'all';
		statusFilter.value = 'all';
		search.value = '';
	}

	function askDelete(profile: ConnectionProfile) {
		deletingProfile.value = profile;
		deleteOpen.value = true;
	}

	// El runtime de Wails todavia no existe corriendo el frontend suelto (vite
	// dev sin Wails, p.ej.): sin el try/catch, Events.On tira un error
	// sincronico aqui mismo que tumba el arranque de toda la app (ver el
	// mismo patron en stores/theme.ts).
	try {
		onProfileSelectRequested(selectProfile);
	} catch {
		// noop: sin Wails no hay notificaciones de sistema de las que
		// recibir este evento.
	}

	function openCreate() {
		editingProfile.value = null;
		formOpen.value = true;
	}

	function openEdit(profile: ConnectionProfile) {
		editingProfile.value = profile;
		formOpen.value = true;
	}

	function openDuplicate(profile: ConnectionProfile) {
		editingProfile.value = profilesStore.duplicate(profile);
		formOpen.value = true;
	}

	return {
		selectedProfileId,
		selectedProfile,
		formOpen,
		editingProfile,
		search,
		view,
		statusFilter,
		resetFilters,
		deletingProfile,
		deleteOpen,
		askDelete,
		selectProfile,
		openCreate,
		openEdit,
		openDuplicate,
	};
});
