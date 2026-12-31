<script setup lang="ts">
import CircularProgress from '@/components/CircularProgress.vue';
import EnvBadge from '@/components/connections/EnvBadge.vue';
import { useClipboard } from '@/composables/useClipboard';
import { connectionStatus, STATUS_TEXT_CLASS } from '@/composables/useConnectionStatus';
import { maskDestination } from '@/composables/useDestination';
import { serviceIcon } from '@/composables/useServiceIcon';
import { useTunnelActions } from '@/composables/useTunnelActions';
import { icons } from '@/constants/icons';
import { useProfileUiStore, type StatusFilter } from '@/stores/profileUi';
import { useProfilesStore } from '@/stores/profiles';
import { useTunnelsStore } from '@/stores/tunnels';
import type { ConnectionProfile } from '@/types/domain';
import type { DropdownMenuItem } from '@nuxt/ui';
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';

const profilesStore = useProfilesStore();
const tunnelsStore = useTunnelsStore();
const profileUi = useProfileUiStore();
const { start, stop, isBusy } = useTunnelActions();
const { copy } = useClipboard();

const ENV_ORDER: Record<string, number> = { prod: 0, dev: 1 };
const envRank = (p: ConnectionProfile) => ENV_ORDER[p.environment ?? ''] ?? 2;
const collator = new Intl.Collator(undefined, { sensitivity: 'base' });
const groupOf = (p: ConnectionProfile) => p.group?.trim() ?? '';

const now = ref(Date.now());
let timer: ReturnType<typeof setInterval> | undefined;
onMounted(() => {
  timer = setInterval(() => {
    now.value = Date.now();
  }, 15_000);
});
onBeforeUnmount(() => clearInterval(timer));

const heading = computed(() => {
  const view = profileUi.view;
  if (view === 'all') return 'Conexiones';
  if (view === 'env:prod') return 'Producción';
  if (view === 'env:dev') return 'Desarrollo';
  return view.slice('group:'.length) || 'Sin grupo';
});

const viewed = computed(() => {
  const view = profileUi.view;
  return profilesStore.profiles.filter((p) => {
    if (view === 'all') return true;
    if (view.startsWith('env:')) return `env:${p.environment}` === view;
    return `group:${groupOf(p)}` === view;
  });
});

const matchesStatus = (p: ConnectionProfile, filter: StatusFilter) =>
  filter === 'all' || Boolean(tunnelsStore.findFor(p)) === (filter === 'active');

const pills = computed(() =>
  (
    [
      { value: 'all', label: 'Todas', dot: '' },
      { value: 'active', label: 'Activas', dot: 'bg-success' },
      { value: 'stopped', label: 'Detenidas', dot: 'bg-(--ui-text-dimmed)' },
    ] as const
  ).map((pill) => ({ ...pill, count: viewed.value.filter((p) => matchesStatus(p, pill.value)).length })),
);

function uptime(startedAt: string): string {
  const startedMs = new Date(startedAt).getTime();
  if (Number.isNaN(startedMs)) return '';
  const minutes = Math.floor(Math.max(0, now.value - startedMs) / 60_000);
  if (minutes < 1) return ' · <1 min';
  return minutes < 60 ? ` · ${minutes} min` : ` · ${Math.floor(minutes / 60)} h`;
}

