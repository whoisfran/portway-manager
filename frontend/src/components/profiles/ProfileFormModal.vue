<script setup lang="ts">
import { icons } from '@/constants/icons';
import { destinationOf, maskDestination } from '@/composables/useDestination';
import { useClipboard } from '@/composables/useClipboard';
import { usePortAvailability } from '@/composables/usePortAvailability';
import { useAwsEnvironmentStore } from '@/stores/awsEnvironment';
import { useProfileUiStore } from '@/stores/profileUi';
import { useProfilesStore } from '@/stores/profiles';
import { useTunnelsStore } from '@/stores/tunnels';
import type { ConnectionProfile } from '@/types/domain';
import { computed, reactive, ref, watch } from 'vue';

const props = defineProps<{ profile: ConnectionProfile | null }>();
const open = defineModel<boolean>('open', { default: false });

const profilesStore = useProfilesStore();
const profileUi = useProfileUiStore();
const tunnelsStore = useTunnelsStore();
const awsEnvironment = useAwsEnvironmentStore();
const toast = useToast();
const { copy } = useClipboard();

function emptyProfile(): ConnectionProfile {
  return {
    id: '',
    label: '',
    type: 'ssm',
    group: '',
    environment: '',
    comments: '',
    localPort: 0,
    remotePort: 0,
    remoteHost: '',
    profile: '',
    region: '',
    instanceId: '',
    instanceLabel: '',
    host: '',
    port: 22,
    user: '',
    authMethod: 'password',
    password: '',
    privateKeyPath: '',
    passphrase: '',
  };
}

const state = reactive<ConnectionProfile>(emptyProfile());
const useRemoteHost = ref(false);
const saving = ref(false);
const pickingKey = ref(false);
const formError = ref<string | null>(null);
const revealed = ref(false);

const groupOptions = computed(() => {
  const seen = new Map<string, string>();
  for (const p of profilesStore.profiles) {
    const g = p.group?.trim();
    if (g && !seen.has(g.toLowerCase())) seen.set(g.toLowerCase(), g);
  }
  return [...seen.values()].sort((a, b) => a.localeCompare(b, undefined, { sensitivity: 'base' }));
});

const isEditing = computed(() => Boolean(props.profile?.id));

const localPortRef = computed(() => state.localPort || null);
const { status: portStatus, checking: checkingPort } = usePortAvailability(localPortRef);

const portOwnerId = computed(
  () => tunnelsStore.activeTunnels.find((t) => t.request.localPort === state.localPort)?.request.favoriteId,
);
const usedByThisProfile = computed(() => Boolean(state.id) && portOwnerId.value === state.id);
const portOwnerLabel = computed(
  () => (portOwnerId.value && profilesStore.getById(portOwnerId.value)?.label) || portStatus.value?.conflictLabel,
);

const authMethodOptions: Array<{ label: string; value: string }> = [
  { label: 'Contraseña', value: 'password' },
  { label: 'Llave privada', value: 'privateKey' },
];

const profileOptions = computed(() => awsEnvironment.profiles.map((p) => ({ label: p, value: p })));
const regionOptions = computed(() => awsEnvironment.regions.map((r) => ({ label: r, value: r })));
const instanceOptions = computed(() =>
  awsEnvironment.instances.map((i) => ({
    label: i.name ? `${i.name} — ${i.instanceId}` : i.instanceId,
    value: i.instanceId,
  })),
);

const environmentOptions = [
  { label: 'Ninguno', value: 'none' },
  { label: 'Prod', value: 'prod' },
  { label: 'Dev', value: 'dev' },
];
const environmentModel = computed({
  get: () => state.environment || 'none',
  set: (value: string) => {
    state.environment = value === 'prod' || value === 'dev' ? value : '';
  },
});

const typeCards = [
  { value: 'ssm', title: 'AWS SSM', hint: 'Session Manager, sin bastión', icon: icons.cloud },
  { value: 'ssh', title: 'SSH', hint: 'Túnel por un host bastión', icon: icons.terminal },
];

