<script setup lang="ts">
import { icons } from '@/constants/icons';
import { usePrerequisitesStore } from '@/stores/prerequisites';
import { useProfilesStore } from '@/stores/profiles';
import { useTunnelsStore } from '@/stores/tunnels';
import { computed, onMounted } from 'vue';

const prerequisites = usePrerequisitesStore();
const profilesStore = useProfilesStore();
const tunnelsStore = useTunnelsStore();

const active = computed(() => tunnelsStore.activeTunnels.filter((t) => t.status === 'running' || t.status === 'starting').length);
const retrying = computed(() => tunnelsStore.activeTunnels.filter((t) => t.status === 'reconnecting').length);

onMounted(() => {
  prerequisites.check();
});
</script>

<template>
  <footer class="flex h-7 shrink-0 items-center gap-4 border-t border-muted px-4 text-[0.8rem] text-muted">
    <span>{{ active }} activos · {{ retrying }} reintentando · {{ profilesStore.profiles.length }} conexiones</span>
    <div class="flex-1" />

    <span v-if="prerequisites.loading" class="font-mono">Verificando AWS CLI…</span>

    <template v-else-if="prerequisites.result && !prerequisites.result.allOk">
      <span class="flex items-center gap-1.5 text-error">
        <UIcon :name="icons.warning" class="size-3.5 shrink-0" />
        Falta AWS CLI o Session Manager Plugin
      </span>
      <UButton label="Ver instalación" :icon="icons.external" color="error" variant="link" size="xs"
        class="p-0" @click="prerequisites.openInstallDocs()" />
    </template>

    <template v-else-if="prerequisites.result">
      <span class="font-mono">aws-cli {{ prerequisites.result.awsCliVersion }}</span>
      <span class="font-mono">session-manager-plugin {{ prerequisites.result.sessionPluginVersion }}</span>
    </template>
  </footer>
</template>
