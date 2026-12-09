<script setup lang="ts">
import { icons } from '@/constants/icons';
import ConfirmModal from '@/components/shared/ConfirmModal.vue';
import StatusBadge from '@/components/shared/StatusBadge.vue';
import EnvBadge from '@/components/connections/EnvBadge.vue';
import { useClipboard } from '@/composables/useClipboard';
import { destinationOf, maskDestination } from '@/composables/useDestination';
import { useTunnelActions } from '@/composables/useTunnelActions';
import { regionLabel } from '@/constants/awsRegions';
import { useProfileUiStore } from '@/stores/profileUi';
import { useProfilesStore } from '@/stores/profiles';
import { useTunnelsStore } from '@/stores/tunnels';
import { computed, ref, watch } from 'vue';

const profilesStore = useProfilesStore();
const tunnelsStore = useTunnelsStore();
const profileUi = useProfileUiStore();
const toast = useToast();
const { copy } = useClipboard();
const { start, stop, isBusy } = useTunnelActions();

const profile = computed(() => profileUi.selectedProfile);
const activeTunnel = computed(() => (profile.value ? tunnelsStore.findFor(profile.value) : undefined));
const logLines = computed(() => (profile.value ? tunnelsStore.logsByProfile[profile.value.id] ?? [] : []));

const confirmingDelete = ref(false);
const revealed = ref(false);

watch(
  () => profile.value?.id,
  () => {
    revealed.value = false;
  },
);

const typeLabel = computed(() => (profile.value?.type === 'ssh' ? 'SSH' : 'SSM'));
const isSsh = computed(() => profile.value?.type === 'ssh');
const fullDestination = computed(() => (profile.value ? destinationOf(profile.value) : ''));
const shownDestination = computed(() =>
  profile.value ? (revealed.value ? fullDestination.value : maskDestination(profile.value)) : '',
);
const bridge = computed(() =>
  isSsh.value ? profile.value?.host || '—' : profile.value?.instanceId || '—',
);

type MetaItem = { label: string; value: string };

const metaItems = computed<MetaItem[]>(() => {
  if (!profile.value) return [];
  const first = isSsh.value
    ? { label: 'Host', value: profile.value.host || '—' }
    : { label: 'Región', value: regionLabel(profile.value.region ?? '') };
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
    if (lower.includes('tunel desconectado:') || lower.includes('fallo') || lower.includes('no se pudo')) return 'text-red-400';
    if (lower.includes('conexion perdida') || lower.includes('reintento')) return 'text-amber-400';
    if (lower.includes('restablecida')) return 'text-green-400';
    return 'text-muted';
  }
  if (lower.includes('error') || lower.includes('fall')) return 'text-red-400';
  if (lower.includes('iniciado') || lower.includes('correctamente') || lower.includes('exitosa')) return 'text-green-400';
  if (lower.includes('conectando') || lower.includes('iniciando')) return 'text-blue-400';
  return 'text-muted';
}

async function remove() {
  if (!profile.value) return;
  try {
    await profilesStore.remove(profile.value.id);
  } catch (err) {
    toast.add({ title: 'No se pudo eliminar el perfil', description: (err as Error).message, color: 'error' });
  }
}

function clearLogs() {
  if (profile.value) tunnelsStore.clearLogs(profile.value.id);
}
</script>

