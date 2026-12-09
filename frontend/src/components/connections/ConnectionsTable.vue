<script setup lang="ts">
import { icons } from '@/constants/icons';
import CircularProgress from '@/components/CircularProgress.vue';
import EnvBadge from '@/components/connections/EnvBadge.vue';
import { connectionStatus } from '@/composables/useConnectionStatus';
import { maskDestination } from '@/composables/useDestination';
import { useTunnelActions } from '@/composables/useTunnelActions';
import { useProfileUiStore } from '@/stores/profileUi';
import { useProfilesStore } from '@/stores/profiles';
import { useTunnelsStore } from '@/stores/tunnels';
import type { ConnectionProfile } from '@/types/domain';
import { computed } from 'vue';

const profilesStore = useProfilesStore();
const tunnelsStore = useTunnelsStore();
const profileUi = useProfileUiStore();
const { start, stop, isBusy } = useTunnelActions();

type ProfileGroup = { name: string; profiles: ConnectionProfile[]; activeCount: number };

const DOT_CLASS: Record<string, string> = {
  success: 'bg-green-500 shadow-[0_0_0_3px_rgb(34_197_94/0.18)]',
  warning: 'bg-amber-500',
  error: 'bg-red-500',
  neutral: 'bg-(--ui-text-dimmed)',
};

const ENV_ORDER: Record<string, number> = { prod: 0, dev: 1 };
const envRank = (p: ConnectionProfile) => ENV_ORDER[p.environment ?? ''] ?? 2;
const collator = new Intl.Collator(undefined, { sensitivity: 'base' });

const visibleProfiles = computed(() => {
  const query = profileUi.search.trim().toLowerCase();
  return profilesStore.profiles.filter((p) => {
    if (profileUi.activeOnly && !tunnelsStore.findFor(p)) return false;
    if (!query) return true;
    return (
      p.label.toLowerCase().includes(query) ||
      (p.group ?? '').toLowerCase().includes(query) ||
      String(p.localPort).includes(query)
    );
  });
});

const groups = computed<ProfileGroup[]>(() => {
  const byGroup = new Map<string, ConnectionProfile[]>();
  for (const profile of visibleProfiles.value) {
    const name = profile.group?.trim() ?? '';
    byGroup.set(name, [...(byGroup.get(name) ?? []), profile]);
  }

  return Array.from(byGroup.entries())
    .sort(([a], [b]) => (a === '' ? 1 : b === '' ? -1 : collator.compare(a, b)))
    .map(([name, profiles]) => ({
      name,
      profiles: [...profiles].sort((a, b) => envRank(a) - envRank(b) || collator.compare(a.label, b.label)),
      activeCount: profiles.filter((p) => tunnelsStore.findFor(p)).length,
    }));
});

const statusOf = (profile: ConnectionProfile) => connectionStatus(profile, tunnelsStore.findFor(profile));
</script>

