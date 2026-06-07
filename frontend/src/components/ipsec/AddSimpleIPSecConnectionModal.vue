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
            <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-xl bg-surface shadow-2xl transition-all">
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
                        Add IPSec Connection
                      </DialogTitle>
                      <p class="text-sm text-text-secondary">Create a new IPSec/IKEv2 connection (Child SA)</p>
                    </div>
                  </div>
                  <button @click="handleClose" class="text-text-secondary hover:text-text">
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <form @submit.prevent="submitCreate" class="p-6 space-y-4">
                <!-- Row 1: Interface Selection -->
                <div>
                  <label class="block text-sm font-medium text-text">
                    IPSec Interface <span class="text-error-500">*</span>
                  </label>
                  <div class="mt-1">
                    <Menu as="div" class="relative">
                      <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                        <span v-if="selectedInterface" class="flex items-center">
                          <span class="truncate">{{ selectedInterface.interface_name }}</span>
                          <span class="ml-2 text-text-secondary text-xs">({{ selectedInterface.agent_id }})</span>
                        </span>
                        <span v-else class="text-text-tertiary">Select an interface...</span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                        </span>
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <MenuItem v-if="interfaces.length === 0" disabled>
                            <div class="px-4 py-2 text-sm text-text-secondary">No IPSec interfaces available</div>
                          </MenuItem>
                          <MenuItem v-for="iface in interfaces" :key="iface.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="selectInterface(iface)"
                              :class="[
                                active ? 'bg-primary-600 text-white' : 'text-text',
                                'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                              ]"
                            >
                              <div class="flex items-center justify-between">
                                <span class="truncate">{{ iface.interface_name }}</span>
                                <span :class="[active ? 'text-primary-100' : 'text-text-tertiary', 'text-xs ml-2']">
                                  {{ iface.agent_id }}
                                </span>
                              </div>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>
                  <p class="mt-1 text-xs text-text-tertiary">The IPSec interface to add this connection to</p>
                </div>

                <!-- Row 2: Connection Name -->
                <div>
                  <label class="block text-sm font-medium text-text">
                    Connection Name <span class="text-error-500">*</span>
                  </label>
                  <div class="mt-1">
                    <input
                      v-model="formData.connection_name"
                      type="text"
                      required
                      placeholder="site-to-site-office"
                      class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                    />
                  </div>
                  <p class="mt-1 text-xs text-text-tertiary">Unique name for this IPSec connection (Child SA)</p>
                </div>

                <!-- Row 3: Remote ID + Remote Address -->
                <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  <div>
                    <label class="block text-sm font-medium text-text">Remote ID</label>
                    <div class="mt-1">
                      <input
                        v-model="formData.remote_id"
                        type="text"
                        placeholder="remote@example.com"
                        class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                      />
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">IKE identity of the remote peer</p>
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-text">Remote Address</label>
                    <div class="mt-1">
                      <input
                        v-model="formData.remote_address"
                        type="text"
                        placeholder="203.0.113.1"
                        class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                      />
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">IP address or hostname of remote peer</p>
                  </div>
                </div>

                <!-- Row 4: Traffic Selectors -->
                <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  <div>
                    <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8)."><label class="block text-sm font-medium text-text">Traffic Selectors (Local)</label></AppTooltip>
                    <div class="mt-1">
                      <input
                        v-model="localTsInput"
                        type="text"
                        placeholder="10.0.0.0/24, 192.168.1.0/24"
                        class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                      />
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">Local subnets (comma-separated CIDR)</p>
                  </div>

                  <div>
                    <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8)."><label class="block text-sm font-medium text-text">Traffic Selectors (Remote)</label></AppTooltip>
                    <div class="mt-1">
                      <input
                        v-model="remoteTsInput"
                        type="text"
                        placeholder="10.1.0.0/24, 172.16.0.0/16"
                        class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                      />
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">Remote subnets (comma-separated CIDR)</p>
                  </div>
                </div>

                <!-- Bypass Networks (only for overlay_clients interfaces) -->
                <!-- Server-side: route via local LAN interface instead of overlay exit -->
                <div v-if="isOverlayClientInterface" class="p-4 rounded-lg border border-warning-200 dark:border-warning-700 bg-primary-50 dark:bg-primary-900/20">
                  <BypassNetworkSelector v-model="bypassNetworks" />
                </div>

                <!-- Excluded Networks (only for overlay_clients interfaces) -->
                <!-- Client-side: traffic to these networks bypasses the VPN entirely -->
                <div v-if="isOverlayClientInterface" class="p-4 rounded-lg border border-error-200 dark:border-error-700 bg-error-50 dark:bg-error-900/10">
                  <ExcludedNetworkSelector
                    v-model="excludedNetworks"
                    label="Excluded Networks"
                    helpText="Networks that bypass the VPN tunnel entirely. The client routes these via its local network instead of through the VPN. Use for resources that must never enter the tunnel."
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

                <!-- Access Duration -->
                <div>
                  <label class="block text-sm font-medium text-text">
                    Access Duration <span class="text-xs text-text-tertiary">(Optional)</span>
                  </label>
                  <AppListbox
                    v-model="expiresInHours"
                    :options="[
                      { value: 0, label: 'Permanent (no expiry)' },
                      { value: 1, label: '1 hour' },
                      { value: 4, label: '4 hours' },
                      { value: 8, label: '8 hours' },
                      { value: 24, label: '24 hours' },
                      { value: 168, label: '7 days' },
                      { value: 720, label: '30 days' },
                    ]"
                    placeholder="Select duration..."
                  />
                  <p class="mt-1 text-xs text-text-tertiary">Connection will be automatically terminated after this duration</p>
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
                    {{ isSubmitting ? 'Creating...' : 'Create Connection' }}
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
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { XMarkIcon, ChevronDownIcon, ArrowPathIcon, ExclamationCircleIcon } from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'
import { addIPSecBypassNetwork } from '@/services/ipsecApi'
import AppListbox from '@/components/ui/AppListbox.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '@/components/peers/ExcludedNetworkSelector.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  }
})

