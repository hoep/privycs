<template>
  <TransitionRoot as="template" :show="true" @after-leave="$emit('close')">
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
        <div class="fixed inset-0 ax-backdrop transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="set-scope ax-panel relative transform text-left transition-all sm:my-8 sm:w-full sm:max-w-lg">
              <div>
                <div class="ax-head">
                  <div class="ax-icon">
                    <!-- WireGuard logo -->
                    <svg class="ax-proto-wg" viewBox="0 0 24 24" aria-hidden="true">
                      <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z"/>
                    </svg>
                  </div>
                  <div class="ax-headtext">
                    <span class="kick">WireGuard Overlay</span>
                    <DialogTitle as="h3" class="ttl ax-title">
                      Add WireGuard Exit Point
                    </DialogTitle>
                  </div>
                  <button
                    @click="$emit('close')"
                    type="button"
                    class="ax-close"
                  >
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>

                <!-- No interfaces -->
                <div v-if="props.interfaces.length === 0" class="ax-state">
                  No WireGuard overlay provider interfaces configured. Create one first.
                </div>

                <form v-else @submit.prevent="handleSubmit" class="ax-body">

                  <!-- 1. Provider Interface -->
                  <div>
                    <label class="fl">
                      Provider Interface <span class="ax-req">*</span>
                    </label>
                    <AppListbox
                      :model-value="form.interface_id"
                      :options="sortedInterfaces.map(i => ({ value: i.id, label: i.interface_name }))"
                      placeholder="Select Interface"
                      @update:model-value="val => form.interface_id = val"
                    />
                  </div>

                  <!-- 2. .conf Import drop-zone (shown first, above the fields it fills) -->
                  <div class="ax-section">
                    <div class="ax-section-head">
                      <h4 class="ttl">.conf Import</h4>
                      <span class="txt-xs">Fills all key fields automatically</span>
                    </div>

                    <input ref="configFileInput" type="file" accept=".conf" class="hidden" @change="handleProviderConfigUpload" />
                    <div
                      @dragover.prevent="dragOver = true"
                      @dragleave.prevent="dragOver = false"
                      @drop.prevent="handleConfigDrop"
                      @click="configFileInput?.click()"
                      :class="['ax-dropzone', dragOver ? 'ax-dropzone--active' : '']"
                    >
                      <div class="text-center">
                        <ArrowUpTrayIcon class="mx-auto ax-drop-icon" />
                        <p class="ax-drop-label">
                          <span class="ax-drop-cta">Click to upload</span> or drag and drop
                        </p>
                        <p class="ax-drop-hint">.conf file from Mullvad, NordVPN, Surfshark, etc.</p>
                      </div>
                    </div>
                    <div v-if="configFileName" class="ax-drop-ok">
                      <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                      </svg>
                      <span>{{ configFileName }}</span>
                    </div>
                  </div>

                  <!-- 3. Exit Name -->
                  <div>
                    <label class="fl">
                      Exit Name <span class="ax-req">*</span>
                    </label>
                    <input
                      v-model="form.exit_name"
                      @input="validateExitName"
                      type="text"
                      required
                      class="inp"
                      :class="{ 'ax-inp-error': exitNameError }"
                      placeholder="e.g., US-East, Germany-Frankfurt"
                    />
                    <p v-if="exitNameError" class="fh ax-error">{{ exitNameError }}</p>
                  </div>

                  <!-- 4. Public Key — read-only, filled from .conf -->
                  <div>
                    <label class="fl">
                      Public Key
                    </label>
                    <input
                      :value="parsed.publicKey"
                      type="text"
                      readonly
                      class="inp mono ax-readonly"
                      placeholder="Imported from the .conf"
                    />
                    <p class="fh" style="color:var(--fg-4)">Imported from the .conf</p>
                  </div>

                  <!-- 5. Endpoint — read-only, filled from .conf -->
                  <div>
                    <label class="fl">
                      Endpoint
                    </label>
                    <input
                      :value="parsed.endpoint"
                      type="text"
                      readonly
                      class="inp mono ax-readonly"
                      placeholder="Imported from the .conf (e.g. 146.70.116.98:51820)"
                    />
                  </div>

                  <!-- 6. Location -->
                  <div class="sgrid2">
                    <div>
                      <label class="fl">
                        Country Code <span class="ax-req">*</span>
                      </label>
                      <input
                        v-model="form.country_code"
                        type="text"
                        maxlength="2"
                        class="inp ax-upper"
                        placeholder="US"
                        @input="form.country_code = form.country_code.toUpperCase()"
                      />
                    </div>
                    <div>
                      <label class="fl">
                        City <span class="opt">(optional)</span>
                      </label>
                      <input
                        v-model="form.city"
                        type="text"
                        class="inp"
                        placeholder="New York"
                      />
                    </div>
                  </div>

                  <!-- 7. Autostart -->
                  <div class="ax-switch-row">
                    <AppSwitch v-model="form.autostart" size="md" />
                    <span class="txt">Autostart on agent boot</span>
                  </div>

                  <!-- 8. DNS only -->
                  <div class="ax-switch-row">
                    <AppSwitch v-model="form.dns_only" size="md" />
                    <span class="txt">DNS only — used only for DNS routing rules, excluded from overlay routing (geo, latency, round-robin, failover)</span>
                  </div>

                  <!-- Error -->
                  <div v-if="error" class="ax-note ax-note--danger">
                    <ExclamationCircleIcon class="ax-note-icon" />
                    <p class="txt ax-note-text">{{ error }}</p>
                  </div>

                  <!-- Actions -->
                  <div class="ax-btnbar">
                    <button
                      type="button"
                      @click="$emit('close')"
                      class="btn btn-ghost btn-sm"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="submitting || !isFormValid"
                      class="btn btn-primary btn-sm"
                      :style="(!isFormValid && !submitting) ? 'opacity:.5;cursor:not-allowed' : ''"
                    >
                      <span v-if="submitting" class="ax-loading">
                        <svg class="ax-spin-sm" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        Creating...
                      </span>
                      <span v-else>Add Exit</span>
                    </button>
                  </div>
                </form>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import { XMarkIcon, ExclamationCircleIcon, ArrowUpTrayIcon } from '@heroicons/vue/24/outline'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  interfaces: {
    type: Array,
    required: true
  }
})

