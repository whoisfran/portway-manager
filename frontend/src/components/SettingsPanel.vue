<script setup lang="ts">
import { icons } from '@/constants/icons';
import { appApi } from '@/api/app';
import type { ThemeMode } from '@/stores/theme';
import { useThemeStore } from '@/stores/theme';
import type { AppSettings, UpdateInfo } from '@/types/domain';
import { onMounted, ref } from 'vue';

const open = defineModel<boolean>('open', { default: false });
const themeStore = useThemeStore();

const themeOptions: { label: string; icon: typeof icons.themeLight; value: ThemeMode }[] = [
  { label: 'Claro', icon: icons.themeLight, value: 'light' },
  { label: 'Oscuro', icon: icons.themeDark, value: 'dark' },
  { label: 'Sistema', icon: icons.themeSystem, value: 'system' },
];

const version = ref('');
const settings = ref<AppSettings | null>(null);

onMounted(async () => {
  version.value = await appApi.getVersion();
  settings.value = await appApi.getSettings();
});

const toast = useToast();

async function updateSetting(key: keyof AppSettings, value: boolean) {
  if (!settings.value) return;
  const previous = settings.value;
  const next = { ...settings.value, [key]: value };
  settings.value = next; // optimista: la UI responde de inmediato
  try {
    settings.value = await appApi.saveSettings(next);
  } catch (err) {
    settings.value = previous;
    toast.add({ title: 'No se pudo guardar el ajuste', description: (err as Error).message, color: 'error' });
  }
}

const checkingUpdate = ref(false);
const updateInfo = ref<UpdateInfo | null>(null);

async function checkForUpdates() {
  checkingUpdate.value = true;
  updateInfo.value = null;
  try {
    updateInfo.value = await appApi.checkForUpdates();
  } catch (err) {
    toast.add({ title: 'No se pudo buscar actualizaciones', description: (err as Error).message, color: 'error' });
  } finally {
    checkingUpdate.value = false;
  }
}
</script>

<template>
  <UModal v-model:open="open" title="Ajustes" close>
    <template #body>
      <div class="flex items-center justify-between gap-4">
        <div>
          <p class="font-medium">Tema</p>
          <p class="text-[13px] text-muted">"Sistema" sigue el tema claro/oscuro de tu equipo.</p>
        </div>
        <UTabs :model-value="themeStore.mode" :items="themeOptions" :content="false" color="neutral" size="xs"
          @update:model-value="(value: string | number) => themeStore.setMode(value as ThemeMode)" />
      </div>

      <div v-if="settings" class="mt-4 flex flex-col gap-3 border-t border-default pt-4">
        <p class="font-medium">Reconexión automática</p>
        <p class="text-[13px] text-muted">
          Si un túnel se cae solo, reintenta abrirlo unas pocas veces antes de avisarte.
        </p>

        <div class="flex items-center justify-between gap-4">
          <span>Conexiones SSM</span>
          <USwitch :model-value="settings.autoReconnectSsm"
            @update:model-value="(value: boolean) => updateSetting('autoReconnectSsm', value)" />
        </div>
        <div class="flex items-center justify-between gap-4">
          <span>Conexiones SSH</span>
          <USwitch :model-value="settings.autoReconnectSsh"
            @update:model-value="(value: boolean) => updateSetting('autoReconnectSsh', value)" />
        </div>
      </div>

      <div class="mt-4 flex items-center justify-between gap-4 border-t border-default pt-4">
        <div>
          <p class="text-[13px] text-muted select-text">Portway Manager {{ version || '…' }}</p>
          <p v-if="updateInfo" class="text-[13px]" :class="updateInfo.available ? 'text-link' : 'text-muted'">
            {{ updateInfo.available ? `Hay una versión nueva: ${updateInfo.latestVersion}` : 'Estás al día' }}
          </p>
        </div>
        <UButton
          v-if="updateInfo?.available"
          label="Ver en GitHub"
          class="h-8"
          variant="soft"
          @click="appApi.openUpdateUrl(updateInfo.url)"
        />
        <UButton
          v-else
          label="Buscar actualizaciones"
          class="h-8 shrink-0"
          color="neutral"
          variant="outline"
          :loading="checkingUpdate"
          @click="checkForUpdates"
        />
      </div>
    </template>
  </UModal>
</template>
