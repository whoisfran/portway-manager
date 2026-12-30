<script setup lang="ts">
import ConnectionDetailPanel from '@/components/connections/ConnectionDetailPanel.vue';
import ConnectionsSidebar from '@/components/connections/ConnectionsSidebar.vue';
import ConnectionsTable from '@/components/connections/ConnectionsTable.vue';
import ConfirmModal from '@/components/shared/ConfirmModal.vue';
import { useProfileUiStore } from '@/stores/profileUi';
import { useProfilesStore } from '@/stores/profiles';
import { useTunnelsStore } from '@/stores/tunnels';
import { onMounted } from 'vue';

const profilesStore = useProfilesStore();
const tunnelsStore = useTunnelsStore();
const profileUi = useProfileUiStore();
const toast = useToast();

onMounted(() => {
  profilesStore.fetchAll();
  tunnelsStore.fetchAll();
  tunnelsStore.subscribe();
});

async function remove() {
  if (!profileUi.deletingProfile) return;
  try {
    await profilesStore.remove(profileUi.deletingProfile.id);
  } catch (err) {
    toast.add({ title: 'No se pudo eliminar el perfil', description: (err as Error).message, color: 'error' });
  }
}
</script>

<template>
  <div class="relative flex min-h-0 flex-1 overflow-hidden">
    <ConnectionsSidebar />
    <ConnectionsTable />
    <ConnectionDetailPanel />
  </div>

  <ConfirmModal v-model:open="profileUi.deleteOpen" title="Eliminar perfil"
    :description="`Se eliminará «${profileUi.deletingProfile?.label}» de la lista de conexiones guardadas.`"
    confirm-label="Eliminar" danger @confirm="remove" />
</template>
