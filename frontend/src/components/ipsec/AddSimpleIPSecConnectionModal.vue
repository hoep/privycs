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
            <DialogPanel class="relative transform rounded-2xl bg-surface border border-border text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-3xl">
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-start justify-between">
                  <div>
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ IPSEC CONNECTION ]</div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      Add IPSec Connection
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">Create a new IPSec/IKEv2 connection (Child SA)</p>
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

              <form @submit.prevent="submitCreate">
                <div class="px-6 pt-5">
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Basics</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Options</button>
                    <button type="button" :class="{ active: page === 2 }" @click="page = 2">Connectivity</button>
                  </div>
                </div>
                <div class="px-6 pb-5 max-h-[75vh] overflow-y-auto">
                <div v-show="page === 0" class="space-y-4">
                <!-- Row 1: Interface Selection -->
                <div>
                  <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                    IPSec Interface <span class="text-error-500">*</span>
                  </label>
                  <div class="mt-1">
                    <Menu as="div" class="relative">
                      <MenuButton class="relative w-full cursor-pointer rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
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
                          <MenuItem v-for="iface in sortedInterfaces" :key="iface.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="selectInterface(iface)"
                              :class="[
                                active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text',
                                'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                              ]"
                            >
                              <div class="flex items-center justify-between">
                                <span class="truncate">{{ iface.interface_name }}</span>
                                <span :class="[active ? 'text-[var(--teal)]' : 'text-text-tertiary', 'text-xs ml-2']">
                                  {{ iface.agent_id }}
                                </span>
                              </div>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>
                  <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">The IPSec interface to add this connection to</p>
                </div>

                <!-- Row 2: Connection Name -->
                <div>
                  <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                    Connection Name <span class="text-error-500">*</span>
                  </label>
                  <div class="mt-1">
                    <input
                      v-model="formData.connection_name"
                      type="text"
                      required
                      placeholder="site-to-site-office"
                      class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                    />
                  </div>
                  <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Unique name for this IPSec connection (Child SA)</p>
                </div>

                <!-- Row 3: Remote ID + Remote Address -->
                <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  <div>
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Remote ID</label>
                    <div class="mt-1">
                      <input
                        v-model="formData.remote_id"
                        type="text"
                        placeholder="remote@example.com"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                      />
                    </div>
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">IKE identity of the remote peer</p>
                  </div>

                  <div>
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Remote Address</label>
                    <div class="mt-1">
                      <input
                        v-model="formData.remote_address"
                        type="text"
                        placeholder="203.0.113.1"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                      />
                    </div>
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">IP address or hostname of remote peer</p>
                  </div>
                </div>
                </div>

                <div v-show="page === 1" class="space-y-4">
                <!-- Access Duration -->
                <div>
                  <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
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
                  <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Connection will be automatically terminated after this duration</p>
                </div>
                </div>

                <!-- PAGE 3: Connectivity -->
                <div v-show="page === 2" class="space-y-4">
                <!-- Row 4: Traffic Selectors -->
                <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  <div>
                    <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8)."><label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Traffic Selectors (Local)</label></AppTooltip>
                    <div class="mt-1">
                      <input
                        v-model="localTsInput"
                        type="text"
                        placeholder="10.0.0.0/24, 192.168.1.0/24"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                      />
                    </div>
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Local subnets (comma-separated CIDR)</p>
                  </div>

                  <div>
                    <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8)."><label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Traffic Selectors (Remote)</label></AppTooltip>
                    <div class="mt-1">
                      <input
                        v-model="remoteTsInput"
                        type="text"
                        placeholder="10.1.0.0/24, 172.16.0.0/16"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                      />
                    </div>
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Remote subnets (comma-separated CIDR)</p>
                  </div>
                </div>

                <!-- Bypass Networks (only for overlay_clients interfaces) -->
                <!-- Server-side: route via local LAN interface instead of overlay exit -->
                <div v-if="isOverlayClientInterface" class="p-4 rounded-lg border border-warning-200 dark:border-warning-700 bg-[rgba(0,205,171,0.08)]">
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

                <p class="text-[11.5px] text-[var(--fg-4)] py-2">No connectivity options for this configuration.</p>
                </div>

                <!-- Error Message (always visible) -->
                <div v-if="errorMessage" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4 mt-4">
                  <div class="flex">
                    <ExclamationCircleIcon class="h-5 w-5 text-error-400" />
                    <div class="ml-3">
                      <p class="text-sm text-error-700 dark:text-error-400">{{ errorMessage }}</p>
                    </div>
                  </div>
                </div>
                </div>

                <!-- Actions -->
                <div class="px-6 py-4 border-t border-border flex items-center justify-between gap-3">
                  <span class="text-[11.5px] font-mono text-[var(--fg-4)]">step {{ page + 1 }} of 3</span>
                  <div class="flex gap-3">
                    <button v-if="page === 0" type="button" @click="handleClose" class="btn btn-ghost btn-sm">Cancel</button>
                    <button v-else type="button" @click="page--" class="btn btn-ghost btn-sm">Back</button>
                    <button v-if="page < 2" type="button" @click="page++" class="btn btn-primary btn-sm">Continue</button>
                    <button
                      v-else
                      type="submit"
                      :disabled="isSubmitting || !isFormValid"
                      class="btn btn-primary btn-sm"
                      :style="(isSubmitting || !isFormValid) ? 'opacity:.5;cursor:not-allowed' : ''"
                    >
                      <ArrowPathIcon v-if="isSubmitting" class="h-4 w-4 mr-2 animate-spin" />
                      {{ isSubmitting ? 'Creating...' : 'Create Connection' }}
                    </button>
                  </div>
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
const page = ref(0)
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

// Alphabetically-sorted copy of the interface list (A->Z, case-insensitive),
// sorted by the same expression shown as the label.
const sortedInterfaces = computed(() =>
  [...(interfaces.value ?? [])].sort((a, b) =>
    String(a.interface_name).localeCompare(String(b.interface_name), undefined, { sensitivity: 'base', numeric: true })
  )
)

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
    page.value = 0
    fetchInterfaces()
  }
})

onMounted(() => {
  if (props.open) {
    fetchInterfaces()
  }
})
</script>

<style scoped>
.tabs2 { display: inline-flex; gap: 4px; padding: 4px; border: 1px solid var(--line-2); border-radius: 12px; background: var(--surface-2); margin-bottom: 18px; flex-wrap: wrap; }
.tabs2 button { font-family: var(--sans); font-size: 13px; font-weight: 600; color: var(--fg-3); background: transparent; border: 0; border-radius: 9px; padding: 8px 16px; cursor: pointer; transition: .2s; }
.tabs2 button:hover { color: var(--fg); }
.tabs2 button.active { color: #04231d; background: var(--teal); }
</style>
