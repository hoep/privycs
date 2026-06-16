<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="handleClose">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay backdrop-blur-sm" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="relative transform overflow-hidden rounded-2xl bg-surface border border-border text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-lg">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-start justify-between">
                  <div>
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ IPSEC TEMPLATE ]</div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      Quick IPSec Template
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">Create a connection template for Child SAs</p>
                  </div>
                  <button
                    type="button"
                    class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]"
                    style="color:var(--fg-3)"
                    @click="handleClose"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <form @submit.prevent="submitCreate" class="px-6 py-5 max-h-[70vh] overflow-y-auto space-y-4">
                <!-- Interface Selection (Required) -->
                <div>
                  <Listbox v-model="selectedInterface" @update:model-value="onInterfaceSelected">
                    <ListboxLabel class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      IPSec Interface <span class="text-error-500">*</span>
                    </ListboxLabel>
                    <div class="relative mt-1">
                      <ListboxButton class="relative w-full cursor-pointer rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
                        <span v-if="selectedInterface" class="flex items-center">
                          <span class="block truncate">{{ selectedInterface.interface_name }}</span>
                          <span class="ml-2 text-text-tertiary text-xs">({{ selectedInterface.agent_id }})</span>
                        </span>
                        <span v-else class="text-text-tertiary">Select an interface...</span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                        </span>
                      </ListboxButton>
                      <transition leave-active-class="transition ease-in duration-100" leave-from-class="opacity-100" leave-to-class="opacity-0">
                        <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <div v-if="loadingInterfaces" class="px-4 py-2 text-sm text-text-secondary">
                            <ArrowPathIcon class="h-4 w-4 animate-spin inline mr-2" />
                            Loading interfaces...
                          </div>
                          <div v-else-if="interfaces.length === 0" class="px-4 py-2 text-sm text-text-secondary">
                            No IPSec interfaces available
                          </div>
                          <ListboxOption v-for="iface in sortedInterfaces" :key="iface.id" :value="iface" v-slot="{ active, selected }">
                            <li :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-default select-none py-2 pl-10 pr-4']">
                              <div class="flex items-center justify-between">
                                <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ iface.interface_name }}</span>
                                <span :class="[active ? 'text-[var(--teal)]' : 'text-text-tertiary', 'text-xs ml-2']">
                                  {{ iface.agent_id }}
                                </span>
                              </div>
                              <span v-if="selected" :class="[active ? 'text-[var(--teal)]' : 'text-[var(--teal)]', 'absolute inset-y-0 left-0 flex items-center pl-3']">
                                <CheckIcon class="h-5 w-5" />
                              </span>
                            </li>
                          </ListboxOption>
                        </ListboxOptions>
                      </transition>
                    </div>
                  </Listbox>
                  <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">The interface this template will create connections for</p>
                </div>

                <!-- Inherited Settings Info -->
                <div v-if="selectedInterface" class="rounded-lg bg-[rgba(0,205,171,0.08)] p-3 border border-[var(--line-teal)]">
                  <p class="text-xs font-medium text-[var(--teal)] mb-2">Settings inherited from interface:</p>
                  <div class="grid grid-cols-2 gap-2 text-xs text-[var(--teal)]">
                    <div>Auth: <span class="font-medium">{{ getAuthLabel(selectedInterface.auth_method) }}</span></div>
                    <div>IKE: <span class="font-medium">v{{ getIkeVersion(selectedInterface.interface_mode) }}</span></div>
                  </div>
                </div>

                <!-- Template Name -->
                <div>
                  <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                    Template Name <span class="text-error-500">*</span>
                  </label>
                  <input
                    v-model="formData.template_name"
                    type="text"
                    required
                    maxlength="100"
                    placeholder="My IPSec Template"
                    class="mt-1 w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                  />
                </div>

                <!-- Template Type -->
                <div>
                  <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5 mb-2">Template Type</label>
                  <div class="grid grid-cols-2 gap-3">
                    <button
                      v-for="type in quickTypes"
                      :key="type.value"
                      type="button"
                      @click="selectType(type.value)"
                      :class="[
                        formData.template_type === type.value
                          ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)] ring-1 ring-[var(--teal)]'
                          : 'border-border hover:border-[var(--line-teal)]',
                        'flex flex-col items-start p-3 rounded-lg border-2 transition-all text-left'
                      ]"
                    >
                      <span class="text-sm font-medium text-text">{{ type.label }}</span>
                      <span class="text-xs text-text-secondary mt-1">{{ type.description }}</span>
                    </button>
                  </div>
                </div>

                <!-- Traffic Selector Mode -->
                <div>
                  <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5 mb-2">Tunnel Mode</label>
                  <RadioGroup v-model="tunnelMode">
                    <div class="flex gap-4">
                      <RadioGroupOption v-slot="{ checked }" value="full">
                        <div
                          :class="[
                            checked ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)]' : 'border-border',
                            'relative flex cursor-pointer rounded-lg border px-4 py-3 focus:outline-none'
                          ]"
                        >
                          <div class="flex items-center">
                            <div class="flex-shrink-0">
                              <span
                                :class="[
                                  checked ? 'bg-[var(--teal)] border-transparent' : 'bg-white dark:bg-surface-tertiary border-border',
                                  'h-4 w-4 rounded-full border flex items-center justify-center'
                                ]"
                              >
                                <span v-if="checked" class="h-1.5 w-1.5 rounded-full bg-white" />
                              </span>
                            </div>
                            <RadioGroupLabel as="span" class="ml-3 text-sm font-medium text-text">
                              Full Tunnel
                            </RadioGroupLabel>
                          </div>
                        </div>
                      </RadioGroupOption>
                      <RadioGroupOption v-slot="{ checked }" value="split">
                        <div
                          :class="[
                            checked ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.08)]' : 'border-border',
                            'relative flex cursor-pointer rounded-lg border px-4 py-3 focus:outline-none'
                          ]"
                        >
                          <div class="flex items-center">
                            <div class="flex-shrink-0">
                              <span
                                :class="[
                                  checked ? 'bg-[var(--teal)] border-transparent' : 'bg-white dark:bg-surface-tertiary border-border',
                                  'h-4 w-4 rounded-full border flex items-center justify-center'
                                ]"
                              >
                                <span v-if="checked" class="h-1.5 w-1.5 rounded-full bg-white" />
                              </span>
                            </div>
                            <RadioGroupLabel as="span" class="ml-3 text-sm font-medium text-text">
                              Split Tunnel
                            </RadioGroupLabel>
                          </div>
                        </div>
                      </RadioGroupOption>
                    </div>
                  </RadioGroup>
                </div>

                <!-- Split Tunnel Networks (conditional) -->
                <div v-if="tunnelMode === 'split'" class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  <div>
                    <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8)."><label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Traffic Selectors (Local)</label></AppTooltip>
                    <input
                      v-model="localTsInput"
                      type="text"
                      placeholder="10.0.0.0/24"
                      class="mt-1 w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                    />
                  </div>
                  <div>
                    <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8)."><label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Traffic Selectors (Remote)</label></AppTooltip>
                    <input
                      v-model="remoteTsInput"
                      type="text"
                      placeholder="10.1.0.0/24"
                      class="mt-1 w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                    />
                  </div>
                </div>

                <!-- Bypass Networks (only for overlay_clients interfaces) -->
                <div v-if="isOverlayClientInterface" class="p-4 rounded-lg border border-warning-200 dark:border-warning-700 bg-[rgba(0,205,171,0.08)]">
                  <BypassNetworkSelector v-model="formData.bypass_networks" />
                </div>

                <!-- Description (optional) -->
                <div>
                  <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Description</label>
                  <input
                    v-model="formData.description"
                    type="text"
                    placeholder="Optional description..."
                    class="mt-1 w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                  />
                </div>

                <!-- Error Message -->
                <div v-if="errorMessage" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4">
                  <div class="flex">
                    <ExclamationCircleIcon class="h-5 w-5 text-error-400" />
                    <div class="ml-3">
                      <p class="text-sm text-error-700 dark:text-error-400">{{ errorMessage }}</p>
                    </div>
                  </div>
                </div>

                <!-- Actions -->
                <div class="-mx-6 -mb-5 mt-1 px-6 py-4 border-t border-border flex justify-end gap-3">
                  <button
                    type="button"
                    @click="handleClose"
                    class="btn btn-ghost btn-sm"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="isSubmitting || !isFormValid"
                    class="btn btn-primary btn-sm"
                    :style="(isSubmitting || !isFormValid) ? 'opacity:.5;cursor:not-allowed' : ''"
                  >
                    <ArrowPathIcon v-if="isSubmitting" class="h-4 w-4 mr-2 animate-spin" />
                    {{ isSubmitting ? 'Creating...' : 'Create Template' }}
                  </button>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild,
  RadioGroup,
  RadioGroupOption,
  RadioGroupLabel,
  Listbox,
  ListboxButton,
  ListboxOptions,
  ListboxOption,
  ListboxLabel
} from '@headlessui/vue'
import { XMarkIcon, ArrowPathIcon, ExclamationCircleIcon, ChevronUpDownIcon, CheckIcon } from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { createIPSecTemplate } from '@/services/ipsecTemplatesApi'
import { listIPSecInterfaces } from '@/services/ipsecApi'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  }
})

