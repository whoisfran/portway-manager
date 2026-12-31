<script setup lang="ts">
import { icons } from '@/constants/icons';
import LogViewer from '@/components/connections/LogViewer.vue';
import ConfirmModal from '@/components/shared/ConfirmModal.vue';
import StatusBadge from '@/components/shared/StatusBadge.vue';
import EnvBadge from '@/components/connections/EnvBadge.vue';
import { useClipboard } from '@/composables/useClipboard';
import { connectionStatus, STATUS_TEXT_CLASS } from '@/composables/useConnectionStatus';
import { destinationOf, maskDestination } from '@/composables/useDestination';
import { formatLogTime, plainText } from '@/composables/useLogFormat';
import { serviceIcon } from '@/composables/useServiceIcon';
import { useTunnelActions } from '@/composables/useTunnelActions';
import { useProfileUiStore } from '@/stores/profileUi';
import { MAX_LOG_LINES, useTunnelsStore } from '@/stores/tunnels';
import type { ConnectionProfile } from '@/types/domain';
import { useToast } from '@nuxt/ui/composables';
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';

const tunnelsStore = useTunnelsStore();
const profileUi = useProfileUiStore();
const { copy } = useClipboard();
const { start, stop, isBusy } = useTunnelActions();
const toast = useToast();

const profile = computed(() => profileUi.selectedProfile);
const activeTunnel = computed(() => (profile.value ? tunnelsStore.findFor(profile.value) : undefined));

const TABS = [
  { id: 'logs', label: 'Logs' },
  { id: 'info', label: 'Detalles' },
] as const;
const tab = ref<(typeof TABS)[number]['id']>('logs');
const expanded = ref(false);
const query = ref('');
const follow = ref(true);

// undefined while the history is being read.
const logs = computed(() => (profile.value ? tunnelsStore.logsByProfile[profile.value.id] : undefined));
const visibleLogs = computed(() => {
  const all = logs.value ?? [];
  const needle = query.value.toLowerCase();
  return needle ? all.filter((e) => plainText(e.line).toLowerCase().includes(needle)) : all;
});

const revealed = ref(false);

watch(
  () => profile.value?.id,
  async (id) => {
    revealed.value = false;
    query.value = '';
    follow.value = true;
    if (!id) return;
    try {
      await tunnelsStore.loadLogs(id);
    } catch (err) {
      toast.add({ title: 'No se pudieron cargar los logs', description: (err as Error).message, color: 'error' });
    }
  },
  { immediate: true },
);

const isSsh = computed(() => profile.value?.type === 'ssh');
const fullDestination = computed(() => (profile.value ? destinationOf(profile.value) : ''));
const shownDestination = computed(() =>
  profile.value ? (revealed.value ? fullDestination.value : maskDestination(profile.value)) : '',
);
const bridge = computed(() => (isSsh.value ? profile.value?.host : profile.value?.instanceId) || '');
const subtitle = computed(() => `${isSsh.value ? 'SSH' : 'SSM'} · ${profile.value?.group?.trim() || 'Sin grupo'}`);
const service = computed(() => serviceIcon(profile.value?.remotePort ?? 0));
const dotClass = computed(() =>
  profile.value ? STATUS_TEXT_CLASS[connectionStatus(profile.value, activeTunnel.value).color] : '',
);

const metaItems = computed(() => {
  if (!profile.value) return [];
  return isSsh.value
    ? [
        { label: 'Host', value: profile.value.host || '—' },
        { label: 'Usuario', value: profile.value.user || '—' },
      ]
    : [
        { label: 'Región', value: profile.value.region || '—' },
        { label: 'Perfil', value: profile.value.profile || 'Por defecto' },
      ];
});

function formatLastConnected(iso: string | undefined): string {
  if (!iso) return 'Nunca';
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return 'Nunca';
  return new Intl.DateTimeFormat('es', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  }).format(date);
}

function selectTab(id: (typeof TABS)[number]['id']) {
  tab.value = id;
  document.getElementById(`detail-tab-${id}`)?.focus();
}

function copyLogs() {
  copy(visibleLogs.value.map((e) => `${formatLogTime(e.at)} ${plainText(e.line)}`).join('\n'), 'Logs');
}

function onEscape(event: KeyboardEvent) {
  if (event.key !== 'Escape' || event.isComposing) return;
  if (document.querySelector('[role=dialog], [role=menu], [role=listbox]')) return;
  profileUi.selectProfile(null);
}
// Capture phase: runs before an open modal or menu handles the same key and is gone from the DOM.
onMounted(() => window.addEventListener('keydown', onEscape, true));
onBeforeUnmount(() => window.removeEventListener('keydown', onEscape, true));

// Captured when asking, so a selection change cannot redirect the deletion.
const clearTarget = ref<ConnectionProfile | null>(null);
const clearOpen = ref(false);

function askClearLogs() {
  clearTarget.value = profile.value;
  clearOpen.value = true;
}

