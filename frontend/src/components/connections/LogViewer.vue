<script setup lang="ts">
import LogLine from '@/components/connections/LogLine.vue';
import type { LogEntry } from '@/types/domain';
import { onBeforeUnmount, onMounted, ref, watch } from 'vue';

const props = defineProps<{
  /** Lines matching the search. */
  entries: LogEntry[];
  /** Lines loaded, before the search; undefined while they are still loading. */
  total: number | undefined;
  limit: number;
  query: string;
}>();
const follow = defineModel<boolean>('follow', { required: true });

const scroller = ref<HTMLElement | null>(null);
const content = ref<HTMLElement | null>(null);
let lastTop = 0;

function toBottom() {
  const el = scroller.value;
  if (el && follow.value) el.scrollTop = el.scrollHeight;
}

// Rows are only measured once they become visible, so the height keeps changing after a patch.
const observer = new ResizeObserver(toBottom);
onMounted(() => {
  observer.observe(scroller.value!);
  observer.observe(content.value!);
});
onBeforeUnmount(() => observer.disconnect());

// Covers a full log, where a new line replaces an old one and the height may not change.
watch([() => props.entries, follow], toBottom, { flush: 'post' });

function onScroll() {
  const el = scroller.value!;
  if (el.scrollHeight - el.scrollTop - el.clientHeight < 4) follow.value = true;
  else if (el.scrollTop < lastTop) follow.value = false;
  lastTop = el.scrollTop;
}

// A new line can scroll back down before the scroll event of the user's wheel is delivered.
function onWheel(event: WheelEvent) {
  const el = scroller.value!;
  if (event.deltaY < 0 && el.scrollHeight > el.clientHeight) follow.value = false;
}
</script>

<template>
  <div ref="scroller" role="log" aria-label="Logs de la conexión" tabindex="0"
    class="min-h-0 flex-1 select-text overflow-y-auto rounded-[10px] border border-default bg-default px-3.5 py-2.5 font-mono text-[12.5px] leading-[1.7]"
    :class="{ '[overflow-anchor:none]': follow }" @scroll.passive="onScroll" @wheel.passive="onWheel">
    <div ref="content">
      <p v-if="total === 0" class="text-muted">Sin logs todavía.</p>
      <p v-else-if="total && entries.length === 0" class="text-muted">Ninguna línea coincide con la búsqueda.</p>
      <p v-if="total && total >= limit" class="text-muted">Se muestran las últimas {{ limit }} líneas.</p>
      <LogLine v-for="(entry, index) in entries" :key="entry.at" :entry="entry" :query="query"
        :separated="index > 0 && entry.source === 'session' && entry.line === 'Sesión iniciada'" />
    </div>
  </div>
</template>
