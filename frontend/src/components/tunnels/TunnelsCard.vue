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
const summary = computed(() => {
  if (total.value === 0) return 'Ninguno activo';
  return total.value === 1 ? '1 activo' : `${total.value} activos`;
});
const ssh = computed(() => tunnelsStore.activeTunnels.filter((t) => t.request.type === 'ssh').length);
const ssm = computed(() => total.value - ssh.value);
const retrying = computed(() => tunnelsStore.activeTunnels.filter((t) => t.status === 'reconnecting').length);
const byType = computed(() =>
  [ssm.value > 0 && `${ssm.value} SSM`, ssh.value > 0 && `${ssh.value} SSH`].filter(Boolean).join(' · '),
);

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
  <section aria-label="Túneles"
    class="mt-3 flex shrink-0 flex-col gap-[7px] rounded-xl border border-default bg-default p-3.5 dark:bg-elevated">
    <div class="mb-[3px] flex items-center gap-2">
      <span class="size-[9px] rounded-full ring-3"
        :class="total > 0 ? 'bg-success ring-success/25' : 'bg-(--ui-text-dimmed) ring-transparent'" />
      <span class="font-semibold">Túneles</span>
      <span class="flex-1 text-right text-toned">{{ summary }}</span>
    </div>
    <div class="flex justify-between text-toned"><span>SSM</span><b class="font-semibold text-default">{{ ssm }}</b></div>
    <div class="flex justify-between text-toned"><span>SSH</span><b class="font-semibold text-default">{{ ssh }}</b></div>
    <div class="flex justify-between text-toned">
      <span>Reintentando</span>
      <b class="font-semibold" :class="retrying > 0 ? 'text-warning' : 'text-default'">{{ retrying }}</b>
    </div>
    <UButton label="Detener todo" :icon="icons.stop" block class="mt-1.5 h-9 font-semibold"
      :class="{ 'bg-error/14 ring-error/50': total > 0 }" :ui="{ leadingIcon: 'size-4' }"
      :color="total > 0 ? 'error' : 'neutral'" :variant="total > 0 ? 'subtle' : 'outline'" :disabled="total === 0"
      :loading="stopping" @click="confirming = true" />
  </section>

  <ConfirmModal v-model:open="confirming" title="Detener todos los túneles"
    :description="`Se detendrá todo: ${title} (${byType}). Las aplicaciones que los estén usando perderán la conexión.`"
    confirm-label="Detener todo" danger @confirm="stopAll" />
</template>
