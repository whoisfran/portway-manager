<script setup lang="ts">
import { icons } from '@/constants/icons';
import { usePrerequisitesStore } from '@/stores/prerequisites';
import { useProfilesStore } from '@/stores/profiles';
import { useTunnelsStore } from '@/stores/tunnels';
import { computed, onMounted } from 'vue';

const prerequisites = usePrerequisitesStore();
const profilesStore = useProfilesStore();
const tunnelsStore = useTunnelsStore();

const active = computed(() => profilesStore.profiles.filter((p) => tunnelsStore.findFor(p)).length);

onMounted(() => {
  prerequisites.check();
});
</script>

<template>
  <footer class="flex h-[30px] shrink-0 items-center gap-[18px] whitespace-nowrap border-t border-default bg-muted px-[18px] text-[12.5px] text-toned">
    <span>{{ active }} de {{ profilesStore.profiles.length }} conexiones activas</span>
    <div class="flex-1" />

    <span v-if="prerequisites.loading" >Verificando AWS CLI…</span>

    <template v-else-if="prerequisites.result && !prerequisites.result.allOk">
      <span class="flex items-center gap-1.5 text-error">
        <UIcon :name="icons.warning" class="size-3.5 shrink-0" />
        Falta AWS CLI o Session Manager Plugin
      </span>
      <UButton label="Ver instalación" :icon="icons.external" color="error" variant="link" size="xs"
        class="p-0" @click="prerequisites.openInstallDocs()" />
    </template>

    <template v-else-if="prerequisites.result">
      <span class="flex items-center gap-[7px]"><span class="size-[7px] rounded-full bg-success" />AWS CLI {{ prerequisites.result.awsCliVersion }}</span>
      <span class="flex items-center gap-[7px]"><span class="size-[7px] rounded-full bg-success" />Session Manager Plugin {{ prerequisites.result.sessionPluginVersion }}</span>
    </template>
  </footer>
</template>