const emit = defineEmits(['close', 'saved'])

const { showToast } = useToast()

// Quick type options
const quickTypes = [
  { value: 'site-to-site', label: 'Site-to-Site', description: 'Network-to-network VPN' },
  { value: 'roadwarrior', label: 'Road Warrior', description: 'Mobile/remote clients' },
  { value: 'hub-spoke', label: 'Hub & Spoke', description: 'Central hub topology' },
  { value: 'custom', label: 'Custom', description: 'Custom configuration' }
]

// State
const isSubmitting = ref(false)
const errorMessage = ref('')
const tunnelMode = ref('full')
const localTsInput = ref('')
const remoteTsInput = ref('')
const interfaces = ref([])
const loadingInterfaces = ref(false)
const selectedInterface = ref(null)

const formData = reactive({
  template_name: '',
  template_type: 'site-to-site',
  description: '',
  interface_id: null,
  bypass_networks: ''
})

// Computed
const isFormValid = computed(() => {
  return formData.template_name?.trim() && selectedInterface.value
})

const isOverlayClientInterface = computed(() => {
  if (!selectedInterface.value) return false
  return selectedInterface.value.interface_role === 'overlay_clients'
})

// Alphabetically-sorted copy of the interface list (A->Z, case-insensitive),
// sorted by the same expression shown as the label.
const sortedInterfaces = computed(() =>
  [...(interfaces.value ?? [])].sort((a, b) =>
    String(a.interface_name).localeCompare(String(b.interface_name), undefined, { sensitivity: 'base', numeric: true })
  )
)

