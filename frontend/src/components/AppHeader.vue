<script setup lang="ts">
import { icons } from '@/constants/icons';
import { windowControlsApi } from '@/api/windowControls';
import AppLogo from '@/components/AppLogo.vue';
import SettingsPanel from '@/components/SettingsPanel.vue';
import { useProfileUiStore } from '@/stores/profileUi';
import { useProfilesStore } from '@/stores/profiles';
import { useTunnelsStore } from '@/stores/tunnels';
import { computed, onMounted, onUnmounted, ref, watch } from 'vue';

const profilesStore = useProfilesStore();
const tunnelsStore = useTunnelsStore();
const profileUi = useProfileUiStore();
const toast = useToast();

const isMaximised = ref(false);
const exporting = ref(false);
const importing = ref(false);
const settingsOpen = ref(false);

const activeCount = computed(() => profilesStore.profiles.filter((p) => tunnelsStore.findFor(p)).length);

watch(isMaximised, (value) => document.documentElement.classList.toggle('maximised', value));

// Maximising via the OS (keyboard, snap) bypasses the button, so resync on resize.
async function syncMaximised() {
  isMaximised.value = await windowControlsApi.isMaximised();
}

onMounted(() => {
  syncMaximised();
  window.addEventListener('resize', syncMaximised);
});

onUnmounted(() => window.removeEventListener('resize', syncMaximised));

function toggleMaximise() {
  windowControlsApi.toggleMaximise();
  isMaximised.value = !isMaximised.value;
}

function onDoubleClick(event: MouseEvent) {
  if ((event.target as HTMLElement).closest('.app-region-no-drag')) return;
  toggleMaximise();
}

async function exportProfiles() {
  exporting.value = true;
  try {
    const path = await profilesStore.exportProfiles();
    if (path) {
      toast.add({ title: 'Perfiles exportados', description: path, color: 'success' });
    }
  } catch (err) {
    toast.add({ title: 'No se pudieron exportar los perfiles', description: (err as Error).message, color: 'error' });
  } finally {
    exporting.value = false;
  }
}

async function importProfiles() {
  importing.value = true;
  try {
    const result = await profilesStore.importProfiles();
    if (!result || (result.importedCount === 0 && result.failures.length === 0)) {
      return; // el usuario cerro el dialogo sin elegir archivo
    }

    toast.add({
      title: `Se importaron ${result.importedCount} perfil(es)`,
      description:
        result.failures.length > 0
          ? `${result.failures.length} no se pudieron importar: ${result.failures.map((f) => f.label).join(', ')}`
          : 'Revisa el perfil de AWS de cada uno antes de usarlo: no viaja en la exportación.',
      color: result.failures.length > 0 ? 'warning' : 'success',
    });
  } catch (err) {
    toast.add({ title: 'No se pudo importar el archivo', description: (err as Error).message, color: 'error' });
  } finally {
    importing.value = false;
  }
}
</script>

<template>
  <header class="app-region-drag flex h-13 shrink-0 items-center gap-3 border-b border-muted pl-4 pr-2.5"
    @dblclick="onDoubleClick">
    <div class="flex items-center gap-2 select-none">
      <AppLogo :size="24" />
      <span class="font-semibold">Portway</span>
    </div>

    <div class="app-region-no-drag ml-4 flex min-w-0 items-center gap-3">
      <UInput v-model="profileUi.search" :icon="icons.search" placeholder="Buscar" aria-label="Buscar" size="md"
        class="w-[clamp(160px,22vw,420px)]" />
      <div class="flex items-center gap-2">
        <button type="button"
          class="rounded-full border px-2.5 py-1 text-[0.8rem] font-medium transition-colors"
          :class="!profileUi.activeOnly ? 'border-transparent bg-accented text-default' : 'border-default text-toned hover:bg-elevated'"
          :aria-pressed="!profileUi.activeOnly" @click="profileUi.activeOnly = false">
          Todas
        </button>
        <button type="button"
          class="rounded-full border px-2.5 py-1 text-[0.8rem] font-medium transition-colors"
          :class="profileUi.activeOnly ? 'border-transparent bg-accented text-default' : 'border-default text-toned hover:bg-elevated'"
          :aria-pressed="profileUi.activeOnly" @click="profileUi.activeOnly = true">
          Activas {{ activeCount }}
        </button>
      </div>
    </div>

    <div class="flex-1" />

    <div class="app-region-no-drag flex items-center gap-1.5">
      <UButton :icon="icons.import" color="neutral" variant="ghost" class="size-9 justify-center text-toned hover:text-highlighted" :ui="{ leadingIcon: 'size-5' }" aria-label="Importar" :loading="importing"
        @click="importProfiles" />
      <UButton :icon="icons.export" color="neutral" variant="ghost" class="size-9 justify-center text-toned hover:text-highlighted" :ui="{ leadingIcon: 'size-5' }" aria-label="Exportar" :loading="exporting"
        @click="exportProfiles" />
      <UButton :icon="icons.add" label="Nueva" color="primary" class="mx-1 text-white" @click="profileUi.openCreate" />
      <span class="mx-1 h-5.5 w-px bg-(--ui-border)" />
      <UButton :icon="icons.settings" color="neutral" variant="ghost" class="size-9 justify-center text-toned hover:text-highlighted" :ui="{ leadingIcon: 'size-5' }" aria-label="Ajustes"
        @click="settingsOpen = true" />
    </div>

    <span class="mx-3 h-5.5 w-px bg-(--ui-border)" />

    <div class="app-region-no-drag flex items-center gap-3">
      <UButton :icon="icons.minimise" color="neutral" variant="ghost" class="size-9 justify-center text-toned hover:text-highlighted" :ui="{ leadingIcon: 'size-5' }" aria-label="Minimizar"
        @click="windowControlsApi.minimise()" />
      <UButton :icon="isMaximised ? icons.restore : icons.maximise" color="neutral" variant="ghost" class="size-9 justify-center text-toned hover:text-highlighted" :ui="{ leadingIcon: 'size-5' }"
        :aria-label="isMaximised ? 'Restaurar' : 'Maximizar'" @click="toggleMaximise" />
      <UButton :icon="icons.close" color="neutral" variant="ghost" class="size-9 justify-center text-toned hover:bg-error/15! hover:text-error!" :ui="{ leadingIcon: 'size-5' }" aria-label="Cerrar"
        @click="windowControlsApi.close()" />
    </div>
  </header>

  <SettingsPanel v-model:open="settingsOpen" />
</template>
