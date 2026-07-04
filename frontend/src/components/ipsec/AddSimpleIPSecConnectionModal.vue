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
            <DialogPanel class="dlg dlg--lg">
              <div class="dlg-head">
                <span class="gi">
                  <ArrowsRightLeftIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> IPSEC CONNECTION <span class="br">]</span></span>
                  <DialogTitle as="h3">Add IPSec Connection</DialogTitle>
                  <p class="sub">Create a new IPSec/IKEv2 connection (Child SA)</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="handleClose">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <form @submit.prevent="submitCreate">
                <div class="dlg-body">
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Basics</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Options</button>
                    <button type="button" :class="{ active: page === 2 }" @click="page = 2">Connectivity</button>
                  </div>

                  <div v-show="page === 0" class="dlg-sec" style="margin:0;padding:0;border:0">
                    <!-- Row 1: Interface Selection -->
                    <div>
                      <label class="flabel">
                        IPSec Interface <span class="req">*</span>
                      </label>
                      <AppListbox
                        :model-value="selectedInterface?.id ?? null"
                        :options="sortedInterfaces.map(i => ({ value: i.id, label: `${i.interface_name} (${i.agent_id})` }))"
                        placeholder="Select an interface..."
                        @update:model-value="onSelectInterfaceId"
                      />
                      <div class="fhint">The IPSec interface to add this connection to</div>
                    </div>

                    <!-- Row 2: Connection Name -->
                    <div style="margin-top:18px">
                      <label class="flabel">
                        Connection Name <span class="req">*</span>
                      </label>
                      <input
                        v-model="formData.connection_name"
                        type="text"
                        required
                        placeholder="site-to-site-office"
                        class="inp mono"
                      />
                      <div class="fhint">Unique name for this IPSec connection (Child SA)</div>
                    </div>

                    <!-- Row 3: Remote ID + Remote Address -->
                    <div class="f2" style="margin-top:18px">
                      <div>
                        <label class="flabel">Remote ID</label>
                        <input
                          v-model="formData.remote_id"
                          type="text"
                          placeholder="remote@example.com"
                          class="inp mono"
                        />
                        <div class="fhint">IKE identity of the remote peer</div>
                      </div>

                      <div>
                        <label class="flabel">Remote Address</label>
                        <input
                          v-model="formData.remote_address"
                          type="text"
                          placeholder="203.0.113.1"
                          class="inp mono"
                        />
                        <div class="fhint">IP address or hostname of remote peer</div>
                      </div>
                    </div>
                  </div>

                  <div v-show="page === 1" class="dlg-sec" style="margin:0;padding:0;border:0">
                    <!-- Access Duration -->
                    <div>
                      <label class="flabel">
                        Access Duration <span class="opt">(Optional)</span>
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
                      <div class="fhint">Connection will be automatically terminated after this duration</div>
                    </div>
                  </div>

                  <!-- PAGE 3: Connectivity -->
                  <div v-show="page === 2" class="dlg-sec" style="margin:0;padding:0;border:0">
                    <!-- Row 4: Traffic Selectors -->
                    <div class="f2">
                      <div>
                        <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8).">
                          <label class="flabel">Traffic Selectors (Local)</label>
                        </AppTooltip>
                        <input
                          v-model="localTsInput"
                          type="text"
                          placeholder="10.0.0.0/24, 192.168.1.0/24"
                          class="inp mono"
                        />
                        <div class="fhint">Local subnets (comma-separated CIDR)</div>
                      </div>

                      <div>
                        <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8).">
                          <label class="flabel">Traffic Selectors (Remote)</label>
                        </AppTooltip>
                        <input
                          v-model="remoteTsInput"
                          type="text"
                          placeholder="10.1.0.0/24, 172.16.0.0/16"
                          class="inp mono"
                        />
                        <div class="fhint">Remote subnets (comma-separated CIDR)</div>
                      </div>
                    </div>

                    <!-- Bypass Networks (only for overlay_clients interfaces) -->
                    <!-- Server-side: route via local LAN interface instead of overlay exit -->
                    <div v-if="isOverlayClientInterface" class="p-4 rounded-lg border border-warning-200 dark:border-warning-700 bg-[rgba(0,205,171,0.08)]" style="margin-top:18px">
                      <BypassNetworkSelector v-model="bypassNetworks" />
                    </div>

                    <!-- Excluded Networks (only for overlay_clients interfaces) -->
                    <!-- Client-side: traffic to these networks bypasses the VPN entirely -->
                    <div v-if="isOverlayClientInterface" class="p-4 rounded-lg border border-error-200 dark:border-error-700 bg-error-50 dark:bg-error-900/10" style="margin-top:18px">
                      <ExcludedNetworkSelector
                        v-model="excludedNetworks"
                        label="Excluded Networks"
                        helpText="Networks that bypass the VPN tunnel entirely. The client routes these via its local network instead of through the VPN. Use for resources that must never enter the tunnel."
                      />
                    </div>

                    <p class="fhint" style="padding:8px 0">No connectivity options for this configuration.</p>
                  </div>

                  <!-- Error Message (always visible) -->
                  <div v-if="errorMessage" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4" style="margin-top:18px">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" />
                      <div class="ml-3">
                        <p class="text-sm text-error-700 dark:text-error-400">{{ errorMessage }}</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Actions -->
                <div class="dlg-foot">
                  <span class="foot-hint">step {{ page + 1 }} of 3</span>
                  <div class="foot-btns">
                    <button v-if="page === 0" type="button" @click="handleClose" class="btn btn-ghost">Cancel</button>
                    <button v-else type="button" @click="page--" class="btn btn-ghost">Back</button>
                    <button v-if="page < 2" type="button" @click="page++" class="btn btn-primary">Continue</button>
                    <button
                      v-else
                      type="submit"
                      :disabled="isSubmitting || !isFormValid"
                      class="btn btn-primary"
                      :class="(isSubmitting || !isFormValid) ? 'btn-disabled' : ''"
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
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import { XMarkIcon, ArrowPathIcon, ExclamationCircleIcon, ArrowsRightLeftIcon } from '@heroicons/vue/24/outline'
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

const onSelectInterfaceId = (id) => {
  const iface = interfaces.value.find(i => i.id === id)
  if (iface) selectInterface(iface)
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