// Methods
const getAuthLabel = (method) => {
  const labels = {
    psk: 'Pre-Shared Key',
    pubkey: 'Certificate',
    'eap-mschapv2': 'EAP-MSCHAPv2',
    'eap-tls': 'EAP-TLS',
    'eap-radius': 'EAP-RADIUS'
  }
  return labels[method] || method || 'PSK'
}

const getIkeVersion = (mode) => {
  if (mode === 'ikev1') return '1'
  if (mode === 'ikev2') return '2'
  return '2'
}

const fetchInterfaces = async () => {
  loadingInterfaces.value = true
  try {
    const data = await listIPSecInterfaces()
    interfaces.value = data.interfaces || data || []
  } catch (err) {
    console.error('Failed to fetch IPSec interfaces:', err)
    interfaces.value = []
  } finally {
    loadingInterfaces.value = false
  }
}

const onInterfaceSelected = (iface) => {
  if (iface) {
    formData.interface_id = iface.id
    // Auto-generate template name if empty
    if (!formData.template_name) {
      formData.template_name = `${iface.interface_name} Template`
    }

    // Determine tunnel mode from interface traffic selectors
    const localTs = iface.local_ts || []
    const remoteTs = iface.remote_ts || []
    const isFullTunnel = (
      localTs.includes('0.0.0.0/0') ||
      remoteTs.includes('0.0.0.0/0') ||
      localTs.length === 0 // Default to full tunnel if not specified
    )

    if (isFullTunnel) {
      tunnelMode.value = 'full'
      localTsInput.value = ''
      remoteTsInput.value = ''
    } else {
      tunnelMode.value = 'split'
      localTsInput.value = localTs.join(', ')
      remoteTsInput.value = remoteTs.join(', ')
    }
  } else {
    formData.interface_id = null
  }
}