const emit = defineEmits(['close', 'created'])

const { showToast } = useToast()

// Alphabetically-sorted interface list
const sortedInterfaces = computed(() =>
  [...(props.interfaces ?? [])].sort((a, b) =>
    String(a.interface_name).localeCompare(String(b.interface_name), undefined, { sensitivity: 'base', numeric: true })
  )
)

// Form state — editable fields
const form = ref({
  interface_id: props.interfaces.length === 1 ? props.interfaces[0].id : null,
  exit_name: '',
  country_code: '',
  city: '',
  autostart: true,
  dns_only: false
})

// Parsed state — filled from .conf upload (read-only display)
const parsed = ref({
  privateKey: '',
  address: '',
  addressV6: '',
  publicKey: '',
  endpoint: '',
  presharedKey: ''
})

// Upload UI state
const configFileInput = ref(null)
const configFileName = ref('')
const dragOver = ref(false)

// Submission state
const submitting = ref(false)
const error = ref('')
const exitNameError = ref('')

// Form valid: interface, public key, endpoint, exit_name must all be present
const isFormValid = computed(() => {
  if (!form.value.interface_id) return false
  if (!parsed.value.publicKey) return false
  if (!parsed.value.endpoint) return false
  if (!form.value.exit_name) return false
  if (exitNameError.value) return false
  return true
})

// ---- .conf upload handlers (copied verbatim from AddSimplePeerModal) ----

const handleConfigDrop = (event) => {
  dragOver.value = false
  const file = event.dataTransfer?.files?.[0]
  if (file && file.name.endsWith('.conf')) {
    configFileName.value = file.name
    const reader = new FileReader()
    reader.onload = (e) => {
      parseWireGuardConfig(e.target?.result, file.name)
    }
    reader.readAsText(file)
  }
}

