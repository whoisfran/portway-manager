<script setup lang="ts">
import ConfirmModal from '@/components/shared/ConfirmModal.vue';
import { icons } from '@/constants/icons';
import { useTunnelsStore } from '@/stores/tunnels';
import { computed, ref } from 'vue';

const tunnelsStore = useTunnelsStore();
const toast = useToast();

const confirming = ref(false);
const stopping = ref(false);

const total = computed(() => tunnelsStore.activeTunnels.length);
const title = computed(() => {
  if (total.value === 0) return 'Sin túneles activos';
  return total.value === 1 ? '1 túnel activo' : `${total.value} túneles activos`;
});
const byType = computed(() => {
  const ssh = tunnelsStore.activeTunnels.filter((t) => t.request.type === 'ssh').length;
  const ssm = total.value - ssh;
  return [ssm > 0 && `${ssm} SSM`, ssh > 0 && `${ssh} SSH`].filter(Boolean).join(' · ');
});

async function stopAll() {
  stopping.value = true;
  try {
    await tunnelsStore.stopAll();
  } catch (err) {
    toast.add({ title: 'No se pudieron detener todos los túneles', description: (err as Error).message, color: 'error' });
  } finally {
    stopping.value = false;
  }
}
</script>

<template>
  <!-- Always rendered: hiding it would shift the whole table when tunnels start or stop. -->
  <div class="flex shrink-0 items-center gap-3 border-b px-4 py-2 transition-colors"
    :class="total > 0 ? 'border-green-500/25 bg-green-500/10' : 'border-muted'">
    <span class="size-2 rounded-full"
      :class="total > 0 ? 'bg-green-500 shadow-[0_0_0_3px_rgb(34_197_94/0.18)]' : 'bg-(--ui-text-dimmed)'" />
    <span class="text-sm font-semibold" :class="total > 0 ? 'text-highlighted' : 'text-muted'">{{ title }}</span>
    <span class="font-mono text-[0.8rem] text-muted">{{ byType }}</span>
    <div class="flex-1" />
    <UButton label="Detener todo" :icon="icons.stop" variant="solid" :color="total > 0 ? 'error' : 'neutral'"
      :class="{ 'text-white': total > 0 }" :disabled="total === 0" :loading="stopping" @click="confirming = true" />
  </div>

  <ConfirmModal v-model:open="confirming" title="Detener todos los túneles"
    :description="`Se detendrá todo: ${title} (${byType}). Las aplicaciones que los estén usando perderán la conexión.`"
    confirm-label="Detener todo" danger @confirm="stopAll" />
</template>
