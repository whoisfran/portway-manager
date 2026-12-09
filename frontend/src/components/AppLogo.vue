<script setup lang="ts">
withDefaults(defineProps<{ size?: number }>(), { size: 24 });
</script>

<template>
  <svg :width="size" :height="size" viewBox="0 0 24 24" role="img" aria-label="Portway" class="app-logo">
    <defs>
      <mask id="app-logo-notch">
        <rect width="24" height="24" fill="#fff" />
        <rect x="14.5" y="10" width="3" height="4" rx="1" fill="#000" />
      </mask>
    </defs>
    <rect x="1" y="6.5" width="9" height="11" rx="2.6" class="app-logo-plug" />
    <rect x="9" y="10" width="4.2" height="4" rx="1" class="app-logo-plug" />
    <rect x="15" y="4.5" width="8" height="15" rx="2.6" class="app-logo-socket" mask="url(#app-logo-notch)" />
  </svg>
</template>

<style scoped>
.app-logo-plug {
  fill: var(--color-portway-700);
}
.app-logo-socket {
  fill: #9c90f5;
}
:global(.dark) .app-logo-plug {
  fill: var(--color-portway-500);
}
:global(.dark) .app-logo-socket {
  fill: #b4abff;
}
</style>
