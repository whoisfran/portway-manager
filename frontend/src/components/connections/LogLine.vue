<script setup lang="ts">
import { formatLogDate, formatLogTime, highlight, logLevel, parseLog } from '@/composables/useLogFormat';
import type { LogEntry } from '@/types/domain';
import { computed } from 'vue';

const props = defineProps<{ entry: LogEntry; query: string; separated: boolean }>();

const level = computed(() => logLevel(props.entry));
const parsed = computed(() => parseLog(props.entry.line));
const segments = computed(() => highlight(parsed.value, props.query));
</script>

<template>
  <div class="flex gap-3.5 [contain-intrinsic-size:auto_21px] [content-visibility:auto]" :class="{ 'mt-2.5': separated }">
    <span class="shrink-0 text-muted" :title="formatLogDate(entry.at)">{{ formatLogTime(entry.at) }}</span>
    <span class="min-w-0 whitespace-pre-wrap [overflow-wrap:anywhere]" :class="level">
      <span v-for="(segment, index) in segments" :key="index" :class="[segment.class, { 'rounded-sm bg-warning/30': segment.mark }]"
        :style="segment.style">{{ segment.text }}</span>
    </span>
  </div>
</template>