const rows = computed(() => {
  const query = profileUi.search.trim().toLowerCase();
  return viewed.value
    .filter((p) => {
      if (!matchesStatus(p, profileUi.statusFilter)) return false;
      if (!query) return true;
      return (
        p.label.toLowerCase().includes(query) ||
        (p.group ?? '').toLowerCase().includes(query) ||
        String(p.localPort).includes(query)
      );
    })
    .sort((a, b) => {
      const [groupA, groupB] = [groupOf(a), groupOf(b)];
      const byGroup = groupA === groupB ? 0 : !groupA ? 1 : !groupB ? -1 : collator.compare(groupA, groupB);
      return byGroup || envRank(a) - envRank(b) || collator.compare(a.label, b.label);
    })
    .map((profile) => {
      const tunnel = tunnelsStore.findFor(profile);
      const status = connectionStatus(profile, tunnel);
      return {
        profile,
        tunnel,
        service: serviceIcon(profile.remotePort),
        subtitle: `${profile.type === 'ssh' ? 'SSH' : 'SSM'} · ${groupOf(profile) || 'Sin grupo'}`,
        status: tunnel?.status === 'running' ? status.label + uptime(tunnel.startedAt) : status.label,
        statusClass: STATUS_TEXT_CLASS[status.color],
        selected: profile.id === profileUi.selectedProfileId,
      };
    });
});

// The detail panel takes height from the table; post flush so it is already laid out.
const scroller = ref<HTMLElement | null>(null);
watch(
  () => profileUi.selectedProfileId,
  () => scroller.value?.querySelector('tr[data-selected]')?.scrollIntoView({ block: 'nearest' }),
  { flush: 'post' },
);

const menuItems = (profile: ConnectionProfile): DropdownMenuItem[][] => [
  [
    { label: 'Editar', icon: icons.edit, onSelect: () => profileUi.openEdit(profile) },
    { label: 'Duplicar', icon: icons.duplicate, onSelect: () => profileUi.openDuplicate(profile) },
  ],
  [{ label: 'Eliminar', icon: icons.delete, color: 'error', onSelect: () => profileUi.askDelete(profile) }],
];

const th = 'sticky top-0 z-10 h-[34px] border-b border-default bg-default px-2.5';
const td = 'h-[62px] border-b border-default px-2.5';
const actionUi = { leadingIcon: 'size-[17px]' };
</script>

