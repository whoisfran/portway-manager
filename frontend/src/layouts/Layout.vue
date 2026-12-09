<script setup lang="ts">
import AppHeader from '@/components/AppHeader.vue';
import StatusBar from '@/components/StatusBar.vue';
import TunnelNotifier from '@/components/tunnels/TunnelNotifier.vue';
import UpdateNotifier from '@/components/UpdateNotifier.vue';
</script>

<template>
  <div class="flex h-full flex-col overflow-hidden bg-default text-default">
    <AppHeader />
    <slot />
    <StatusBar />
  </div>

  <TunnelNotifier />
  <UpdateNotifier />
</template>
