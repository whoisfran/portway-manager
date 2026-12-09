import { onProfileSelectRequested } from '@/api/events';
import { useProfilesStore } from '@/stores/profiles';
import type { ConnectionProfile } from '@/types/domain';
import { defineStore } from 'pinia';
import { computed, ref, watch } from 'vue';

const COLLAPSED_KEY = 'portway-collapsed-groups';

function readCollapsedGroups(): Record<string, boolean> {
	try {
		const parsed: unknown = JSON.parse(localStorage.getItem(COLLAPSED_KEY) ?? '{}');
		if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) return {};
		return Object.fromEntries(Object.entries(parsed).filter(([, v]) => v === true));
	} catch {
		return {};
	}
}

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
	const activeOnly = ref(false);
	// Persistido en localStorage; la clave es el nombre del grupo ('' = "Sin grupo").
	const collapsedGroups = ref<Record<string, boolean>>(readCollapsedGroups());
	watch(collapsedGroups, (v) => localStorage.setItem(COLLAPSED_KEY, JSON.stringify(v)));

	function toggleGroup(name: string) {
		collapsedGroups.value = { ...collapsedGroups.value, [name]: !collapsedGroups.value[name] };
	}

	const selectedProfile = computed(
		() => profilesStore.profiles.find((p) => p.id === selectedProfileId.value) ?? null,
	);

	// Si la seleccion actual deja de existir (se borro, o todavia no se
	// ha cargado nada), cae al primer perfil disponible.
	watch(
		() => profilesStore.profiles,
		(list) => {
			if (selectedProfileId.value && list.some((p) => p.id === selectedProfileId.value)) return;
			selectedProfileId.value = list[0]?.id ?? null;
		},
		{ immediate: true },
	);

	function selectProfile(id: string) {
		selectedProfileId.value = id;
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
		activeOnly,
		collapsedGroups,
		toggleGroup,
		selectProfile,
		openCreate,
		openEdit,
		openDuplicate,
	};
});