<template>
  <aside v-if="profile" class="@container flex w-[clamp(380px,34vw,560px)] shrink-0 flex-col overflow-hidden bg-muted/40">
    <div class="flex flex-col gap-3.5 border-b border-muted px-5 pb-4 pt-4.5">
      <div class="flex items-center gap-2">
        <h2 class="truncate text-xl font-semibold">{{ profile.label }}</h2>
        <UBadge :label="typeLabel" color="neutral" variant="outline" size="sm" />
        <div class="flex-1" />
        <UButton :icon="icons.edit" color="neutral" variant="ghost" :ui="{ leadingIcon: 'size-5' }" aria-label="Editar"
          @click="profileUi.openEdit(profile)" />
        <UButton :icon="icons.duplicate" color="neutral" variant="ghost" :ui="{ leadingIcon: 'size-5' }" aria-label="Duplicar"
          @click="profileUi.openDuplicate(profile)" />
        <UButton :icon="icons.delete" color="error" variant="ghost" :ui="{ leadingIcon: 'size-5' }" aria-label="Eliminar"
          @click="confirmingDelete = true" />
      </div>

      <div class="flex items-center gap-2.5">
        <StatusBadge :profile="profile" :tunnel="activeTunnel" />
        <div class="flex-1" />
        <UButton v-if="activeTunnel" :icon="icons.stop" label="Detener" color="error" variant="soft"
          :loading="isBusy(profile)" @click="stop(profile)" />
        <UButton v-else :icon="icons.play" label="Iniciar" color="primary" variant="soft"
          :loading="isBusy(profile)" @click="start(profile)" />
      </div>

      <div class="divide-y divide-(--ui-border-muted) rounded-[10px] border border-default bg-elevated">
        <div class="flex items-center gap-2.5 px-3 py-2">
          <span class="w-16 text-[0.8rem] font-semibold uppercase tracking-wider text-muted">Local</span>
          <span class="flex-1 font-mono text-sm text-primary">localhost:{{ profile.localPort }}</span>
          <UButton :icon="icons.copy" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4.5' }"
            aria-label="Copiar dirección local" @click="copy(`localhost:${profile.localPort}`, 'Dirección local')" />
        </div>
        <div class="flex items-center gap-2.5 px-3 py-2.5">
          <span class="w-16 text-[0.8rem] font-semibold uppercase tracking-wider text-muted">Puente</span>
          <span class="min-w-0 flex-1 break-all font-mono text-sm">{{ bridge }}</span>
        </div>
        <div class="flex items-center gap-2.5 px-3 py-2">
          <span class="w-16 text-[0.8rem] font-semibold uppercase tracking-wider text-muted">Destino</span>
          <span class="min-w-0 flex-1 break-all font-mono text-sm">{{ shownDestination }}</span>
          <UButton :icon="revealed ? icons.hide : icons.reveal" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4.5' }"
            :aria-label="revealed ? 'Ocultar destino' : 'Ver destino completo'"
            :title="revealed ? 'Ocultar destino' : 'Ver destino completo'" @click="revealed = !revealed" />
          <UButton :icon="icons.copy" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4.5' }" aria-label="Copiar destino completo"
            title="Copiar destino completo" @click="copy(fullDestination, 'Destino')" />
        </div>
      </div>

      <div class="grid grid-cols-2 gap-x-2.5 @[520px]:grid-cols-4 gap-y-3 text-sm">
        <div v-for="item in metaItems" :key="item.label" class="flex min-w-0 flex-col gap-0.5">
          <span class="text-[0.8rem] text-muted">{{ item.label }}</span>
          <span class="truncate">{{ item.value }}</span>
        </div>
        <div class="flex flex-col gap-0.5">
          <span class="text-[0.8rem] text-muted">Entorno</span>
          <span><EnvBadge v-if="profile.environment" :environment="profile.environment" /><template
              v-else>—</template></span>
        </div>
      </div>
    </div>

    <div class="flex flex-col gap-1.5 px-5 pt-3">
      <div class="flex items-center">
        <h3 class="text-sm font-semibold">Comentarios</h3>
        <div class="flex-1" />
        <UButton :icon="icons.edit" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4.5' }" aria-label="Editar comentarios"
          @click="profileUi.openEdit(profile)" />
      </div>
      <p v-if="profile.comments" class="whitespace-pre-wrap rounded-lg border border-muted bg-elevated px-3 py-2.5 text-sm leading-normal text-toned">{{ profile.comments }}</p>
      <p v-else class="rounded-lg border border-muted bg-elevated px-3 py-2.5 text-sm text-dimmed">Sin comentarios</p>
    </div>

    <div class="flex min-h-0 flex-1 flex-col gap-2 px-5 pb-4 pt-3">
      <div class="flex items-center">
        <h3 class="text-sm font-semibold">Logs</h3>
        <div class="flex-1" />
        <UButton :icon="icons.copy" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4.5' }" aria-label="Copiar logs"
          title="Copiar logs" :disabled="logLines.length === 0" @click="copy(logLines.join('\n'), 'Logs')" />
        <UButton :icon="icons.delete" color="neutral" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4.5' }" aria-label="Limpiar logs"
          :disabled="logLines.length === 0" @click="clearLogs" />
      </div>

      <div class="flex-1 overflow-y-auto rounded-lg border border-muted bg-muted px-2.5 py-2">
        <p v-if="logLines.length === 0" class="font-mono text-[0.8rem] text-dimmed">Sin actividad en el log todavía.</p>
        <p v-for="(line, index) in logLines" :key="index" class="whitespace-pre-wrap font-mono text-[0.8rem] leading-7"
          :class="logColor(line)">
          {{ line }}
        </p>
      </div>
    </div>
  </aside>

  <aside v-else class="flex w-[clamp(380px,34vw,560px)] shrink-0 flex-col items-center justify-center gap-2 text-muted">
    <UIcon :name="icons.tunnel" class="size-8" />
    <span class="select-none font-mono text-[0.8rem] font-semibold">Selecciona o crea una conexión</span>
  </aside>

  <ConfirmModal v-if="profile" v-model:open="confirmingDelete" title="Eliminar perfil"
    :description="`Se eliminará «${profile.label}» de la lista de conexiones guardadas.`" confirm-label="Eliminar"
    danger @confirm="remove" />
</template>
