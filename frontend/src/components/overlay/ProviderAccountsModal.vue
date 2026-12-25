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
                  <IdentificationIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> PROVIDER ACCOUNTS <span class="br">]</span></span>
                  <DialogTitle as="h2">Provider Accounts</DialogTitle>
                  <p class="sub">Read-only device lists of your VPN provider accounts</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <div class="dlg-body space-y-6">
                <p class="text-sm text-text-secondary">
                  Privycs reads each account's devices (WireGuard keys with the tunnel address the provider
                  assigned) and its expiry date every hour, at most every 15 minutes. Nothing is changed at
                  the provider. The account number is stored encrypted and never shown again; check the
                  listed devices after adding an account.
                </p>

                <div v-if="loading" class="flex items-center justify-center py-8">
                  <div class="inline-block h-8 w-8 animate-spin rounded-full border-2 border-solid border-[var(--teal)] border-r-transparent"></div>
                </div>

                <p v-if="error" class="text-sm" style="color:var(--warn-fg)">{{ error }}</p>

                <div v-for="a in accounts" :key="a.id" class="space-y-2">
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <div>
                      <h3 class="text-sm font-semibold text-text">{{ a.label }} <span class="text-text-secondary font-normal">({{ providerLabel(a.provider) }}, ...{{ a.account_hint }})</span></h3>
                      <p class="text-xs text-text-secondary">
                        Devices {{ a.devices.length }}<template v-if="a.max_devices"> of {{ a.max_devices }}</template>
                        <template v-if="a.expiry"> · expires {{ formatDate(a.expiry) }}</template>
                        <template v-if="a.last_sync_at"> · read {{ formatTime(a.last_sync_at) }}</template>
                      </p>
                      <p v-if="a.last_error" class="text-xs" style="color:var(--warn-fg)">{{ a.last_error }}</p>
                    </div>
                    <div class="flex gap-2">
                      <button type="button" class="btn btn-ghost btn-sm" :disabled="busyId === a.id" @click="syncAccount(a)">Read now</button>
                      <button type="button" class="btn btn-ghost btn-sm" :disabled="busyId === a.id" @click="removeAccount(a)">
                        {{ confirmRemoveId === a.id ? 'Confirm remove' : 'Remove' }}
                      </button>
                    </div>
                  </div>
                  <div v-if="a.devices.length" class="overflow-x-auto"><table class="tbl w-full">
                    <thead>
                      <tr><th>Device</th><th>Key</th><th>Tunnel address</th><th>Exits (all agents)</th></tr>
                    </thead>
                    <tbody>
                      <tr v-for="d in a.devices" :key="d.public_key">
                        <td>{{ d.name }}</td>
                        <td class="font-mono text-xs">{{ d.key_prefix }}</td>
                        <td class="font-mono text-xs">{{ d.ipv4_address }}</td>
                        <td>
                          <span class="pill" :class="exitLoadClass(d.active_exits)">
                            <span class="pdot"></span>{{ d.active_exits }}
                          </span>
                        </td>
                      </tr>
                    </tbody>
                  </table></div>
                </div>

                <p v-if="!loading && !accounts.length" class="text-sm text-text-secondary">No provider account registered.</p>

                <div class="space-y-3 border-t border-border pt-4">
                  <h3 class="text-sm font-semibold text-text">Add account</h3>
                  <div class="grid gap-3 sm:grid-cols-3">
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Provider</label>
                      <AppListbox v-model="form.provider" :options="providerOptions" placeholder="Provider" />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Name</label>
                      <input v-model="form.label" type="text" name="provider-account-label" autocomplete="off" maxlength="64" class="inp w-full" placeholder="e.g. 17X" />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Account number</label>
                      <input v-model="form.account_number" type="password" name="provider-account-number" autocomplete="new-password" data-lpignore="true" data-1p-ignore class="inp w-full" placeholder="16 digits" />
                    </div>
                  </div>
                </div>
              </div>

              <div class="dlg-foot dlg-foot--end">
                <button type="button" class="btn btn-ghost" @click="$emit('close')">Close</button>
                <button type="button" class="btn btn-primary" :disabled="saving || !canAdd" @click="addAccount">
                  {{ saving ? 'Adding...' : 'Add account' }}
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
import { showDate, showDateTime } from '@/utils/dateTime'
import { computed, ref, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { XMarkIcon, IdentificationIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import AppListbox from '@/components/ui/AppListbox.vue'

const props = defineProps({
  isOpen: { type: Boolean, required: true },
  // Per-key limit shown for the exit counts (provider's hard limit).
  keyLimit: { type: Number, default: 15 }
})
defineEmits(['close'])

const BASE = '/api/v1/overlay/providers/accounts'

const loading = ref(false)
const saving = ref(false)
const busyId = ref(null)
const confirmRemoveId = ref(null)
const error = ref(null)
const accounts = ref([])
const providers = ref([])
const form = ref({ provider: 'mullvad', label: '', account_number: '' })

const providerOptions = computed(() => providers.value.map((p) => ({ value: p, label: providerLabel(p) })))
const canAdd = computed(() => !!form.value.provider && form.value.label.trim() !== '' && form.value.account_number.replace(/\s/g, '') !== '')

watch(() => props.isOpen, (open) => {
  if (open) load()
}, { immediate: true })

function providerLabel(name) {
  return name === 'mullvad' ? tr('Mullvad') : name
}

async function load() {
  loading.value = true
  error.value = null
  try {
    const res = await apiRequest(BASE)
    accounts.value = res?.accounts || []
    providers.value = res?.providers || []
    if (providers.value.length && !providers.value.includes(form.value.provider)) form.value.provider = providers.value[0]
  } catch (e) {
    error.value = e?.message || tr('Failed to load provider accounts')
  } finally {
    loading.value = false
  }
}

async function addAccount() {
  saving.value = true
  error.value = null
  try {
    await apiRequest(BASE, {
      method: 'POST',
      data: { provider: form.value.provider, label: form.value.label.trim(), account_number: form.value.account_number }
    })
    form.value = { provider: form.value.provider, label: '', account_number: '' }
    await load()
  } catch (e) {
    error.value = e?.message || tr('Failed to add the account')
  } finally {
    saving.value = false
  }
}

async function withAccount(a, fn, failText) {
  busyId.value = a.id
  error.value = null
  try {
    await fn()
    await load()
  } catch (e) {
    error.value = e?.message || failText
  } finally {
    busyId.value = null
  }
}

function syncAccount(a) {
  return withAccount(a, () => apiRequest(`${BASE}/${a.id}/sync`, { method: 'POST' }), tr('Failed to schedule the read'))
}

// Removing needs a second click on the same account.
function removeAccount(a) {
  if (confirmRemoveId.value !== a.id) {
    confirmRemoveId.value = a.id
    return Promise.resolve()
  }
  confirmRemoveId.value = null
  return withAccount(a, () => apiRequest(`${BASE}/${a.id}`, { method: 'DELETE' }), tr('Failed to remove the account'))
}

function exitLoadClass(n) {
  if (n > props.keyLimit) return 'off'
  if (n === props.keyLimit) return 'warn'
  return 'on'
}

function formatDate(ts) {
  return ts ? showDate(ts) : ''
}

function formatTime(ts) {
  return ts ? showDateTime(ts) : ''
}
</script>