async function clearLogs() {
  if (!clearTarget.value) return;
  try {
    await tunnelsStore.clearLogs(clearTarget.value.id);
  } catch (err) {
    toast.add({ title: 'No se pudieron borrar los logs', description: (err as Error).message, color: 'error' });
  }
}
</script>

<template>
  <section v-if="profile" aria-label="Detalle de la conexión"
    class="@container flex max-h-[calc(100%-220px)] shrink-0 flex-col border-t border-default bg-muted px-6 pt-3 pb-3.5"
    :class="expanded ? 'h-[80%]' : 'h-80'">
    <div class="flex items-center gap-3">
      <span class="grid size-10 shrink-0 place-items-center rounded-[10px]" :class="service.class" :title="service.label">
        <UIcon :name="service.icon" class="size-[22px]" />
      </span>
      <div class="min-w-0 flex-1">
        <h2 class="truncate text-[17px] font-semibold" :title="profile.label">{{ profile.label }}</h2>
        <p class="truncate text-[13px] text-muted">{{ subtitle }}</p>
      </div>
      <StatusBadge :profile="profile" :tunnel="activeTunnel" class="shrink-0" />
      <span
        class="flex h-9 shrink-0 items-center gap-0.5 rounded-lg border border-default bg-elevated pr-[3px] pl-3 font-mono text-[13px] text-link @max-[860px]:hidden">
        <span class="select-text">localhost:{{ profile.localPort }}</span>
        <UButton :icon="icons.copy" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4' }" aria-label="Copiar dirección local" title="Copiar dirección local"
          @click="copy(`localhost:${profile.localPort}`, 'Dirección local')" />
      </span>
      <div class="flex shrink-0 items-center gap-1.5">
        <UButton v-if="activeTunnel" :icon="icons.stop" label="Detener" color="error" variant="subtle"
          class="h-9 w-[124px] justify-center bg-error/12 font-semibold ring-error/45" :ui="{ leadingIcon: 'size-4' }"
          :loading="isBusy(profile)" @click="stop(profile)" />
        <UButton v-else :icon="icons.play" label="Iniciar" color="success" variant="subtle"
          class="h-9 w-[124px] justify-center bg-success/12 font-semibold ring-success/45" :ui="{ leadingIcon: 'size-4' }"
          :loading="isBusy(profile)" @click="start(profile)" />
        <UButton :icon="icons.edit" color="neutral" variant="outline" :ui="{ leadingIcon: 'size-[17px]' }" class="size-9 justify-center" aria-label="Editar" title="Editar"
          @click="profileUi.openEdit(profile)" />
        <UButton :icon="icons.duplicate" color="neutral" variant="outline" :ui="{ leadingIcon: 'size-[17px]' }" class="size-9 justify-center" aria-label="Duplicar" title="Duplicar"
          @click="profileUi.openDuplicate(profile)" />
        <UButton :icon="icons.delete" color="neutral" variant="outline" :ui="{ leadingIcon: 'size-[17px]' }" class="size-9 justify-center text-error" aria-label="Eliminar" title="Eliminar"
          @click="profileUi.askDelete(profile)" />
      </div>
      <div class="flex shrink-0 items-center">
        <UButton :icon="expanded ? icons.chevronDown : icons.chevronUp" color="neutral" variant="ghost" :ui="{ leadingIcon: 'size-[17px]' }" class="size-8 justify-center"
          :aria-label="expanded ? 'Contraer panel' : 'Expandir panel'" :title="expanded ? 'Contraer panel' : 'Expandir panel'" :aria-expanded="expanded"
          @click="expanded = !expanded" />
        <UButton :icon="icons.close" color="neutral" variant="ghost" :ui="{ leadingIcon: 'size-[17px]' }" class="size-8 justify-center" aria-label="Cerrar detalle" title="Cerrar detalle (Esc)"
          @click="profileUi.selectProfile(null)" />
      </div>
    </div>

    <div class="-mx-6 mt-1.5 flex h-[42px] shrink-0 items-center gap-1 border-b border-default px-6">
      <div role="tablist" aria-label="Secciones del detalle" class="flex flex-1 gap-5 self-stretch">
        <button v-for="item in TABS" :id="`detail-tab-${item.id}`" :key="item.id" type="button" role="tab"
          :aria-selected="tab === item.id" :tabindex="tab === item.id ? 0 : -1" aria-controls="detail-tabpanel"
          class="-mb-px border-b-2 px-0.5 font-medium" :class="tab === item.id ? 'border-primary text-default' : 'border-transparent text-muted hover:text-default'"
          @click="tab = item.id" @keydown.left.prevent="selectTab(item.id === 'logs' ? 'info' : 'logs')"
          @keydown.right.prevent="selectTab(item.id === 'logs' ? 'info' : 'logs')">{{ item.label }}</button>
      </div>
      <template v-if="tab === 'logs'">
        <UInput v-model="query" :icon="icons.search" size="sm" class="mr-1.5 w-[210px]" placeholder="Buscar en los logs…" aria-label="Buscar en los logs" />
        <UButton :icon="icons.arrowDown" label="Seguir" color="neutral" :variant="follow ? 'soft' : 'ghost'" size="sm" :ui="{ leadingIcon: 'size-4' }"
          :aria-pressed="follow" title="Bajar solo cuando llega una línea nueva" @click="follow = !follow" />
        <UButton :icon="icons.copy" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4' }" aria-label="Copiar logs" title="Copiar logs"
          :disabled="visibleLogs.length === 0" @click="copyLogs" />
        <UButton :icon="icons.delete" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4' }" aria-label="Borrar logs de esta conexión"
          title="Borrar logs de esta conexión" :disabled="!logs?.length" @click="askClearLogs" />
      </template>
    </div>

    <div id="detail-tabpanel" role="tabpanel" :aria-labelledby="`detail-tab-${tab}`" class="mt-3 flex min-h-0 flex-1 flex-col">
      <LogViewer v-if="tab === 'logs'" :key="profile.id" v-model:follow="follow" :entries="visibleLogs" :total="logs?.length"
        :limit="MAX_LOG_LINES" :query="query" />

      <div v-else class="grid min-h-0 flex-1 grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)_minmax(0,1fr)] gap-7 overflow-y-auto">
        <div class="self-start rounded-xl border border-default bg-default px-3.5 py-1 dark:bg-elevated">
          <div class="flex items-center gap-3 py-2.5">
            <span class="size-[9px] shrink-0 rounded-full border-2 border-current" :class="dotClass" />
            <div class="min-w-0 flex-1">
              <div class="text-[12px] text-muted">Local</div>
              <div class="select-text font-mono text-[13px] text-link">localhost:{{ profile.localPort }}</div>
            </div>
            <UButton :icon="icons.copy" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4' }" aria-label="Copiar dirección local" title="Copiar dirección local"
              @click="copy(`localhost:${profile.localPort}`, 'Dirección local')" />
          </div>
          <div class="flex items-center gap-3 py-2.5">
            <span class="size-[9px] shrink-0 rounded-full border-2 border-current" :class="dotClass" />
            <div class="min-w-0 flex-1">
              <div class="text-[12px] text-muted">Puente</div>
              <div class="select-text break-all font-mono text-[13px]">{{ bridge || '—' }}</div>
            </div>
            <UButton :icon="icons.copy" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4' }" aria-label="Copiar puente" title="Copiar puente" :disabled="!bridge"
              @click="copy(bridge, 'Puente')" />
          </div>
          <div class="flex items-center gap-3 py-2.5">
            <span class="size-[9px] shrink-0 rounded-full border-2 border-current" :class="dotClass" />
            <div class="min-w-0 flex-1">
              <div class="text-[12px] text-muted">Destino</div>
              <div class="select-text break-all font-mono text-[13px]">{{ shownDestination }}</div>
            </div>
            <UButton :label="revealed ? 'Ocultar' : 'Ver'" color="neutral" variant="link" size="sm" class="text-[13px] text-link"
              :aria-label="revealed ? 'Ocultar destino' : 'Ver destino completo'" @click="revealed = !revealed" />
            <UButton :icon="icons.copy" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4' }" aria-label="Copiar destino completo" title="Copiar destino completo"
              @click="copy(fullDestination, 'Destino')" />
          </div>
        </div>

        <dl class="grid grid-cols-2 content-start gap-3">
          <div v-for="item in metaItems" :key="item.label" class="min-w-0">
            <dt class="text-[12px] text-muted">{{ item.label }}</dt>
            <dd class="select-text truncate" :title="item.value">{{ item.value }}</dd>
          </div>
          <div class="min-w-0">
            <dt class="text-[12px] text-muted">Entorno</dt>
            <dd>
              <EnvBadge v-if="profile.environment" :environment="profile.environment" />
              <template v-else>—</template>
            </dd>
          </div>
          <div class="min-w-0">
            <dt class="text-[12px] text-muted">Última conexión</dt>
            <dd class="select-text truncate" :title="formatLastConnected(profile.lastConnectedAt)">{{ formatLastConnected(profile.lastConnectedAt) }}</dd>
          </div>
        </dl>

        <div class="min-w-0">
          <div class="mb-1 flex items-center justify-between">
            <h3 class="text-[13px] font-semibold">Comentarios</h3>
            <UButton :icon="icons.edit" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4' }" aria-label="Editar comentarios" title="Editar comentarios"
              @click="profileUi.openEdit(profile)" />
          </div>
          <p class="select-text whitespace-pre-wrap [overflow-wrap:anywhere]" :class="profile.comments ? 'text-toned' : 'text-dimmed'">{{ profile.comments || 'Sin comentarios' }}</p>
        </div>
      </div>
    </div>
  </section>

  <ConfirmModal v-model:open="clearOpen" title="Borrar logs"
    :description="`Se borrarán definitivamente los logs de «${clearTarget?.label}».`" confirm-label="Borrar" danger
    @confirm="clearLogs" />
</template>