const sectionTitle = 'mt-1 text-[12px] font-semibold uppercase tracking-wider text-muted';

const effectiveRemoteHost = computed(() => (useRemoteHost.value ? state.remoteHost?.trim() ?? '' : ''));
const previewBridge = computed(() => {
  if (state.type === 'ssh') {
    return state.user && state.host ? `${state.user}@${state.host}` : state.host || '—';
  }
  return state.instanceId || '—';
});
const maskedRemoteHost = computed(() => `${effectiveRemoteHost.value.slice(0, 12)}***`);
const hideRemoteHost = computed(() => !revealed.value && Boolean(effectiveRemoteHost.value));
const previewDestination = computed(() => {
  const profile = { ...state, remoteHost: effectiveRemoteHost.value };
  if (!profile.remotePort || destinationOf(profile).startsWith(':')) return '—';
  return hideRemoteHost.value ? maskDestination(profile) : destinationOf(profile);
});
const previewCommand = computed(() => {
  if (state.type === 'ssh') {
    const target = effectiveRemoteHost.value || 'localhost';
    const login = state.user ? `${state.user}@${state.host}` : state.host;
    return `ssh -N -L ${state.localPort}:${target}:${state.remotePort} ${login} -p ${state.port || 22}`;
  }
  const flags = [
    state.profile ? `--profile ${state.profile}` : '',
    state.region ? `--region ${state.region}` : '',
  ].filter(Boolean);
  const remote = effectiveRemoteHost.value;
  const document = remote ? 'AWS-StartPortForwardingSessionToRemoteHost' : 'AWS-StartPortForwardingSession';
  const params = `${remote ? `host=${remote},` : ''}portNumber=${state.remotePort},localPortNumber=${state.localPort}`;
  return ['aws ssm start-session', `--target ${state.instanceId || '<instance-id>'}`, `--document-name ${document}`, `--parameters ${params}`, ...flags].join(' \\\n  ');
});

const previewRoute = computed(() => [
  { label: 'Local', value: `localhost:${state.localPort || '—'}`, icon: icons.local, iconClass: 'text-link', valueClass: 'text-link' },
  { label: 'Puente', value: previewBridge.value, icon: icons.bridge, iconClass: 'text-toned', valueClass: '' },
  { label: 'Destino', value: previewDestination.value, icon: icons.destination, iconClass: 'text-toned', valueClass: '' },
]);

const displayedCommand = computed(() =>
  hideRemoteHost.value ? previewCommand.value.replaceAll(effectiveRemoteHost.value, maskedRemoteHost.value) : previewCommand.value,
);

const remoteHostToggleLabel = computed(() =>
  state.type === 'ssh'
    ? 'Túnel hacia un host remoto distinto del servidor SSH'
    : 'Túnel hacia un host remoto distinto de la instancia',
);

watch(
  () => open.value,
  (isOpen) => {
    if (!isOpen) return;

    // Primero se limpia a los valores por defecto y luego se
    // sobreescriben con el perfil a editar: si no se hiciera asi, al
    // editar un perfil de un tipo justo despues de haber editado uno
    // de otro tipo, campos como host/user (SSH) quedarian con el
    // valor del perfil anterior en vez de vacios (esos campos ni
    // siquiera vienen en el JSON de un favorito SSM, por lo que un
    // Object.assign directo nunca los habria limpiado).
    Object.assign(state, emptyProfile(), props.profile ? { ...props.profile } : {});
    useRemoteHost.value = Boolean(props.profile?.remoteHost);
    formError.value = null;
    revealed.value = false;

    if (awsEnvironment.profiles.length === 0) awsEnvironment.loadProfiles();
    if (awsEnvironment.regions.length === 0) awsEnvironment.loadRegions();

    // Solo para un perfil nuevo (no al editar ni duplicar, donde ya
    // hay un perfil/region que no queremos pisar): preselecciona con
    // lo que la AWS CLI usaria por defecto en este equipo.
    if (!props.profile) {
      prefillFromAwsDefaults();
    }
  },
  { immediate: true },
);