const handleProviderConfigUpload = (event) => {
  const file = event.target?.files?.[0]
  if (!file) return
  configFileName.value = file.name
  const reader = new FileReader()
  reader.onload = (e) => {
    const content = e.target?.result
    if (!content) return
    parseWireGuardConfig(content, file.name)
  }
  reader.readAsText(file)
}

const parseWireGuardConfig = (content, filename) => {
  const lines = content.split('\n')
  let section = ''

  for (const line of lines) {
    const trimmed = line.trim()
    if (trimmed === '[Interface]') { section = 'interface'; continue }
    if (trimmed === '[Peer]') { section = 'peer'; continue }
    if (!trimmed || trimmed.startsWith('#')) continue

    const [key, ...rest] = trimmed.split('=')
    const value = rest.join('=').trim()

    if (section === 'interface') {
      if (key.trim() === 'PrivateKey') {
        parsed.value.privateKey = value
      }
      if (key.trim() === 'Address') {
        const addrs = value.split(',').map(a => a.trim())
        const ipv4 = addrs.find(a => /^\d+\.\d+\.\d+\.\d+\//.test(a))
        const ipv6 = addrs.find(a => a.includes(':'))
        if (ipv4) parsed.value.address = ipv4
        if (ipv6) parsed.value.addressV6 = ipv6
      }
    }
    if (section === 'peer') {
      if (key.trim() === 'PublicKey') parsed.value.publicKey = value
      if (key.trim() === 'Endpoint') parsed.value.endpoint = value
      if (key.trim() === 'PresharedKey') parsed.value.presharedKey = value
    }
  }

  // Extract country code from filename (e.g. "at-vie-wg-001.conf")
  const nameMatch = filename.replace(/\.conf$/i, '')
  const ccMatch = nameMatch.match(/^([a-z]{2})[-_]/i)
  if (ccMatch) {
    form.value.country_code = ccMatch[1].toUpperCase()
  }

  // Default exit_name from filename if still empty
  const peerName = nameMatch.replace(/\s+/g, '-').replace(/[^a-zA-Z0-9-]/g, '').toUpperCase()
  if (peerName && !form.value.exit_name) {
    form.value.exit_name = peerName
  }
}

// ---- Exit name validation (mirrors AddExitModal) ----

function validateExitName() {
  const name = form.value.exit_name
  exitNameError.value = ''

  if (!name) return true

  if (name.length < 2) {
    exitNameError.value = 'Exit name must be at least 2 characters'
    return false
  }

  if (name.length > 64) {
    exitNameError.value = 'Exit name must be at most 64 characters'
    return false
  }

  const validPattern = /^[a-zA-Z0-9][a-zA-Z0-9_-]*$/
  if (!validPattern.test(name)) {
    exitNameError.value = 'Exit name can only contain letters, numbers, hyphens, and underscores'
    return false
  }

  const placeholderPattern = /^(insert|your|placeholder|example|xxx|replace|todo|fixme|change_me|edit_this|test|exit|name)$/i
  if (placeholderPattern.test(name)) {
    exitNameError.value = 'Please provide a meaningful exit name (not a placeholder)'
    return false
  }

  return true
}

// ---- Submit ----

async function handleSubmit() {
  if (!validateExitName()) return
  if (!isFormValid.value) return

  submitting.value = true
  error.value = ''

  try {
    // Payload copied verbatim from AddSimplePeerModal's overlay-provider branch
    const peerData = {
      peer_name: form.value.exit_name || null,
      peer_type: 'vpn_exit',
      public_key: parsed.value.publicKey,
      preshared_key: parsed.value.presharedKey || null,
      wg_interface_ip: parsed.value.address || null,
      wg_interface_ipv6: parsed.value.addressV6 || null,
      allowed_ips: ['0.0.0.0/0', '::/0'],
      user_id: null,
      expires_at: null,
      tunnel_type: 'full',
      persistent_keepalive: 25,
      private_key: parsed.value.privateKey || null,
      server_networks: null,
      endpoint: parsed.value.endpoint,
      provider_country_code: form.value.country_code?.toUpperCase() || null,
      provider_city: form.value.city || null,
      overlay_autostart: form.value.autostart !== false,
      dns_only: form.value.dns_only === true,
    }

    await apiRequest(`/api/interfaces/${form.value.interface_id}/peers`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(peerData)
    })

    showToast('Exit point created', 'success')
    emit('created')
  } catch (err) {
    error.value = err.message || 'Failed to create exit point'
    showToast(error.value, 'error')
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.ax-backdrop {
  background: rgba(0, 0, 0, .55);
}

.ax-panel {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 22px;
  box-shadow: 0 18px 50px -12px rgba(0, 0, 0, 0.45);
}

.ax-head {
  display: flex;
  align-items: flex-start;
  gap: 14px;
}

.ax-icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 12px;
  background: rgb(var(--color-proto-wireguard) / 0.10);
  border: 1px solid rgb(var(--color-proto-wireguard) / 0.30);
}

.ax-proto-wg {
  width: 22px;
  height: 22px;
  fill: rgb(var(--color-proto-wireguard) / 1);
}

.ax-headtext {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.ax-title {
  color: var(--fg);
}

.ax-close {
  margin-left: auto;
  color: var(--fg-3);
  background: transparent;
  border: 0;
  cursor: pointer;
  transition: .16s;
}

.ax-close:hover {
  color: var(--fg);
}

.ax-state {
  margin-top: 22px;
  padding: 24px 0;
  text-align: center;
  font-size: 13px;
  color: var(--fg-2);
}

.ax-spin-sm {
  width: 16px;
  height: 16px;
  margin-right: 8px;
  margin-left: -2px;
  animation: ax-spin 1s linear infinite;
}

@keyframes ax-spin {
  to { transform: rotate(360deg); }
}

.ax-body {
  margin-top: 20px;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.ax-req {
  color: var(--danger-fg);
}

.ax-upper {
  text-transform: uppercase;
}

.ax-inp-error {
  border-color: var(--danger-fg) !important;
}

.ax-error {
  color: var(--danger-fg);
}

.ax-readonly {
  opacity: .7;
  cursor: default;
}

.ax-section {
  border-top: 1px solid var(--line);
  padding-top: 18px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.ax-section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

/* Drop-zone */
.ax-dropzone {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px 16px;
  border: 2px dashed var(--line-2);
  border-radius: 10px;
  cursor: pointer;
  transition: border-color .16s, background .16s;
}

.ax-dropzone:hover,
.ax-dropzone--active {
  border-color: rgb(var(--color-proto-wireguard) / 0.60);
  background: rgb(var(--color-proto-wireguard) / 0.06);
}

.ax-drop-icon {
  width: 32px;
  height: 32px;
  color: var(--fg-3);
  margin-bottom: 8px;
}

.ax-drop-label {
  font-size: 13px;
  color: var(--fg-2);
  margin-top: 4px;
}

.ax-drop-cta {
  font-weight: 600;
  color: rgb(var(--color-proto-wireguard) / 1);
}

.ax-drop-hint {
  font-size: 11px;
  color: var(--fg-4);
  margin-top: 4px;
}

.ax-drop-ok {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: var(--ok-fg);
}

/* Switch row */
.ax-switch-row {
  display: flex;
  align-items: center;
  gap: 12px;
}

/* Error note */
.ax-note {
  display: flex;
  gap: 12px;
  padding: 14px;
  border-radius: 12px;
  border: 1px solid var(--line);
  background: var(--surface-2);
}

.ax-note-icon {
  flex-shrink: 0;
  width: 20px;
  height: 20px;
}

.ax-note-text {
  min-width: 0;
}

.ax-note--danger {
  border-color: rgba(244, 63, 94, 0.28);
  background: rgba(244, 63, 94, 0.08);
}

.ax-note--danger .ax-note-icon {
  color: var(--danger-fg);
}

.ax-btnbar {
  margin-top: 4px;
  padding-top: 18px;
  border-top: 1px solid var(--line);
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.ax-loading {
  display: inline-flex;
  align-items: center;
}
</style>
