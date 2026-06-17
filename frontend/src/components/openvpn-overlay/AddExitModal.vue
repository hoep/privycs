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
                    <svg class="ax-proto-openvpn" viewBox="0 0 24 24" aria-hidden="true">
                      <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                    </svg>
                  </div>
                  <div class="ax-headtext">
                    <span class="kick">OpenVPN Overlay</span>
                    <DialogTitle as="h3" class="ttl ax-title">
                      {{ isEditing ? 'Edit Exit Point' : 'Add OpenVPN Overlay Exit' }}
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

                <!-- Loading State -->
                <div v-if="!provider && !isEditing && loadingProviders" class="ax-state">
                  <div class="inline-flex items-center gap-2">
                    <svg class="ax-spin" viewBox="0 0 24 24" fill="none">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
                    </svg>
                    Loading interfaces...
                  </div>
                </div>

                <!-- No Providers -->
                <div v-else-if="!provider && !isEditing && availableProviders.length === 0 && !loadingProviders" class="ax-state">
                  No OpenVPN overlay providers configured. Create a provider first.
                </div>

                <form v-else-if="!loadingProviders && (provider || activeProvider)" @submit.prevent="handleSubmit" class="ax-body">
                  <!-- Interface Selection Dropdown -->
                  <div v-if="!provider && !isEditing && overlayInterfaces.length > 0">
                    <label class="fl">
                      Provider Interface <span class="ax-req">*</span>
                    </label>
                    <AppListbox
                      :model-value="selectedInterfaceId"
                      :options="sortedOverlayInterfaces.map(i => ({ value: i.id, label: `${i.interface_name} (${i.agent_id})` }))"
                      placeholder="Select Interface"
                      @update:model-value="onSelectInterface"
                    />
                  </div>
                  <!-- Exit Name -->
                  <div>
                    <label class="fl">
                      Exit Name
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

                  <!-- Remote Host & Port -->
                  <div class="sgrid2">
                    <div>
                      <label class="fl">
                        Remote Host
                      </label>
                      <input
                        v-model="form.remote_host"
                        type="text"
                        required
                        class="inp"
                        placeholder="vpn.example.com"
                      />
                    </div>
                    <div>
                      <label class="fl">
                        Remote Port
                      </label>
                      <NumberInput
                        v-model="form.remote_port"
                        :min="1"
                        :max="65535"
                        placeholder="1194"
                        size="md"
                      />
                    </div>
                  </div>

                  <!-- Protocol -->
                  <div>
                    <label class="fl">
                      Protocol
                    </label>
                    <AppListbox
                      v-model="form.protocol"
                      :options="[
                        { value: 'udp', label: 'UDP' },
                        { value: 'tcp', label: 'TCP' },
                      ]"
                      placeholder="Select protocol..."
                    />
                  </div>

                  <!-- Authentication (Optional - overrides provider auth) -->
                  <div class="ax-section">
                    <div class="ax-section-head">
                      <h4 class="ttl">Authentication</h4>
                      <span class="txt-xs">Optional - overrides provider credentials</span>
                    </div>
                    <div class="sgrid2">
                      <div>
                        <label class="fl">
                          Username
                        </label>
                        <input
                          v-model="form.auth_username"
                          type="text"
                          autocomplete="off"
                          class="inp"
                          placeholder="VPN username"
                        />
                      </div>
                      <div>
                        <label class="fl">
                          Password
                        </label>
                        <div class="ax-pw">
                          <input
                            v-model="form.auth_password"
                            :type="showPassword ? 'text' : 'password'"
                            autocomplete="new-password"
                            class="inp ax-pw-input"
                            :placeholder="isEditing && hasExistingPassword ? 'Enter new password to change' : 'VPN password'"
                          />
                          <button
                            v-if="form.auth_password"
                            type="button"
                            @click="showPassword = !showPassword"
                            class="ax-pw-toggle"
                          >
                            <EyeSlashIcon v-if="showPassword" class="h-4 w-4" />
                            <EyeIcon v-else class="h-4 w-4" />
                          </button>
                          <span
                            v-else-if="isEditing && hasExistingPassword"
                            class="ax-pw-set"
                            title="Password is already set"
                          >
                            <CheckIcon class="h-4 w-4" />
                          </span>
                        </div>
                        <p v-if="isEditing && hasExistingPassword && !form.auth_password" class="fh ax-ok">
                          Password already set. Leave empty to keep current.
                        </p>
                        <p v-else-if="isEditing && hasExistingPassword && form.auth_password" class="fh ax-warn">
                          New password will replace the existing one.
                        </p>
                      </div>
                    </div>
                    <p class="fh">
                      {{ isEditing ? 'Leave both empty to use provider-level authentication.' : 'Leave empty to use provider-level authentication. Required for most commercial VPN providers.' }}
                    </p>
                  </div>

                  <!-- Location -->
                  <div class="sgrid3">
                    <div>
                      <label class="fl">
                        Country Code
                      </label>
                      <input
                        v-model="form.country_code"
                        type="text"
                        required
                        maxlength="2"
                        class="inp ax-upper"
                        placeholder="US"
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
                    <div>
                      <label class="fl">
                        Region <span class="opt">(optional)</span>
                      </label>
                      <input
                        v-model="form.region"
                        type="text"
                        class="inp"
                        placeholder="NY"
                      />
                    </div>
                  </div>

                  <!-- Extra Config -->
                  <div>
                    <label class="fl">
                      Extra Configuration <span class="opt">(optional)</span>
                    </label>
                    <textarea
                      v-model="form.extra_config"
                      rows="3"
                      class="inp mono ax-textarea"
                      placeholder="Additional OpenVPN directives, one per line"
                    ></textarea>
                  </div>

                  <!-- Error Display -->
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
                      :disabled="submitting"
                      class="btn btn-primary btn-sm"
                    >
                      <span v-if="submitting" class="ax-loading">
                        <svg class="ax-spin-sm" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        {{ isEditing ? 'Saving...' : 'Creating...' }}
                      </span>
                      <span v-else>{{ isEditing ? 'Save Changes' : 'Add Exit' }}</span>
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
import { ref, computed, onMounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import { XMarkIcon, ExclamationCircleIcon, EyeIcon, EyeSlashIcon, CheckIcon } from '@heroicons/vue/24/outline'
import NumberInput from '@/components/ui/NumberInput.vue'
import * as openvpnOverlayApi from '@/services/openvpnOverlayApi'
import { getOpenVPNInterfaces } from '@/services/openvpnApi'
import AppListbox from '@/components/ui/AppListbox.vue'

const props = defineProps({
  provider: {
    type: Object,
    default: null
  },
  exit: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['close', 'created', 'updated'])

// Determine if we're in edit mode
const isEditing = computed(() => !!props.exit)

// Check if the exit has an existing password set (backend returns has_auth_password flag)
const hasExistingPassword = computed(() => {
  if (!props.exit) return false
  return props.exit.has_auth_password === true
})

// Interface + Provider loading
const loadingProviders = ref(false)
const availableProviders = ref([])
const overlayInterfaces = ref([])
const selectedInterfaceId = ref(null)
const selectedProviderId = ref(null)

const selectedInterface = computed(() => {
  if (!selectedInterfaceId.value) return null
  return overlayInterfaces.value.find(i => i.id === selectedInterfaceId.value) || null
})

// Alphabetically-sorted copy of the overlay interface list (A->Z,
// case-insensitive), sorted by the same expression shown as the label.
const sortedOverlayInterfaces = computed(() =>
  [...(overlayInterfaces.value ?? [])].sort((a, b) =>
    String(a.interface_name).localeCompare(String(b.interface_name), undefined, { sensitivity: 'base', numeric: true })
  )
)

const activeProvider = computed(() => {
  if (props.provider) return props.provider
  if (!selectedProviderId.value) return null
  return availableProviders.value.find(p => p.id === selectedProviderId.value) || null
})

function selectInterface(iface) {
  selectedInterfaceId.value = iface.id
  // Auto-select the provider that belongs to this interface's agent
  const matchingProvider = availableProviders.value.find(p => p.agent_id === iface.agent_id)
  if (matchingProvider) {
    selectedProviderId.value = matchingProvider.id
  }
}

function onSelectInterface(id) {
  const iface = overlayInterfaces.value.find(i => i.id === id)
  if (iface) selectInterface(iface)
}

async function loadProviders() {
  loadingProviders.value = true
  try {
    const [providerData, ifaceData] = await Promise.all([
      openvpnOverlayApi.getProviders(),
      getOpenVPNInterfaces()
    ])
    availableProviders.value = providerData.providers || providerData || []
    const allIfaces = Array.isArray(ifaceData) ? ifaceData : (ifaceData.interfaces || [])
    overlayInterfaces.value = allIfaces.filter(i => i.interface_role === 'overlay_providers')

    // Auto-select first interface and its matching provider
    if (overlayInterfaces.value.length > 0) {
      selectInterface(overlayInterfaces.value[0])
    } else if (availableProviders.value.length > 0) {
      selectedProviderId.value = availableProviders.value[0].id
    }
  } catch (err) {
    console.error('Failed to load OpenVPN data:', err)
    availableProviders.value = []
    overlayInterfaces.value = []
  } finally {
    loadingProviders.value = false
  }
}

const form = ref({
  exit_name: '',
  remote_host: '',
  remote_port: 1194,
  protocol: 'udp',
  country_code: '',
  city: '',
  region: '',
  extra_config: '',
  auth_username: '',
  auth_password: ''
})

const submitting = ref(false)
const error = ref('')
const showPassword = ref(false)
const exitNameError = ref('')

// Initialize form with exit data when editing, load providers if needed
onMounted(() => {
  if (!props.provider && !props.exit) {
    loadProviders()
  }
  if (props.exit) {
    form.value = {
      exit_name: props.exit.exit_name || '',
      remote_host: props.exit.server_hostname || props.exit.server_ip || props.exit.remote_host || '',
      remote_port: props.exit.port || props.exit.remote_port || 1194,
      protocol: props.exit.protocol || 'udp',
      country_code: props.exit.country_code || '',
      city: props.exit.city || '',
      region: props.exit.region || '',
      extra_config: props.exit.extra_config || '',
      auth_username: props.exit.auth_username || '',
      auth_password: '' // Don't pre-fill password for security
    }
  }
})

// Validate exit name for namespace-safe characters (used for Linux network namespace naming)
function validateExitName() {
  const name = form.value.exit_name
  exitNameError.value = ''

  if (!name) {
    return true // Empty is handled by required attribute
  }

  if (name.length < 2) {
    exitNameError.value = 'Exit name must be at least 2 characters'
    return false
  }

  if (name.length > 64) {
    exitNameError.value = 'Exit name must be at most 64 characters'
    return false
  }

  // Only allow alphanumeric, hyphens, and underscores (namespace-safe)
  const validPattern = /^[a-zA-Z0-9][a-zA-Z0-9_-]*$/
  if (!validPattern.test(name)) {
    exitNameError.value = 'Exit name can only contain letters, numbers, hyphens, and underscores'
    return false
  }

  // Detect placeholder patterns
  const placeholderPattern = /^(insert|your|placeholder|example|xxx|replace|todo|fixme|change_me|edit_this|test|exit|name)$/i
  if (placeholderPattern.test(name)) {
    exitNameError.value = 'Please provide a meaningful exit name (not a placeholder)'
    return false
  }

  return true
}

async function handleSubmit() {
  submitting.value = true
  error.value = ''

  // Validate exit name before submitting
  if (!validateExitName()) {
    submitting.value = false
    return
  }

  try {
    const resolvedProvider = activeProvider.value
    if (!resolvedProvider) {
      error.value = 'No provider selected'
      submitting.value = false
      return
    }

    const data = {
      provider_id: resolvedProvider.id,
      exit_name: form.value.exit_name,
      remote_host: form.value.remote_host,
      remote_port: form.value.remote_port,
      protocol: form.value.protocol,
      country_code: form.value.country_code.toUpperCase()
    }

    if (form.value.city) {
      data.city = form.value.city
    }
    if (form.value.region) {
      data.region = form.value.region
    }
    if (form.value.extra_config) {
      data.extra_config = form.value.extra_config
    }
    // Add per-exit authentication credentials if provided
    if (form.value.auth_username) {
      data.auth_username = form.value.auth_username
    }
    if (form.value.auth_password) {
      data.auth_password = form.value.auth_password
    }

    if (isEditing.value) {
      // Update existing exit
      await openvpnOverlayApi.updateExit(props.exit.id, data)
      emit('updated')
    } else {
      // Create new exit
      await openvpnOverlayApi.createExit(data)
      emit('created')
    }
  } catch (err) {
    error.value = err.message || (isEditing.value ? 'Failed to update exit' : 'Failed to create exit')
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
  background: rgb(var(--color-proto-openvpn) / 0.10);
  border: 1px solid rgb(var(--color-proto-openvpn) / 0.30);
}

.ax-proto-openvpn {
  width: 22px;
  height: 22px;
  fill: rgb(var(--color-proto-openvpn) / 1);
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

.ax-spin {
  width: 20px;
  height: 20px;
  animation: ax-spin 1s linear infinite;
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

.ax-ok {
  color: var(--ok-fg);
}

.ax-warn {
  color: var(--warn-fg);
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

.ax-pw {
  position: relative;
}

.ax-pw-input {
  padding-right: 38px;
}

.ax-pw-toggle {
  position: absolute;
  inset-block: 0;
  right: 0;
  display: flex;
  align-items: center;
  padding-right: 12px;
  color: var(--fg-3);
  background: transparent;
  border: 0;
  cursor: pointer;
  transition: .16s;
}

.ax-pw-toggle:hover {
  color: var(--fg);
}

.ax-pw-set {
  position: absolute;
  inset-block: 0;
  right: 0;
  display: flex;
  align-items: center;
  padding-right: 12px;
  color: var(--ok-fg);
}

.ax-textarea {
  resize: vertical;
  min-height: 72px;
  line-height: 1.55;
}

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
