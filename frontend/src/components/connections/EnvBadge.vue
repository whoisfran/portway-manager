<script setup lang="ts">
defineProps<{ environment: string }>();
</script>

<template>
  <span v-if="environment === 'prod' || environment === 'dev'" class="rounded-md px-2 py-0.5 text-[12px] font-semibold"
    :class="environment === 'prod' ? 'bg-error/14 text-error' : 'bg-primary/14 text-link'">
    {{ environment === 'prod' ? 'Prod' : 'Dev' }}
  </span>
</template>