// Si el usuario cambia a SSH sin haber tocado el puerto todavia,
// parte de 22 (el default real de un servidor SSH) en vez de 0.
watch(
  () => state.type,
  (type) => {
    if (type === 'ssh' && !state.port) {
      state.port = 22;
    }
  },
);

async function prefillFromAwsDefaults() {
  if (!awsEnvironment.defaults) {
    await awsEnvironment.loadDefaults();
  }
  if (!open.value || props.profile) return; // se cerro, o cambio a editar/duplicar mientras cargaba

  if (!state.profile && awsEnvironment.defaults?.profile) {
    state.profile = awsEnvironment.defaults.profile;
  }
  if (!state.region && awsEnvironment.defaults?.region) {
    state.region = awsEnvironment.defaults.region;
  }
}

// Carga las instancias solas en cuanto perfil y region quedan
// definidos -- por el default preseleccionado, al editar un perfil
// existente, o al cambiarlos a mano -- sin esperar a que el usuario
// le de al boton de refresh.
watch([() => state.profile, () => state.region], ([profile, region]) => {
  if (profile && region) {
    loadInstances();
  }
});

function selectInstance(instanceId: string) {
  state.instanceId = instanceId;
  state.instanceLabel = awsEnvironment.instances.find((i) => i.instanceId === instanceId)?.name || instanceId;
}

function loadInstances() {
  if (!state.profile || !state.region) return;
  return awsEnvironment.loadInstances(state.profile, state.region);
}

async function pickPrivateKey() {
  pickingKey.value = true;
  try {
    const path = await profilesStore.pickPrivateKeyFile();
    if (path) state.privateKeyPath = path;
  } catch (err) {
    formError.value = (err as Error).message;
  } finally {
    pickingKey.value = false;
  }
}

function validate(): string | null {
  if (!state.label.trim()) return 'El perfil debe tener un nombre.';
  if (!state.localPort || state.localPort <= 0) return 'El puerto local es inválido.';
  if (!state.remotePort || state.remotePort <= 0) return 'El puerto remoto es inválido.';

  if (state.type === 'ssm') {
    if (!state.instanceId) return 'Selecciona una instancia.';
    return null;
  }

  if (!state.host?.trim()) return 'Indica el host del servidor SSH.';
  if (!state.user?.trim()) return 'Indica el usuario de la conexión SSH.';

  if (state.authMethod === 'password') {
    // Al editar, un campo vacio significa "no la cambies" (el backend
    // nunca la devuelve, ver ConnectionProfile.password) -- solo es
    // obligatoria al crear un perfil nuevo.
    if (!state.password && !isEditing.value) return 'Indica la contraseña de la conexión SSH.';
  } else if (state.authMethod === 'privateKey') {
    if (!state.privateKeyPath?.trim()) return 'Selecciona el archivo de la llave privada.';
  } else {
    return 'Selecciona un método de autenticación.';
  }
  return null;
}

