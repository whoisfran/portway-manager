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
  const { id } = profileUi.deletingProfile;
  try {
    await profilesStore.remove(id);
    tunnelsStore.forgetLogs(id);
  } catch (err) {
    toast.add({ title: 'No se pudo eliminar el perfil', description: (err as Error).message, color: 'error' });
  }
}
</script>

<template>
  <div class="flex min-h-0 flex-1 overflow-hidden">
    <ConnectionsSidebar />
    <div class="flex min-h-0 min-w-0 flex-1 flex-col">
      <ConnectionsTable />
      <ConnectionDetailPanel />
    </div>
  </div>

  <ConfirmModal v-model:open="profileUi.deleteOpen" title="Eliminar perfil"
    :description="`Se eliminará «${profileUi.deletingProfile?.label}» de la lista de conexiones guardadas.`"
    confirm-label="Eliminar" danger @confirm="remove" />
</template>
