<script setup lang="ts">
withDefaults(
  defineProps<{
    title: string;
    description?: string;
    confirmLabel?: string;
    danger?: boolean;
  }>(),
  { confirmLabel: 'Confirmar', danger: false },
);

const open = defineModel<boolean>('open', { default: false });
const emit = defineEmits<{ confirm: [] }>();

function confirm(close: () => void) {
  close();
  emit('confirm');
}
</script>

<template>
  <UModal v-model:open="open" :title="title" :description="description" close :ui="{ content: 'max-w-[400px]' }">
    <template #footer="{ close }">
      <div class="flex w-full justify-end gap-2">
        <UButton label="Cancelar" color="neutral" variant="outline" class="h-9 px-3.5" @click="close" />
        <UButton :label="confirmLabel" color="primary" class="h-9 px-3.5 font-semibold text-white"
          :class="{ 'bg-[#c93a32] hover:bg-[#b5332c] active:bg-[#b5332c] focus-visible:outline-error/40': danger }" @click="confirm(close)" />
      </div>
    </template>
  </UModal>
</template>