<template>
  <div class="min-w-0 flex-1 overflow-auto border-r border-muted px-2.5 pt-1">
    <div v-if="profilesStore.loading" class="flex flex-col items-center justify-center gap-2 py-10">
      <CircularProgress class="h-6 w-6" />
      <span class="select-none font-mono text-[0.8rem] font-semibold">Cargando…</span>
    </div>
    <div v-else-if="groups.length === 0"
      class="flex flex-col items-center justify-center gap-2 py-10 text-center text-muted">
      <UIcon :name="icons.inbox" class="size-5" />
      <span class="select-none font-mono text-[0.8rem] font-semibold">
        {{ profilesStore.profiles.length === 0 ? 'Sin conexiones' : 'Sin resultados' }}
      </span>
    </div>

    <table v-else class="w-full table-fixed border-collapse text-sm">
      <thead>
        <tr class="text-left text-[0.8rem] font-semibold uppercase tracking-wider text-muted">
          <th class="h-9 w-8 border-b border-default px-2.5"><span class="sr-only">Estado</span></th>
          <th class="h-9 w-[38%] border-b border-default px-2.5">Nombre</th>
          <th class="h-9 w-24 border-b border-default px-2.5">Local</th>
          <th class="h-9 border-b border-default px-2.5">Destino</th>
          <th class="h-9 w-14 border-b border-default px-2.5"><span class="sr-only">Acción</span></th>
        </tr>
      </thead>
      <tbody>
        <template v-for="group in groups" :key="group.name">
          <tr>
            <td colspan="5" class="h-9 border-b border-default bg-muted px-1.5">
              <div class="flex items-center gap-2.5">
                <button type="button"
                  class="inline-flex h-7 items-center gap-2 rounded-md px-1.5 text-sm font-semibold hover:bg-elevated"
                  :class="group.name ? 'text-default' : 'italic text-muted'"
                  :aria-expanded="!profileUi.collapsedGroups[group.name]"
                  :aria-label="`${profileUi.collapsedGroups[group.name] ? 'Expandir' : 'Contraer'} ${group.name || 'Sin grupo'}`"
                  @click="profileUi.toggleGroup(group.name)">
                  <UIcon :name="icons.collapse" class="size-3.5 transition-transform"
                    :class="{ '-rotate-90': profileUi.collapsedGroups[group.name] }" />
                  {{ group.name || 'Sin grupo' }}
                </button>
                <span class="font-mono text-[0.8rem] text-muted">{{ group.profiles.length }}</span>
                <span v-if="group.activeCount > 0"
                  class="inline-flex items-center gap-1.5 text-[0.8rem] text-green-600 dark:text-green-400">
                  <span class="size-1.5 rounded-full bg-green-500" />
                  {{ group.activeCount }} {{ group.activeCount === 1 ? 'activo' : 'activos' }}
                </span>
              </div>
            </td>
          </tr>

          <template v-if="!profileUi.collapsedGroups[group.name]">
            <tr v-for="profile in group.profiles" :key="profile.id" class="group cursor-pointer"
              :class="profile.id === profileUi.selectedProfileId ? 'bg-primary/10 hover:bg-primary/15' : 'hover:bg-elevated'"
              :aria-selected="profile.id === profileUi.selectedProfileId"
              @click="profileUi.selectProfile(profile.id)">
              <td class="relative h-11 border-b border-muted px-2.5 xl:h-12">
                <span v-if="profile.id === profileUi.selectedProfileId" class="absolute inset-y-0 left-0 w-[3px] bg-primary" />
                <span class="block size-2 rounded-full" :class="DOT_CLASS[statusOf(profile).color]"
                  :title="statusOf(profile).label" />
              </td>
              <td class="h-11 border-b border-muted px-2.5 xl:h-12">
                <span class="flex min-w-0 items-center gap-2">
                  <span class="truncate" :title="profile.label"
                    :class="profile.id === profileUi.selectedProfileId ? 'font-semibold text-highlighted' : 'font-medium'">{{ profile.label }}</span>
                  <EnvBadge v-if="profile.environment" :environment="profile.environment" />
                </span>
              </td>
              <td class="h-11 border-b border-muted px-2.5 font-mono text-sm text-primary xl:h-12">:{{ profile.localPort }}</td>
              <td class="h-11 truncate border-b border-muted px-2.5 font-mono text-[0.9rem] text-muted xl:h-12"
                :title="maskDestination(profile)">
                {{ maskDestination(profile) }}
              </td>
              <td class="h-11 border-b border-muted px-2.5 text-right xl:h-12">
                <UButton v-if="tunnelsStore.findFor(profile)" :icon="icons.stop" color="error" variant="ghost"
                  size="sm" :ui="{ leadingIcon: 'size-4.5' }" :loading="isBusy(profile)" :aria-label="`Detener ${profile.label}`"
                  @click.stop="stop(profile)" />
                <UButton v-else :icon="icons.play" color="primary" variant="ghost" size="sm" :ui="{ leadingIcon: 'size-4.5' }"
                  :loading="isBusy(profile)" :aria-label="`Conectar ${profile.label}`" @click.stop="start(profile)" />
              </td>
            </tr>
          </template>
        </template>
      </tbody>
    </table>
  </div>
</template>