const emit = defineEmits(['close', 'created'])

const { showToast } = useToast()

// State
const isSubmitting = ref(false)
const errorMessage = ref('')
const interfaces = ref([])
const selectedInterface = ref(null)
const localTsInput = ref('')
const remoteTsInput = ref('')
const bypassNetworks = ref('')
const excludedNetworks = ref('')
const expiresInHours = ref(0)

const formData = reactive({
  connection_name: '',
  remote_id: '',
  remote_address: ''
})

// Computed
const isFormValid = computed(() => {
  return selectedInterface.value && formData.connection_name.trim()
})

const isOverlayClientInterface = computed(() => {
  if (!selectedInterface.value) return false
  return selectedInterface.value.interface_role === 'overlay_clients'
})

// Methods
const selectInterface = (iface) => {
  selectedInterface.value = iface
}

const fetchInterfaces = async () => {
  try {
    const data = await apiRequest('/api/v1/ipsec/interfaces')
    interfaces.value = data.interfaces || data || []
  } catch (err) {
    console.error('Failed to fetch IPSec interfaces:', err)
    interfaces.value = []
  }
}

const resetForm = () => {
  formData.connection_name = ''
  formData.remote_id = ''
  formData.remote_address = ''
  localTsInput.value = ''
  remoteTsInput.value = ''
  bypassNetworks.value = ''
  excludedNetworks.value = ''
  expiresInHours.value = 0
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
    // Parse traffic selectors
    const localTs = localTsInput.value
      ? localTsInput.value.split(',').map(s => s.trim()).filter(s => s)
      : []
    const remoteTs = remoteTsInput.value
      ? remoteTsInput.value.split(',').map(s => s.trim()).filter(s => s)
      : []

    const payload = {
      connection_name: formData.connection_name.trim(),
      remote_id: formData.remote_id.trim() || null,
      remote_address: formData.remote_address.trim() || null,
      local_ts: localTs.length > 0 ? localTs : null,
      remote_ts: remoteTs.length > 0 ? remoteTs : null,
      expires_at: expiresInHours.value > 0
        ? new Date(Date.now() + expiresInHours.value * 3600000).toISOString()
        : null,
    }

    const response = await apiRequest(
      `/api/v1/ipsec/interfaces/${selectedInterface.value.id}/connections`,
      {
        method: 'POST',
        body: JSON.stringify(payload)
      }
    )

    // Add bypass networks (server-side: route via LAN interface) after connection creation
    if (isOverlayClientInterface.value && bypassNetworks.value) {
      const networks = bypassNetworks.value
        .split(',')
        .map(n => n.trim())
        .filter(n => n)

      const connectionId = response?.id || response?.connection_id
      if (connectionId && networks.length > 0) {
        for (const network of networks) {
          try {
            await addIPSecBypassNetwork(connectionId, { network }, 'bypass')
          } catch (error) {
            console.error('Failed to add bypass network:', network, error)
          }
        }
      }
    }

    // Add excluded networks (client-side: traffic bypasses VPN entirely) after connection creation
    if (isOverlayClientInterface.value && excludedNetworks.value) {
      const networks = excludedNetworks.value
        .split(',')
        .map(n => n.trim())
        .filter(n => n)

      const connectionId = response?.id || response?.connection_id
      if (connectionId && networks.length > 0) {
        for (const network of networks) {
          try {
            await addIPSecBypassNetwork(connectionId, { network }, 'excluded')
          } catch (error) {
            console.error('Failed to add excluded network:', network, error)
          }
        }
      }
    }

    showToast(`IPSec connection "${formData.connection_name}" created successfully`, 'success')
    emit('created', response)
    handleClose()
  } catch (err) {
    console.error('Failed to create IPSec connection:', err)
    errorMessage.value = err.message || 'Failed to create IPSec connection'
    showToast(errorMessage.value, 'error')
  } finally {
    isSubmitting.value = false
  }
}

// Lifecycle
watch(() => props.open, (newVal) => {
  if (newVal) {
    fetchInterfaces()
  }
})

onMounted(() => {
  if (props.open) {
    fetchInterfaces()
  }
})
</script>