async function submit() {
  formError.value = validate();
  if (formError.value) return;

  if (!useRemoteHost.value) {
    state.remoteHost = '';
  }

  const typedGroup = state.group?.trim() ?? '';
  state.group = groupOptions.value.find((g) => g.toLowerCase() === typedGroup.toLowerCase()) ?? typedGroup;

  saving.value = true;
  try {
    const saved = await profilesStore.save({ ...state });
    if (!isEditing.value) profileUi.resetFilters();
    profileUi.selectProfile(saved.id);
    toast.add({ title: isEditing.value ? 'Perfil actualizado' : 'Perfil creado', color: 'success' });
    open.value = false;
  } catch (err) {
    formError.value = (err as Error).message;
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <UModal v-model:open="open" :title="isEditing ? 'Editar conexión' : 'Nueva conexión'" close
    :ui="{ content: 'w-[min(1080px,calc(100vw-40px))] max-w-none max-h-[calc(100dvh-40px)] sm:max-h-[calc(100dvh-40px)]', body: 'p-0 sm:p-0' }">
    <template #body>
      <div class="grid max-h-[calc(100dvh-158px)] min-h-0 grid-cols-1 overflow-y-auto min-[1100px]:grid-cols-[minmax(0,1fr)_352px] min-[1100px]:grid-rows-[minmax(0,1fr)] min-[1100px]:overflow-hidden">
        <form class="flex min-w-0 flex-col gap-3.5 px-[22px] py-[18px] min-[1100px]:overflow-y-auto" @submit.prevent="submit">
          <div role="radiogroup" aria-label="Tipo de conexión" class="grid grid-cols-2 gap-3.5">
            <button v-for="card in typeCards" :key="card.value" type="button" role="radio"
              :aria-checked="state.type === card.value"
              class="flex items-center gap-3 rounded-[10px] border px-3 py-2.5 text-left transition-colors"
              :class="state.type === card.value ? 'border-primary bg-primary/10' : 'border-default hover:bg-elevated'"
              @click="state.type = card.value">
              <span class="grid size-[34px] shrink-0 place-items-center rounded-[9px]"
                :class="state.type === card.value ? 'bg-primary text-white' : 'bg-accented text-toned'">
                <UIcon :name="card.icon" class="size-[19px]" />
              </span>
              <span class="flex flex-col">
                <span class="font-semibold">{{ card.title }}</span>
                <span class="text-[13px] text-toned">{{ card.hint }}</span>
              </span>
            </button>
          </div>

          <div class="grid grid-cols-[minmax(0,1.15fr)_minmax(0,1fr)_minmax(0,1.1fr)] gap-3.5">
            <UFormField label="Nombre" required>
              <UInput v-model="state.label" placeholder="ej. DB producción" class="w-full" />
            </UFormField>
            <UFormField label="Grupo">
              <UInputMenu v-model="state.group" mode="autocomplete" :items="groupOptions" placeholder="Opcional"
                class="w-full" />
            </UFormField>
            <div role="group" aria-label="Entorno" class="flex min-w-0 flex-col gap-1.5">
              <span class="text-[13px] font-medium text-toned">Entorno</span>
              <UTabs :model-value="environmentModel" :items="environmentOptions" :content="false" color="neutral" size="xs"
                @update:model-value="(value: string | number) => (environmentModel = String(value))" />
            </div>
          </div>

          <template v-if="state.type === 'ssm'">
            <h3 :class="sectionTitle">AWS</h3>
            <div class="grid grid-cols-2 gap-3.5">
              <UFormField label="Perfil" required>
                <USelect v-model="state.profile" :items="profileOptions" :loading="awsEnvironment.loadingProfiles"
                  placeholder="Selecciona un perfil" class="w-full" />
              </UFormField>
              <UFormField label="Región" required>
                <USelect v-model="state.region" :items="regionOptions" placeholder="Selecciona una región"
                  class="w-full" />
              </UFormField>
            </div>

            <UFormField label="Instancia" required>
              <div class="flex gap-2">
                <USelect :model-value="state.instanceId" :items="instanceOptions"
                  :loading="awsEnvironment.loadingInstances" :disabled="!state.profile || !state.region"
                  placeholder="Selecciona una instancia" class="w-full" @update:model-value="selectInstance" />
                <UButton :icon="icons.refresh" color="neutral" variant="outline" aria-label="Actualizar instancias"
                  class="size-[38px] shrink-0 justify-center text-toned" :ui="{ leadingIcon: 'size-[17px]' }"
                  :loading="awsEnvironment.loadingInstances" :disabled="!state.profile || !state.region"
                  @click="loadInstances" />
              </div>
              <p v-if="awsEnvironment.instancesError" class="mt-1 text-[12.5px] text-error">{{ awsEnvironment.instancesError
                }}</p>
            </UFormField>
          </template>

          <template v-else>
            <h3 :class="sectionTitle">Servidor SSH</h3>
            <div class="grid grid-cols-[minmax(0,2fr)_minmax(0,0.8fr)_minmax(0,1.2fr)] gap-3.5">
              <UFormField label="Host" required>
                <UInput v-model="state.host" placeholder="ej. bastion.midominio.com" class="w-full" />
              </UFormField>
              <UFormField label="Puerto SSH">
                <UInputNumber v-model="state.port" :min="1" :max="65535" :increment="false" :decrement="false"
                  :format-options="{ useGrouping: false }" :ui="{ base: 'text-left' }" class="w-full" />
              </UFormField>
              <UFormField label="Usuario" required>
                <UInput v-model="state.user" placeholder="ej. ec2-user" class="w-full" />
              </UFormField>
            </div>

            <div class="grid grid-cols-2 items-start gap-3.5">
              <div role="group" aria-label="Método de autenticación" class="flex min-w-0 flex-col gap-1.5">
                <span class="text-[13px] font-medium text-toned">Método de autenticación</span>
                <UTabs :model-value="state.authMethod" :items="authMethodOptions" :content="false" color="neutral"
                  size="xs"
                  @update:model-value="(value: string | number) => (state.authMethod = String(value))" />
              </div>

              <UFormField v-if="state.authMethod === 'password'" label="Contraseña" :required="!isEditing">
                <UInput v-model="state.password" type="password" :placeholder="isEditing ? 'Sin cambios' : ''"
                  class="w-full" />
                <p v-if="isEditing" class="mt-1 text-[12.5px] text-muted">Déjala en blanco para conservar la contraseña ya
                  guardada.</p>
              </UFormField>
              <UFormField v-else label="Passphrase (opcional)">
                <UInput v-model="state.passphrase" type="password" :placeholder="isEditing ? 'Sin cambios' : ''"
                  class="w-full" />
                <p v-if="isEditing" class="mt-1 text-[12.5px] text-muted">Déjala en blanco para conservar la ya guardada.</p>
              </UFormField>
            </div>

            <UFormField v-if="state.authMethod !== 'password'" label="Llave privada" required>
              <div class="flex gap-2">
                <UInput :model-value="state.privateKeyPath" readonly placeholder="Selecciona un archivo…"
                  class="w-full" :ui="{ base: 'font-mono md:text-[13px]' }" />
                <UButton label="Buscar…" :icon="icons.folderOpen" color="neutral" variant="outline"
                  class="h-[38px] shrink-0 px-3.5" :loading="pickingKey" @click="pickPrivateKey" />
              </div>
            </UFormField>
          </template>

          <h3 :class="sectionTitle">Puertos y destino</h3>
          <div class="grid grid-cols-[minmax(0,1fr)_20px_minmax(0,1fr)] items-start gap-3">
            <UFormField label="Puerto local" required>
              <UInputNumber :model-value="state.localPort || null" placeholder="5433"
                @update:model-value="(value: number | null) => (state.localPort = value ?? 0)" :min="1" :max="65535" :increment="false" :decrement="false"
                :format-options="{ useGrouping: false }" :ui="{ base: 'text-left font-mono md:text-[13px]' }" class="w-full" />
              <p v-if="checkingPort" class="mt-1.5 text-[12.5px] text-muted">Comprobando puerto…</p>
              <p v-else-if="!state.localPort" class="mt-1.5 text-[12.5px] text-muted">Se comprueba al escribirlo</p>
              <p v-else-if="portStatus?.available" class="mt-1.5 flex items-center gap-1 text-[12.5px] text-success">
                <UIcon :name="icons.check" class="size-3.5" />Libre
              </p>
              <p v-else-if="portStatus?.inUseBySameApp && usedByThisProfile" class="mt-1.5 text-[12.5px] text-muted">
                En uso por esta conexión
              </p>
              <p v-else-if="portStatus?.inUseBySameApp" class="mt-1.5 text-[12.5px] text-warning">
                En uso por el túnel «{{ portOwnerLabel }}». Podrías detenerlo antes de iniciar este.
              </p>
              <p v-else-if="portStatus" class="mt-1 text-[12.5px] text-error">
                Ocupado por el sistema. Elige otro.
              </p>
            </UFormField>
            <UIcon :name="icons.arrowRight" class="mt-[33px] size-5 text-muted" />
            <UFormField label="Puerto remoto" required>
              <UInputNumber :model-value="state.remotePort || null" placeholder="5432"
                @update:model-value="(value: number | null) => (state.remotePort = value ?? 0)" :min="1" :max="65535" :increment="false" :decrement="false"
                :format-options="{ useGrouping: false }" :ui="{ base: 'text-left font-mono md:text-[13px]' }" class="w-full" />
            </UFormField>
          </div>

          <USwitch v-model="useRemoteHost" color="primary" :label="remoteHostToggleLabel" />
          <UFormField v-if="useRemoteHost" label="Host remoto">
            <div class="flex gap-2">
              <UInput v-model="state.remoteHost" :type="revealed ? 'text' : 'password'" autocomplete="off"
                placeholder="ej. mi-base.internal" class="w-full" :ui="{ base: 'font-mono md:text-[13px]' }" />
              <UButton :icon="revealed ? icons.hide : icons.reveal" color="neutral" variant="outline"
                class="size-[38px] shrink-0 justify-center text-toned" :ui="{ leadingIcon: 'size-[17px]' }"
                :aria-label="revealed ? 'Ocultar host remoto' : 'Mostrar host remoto'"
                :aria-pressed="revealed" @click="revealed = !revealed" />
            </div>
          </UFormField>

          <UFormField label="Comentarios (opcional)">
            <UTextarea v-model="state.comments" :rows="2" autoresize class="w-full" :ui="{ base: 'min-h-[58px]' }" />
          </UFormField>
        </form>

        <aside aria-label="Vista previa"
          class="flex min-w-0 flex-col gap-3 border-t border-default bg-muted px-5 py-[18px] dark:bg-default min-[1100px]:overflow-y-auto min-[1100px]:border-t-0 min-[1100px]:border-l">
          <h3 :class="sectionTitle">Vista previa</h3>
          <div class="rounded-xl border border-default bg-default px-3.5 py-1 dark:bg-elevated">
            <div v-for="step in previewRoute" :key="step.label" class="flex items-center gap-3 py-2.5">
              <UIcon :name="step.icon" class="size-[18px] shrink-0" :class="step.iconClass" />
              <div class="min-w-0">
                <div class="text-[12px] text-muted">{{ step.label }}</div>
                <div class="font-mono text-[13px] [overflow-wrap:anywhere]" :class="step.valueClass">{{ step.value }}</div>
              </div>
            </div>
          </div>

          <div class="mt-1.5 flex items-center justify-between">
            <h3 :class="sectionTitle">Comando equivalente</h3>
            <UButton :icon="icons.copy" color="neutral" variant="ghost" class="size-[30px] justify-center text-toned"
              :ui="{ leadingIcon: 'size-4' }" aria-label="Copiar comando"
              @click="copy(previewCommand, 'Comando')" />
          </div>
          <pre
            class="select-text whitespace-pre-wrap rounded-[10px] border border-default bg-default px-3.5 py-3 font-mono text-[12px] leading-[1.7] text-toned [overflow-wrap:anywhere] dark:bg-muted">{{ displayedCommand }}</pre>
          <span class="text-[13px] text-muted">Útil para depurar o compartir la conexión con alguien sin la
            app.</span>
        </aside>
      </div>
    </template>

    <template #footer="{ close }">
      <div class="flex w-full items-center justify-end gap-2">
        <span role="alert" class="min-w-0 flex-1 text-error">{{ formError }}</span>
        <UButton label="Cancelar" color="neutral" variant="outline" class="h-9 bg-transparent px-3.5 dark:bg-transparent" @click="close" />
        <UButton :label="isEditing ? 'Guardar cambios' : 'Guardar'" color="primary" class="h-9 px-[18px] font-semibold text-white" :loading="saving" @click="submit" />
      </div>
    </template>
  </UModal>
</template>
