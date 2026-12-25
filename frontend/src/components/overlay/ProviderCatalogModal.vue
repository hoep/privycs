<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog as="div" class="relative z-50" @close="$emit('close')">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="dlg dlg--lg">
              <div class="dlg-head">
                <span class="gi">
                  <ServerStackIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> SERVER CATALOG <span class="br">]</span></span>
                  <DialogTitle as="h2">Provider Server Catalog</DialogTitle>
                  <p class="sub">{{ settings?.interface_name || 'Loading...' }}</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <div class="dlg-body">
                <div v-if="loading" class="flex items-center justify-center py-12">
                  <div class="inline-block h-8 w-8 animate-spin rounded-full border-2 border-solid border-[var(--teal)] border-r-transparent"></div>
                </div>

                <div v-else-if="error && !settings" class="text-center py-8">
                  <ExclamationTriangleIcon class="h-12 w-12 mx-auto mb-4" style="color:var(--warn-fg)" />
                  <p style="color:var(--warn-fg)">{{ error }}</p>
                  <button type="button" class="mt-4 text-sm font-medium hover:underline" style="color:var(--teal)" @click="load">
                    Try Again
                  </button>
                </div>

                <div v-else-if="settings" class="space-y-6">
                  <p class="text-sm text-text-secondary">
                    Compares the provider's public server list with the exits of this interface.
                    Servers are matched by their WireGuard public key. Servers that moved to a new
                    address can be updated automatically; removed or deactivated servers are only
                    reported, with a replacement suggestion from the same city.
                  </p>

                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Catalog</label>
                    <AppListbox v-model="form.provider_catalog" :options="catalogOptions" placeholder="Select a catalog" />
                  </div>

                  <div class="flex items-center justify-between gap-4">
                    <div>
                      <p class="text-sm font-medium text-text">Update changed server addresses automatically</p>
                      <p class="text-xs text-text-secondary">Same server (same key), new IP: the exit's endpoint is updated and its tunnel restarted.</p>
                    </div>
                    <AppSwitch v-model="form.catalog_auto_update_endpoint" :disabled="!form.provider_catalog" size="md" />
                  </div>

                  <div class="flex items-center justify-between gap-4">
                    <div>
                      <p class="text-sm font-medium text-text">Correct tunnel addresses automatically</p>
                      <p class="text-xs text-text-secondary">Needs a registered provider account. An exit whose tunnel address is not the one of its key gets its key's address and its tunnel restarted.</p>
                    </div>
                    <AppSwitch v-model="form.catalog_auto_fix_address" :disabled="!form.provider_catalog" size="md" />
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Warn above active connections per key</label>
                    <NumberInput v-model="form.max_connections_per_key" :min="0" :max="1000" input-class="w-full" :disabled="!form.provider_catalog" />
                    <p class="text-xs text-text-secondary mt-1">
                      0 = no warning. {{ defaultLimitHint }}
                    </p>
                  </div>

                  <p v-if="error" class="text-sm" style="color:var(--warn-fg)">{{ error }}</p>

                  <div v-if="lastCheck" class="space-y-3">
                    <h3 class="text-sm font-semibold text-text">Last check</h3>
                    <p class="text-xs text-text-secondary">{{ formatTime(lastCheck.checked_at) }}</p>
                    <p v-if="lastCheck.error" class="text-sm" style="color:var(--warn-fg)">{{ lastCheck.error }}</p>
                    <div v-else class="flex flex-wrap gap-2">
                      <span v-for="(n, status) in lastCheck.counts" :key="status" class="pill" :class="statusPillClass(status)">
                        <span class="pdot"></span>{{ statusLabel(status) }}: {{ n }}
                      </span>
                    </div>

                    <div v-if="lastCheck.key_load && lastCheck.key_load.length">
                      <h3 class="text-sm font-semibold text-text mb-2">Active connections per key</h3>
                      <div class="overflow-x-auto"><table class="tbl w-full">
                        <thead>
                          <tr><th>Key</th><th>Active here</th><th>All agents</th><th>Limit</th><th>Status</th></tr>
                        </thead>
                        <tbody>
                          <tr v-for="k in lastCheck.key_load" :key="k.key_prefix">
                            <td class="font-mono text-xs">{{ k.key_prefix }}</td>
                            <td>{{ k.active }}</td>
                            <td>{{ k.total_active || k.active }}</td>
                            <td>{{ k.limit || '-' }}</td>
                            <td>
                              <span class="pill" :class="(k.over_limit || k.over_total) ? 'off' : 'on'">
                                <span class="pdot"></span>{{ (k.over_limit || k.over_total) ? 'Over limit' : 'OK' }}
                              </span>
                            </td>
                          </tr>
                        </tbody>
                      </table></div>
                    </div>
                  </div>
                  <div v-if="exitFindings.length" class="space-y-2">
                    <h3 class="text-sm font-semibold text-text">Exits needing attention</h3>
                    <p class="text-xs text-text-secondary">
                      Exclude exits that do not use a server of this provider, such as your own server.
                      Excluded exits are not checked, not updated and not counted per key.
                      For a city without an active server the nearest city is suggested.
                    </p>
                    <div class="overflow-x-auto"><table class="tbl w-full">
                      <thead>
                        <tr><th>Exit</th><th>Status</th><th>Detail</th><th></th></tr>
                      </thead>
                      <tbody>
                        <tr v-for="e in exitFindings" :key="e.exit_id">
                          <td class="font-mono text-xs">{{ e.exit_name }}</td>
                          <td>
                            <span class="pill" :class="statusPillClass(e.catalog_status)">
                              <span class="pdot"></span>{{ statusLabel(e.catalog_status) }}
                            </span>
                          </td>
                          <td class="text-xs text-text-secondary">{{ e.catalog_note }}</td>
                          <td class="text-right">
                            <button type="button" class="btn btn-ghost btn-sm" :disabled="togglingId === e.exit_id" @click="setExcluded(e, e.catalog_status !== 'excluded')">
                              {{ e.catalog_status === 'excluded' ? 'Include' : 'Exclude' }}
                            </button>
                          </td>
                        </tr>
                      </tbody>
                    </table></div>
                  </div>
                  <p v-else-if="settings.provider_catalog" class="text-xs text-text-secondary">
                    No check since the gateway started. A check runs after saving and every hour.
                  </p>
                </div>
              </div>

              <div class="dlg-foot dlg-foot--end">
                <button type="button" class="btn btn-ghost" @click="$emit('close')">Close</button>
                <button type="button" class="btn btn-primary" :disabled="saving || !settings" @click="save">
                  {{ saving ? 'Saving...' : 'Save' }}
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { tr } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { computed, ref, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { XMarkIcon, ServerStackIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import NumberInput from '@/components/ui/NumberInput.vue'

const props = defineProps({
  isOpen: { type: Boolean, required: true },
  interfaceId: { type: Number, default: null }
})
const emit = defineEmits(['close', 'saved'])

const loading = ref(false)
const saving = ref(false)
const error = ref(null)
const settings = ref(null)
const form = ref({ provider_catalog: '', catalog_auto_update_endpoint: false, max_connections_per_key: 0, catalog_auto_fix_address: false })

const lastCheck = computed(() => settings.value?.last_check || null)
const exitStatus = ref([])
const togglingId = ref(null)

// Exits of this interface whose server is not current, that carry a provider
// notice or an identity finding, plus excluded exits.
const exitFindings = computed(() =>
  exitStatus.value.filter((e) => e.interface_id === props.interfaceId &&
    (!['ok', 'endpoint_updated', 'address_updated'].includes(e.catalog_status) || (e.catalog_note || '').includes('provider notice:')))
)

const catalogOptions = computed(() => [
  { value: '', label: tr('None (off)') },
  ...(settings.value?.available_catalogs || []).map((c) => ({ value: c.name, label: catalogLabel(c.name) }))
])

const selectedCatalog = computed(() =>
  (settings.value?.available_catalogs || []).find((c) => c.name === form.value.provider_catalog)
)

const defaultLimitHint = computed(() => {
  const c = selectedCatalog.value
  return c && c.default_max_connections_per_key
    ? tr('{0} rejects keys used on more than {1} servers at once.', [catalogLabel(c.name), c.default_max_connections_per_key])
    : ''
})

// Pre-fill the provider's known limit when a catalog is first selected.
watch(() => form.value.provider_catalog, (name, old) => {
  const c = selectedCatalog.value
  if (name && name !== old && c && !form.value.max_connections_per_key) {
    form.value.max_connections_per_key = c.default_max_connections_per_key || 0
  }
})

watch(() => props.isOpen, (open) => {
  if (open && props.interfaceId) load()
}, { immediate: true })

function catalogLabel(name) {
  return name === 'mullvad' ? tr('Mullvad') : name
}

function applySettings(data) {
  settings.value = data
  form.value = {
    provider_catalog: data.provider_catalog || '',
    catalog_auto_update_endpoint: !!data.catalog_auto_update_endpoint,
    max_connections_per_key: data.max_connections_per_key || 0,
    catalog_auto_fix_address: !!data.catalog_auto_fix_address
  }
}

async function load() {
  loading.value = true
  error.value = null
  try {
    applySettings(await apiRequest(`/api/v1/overlay/providers/interfaces/${props.interfaceId}/catalog`))
    await loadExitStatus()
  } catch (e) {
    error.value = e?.message || tr('Failed to load catalog settings')
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  error.value = null
  try {
    const data = await apiRequest(`/api/v1/overlay/providers/interfaces/${props.interfaceId}/catalog`, {
      method: 'PUT',
      data: {
        provider_catalog: form.value.provider_catalog,
        catalog_auto_update_endpoint: !!form.value.catalog_auto_update_endpoint,
        max_connections_per_key: Number(form.value.max_connections_per_key) || 0,
        catalog_auto_fix_address: !!form.value.catalog_auto_fix_address
      }
    })
    applySettings(data)
    emit('saved', data)
  } catch (e) {
    error.value = e?.message || tr('Failed to save catalog settings')
  } finally {
    saving.value = false
  }
}

async function loadExitStatus() {
  try {
    const res = await apiRequest('/api/v1/overlay/providers/catalog-status')
    exitStatus.value = res?.exits || []
  } catch {
    exitStatus.value = []
  }
}

async function setExcluded(exit, excluded) {
  togglingId.value = exit.exit_id
  error.value = null
  try {
    await apiRequest(`/api/v1/overlay/providers/interfaces/${props.interfaceId}/catalog/exits/${exit.exit_id}`, {
      method: 'PUT',
      data: { excluded }
    })
    exit.catalog_status = excluded ? 'excluded' : ''
    exit.catalog_note = excluded ? '' : tr('Included again, checked shortly')
  } catch (e) {
    error.value = e?.message || tr('Failed to change the exclusion')
  } finally {
    togglingId.value = null
  }
}

const STATUS_LABELS = {
  ok: tr('Current'),
  endpoint_updated: tr('Address updated'),
  endpoint_changed: tr('Address changed'),
  server_inactive: tr('Server deactivated'),
  server_gone: tr('Server removed'),
  identity_mismatch: tr('Wrong exit server'),
  exit_ip_listed: tr('Exit IP blocklisted'),
  key_unregistered: tr('Key not in any account'),
  address_mismatch: tr('Wrong tunnel address'),
  address_updated: tr('Address corrected'),
  excluded: tr('Excluded')
}

function statusLabel(status) {
  return STATUS_LABELS[status] || status
}

function statusPillClass(status) {
  if (['ok', 'endpoint_updated', 'address_updated'].includes(status)) return 'on'
  if (['endpoint_changed', 'server_inactive', 'identity_mismatch', 'exit_ip_listed', 'address_mismatch', 'key_unregistered'].includes(status)) return 'warn'
  if (status === 'excluded') return 'off'
  return 'off'
}

function formatTime(ts) {
  return ts ? showDateTime(ts) : ''
}
</script>