<template>
  <main class="flex min-h-0 min-w-0 flex-1 flex-col px-6 pt-5">
    <div class="mb-3.5 flex flex-wrap items-center gap-2">
      <h1 class="min-w-0 flex-1 truncate text-[21px] font-bold tracking-tight">{{ heading }}</h1>
      <button v-for="pill in pills" :key="pill.value" type="button" :aria-pressed="profileUi.statusFilter === pill.value"
        class="flex h-8 items-center gap-[7px] whitespace-nowrap rounded-full border px-3 font-medium"
        :class="profileUi.statusFilter === pill.value ? 'border-primary bg-primary/22 text-default' : 'border-default text-toned hover:bg-elevated'"
        @click="profileUi.statusFilter = pill.value">
        <span v-if="pill.dot" class="size-2 rounded-full" :class="pill.dot" />
        {{ pill.label }}
        <span class="tabular-nums text-toned">{{ pill.count }}</span>
      </button>
      <UButton :icon="icons.add" label="Nueva" color="primary" class="ml-1.5 h-[34px] pr-3.5 font-semibold text-white"
        :ui="{ leadingIcon: 'size-4' }"
        @click="profileUi.openCreate" />
    </div>

    <div ref="scroller" class="@container min-h-0 flex-1 scroll-pt-[34px] overflow-auto">
      <div v-if="profilesStore.loading" class="flex flex-col items-center justify-center gap-2 py-10">
        <CircularProgress class="h-6 w-6" />
        <span class="select-none text-[13px]">Cargando…</span>
      </div>
      <div v-else-if="rows.length === 0" class="flex flex-col items-center justify-center gap-2 py-10 text-center text-muted">
        <UIcon :name="icons.inbox" class="size-5" />
        <span class="select-none text-[13px]">
          {{ profilesStore.profiles.length === 0 ? 'Sin conexiones' : 'Sin resultados' }}
        </span>
      </div>

      <table v-else class="w-full table-fixed border-separate border-spacing-0 text-left">
        <thead>
          <tr class="text-[12px] uppercase tracking-wider text-muted">
            <th scope="col" :class="th" class="w-[27%] @max-[900px]:w-[32%]">Nombre</th>
            <th scope="col" :class="th" class="w-[17%] @max-[900px]:w-[24%]">Estado</th>
            <th scope="col" :class="th" class="w-[15%] @max-[900px]:w-[20%]">Puertos</th>
            <th scope="col" :class="th" class="w-[20%] @max-[900px]:hidden">Destino</th>
            <th scope="col" :class="th" class="w-[9%] @max-[900px]:hidden">Entorno</th>
            <th scope="col" :class="th" class="w-[138px] text-right">Acciones</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in rows" :key="row.profile.id" class="cursor-pointer"
            :class="row.selected ? 'bg-primary/13' : 'hover:bg-elevated'" :data-selected="row.selected || undefined"
            @click="profileUi.selectProfile(row.selected ? null : row.profile.id)">
            <th scope="row" :class="td" class="font-normal">
              <div class="flex items-center gap-3">
                <span class="grid size-9 shrink-0 place-items-center rounded-[9px]" :class="row.service.class" :title="row.service.label">
                  <UIcon :name="row.service.icon" class="size-5" />
                </span>
                <span class="flex min-w-0 flex-col items-start">
                  <!-- No handler: the click bubbles to the row, which makes it keyboard accessible. -->
                  <button type="button" class="max-w-full truncate rounded-sm font-medium text-link focus-visible:outline-offset-2" :title="row.profile.label"
                    :aria-expanded="row.selected">{{ row.profile.label }}</button>
                  <span class="max-w-full truncate text-[13px] text-muted">{{ row.subtitle }}</span>
                </span>
              </div>
            </th>
            <td :class="td">
              <span class="flex items-center gap-2 text-toned" :title="row.status">
                <span class="size-2 shrink-0 rounded-full bg-current" :class="row.statusClass" />
                <span class="truncate">{{ row.status }}</span>
              </span>
            </td>
            <td :class="td" class="whitespace-nowrap font-mono text-[13px] text-link">
              <span class="flex items-center gap-1.5">
                {{ row.profile.localPort }}<UIcon :name="icons.arrowRight" class="size-3.5 shrink-0" />{{ row.profile.remotePort }}
              </span>
            </td>
            <td :class="td" class="truncate font-mono text-[13px] text-toned @max-[900px]:hidden"
              :title="maskDestination(row.profile)">
              {{ maskDestination(row.profile) }}
            </td>
            <td :class="td" class="@max-[900px]:hidden">
              <EnvBadge v-if="row.profile.environment" :environment="row.profile.environment" />
              <span v-else class="text-muted">—</span>
            </td>
            <td :class="td" @click.stop>
              <div class="flex justify-end gap-1.5">
                <UButton v-if="row.tunnel" :icon="icons.stop" color="neutral" variant="outline" :ui="actionUi"
                  class="h-8 w-[34px] justify-center text-error" :loading="isBusy(row.profile)"
                  :aria-label="`Detener ${row.profile.label}`" title="Detener" @click="stop(row.profile)" />
                <UButton v-else :icon="icons.play" color="neutral" variant="outline" :ui="actionUi"
                  class="h-8 w-[34px] justify-center text-success" :loading="isBusy(row.profile)"
                  :aria-label="`Iniciar ${row.profile.label}`" title="Iniciar" @click="start(row.profile)" />
                <UButton :icon="icons.copy" color="neutral" variant="outline" :ui="actionUi"
                  class="h-8 w-[34px] justify-center text-toned" aria-label="Copiar dirección local"
                  title="Copiar dirección local" @click="copy(`localhost:${row.profile.localPort}`, 'Dirección local')" />
                <UDropdownMenu :items="menuItems(row.profile)" :content="{ align: 'end' }">
                  <UButton :icon="icons.more" color="neutral" variant="outline" :ui="actionUi"
                    class="h-8 w-[34px] justify-center text-toned" aria-label="Más acciones" title="Más acciones" />
                </UDropdownMenu>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </main>
</template>
