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
        <div class="fixed inset-0 bg-overlay transition-opacity" />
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
            <DialogPanel class="modal relative transform overflow-hidden px-4 pb-4 pt-5 text-left transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6 border border-border">
              <div>
                <div class="flex items-center justify-between mb-4">
                  <div class="flex items-center gap-3">
                    <div class="w-10 h-10 rounded-full bg-proto-openvpn/10 flex items-center justify-center">
                      <svg class="h-6 w-6 fill-proto-openvpn" viewBox="0 0 24 24" >
                        <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                      </svg>
                    </div>
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                      {{ isEditing ? 'Edit Exit Point' : 'Add OpenVPN Overlay Exit' }}
                    </DialogTitle>
                  </div>
                  <button
                    @click="$emit('close')"
                    class="text-text-tertiary hover:text-text-secondary"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>

                <!-- Loading State -->
                <div v-if="!provider && !isEditing && loadingProviders" class="py-8 text-center">
                  <div class="inline-flex items-center gap-2 text-text-secondary">
                    <svg class="animate-spin h-5 w-5" viewBox="0 0 24 24" fill="none">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
                    </svg>
                    Loading interfaces...
                  </div>
                </div>

                <!-- No Providers -->
                <div v-else-if="!provider && !isEditing && availableProviders.length === 0 && !loadingProviders" class="py-8 text-center text-text-secondary">
                  No OpenVPN overlay providers configured. Create a provider first.
                </div>

                <form v-else-if="!loadingProviders && (provider || activeProvider)" @submit.prevent="handleSubmit" class="space-y-4">
                  <!-- Interface Selection Dropdown -->
                  <div v-if="!provider && !isEditing && overlayInterfaces.length > 0">
                    <label class="block text-sm font-medium text-text">
                      Provider Interface <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                          <span class="block truncate">{{ selectedInterface ? `${selectedInterface.interface_name} (${selectedInterface.agent_id})` : 'Select Interface' }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                          </span>
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                          <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                            <MenuItem v-for="iface in sortedOverlayInterfaces" :key="iface.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="selectInterface(iface)"
                                :class="[
                                  active ? 'bg-primary-600 text-white' : 'text-text',
                                  selectedInterfaceId === iface.id ? 'font-semibold' : '',
                                  'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                                ]"
                              >
                                <span class="block truncate">{{ iface.interface_name }}</span>
                                <span class="block truncate text-xs" :class="active ? 'text-primary-200' : 'text-text-tertiary'">
                                  {{ iface.agent_id }}
                                </span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>
                  <!-- Exit Name -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Exit Name
                    </label>
                    <input
                      v-model="form.exit_name"
                      @input="validateExitName"
                      type="text"
                      required
                      :class="[
                        'mt-1 block w-full rounded-md shadow-sm dark:bg-surface-secondary dark:text-white sm:text-sm',
                        exitNameError ? 'border-error-500 focus:border-error-500 focus:ring-error-500' : 'border-border focus:border-primary-500 focus:ring-primary-500'
                      ]"
                      placeholder="e.g., US-East, Germany-Frankfurt"
                    />
                    <p v-if="exitNameError" class="mt-1 text-xs text-error-500">{{ exitNameError }}</p>
                  </div>

                  <!-- Remote Host & Port -->
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Remote Host
                      </label>
                      <input
                        v-model="form.remote_host"
                        type="text"
                        required
                        class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm"
                        placeholder="vpn.example.com"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Remote Port
                      </label>
                      <NumberInput
                        v-model="form.remote_port"
                        :min="1"
                        :max="65535"
                        placeholder="1194"
                        size="md"
                        input-class="mt-1"
                      />
                    </div>
                  </div>

                  <!-- Protocol -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Protocol
                    </label>
                    <div class="mt-1">
                      <AppListbox
                        v-model="form.protocol"
                        :options="[
                          { value: 'udp', label: 'UDP' },
                          { value: 'tcp', label: 'TCP' },
                        ]"
                        placeholder="Select protocol..."
                      />
                    </div>
                  </div>

                  <!-- Authentication (Optional - overrides provider auth) -->
                  <div class="border-t border-border pt-4">
                    <div class="flex items-center justify-between mb-3">
                      <h4 class="text-sm font-medium text-text">Authentication</h4>
                      <span class="text-xs text-text-tertiary">Optional - overrides provider credentials</span>
                    </div>
                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Username
                        </label>
                        <input
                          v-model="form.auth_username"
                          type="text"
                          autocomplete="off"
                          class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm"
                          placeholder="VPN username"
                        />
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Password
                        </label>
                        <div class="relative mt-1">
                          <input
                            v-model="form.auth_password"
                            :type="showPassword ? 'text' : 'password'"
                            autocomplete="new-password"
                            class="block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm pr-10"
                            :placeholder="isEditing && hasExistingPassword ? 'Enter new password to change' : 'VPN password'"
                          />
                          <button
                            v-if="form.auth_password"
                            type="button"
                            @click="showPassword = !showPassword"
                            class="absolute inset-y-0 right-0 flex items-center pr-3 text-text-tertiary hover:text-text-secondary"
                          >
                            <EyeSlashIcon v-if="showPassword" class="h-4 w-4" />
                            <EyeIcon v-else class="h-4 w-4" />
                          </button>
                          <span
                            v-else-if="isEditing && hasExistingPassword"
                            class="absolute inset-y-0 right-0 flex items-center pr-3 text-success-500"
                            title="Password is already set"
                          >
                            <CheckIcon class="h-4 w-4" />
                          </span>
                        </div>
                        <p v-if="isEditing && hasExistingPassword && !form.auth_password" class="mt-1 text-xs text-success-600 dark:text-success-400">
                          Password already set. Leave empty to keep current.
                        </p>
                        <p v-else-if="isEditing && hasExistingPassword && form.auth_password" class="mt-1 text-xs text-warning-600 dark:text-warning-400">
                          New password will replace the existing one.
                        </p>
                      </div>
                    </div>
                    <p class="mt-2 text-xs text-text-tertiary">
                      {{ isEditing ? 'Leave both empty to use provider-level authentication.' : 'Leave empty to use provider-level authentication. Required for most commercial VPN providers.' }}
                    </p>
                  </div>

                  <!-- Location -->
                  <div class="grid grid-cols-3 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Country Code
                      </label>
                      <input
                        v-model="form.country_code"
                        type="text"
                        required
                        maxlength="2"
                        class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm uppercase"
                        placeholder="US"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text">
                        City (optional)
                      </label>
                      <input
                        v-model="form.city"
                        type="text"
                        class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm"
                        placeholder="New York"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Region (optional)
                      </label>
                      <input
                        v-model="form.region"
                        type="text"
                        class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm"
                        placeholder="NY"
                      />
                    </div>
                  </div>

                  <!-- Extra Config -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Extra Configuration (optional)
                    </label>
                    <textarea
                      v-model="form.extra_config"
                      rows="3"
                      class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm font-mono text-xs"
                      placeholder="Additional OpenVPN directives, one per line"
                    ></textarea>
                  </div>

                  <!-- Error Display -->
                  <div v-if="error" class="rounded-md bg-error-50 dark:bg-error-900/50 p-4">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" />
                      <div class="ml-3">
                        <h3 class="text-sm font-medium text-error-800 dark:text-error-200">{{ error }}</h3>
                      </div>
                    </div>
                  </div>

                  <!-- Actions -->
                  <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
                    <button
                      type="submit"
                      :disabled="submitting"
                      class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 sm:col-start-2 disabled:opacity-50"
                    >
                      <span v-if="submitting" class="flex items-center">
                        <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        {{ isEditing ? 'Saving...' : 'Creating...' }}
                      </span>
                      <span v-else>{{ isEditing ? 'Save Changes' : 'Add Exit' }}</span>
                    </button>
                    <button
                      type="button"
                      @click="$emit('close')"
                      class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary sm:col-start-1 sm:mt-0"
                    >
                      Cancel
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
import { XMarkIcon, ExclamationCircleIcon, EyeIcon, EyeSlashIcon, CheckIcon, ChevronDownIcon } from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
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