const selectType = (type) => {
  formData.template_type = type
}

const resetForm = () => {
  formData.template_name = ''
  formData.template_type = 'site-to-site'
  formData.description = ''
  formData.interface_id = null
  formData.bypass_networks = ''
  tunnelMode.value = 'full'
  localTsInput.value = ''
  remoteTsInput.value = ''
  selectedInterface.value = null
  errorMessage.value = ''
  isSubmitting.value = false
}

const handleClose = () => {
  resetForm()
  emit('close')
}

const submitCreate = async () => {
  if (!isFormValid.value) return

  isSubmitting.value = true
  errorMessage.value = ''

  try {
    // Build traffic selectors based on mode
    let localTs, remoteTs
    if (tunnelMode.value === 'full') {
      localTs = ['0.0.0.0/0', '::/0']
      remoteTs = ['0.0.0.0/0', '::/0']
    } else {
      localTs = localTsInput.value
        ? localTsInput.value.split(',').map(s => s.trim()).filter(s => s)
        : ['10.0.0.0/8']
      remoteTs = remoteTsInput.value
        ? remoteTsInput.value.split(',').map(s => s.trim()).filter(s => s)
        : ['10.0.0.0/8']
    }

    // Determine defaults based on type
    let startAction = 'none'
    let closeAction = 'none'

    if (formData.template_type === 'roadwarrior') {
      startAction = 'start'
      closeAction = 'restart'
    } else if (formData.template_type === 'site-to-site') {
      startAction = 'start'
      closeAction = 'restart'
    } else if (formData.template_type === 'hub-spoke') {
      startAction = 'trap'
    }

    // Use settings from interface
    const iface = selectedInterface.value
    const ikeVersion = iface.interface_mode === 'ikev1' ? 1 : 2
    const ikeProposals = iface.ike_proposals
      ? (typeof iface.ike_proposals === 'string' ? iface.ike_proposals.split(',').map(s => s.trim()) : iface.ike_proposals)
      : ['aes256-sha256-modp2048']
    const espProposals = iface.esp_proposals
      ? (typeof iface.esp_proposals === 'string' ? iface.esp_proposals.split(',').map(s => s.trim()) : iface.esp_proposals)
      : ['aes256-sha256']

    const payload = {
      template_name: formData.template_name.trim(),
      interface_id: formData.interface_id,
      description: formData.description?.trim() || '',
      template_type: formData.template_type,
      local_ts: localTs,
      remote_ts: remoteTs,
      auth_method: iface.auth_method || 'psk',
      ike_version: ikeVersion,
      ike_proposals: ikeProposals,
      ike_lifetime: '4h',
      esp_proposals: espProposals,
      child_lifetime: '1h',
      dpd_delay: iface.dpd_delay ? `${iface.dpd_delay}s` : '30s',
      dpd_timeout: iface.dpd_timeout ? `${iface.dpd_timeout}s` : '120s',
      dpd_action: 'restart',
      start_action: startAction,
      close_action: closeAction,
      mode: 'tunnel',
      bypass_networks: isOverlayClientInterface.value && formData.bypass_networks
        ? formData.bypass_networks.split(',').map(s => s.trim()).filter(s => s)
        : []
    }

    await createIPSecTemplate(payload)
    showToast(`Template "${formData.template_name}" created successfully`, 'success')
    emit('saved')
    handleClose()
  } catch (err) {
    console.error('Failed to create template:', err)
    errorMessage.value = err.message || 'Failed to create template'
    showToast(errorMessage.value, 'error')
  } finally {
    isSubmitting.value = false
  }
}

// Watch for modal open
watch(() => props.open, (isOpen) => {
  if (isOpen) {
    fetchInterfaces()
  }
})

onMounted(() => {
  if (props.open) {
    fetchInterfaces()
  }
})
</script>
