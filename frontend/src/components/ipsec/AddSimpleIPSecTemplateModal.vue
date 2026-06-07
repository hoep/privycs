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
            <DialogPanel class="w-full max-w-lg transform overflow-hidden rounded-xl bg-surface shadow-2xl transition-all">
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-center justify-between">
                  <div class="flex items-center gap-3">
                    <div class="w-10 h-10 rounded-full bg-proto-ipsec/10 flex items-center justify-center">
                      <svg class="h-6 w-6 fill-proto-ipsec" viewBox="0 0 80 50" >
                        <path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/>
                      </svg>
                    </div>
                    <div>
                      <DialogTitle class="text-lg font-medium text-text">
                        Quick IPSec Template
                      </DialogTitle>
                      <p class="text-sm text-text-secondary">Create a connection template for Child SAs</p>
                    </div>
                  </div>
                  <button @click="handleClose" class="text-text-secondary hover:text-text">
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <form @submit.prevent="submitCreate" class="p-6 space-y-4">
                <!-- Interface Selection (Required) -->
                <div>
                  <Listbox v-model="selectedInterface" @update:model-value="onInterfaceSelected">
                    <ListboxLabel class="block text-sm font-medium text-text">
                      IPSec Interface <span class="text-error-500">*</span>
                    </ListboxLabel>
                    <div class="relative mt-1">
                      <ListboxButton class="relative w-full cursor-default rounded-md bg-background py-2.5 pl-3 pr-10 text-left text-text shadow-sm ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 sm:text-sm">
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
                          <ListboxOption v-for="iface in interfaces" :key="iface.id" :value="iface" v-slot="{ active, selected }">
                            <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-10 pr-4']">
                              <div class="flex items-center justify-between">
                                <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ iface.interface_name }}</span>
                                <span :class="[active ? 'text-primary-100' : 'text-text-tertiary', 'text-xs ml-2']">
                                  {{ iface.agent_id }}
                                </span>
                              </div>
                              <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 left-0 flex items-center pl-3']">
                                <CheckIcon class="h-5 w-5" />
                              </span>
                            </li>
                          </ListboxOption>
                        </ListboxOptions>
                      </transition>
                    </div>
                  </Listbox>
                  <p class="mt-1 text-xs text-text-tertiary">The interface this template will create connections for</p>
                </div>

                <!-- Inherited Settings Info -->
                <div v-if="selectedInterface" class="rounded-lg bg-info-50 dark:bg-info-900/20 p-3 border border-info-200 dark:border-info-800">
                  <p class="text-xs font-medium text-info-800 dark:text-info-300 mb-2">Settings inherited from interface:</p>
                  <div class="grid grid-cols-2 gap-2 text-xs text-info-700 dark:text-info-400">
                    <div>Auth: <span class="font-medium">{{ getAuthLabel(selectedInterface.auth_method) }}</span></div>
                    <div>IKE: <span class="font-medium">v{{ getIkeVersion(selectedInterface.interface_mode) }}</span></div>
                  </div>
                </div>

                <!-- Template Name -->
                <div>
                  <label class="block text-sm font-medium text-text">
                    Template Name <span class="text-error-500">*</span>
                  </label>
                  <input
                    v-model="formData.template_name"
                    type="text"
                    required
                    maxlength="100"
                    placeholder="My IPSec Template"
                    class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                  />
                </div>

                <!-- Template Type -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">Template Type</label>
                  <div class="grid grid-cols-2 gap-3">
                    <button
                      v-for="type in quickTypes"
                      :key="type.value"
                      type="button"
                      @click="selectType(type.value)"
                      :class="[
                        formData.template_type === type.value
                          ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 ring-1 ring-primary-500'
                          : 'border-border hover:border-primary-300',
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
                  <label class="block text-sm font-medium text-text mb-2">Tunnel Mode</label>
                  <RadioGroup v-model="tunnelMode">
                    <div class="flex gap-4">
                      <RadioGroupOption v-slot="{ checked }" value="full">
                        <div
                          :class="[
                            checked ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20' : 'border-border',
                            'relative flex cursor-pointer rounded-lg border px-4 py-3 focus:outline-none'
                          ]"
                        >
                          <div class="flex items-center">
                            <div class="flex-shrink-0">
                              <span
                                :class="[
                                  checked ? 'bg-primary-600 border-transparent' : 'bg-white dark:bg-surface-tertiary border-border',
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
                            checked ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20' : 'border-border',
                            'relative flex cursor-pointer rounded-lg border px-4 py-3 focus:outline-none'
                          ]"
                        >
                          <div class="flex items-center">
                            <div class="flex-shrink-0">
                              <span
                                :class="[
                                  checked ? 'bg-primary-600 border-transparent' : 'bg-white dark:bg-surface-tertiary border-border',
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
                    <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8)."><label class="block text-sm font-medium text-text">Traffic Selectors (Local)</label></AppTooltip>
                    <input
                      v-model="localTsInput"
                      type="text"
                      placeholder="10.0.0.0/24"
                      class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                    />
                  </div>
                  <div>
                    <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8)."><label class="block text-sm font-medium text-text">Traffic Selectors (Remote)</label></AppTooltip>
                    <input
                      v-model="remoteTsInput"
                      type="text"
                      placeholder="10.1.0.0/24"
                      class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                    />
                  </div>
                </div>

                <!-- Bypass Networks (only for overlay_clients interfaces) -->
                <div v-if="isOverlayClientInterface" class="p-4 rounded-lg border border-warning-200 dark:border-warning-700 bg-primary-50 dark:bg-primary-900/20">
                  <BypassNetworkSelector v-model="formData.bypass_networks" />
                </div>

                <!-- Description (optional) -->
                <div>
                  <label class="block text-sm font-medium text-text">Description</label>
                  <input
                    v-model="formData.description"
                    type="text"
                    placeholder="Optional description..."
                    class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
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
                <div class="flex justify-end space-x-3 pt-4 border-t border-border">
                  <button
                    type="button"
                    @click="handleClose"
                    class="px-4 py-2 text-sm font-medium text-text hover:bg-surface-secondary rounded-md transition-colors"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="isSubmitting || !isFormValid"
                    class="inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 rounded-md disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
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
