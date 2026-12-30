<script setup lang="ts">
import TunnelsCard from '@/components/tunnels/TunnelsCard.vue';
import { icons } from '@/constants/icons';
import { useProfileUiStore, type ConnectionsView } from '@/stores/profileUi';
import { useProfilesStore } from '@/stores/profiles';
import { computed, type FunctionalComponent } from 'vue';

type NavItem = { view: ConnectionsView; label: string; icon: FunctionalComponent; count: number };

const profilesStore = useProfilesStore();
const profileUi = useProfileUiStore();
const collator = new Intl.Collator(undefined, { sensitivity: 'base' });

const sections = computed(() => {
  const profiles = profilesStore.profiles;
  const inEnv = (env: string) => profiles.filter((p) => p.environment === env).length;
  const connections: NavItem[] = [
    { view: 'all', label: 'Todas', icon: icons.tunnel, count: profiles.length },
    { view: 'env:prod', label: 'Producción', icon: icons.shield, count: inEnv('prod') },
    { view: 'env:dev', label: 'Desarrollo', icon: icons.code, count: inEnv('dev') },
  ];

  const counts = new Map<string, number>();
  for (const profile of profiles) {
    const name = profile.group?.trim() ?? '';
    counts.set(name, (counts.get(name) ?? 0) + 1);
  }
  const groups: NavItem[] = [...counts]
    .sort(([a], [b]) => (a === '' ? 1 : b === '' ? -1 : collator.compare(a, b)))
    .map(([name, count]) => ({ view: `group:${name}`, label: name || 'Sin grupo', icon: icons.folder, count }));

  const result = [{ title: 'Conexiones', items: connections, scrolls: false }];
  if ([...counts.keys()].some(Boolean)) result.push({ title: 'Grupos', items: groups, scrolls: true });
  return result;
});
</script>

<template>
  <nav aria-label="Vistas" class="flex w-[228px] shrink-0 flex-col border-r border-default bg-muted px-3 pb-3 pt-4">
    <div class="flex min-h-0 flex-1 flex-col gap-[18px]">
      <div v-for="section in sections" :key="section.title" class="flex flex-col"
        :class="section.scrolls ? 'min-h-0' : 'shrink-0'">
        <span class="px-2.5 pb-1.5 text-[12px] font-semibold uppercase tracking-wider text-muted">{{ section.title }}</span>
        <div class="flex flex-col gap-0.5" :class="{ 'min-h-0 overflow-y-auto': section.scrolls }">
          <button v-for="item in section.items" :key="item.view" type="button" :aria-pressed="profileUi.view === item.view"
            class="flex h-[34px] shrink-0 items-center gap-2.5 rounded-lg border px-2.5 text-left font-medium"
            :class="profileUi.view === item.view ? 'border-default bg-accented text-default' : 'border-transparent text-toned hover:bg-elevated'"
            :title="item.label" @click="profileUi.view = item.view">
            <UIcon :name="item.icon" class="size-[18px] shrink-0" :class="{ 'text-link': profileUi.view === item.view }" />
            <span class="min-w-0 flex-1 truncate">{{ item.label }}</span>
            <span class="tabular-nums text-muted">{{ item.count }}</span>
          </button>
        </div>
      </div>
    </div>

    <TunnelsCard />
  </nav>
</template>
