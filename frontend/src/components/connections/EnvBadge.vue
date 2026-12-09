<script setup lang="ts">
defineProps<{ environment: string }>();
</script>

<template>
  <span v-if="environment === 'prod' || environment === 'dev'" class="rounded px-1.5 text-[0.8rem] font-bold leading-4 tracking-wide" :class="environment === 'prod'
    ? 'bg-red-500/15 text-red-600 dark:text-red-300'
    : 'bg-primary/15 text-primary'">
    {{ environment === 'prod' ? 'PROD' : 'DEV' }}
  </span>
</template>
