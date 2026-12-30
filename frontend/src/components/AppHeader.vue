<script setup lang="ts">
import { icons } from '@/constants/icons';
import { windowControlsApi } from '@/api/windowControls';
import AppLogo from '@/components/AppLogo.vue';
import SettingsPanel from '@/components/SettingsPanel.vue';
import { useProfileUiStore } from '@/stores/profileUi';
import { useProfilesStore } from '@/stores/profiles';
import { onMounted, onUnmounted, ref, watch } from 'vue';

const profilesStore = useProfilesStore();
const profileUi = useProfileUiStore();
const toast = useToast();

const isMaximised = ref(false);
const exporting = ref(false);
const importing = ref(false);
const settingsOpen = ref(false);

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
  <header class="app-region-drag flex h-[52px] shrink-0 items-center gap-2 border-b border-default bg-muted pl-[18px] pr-3"
    @dblclick="onDoubleClick">
    <div class="flex items-center gap-2 select-none">
      <AppLogo :size="24" />
      <span class="text-[16px] font-semibold">Portway</span>
    </div>

    <div class="flex-1" />

    <div class="app-region-no-drag flex items-center gap-2">
      <UInput v-model="profileUi.search" :icon="icons.search" placeholder="Buscar conexiones…"
        aria-label="Buscar conexiones" size="md" class="w-[280px]" :ui="{ base: 'h-[34px] rounded-[9px]', leadingIcon: 'size-[17px]' }" />
      <UButton :icon="icons.import" color="neutral" variant="ghost" class="size-[34px] justify-center text-toned hover:text-highlighted" :ui="{ leadingIcon: 'size-[19px]' }"
        aria-label="Importar" title="Importar" :loading="importing" @click="importProfiles" />
      <UButton :icon="icons.export" color="neutral" variant="ghost" class="size-[34px] justify-center text-toned hover:text-highlighted" :ui="{ leadingIcon: 'size-[19px]' }"
        aria-label="Exportar" title="Exportar" :loading="exporting" @click="exportProfiles" />
      <UButton :icon="icons.settings" color="neutral" variant="ghost" class="size-[34px] justify-center text-toned hover:text-highlighted" :ui="{ leadingIcon: 'size-[19px]' }"
        aria-label="Ajustes" title="Ajustes" @click="settingsOpen = true" />
    </div>

    <span class="mx-1 h-5 w-px bg-(--ui-border)" />

    <div class="app-region-no-drag flex items-center gap-1">
      <UButton :icon="isMaximised ? icons.restore : icons.maximise" color="neutral" variant="ghost" class="size-8 justify-center text-toned hover:text-highlighted" :ui="{ leadingIcon: 'size-4' }"
        :aria-label="isMaximised ? 'Restaurar' : 'Maximizar'" @click="toggleMaximise" />
      <UButton :icon="icons.close" color="neutral" variant="ghost" class="size-8 justify-center text-toned hover:bg-error/15! hover:text-error!" :ui="{ leadingIcon: 'size-4' }" aria-label="Cerrar"
        @click="windowControlsApi.close()" />
    </div>
  </header>

  <SettingsPanel v-model:open="settingsOpen" />
</template>
