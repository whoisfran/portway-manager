<script setup lang="ts">
import { icons } from '@/constants/icons';
import { destinationOf, maskDestination } from '@/composables/useDestination';
import { useClipboard } from '@/composables/useClipboard';
import { usePortAvailability } from '@/composables/usePortAvailability';
import { useAwsEnvironmentStore } from '@/stores/awsEnvironment';
import { useProfileUiStore } from '@/stores/profileUi';
import { useProfilesStore } from '@/stores/profiles';
import type { ConnectionProfile } from '@/types/domain';
import { computed, reactive, ref, watch } from 'vue';

const props = defineProps<{ profile: ConnectionProfile | null }>();
const open = defineModel<boolean>('open', { default: false });

const profilesStore = useProfilesStore();
const profileUi = useProfileUiStore();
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

// value queda como string abierto (no ConnectionType/SSHAuthMethod)
// para que coincida con el tipo de state.type/state.authMethod, que
// tambien es string abierto -- ver el comentario en types/domain.ts.
const typeOptions: Array<{ label: string; value: string }> = [
  { label: 'AWS Systems Manager (SSM)', value: 'ssm' },
  { label: 'SSH', value: 'ssh' },
];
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
  { value: 'ssm', title: 'AWS SSM', hint: 'Session Manager, sin bastión' },
  { value: 'ssh', title: 'SSH', hint: 'Túnel por un host bastión' },
];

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
    :ui="{ content: 'w-[min(1240px,94vw)] max-w-none', body: 'p-0 sm:p-0' }">
    <template #body>
      <div class="grid max-h-[calc(100vh-160px)] min-h-0 grid-cols-1 overflow-y-auto min-[1100px]:grid-cols-[minmax(0,1fr)_clamp(340px,34%,480px)] min-[1100px]:grid-rows-[minmax(0,1fr)] min-[1100px]:overflow-hidden">
        <form class="flex min-w-0 flex-col gap-3.5 px-5.5 py-4.5 min-[1100px]:overflow-y-auto" @submit.prevent="submit">
          <div role="radiogroup" aria-label="Tipo de conexión" class="grid grid-cols-2 gap-2.5">
            <button v-for="card in typeCards" :key="card.value" type="button" role="radio"
              :aria-checked="state.type === card.value"
              class="flex flex-col rounded-[10px] border px-3 py-2.5 text-left transition-colors"
              :class="state.type === card.value ? 'border-primary bg-primary/10' : 'border-default hover:bg-elevated'"
              @click="state.type = card.value">
              <span class="font-semibold">{{ card.title }}</span>
              <span class="text-xs text-muted">{{ card.hint }}</span>
            </button>
          </div>

          <div class="grid grid-cols-3 gap-3.5">
            <UFormField label="Nombre" required>
              <UInput v-model="state.label" placeholder="ej. DB producción" class="w-full" />
            </UFormField>
            <UFormField label="Grupo">
              <UInputMenu v-model="state.group" mode="autocomplete" :items="groupOptions" placeholder="Opcional"
                class="w-full" />
            </UFormField>
            <UFormField label="Entorno">
              <USelect v-model="environmentModel" :items="environmentOptions" class="w-full" />
            </UFormField>
          </div>

          <template v-if="state.type === 'ssm'">
            <p class="text-[0.8rem] font-semibold uppercase tracking-wider text-muted">AWS</p>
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
                <UButton :icon="icons.refresh" color="neutral" variant="soft" aria-label="Actualizar instancias"
                  :loading="awsEnvironment.loadingInstances" :disabled="!state.profile || !state.region"
                  @click="loadInstances" />
              </div>
              <p v-if="awsEnvironment.instancesError" class="mt-1 text-xs text-error">{{ awsEnvironment.instancesError
                }}</p>
            </UFormField>
          </template>

          <template v-else>
            <p class="text-[0.8rem] font-semibold uppercase tracking-wider text-muted">SSH</p>
            <UFormField label="Host" required>
              <UInput v-model="state.host" placeholder="ej. bastion.midominio.com" class="w-full" />
            </UFormField>

            <div class="grid grid-cols-2 gap-3.5">
              <UFormField label="Puerto SSH">
                <UInputNumber v-model="state.port" :min="1" :max="65535" :increment="false" :decrement="false"
                  :format-options="{ useGrouping: false }" :ui="{ base: 'text-left' }" class="w-full" />
              </UFormField>
              <UFormField label="Usuario" required>
                <UInput v-model="state.user" placeholder="ej. ec2-user" class="w-full" />
              </UFormField>
            </div>

            <UFormField label="Método de autenticación" required>
              <USelect v-model="state.authMethod" :items="authMethodOptions" class="w-full" />
            </UFormField>

            <UFormField v-if="state.authMethod === 'password'" label="Contraseña" :required="!isEditing">
              <UInput v-model="state.password" type="password" :placeholder="isEditing ? 'Sin cambios' : ''"
                class="w-full" />
              <p v-if="isEditing" class="mt-1 text-xs text-muted">Déjala en blanco para conservar la contraseña ya
                guardada.</p>
            </UFormField>

            <template v-else>
              <UFormField label="Llave privada" required>
                <div class="flex gap-2">
                  <UInput :model-value="state.privateKeyPath" readonly placeholder="Selecciona un archivo…"
                    class="w-full" />
                  <UButton label="Buscar…" :icon="icons.folderOpen" color="neutral" variant="soft"
                    :loading="pickingKey" @click="pickPrivateKey" />
                </div>
              </UFormField>
              <UFormField label="Passphrase (opcional)">
                <UInput v-model="state.passphrase" type="password" :placeholder="isEditing ? 'Sin cambios' : ''"
                  class="w-full" />
                <p v-if="isEditing" class="mt-1 text-xs text-muted">Déjala en blanco para conservar la ya guardada.</p>
              </UFormField>
            </template>
          </template>

          <p class="text-[0.8rem] font-semibold uppercase tracking-wider text-muted">Puertos y destino</p>
          <div class="grid grid-cols-2 gap-3.5">
            <UFormField label="Puerto local" required>
              <UInputNumber v-model="state.localPort" :min="1" :max="65535" :increment="false" :decrement="false"
                :format-options="{ useGrouping: false }" :ui="{ base: 'text-left' }" class="w-full" />
              <p v-if="checkingPort" class="mt-1 text-xs text-muted">Comprobando puerto…</p>
              <p v-else-if="portStatus?.available" class="mt-1 flex items-center gap-1 text-xs text-green-600 dark:text-green-400">
                <UIcon :name="icons.check" class="size-3.5" />Libre
              </p>
              <p v-else-if="portStatus && portStatus.inUseBySameApp" class="mt-1 text-xs text-warning">
                En uso por el túnel «{{ portStatus.conflictLabel }}». Podrías detenerlo antes de iniciar este.
              </p>
              <p v-else-if="portStatus" class="mt-1 text-xs text-error">
                Ocupado por el sistema. Elige otro.
              </p>
            </UFormField>
            <UFormField label="Puerto remoto" required>
              <UInputNumber v-model="state.remotePort" :min="1" :max="65535" :increment="false" :decrement="false"
                :format-options="{ useGrouping: false }" :ui="{ base: 'text-left' }" class="w-full" />
            </UFormField>
          </div>

          <USwitch v-model="useRemoteHost" color="primary" :label="remoteHostToggleLabel" />
          <UFormField v-if="useRemoteHost" label="Host remoto">
            <UInput v-model="state.remoteHost" :type="revealed ? 'text' : 'password'" autocomplete="off"
              placeholder="ej. mi-base.internal" class="w-full" :ui="{ trailing: 'pe-1' }">
              <template #trailing>
                <UButton :icon="revealed ? icons.hide : icons.reveal" color="neutral" variant="link" size="sm"
                  :aria-label="revealed ? 'Ocultar host remoto' : 'Mostrar host remoto'"
                  :aria-pressed="revealed" @click="revealed = !revealed" />
              </template>
            </UInput>
          </UFormField>

          <UFormField label="Comentarios (opcional)">
            <UTextarea v-model="state.comments" :rows="2" autoresize class="w-full" />
          </UFormField>

          <p v-if="formError" class="text-sm text-error">{{ formError }}</p>
        </form>

        <aside
          class="flex min-w-0 flex-col gap-3.5 border-t border-muted bg-muted/40 p-5 min-[1100px]:overflow-y-auto min-[1100px]:border-t-0 min-[1100px]:border-l">
          <span class="text-[0.8rem] font-semibold uppercase tracking-wider text-muted">Vista previa</span>
          <div class="divide-y divide-(--ui-border-muted) rounded-[10px] border border-default bg-elevated">
            <div class="flex items-center gap-2.5 px-3.5 py-3">
              <UIcon :name="icons.local" class="size-4 shrink-0 text-primary" />
              <span class="font-mono text-sm text-primary">localhost:{{ state.localPort || '—' }}</span>
            </div>
            <div class="flex items-center gap-2.5 px-3.5 py-3">
              <UIcon :name="icons.bridge" class="size-4 shrink-0 text-toned" />
              <span class="min-w-0 [overflow-wrap:anywhere] font-mono text-sm">{{ previewBridge }}</span>
            </div>
            <div class="flex items-center gap-2.5 px-3.5 py-3">
              <UIcon :name="icons.destination" class="size-4 shrink-0 text-toned" />
              <span class="min-w-0 [overflow-wrap:anywhere] font-mono text-xs">{{ previewDestination }}</span>
            </div>
          </div>

          <div class="mt-1.5 flex items-center justify-between">
            <span class="text-[0.8rem] font-semibold uppercase tracking-wider text-muted">Comando equivalente</span>
            <UButton :icon="icons.copy" color="neutral" variant="ghost" size="xs" aria-label="Copiar comando"
              @click="copy(previewCommand, 'Comando')" />
          </div>
          <pre
            class="overflow-x-auto whitespace-pre rounded-lg border border-muted bg-muted p-3 font-mono text-[0.8rem] leading-relaxed text-toned">{{ displayedCommand }}</pre>
          <span class="text-xs leading-normal text-muted">Útil para depurar o compartir la conexión con alguien sin la
            app.</span>
        </aside>
      </div>
    </template>

    <template #footer="{ close }">
      <div class="flex w-full justify-end gap-2">
        <UButton label="Cancelar" color="neutral" variant="ghost" @click="close" />
        <UButton label="Guardar" color="primary" class="text-white" :loading="saving" @click="submit" />
      </div>
    </template>
  </UModal>
</template>
