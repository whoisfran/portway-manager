<script setup lang="ts">
import { icons } from '@/constants/icons';
import StatusBadge from '@/components/shared/StatusBadge.vue';
import EnvBadge from '@/components/connections/EnvBadge.vue';
import { useClipboard } from '@/composables/useClipboard';
import { connectionStatus, STATUS_TEXT_CLASS } from '@/composables/useConnectionStatus';
import { destinationOf, maskDestination } from '@/composables/useDestination';
import { serviceIcon } from '@/composables/useServiceIcon';
import { useTunnelActions } from '@/composables/useTunnelActions';
import { useProfileUiStore } from '@/stores/profileUi';
import { useTunnelsStore } from '@/stores/tunnels';
import { computed, ref, watch } from 'vue';

const tunnelsStore = useTunnelsStore();
const profileUi = useProfileUiStore();
const { copy } = useClipboard();
const { start, stop, isBusy } = useTunnelActions();

const profile = computed(() => profileUi.selectedProfile);
const activeTunnel = computed(() => (profile.value ? tunnelsStore.findFor(profile.value) : undefined));
const logLines = computed(() => (profile.value ? tunnelsStore.logsByProfile[profile.value.id] ?? [] : []));

const revealed = ref(false);

watch(
  () => profile.value?.id,
  () => {
    revealed.value = false;
  },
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

type MetaItem = { label: string; value: string };

const metaItems = computed<MetaItem[]>(() => {
  if (!profile.value) return [];
  const first = isSsh.value
    ? { label: 'Host', value: profile.value.host || '—' }
    : { label: 'Región', value: profile.value.region || '—' };
  const second = isSsh.value
    ? { label: 'Usuario', value: profile.value.user || '—' }
    : { label: 'Perfil', value: profile.value.profile || 'Por defecto' };
  return [first, second, { label: 'Última conexión', value: formatLastConnected(profile.value.lastConnectedAt) }];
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

function logColor(line: string): string {
  const lower = line.toLowerCase();
  // Lineas propias de la app (ver logf en tunnel_service.go): reintentos,
  // desconexiones y su motivo.
  if (lower.startsWith('[portway]')) {
    if (lower.includes('tunel desconectado:') || lower.includes('fallo') || lower.includes('no se pudo')) return 'text-error';
    if (lower.includes('conexion perdida') || lower.includes('reintento')) return 'text-warning';
    if (lower.includes('restablecida')) return 'text-success';
    return 'text-muted';
  }
  if (lower.includes('error') || lower.includes('fall')) return 'text-error';
  if (lower.includes('iniciado') || lower.includes('correctamente') || lower.includes('exitosa')) return 'text-success';
  if (lower.includes('conectando') || lower.includes('iniciando')) return 'text-link';
  return 'text-muted';
}

function clearLogs() {
  if (profile.value) tunnelsStore.clearLogs(profile.value.id);
}
</script>

<template>
  <aside v-if="profile" aria-label="Detalle de la conexión"
    class="flex w-[372px] shrink-0 flex-col gap-4 overflow-y-auto border-l border-default bg-muted p-5 max-[1180px]:absolute max-[1180px]:inset-y-0 max-[1180px]:right-0 max-[1180px]:z-20 max-[1180px]:shadow-2xl">
    <div class="flex items-center gap-3">
      <span class="grid size-10 shrink-0 place-items-center rounded-[10px]" :class="service.class">
        <UIcon :name="service.icon" class="size-[22px]" />
      </span>
      <div class="min-w-0 flex-1">
        <h2 class="truncate text-[17px] font-semibold" :title="profile.label">{{ profile.label }}</h2>
        <p class="truncate text-[13px] text-muted">{{ subtitle }}</p>
      </div>
      <UButton :icon="icons.close" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4' }" aria-label="Cerrar detalle" title="Cerrar detalle"
        @click="profileUi.selectProfile(null)" />
    </div>

    <div class="flex items-center gap-1.5">
      <UButton v-if="activeTunnel" :icon="icons.stop" label="Detener" color="error" variant="subtle"
        class="h-9 flex-1 justify-center bg-error/12 font-semibold ring-error/45" :ui="{ leadingIcon: 'size-4' }"
        :loading="isBusy(profile)" @click="stop(profile)" />
      <UButton v-else :icon="icons.play" label="Iniciar" color="success" variant="subtle"
        class="h-9 flex-1 justify-center bg-success/12 font-semibold ring-success/45" :ui="{ leadingIcon: 'size-4' }"
        :loading="isBusy(profile)" @click="start(profile)" />
      <UButton :icon="icons.edit" color="neutral" variant="outline" :ui="{ leadingIcon: 'size-[17px]' }" class="size-9 justify-center" aria-label="Editar" title="Editar"
        @click="profileUi.openEdit(profile)" />
      <UButton :icon="icons.duplicate" color="neutral" variant="outline" :ui="{ leadingIcon: 'size-[17px]' }" class="size-9 justify-center" aria-label="Duplicar" title="Duplicar"
        @click="profileUi.openDuplicate(profile)" />
      <UButton :icon="icons.delete" color="neutral" variant="outline" :ui="{ leadingIcon: 'size-[17px]' }" class="size-9 justify-center text-error" aria-label="Eliminar" title="Eliminar"
        @click="profileUi.askDelete(profile)" />
    </div>

    <StatusBadge :profile="profile" :tunnel="activeTunnel" />

    <div class="shrink-0 rounded-xl border border-default bg-default px-3.5 py-1 dark:bg-elevated">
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

    <dl class="grid grid-cols-2 gap-3">
      <div v-for="item in metaItems" :key="item.label" class="min-w-0">
        <dt class="text-[12px] text-muted">{{ item.label }}</dt>
        <dd class="select-text truncate" :title="item.value">{{ item.value }}</dd>
      </div>
      <div>
        <dt class="text-[12px] text-muted">Entorno</dt>
        <dd>
          <EnvBadge v-if="profile.environment" :environment="profile.environment" />
          <template v-else>—</template>
        </dd>
      </div>
    </dl>

    <div>
      <div class="mb-1 flex items-center justify-between">
        <h3 class="text-[13px] font-semibold">Comentarios</h3>
        <UButton :icon="icons.edit" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4' }" aria-label="Editar comentarios" title="Editar comentarios"
          @click="profileUi.openEdit(profile)" />
      </div>
      <p class="select-text whitespace-pre-wrap [overflow-wrap:anywhere]" :class="profile.comments ? 'text-toned' : 'text-dimmed'">{{ profile.comments || 'Sin comentarios' }}</p>
    </div>

    <div class="flex min-h-[150px] flex-1 flex-col">
      <div class="mb-2 flex items-center">
        <h3 class="flex-1 text-[13px] font-semibold">Logs</h3>
        <UButton :icon="icons.copy" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4' }" aria-label="Copiar logs" title="Copiar logs"
          :disabled="logLines.length === 0" @click="copy(logLines.join('\n'), 'Logs')" />
        <UButton :icon="icons.delete" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4' }" aria-label="Limpiar logs" title="Limpiar logs"
          :disabled="logLines.length === 0" @click="clearLogs" />
      </div>

      <div class="min-h-0 flex-1 select-text overflow-y-auto rounded-[10px] border border-default bg-default px-3 py-2.5 font-mono text-[12px] leading-[1.75]">
        <p v-if="logLines.length === 0" class="text-dimmed">Sin actividad en el log todavía.</p>
        <p v-for="(line, index) in logLines" :key="index" class="whitespace-pre-wrap [overflow-wrap:anywhere]"
          :class="logColor(line)">{{ line }}</p>
      </div>
    </div>
  </aside>
</template>
