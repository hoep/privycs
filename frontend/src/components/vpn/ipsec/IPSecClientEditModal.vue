<template>
  <TransitionRoot appear :show="open" as="template">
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

      <div class="fixed inset-0 overflow-y-auto">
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
                  <DialogTitle class="text-lg font-medium text-text">
                    Edit IPSec Client: {{ client?.connection_name }}
                  </DialogTitle>
                  <button @click="handleClose" class="text-text-secondary hover:text-text">
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Loading State -->
              <div v-if="loading" class="flex items-center justify-center py-12">
                <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-proto-ipsec-600"></div>
                <span class="ml-3 text-text-secondary">Loading client data...</span>
              </div>

              <form v-else @submit.prevent="handleSubmit" class="p-6 space-y-4">
                <!-- Error Message -->
                <div v-if="formError" class="rounded-md bg-danger-50 dark:bg-danger-900/20 p-4">
                  <div class="flex">
                    <ExclamationCircleIcon class="h-5 w-5 text-danger-400 flex-shrink-0" />
                    <p class="ml-3 text-sm text-danger-700 dark:text-danger-400">{{ formError }}</p>
                  </div>
                </div>

                <!-- Connection Name -->
                <div>
                  <label class="block text-sm font-medium text-text mb-1">Connection Name</label>
                  <input
                    v-model="formData.connection_name"
                    type="text"
                    class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-ipsec-600 bg-background sm:text-sm"
                    placeholder="e.g., Alices-iPhone"
                  />
                </div>

                <!-- Device Type -->
                <PeerTypeSelector
                  v-model="formData.device_type"
                  label="Device Type"
                  :show-preview="false"
                />

                <!-- Remote Address -->
                <div>
                  <label class="block text-sm font-medium text-text mb-1">Remote Address</label>
                  <input
                    v-model="formData.remote_address"
                    type="text"
                    placeholder="%any (dynamic IP)"
                    class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-ipsec-600 bg-background font-mono sm:text-sm"
                  />
                  <p class="mt-1 text-xs text-text-secondary">Use %any for mobile clients with dynamic IPs.</p>
                </div>

                <!-- Remote ID (Client Identity) -->
                <div>
                  <label class="block text-sm font-medium text-text mb-1">Remote ID (Client Identity)</label>
                  <input
                    v-model="formData.remote_id"
                    type="text"
                    placeholder="e.g., client@vpn.example.com or CN from certificate"
                    class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-proto-ipsec-600 bg-background sm:text-sm"
                  />
                  <p class="mt-1 text-xs text-text-secondary">The identity the client uses to authenticate (often the certificate CN).</p>
                </div>

                <!-- Client Certificate -->
                <div>
                  <label class="block text-sm font-medium text-text mb-1">Client Certificate</label>
                  <AppListbox
                    v-model="formData.remote_cert_id"
                    :options="[
                      { value: null, label: 'Auto-detect (latest client cert)' },
                      ...availableCerts.map(c => ({ value: c.id, label: `${c.common_name} (${c.certificate_type})` })),
                    ]"
                    placeholder="Auto-detect"
                  />
                  <p class="mt-1 text-xs text-text-secondary">Assign a specific client certificate for mobile profile generation.</p>
                </div>

                <!-- Network Selection (routing, server, client roles only) -->
                <NetworkSelector
                  v-if="isRoutingLike"
                  v-model:serverNetworks="formData.server_networks_string"
                  v-model:peerNetworks="formData.peer_networks_string"
                  serverLabel="Networks Behind Server"
                  peerLabel="Networks Behind Peer"
                  serverHelpText="Networks this client can reach through the VPN tunnel. Leave empty for full tunnel."
                  peerHelpText="Networks reachable behind this client (for site-to-site routing)."
                />

                <!-- Bypass Networks (overlay_clients only) -->
                <BypassNetworkSelector
                  v-if="isOverlayClient"
                  v-model="formData.bypass_networks_string"
                  label="Bypass Networks"
                  helpText="Networks that bypass the overlay/privacy tunnel and go directly to the ISP."
                />

                <!-- Excluded Networks (overlay_clients only) -->
                <ExcludedNetworkSelector
                  v-if="isOverlayClient"
                  v-model="formData.excluded_networks_string"
                  label="Excluded Networks"
                  helpText="Networks that bypass the VPN tunnel entirely. The client routes these via its local network instead of through the VPN."
                />

                <!-- Actions -->
                <div class="flex justify-end space-x-3 pt-4 border-t border-border">
                  <button
                    type="button"
                    @click="handleClose"
                    class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-lg hover:bg-surface-tertiary transition-colors"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="saving"
                    class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                  >
                    {{ saving ? 'Saving...' : 'Save Changes' }}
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
import { ref, computed, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import { XMarkIcon, ExclamationCircleIcon } from '@heroicons/vue/24/outline'
import PeerTypeSelector from '@/components/peers/PeerTypeSelector.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '@/components/peers/ExcludedNetworkSelector.vue'
import {
  updateIPSecConnection,
  getIPSecCAs,
  getIPSecCertificates,
  getIPSecConnections,
  listIPSecBypassNetworks,
  addIPSecBypassNetwork,
  deleteIPSecBypassNetwork,
} from '@/services/ipsecApi'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: { type: Boolean, default: false },
  client: { type: Object, default: null },
  interfaceRole: { type: String, default: '' }
})

const emit = defineEmits(['close', 'updated'])

const { showToast } = useToast()
const loading = ref(false)
const saving = ref(false)
const formError = ref('')
const availableCerts = ref([])
const originalData = ref(null) // Stores hydrated connection data for dirty-checking

// Role-derived visibility flags. The interfaceRole prop is the authoritative
// source; if absent, fall back to the role embedded on the client object
// (present when coming from the unified connections view).
const effectiveRole = computed(() => {
  return props.interfaceRole || props.client?.interface_role || ''
})

const isOverlayClient = computed(() => effectiveRole.value === 'overlay_clients')
const isRoutingLike = computed(() => ['routing', 'server', 'client'].includes(effectiveRole.value))

const formData = ref({
  connection_name: '',
  device_type: 'mobile',
  remote_address: '',
  remote_id: '',
  remote_cert_id: null,
  peer_networks_string: '',
  server_networks_string: '',
  bypass_networks_string: '',
  excluded_networks_string: '',
})

watch(() => props.open, async (isOpen) => {
  if (isOpen && props.client) {
    loading.value = true
    formError.value = ''
    try {
      // The client object may come from the unified API (missing IPSec-specific fields
      // like remote_id, remote_address, remote_cert_id, device_type).
      // Hydrate by fetching the full connection from the IPSec-specific API.
      let fullClient = props.client
      if (!props.client.remote_id && props.client.id) {
        try {
          const response = await getIPSecConnections()
          const connections = response.connections || response || []
          const match = connections.find(c => c.id === props.client.id)
          if (match) {
            fullClient = match
          }
        } catch (e) {
          console.warn('Could not hydrate IPSec connection from API, using passed data:', e)
        }
      }

      formData.value = {
        connection_name: fullClient.connection_name || fullClient.name || '',
        device_type: fullClient.device_type || fullClient.peer_type || fullClient.client_type || 'mobile',
        remote_address: fullClient.remote_address || '%any',
        remote_id: fullClient.remote_id || '',
        remote_cert_id: fullClient.remote_cert_id || null,
        peer_networks_string: Array.isArray(fullClient.peer_networks) ? fullClient.peer_networks.join(',') : '',
        server_networks_string: Array.isArray(fullClient.server_networks) ? fullClient.server_networks.join(',') : '',
        bypass_networks_string: '',
        excluded_networks_string: '',
      }

      // Load existing bypass + excluded networks (overlay_clients only — backend
      // returns empty for non-overlay roles, so this is a safe always-call).
      try {
        const [bypassResp, excludedResp] = await Promise.all([
          listIPSecBypassNetworks(fullClient.id, 'bypass'),
          listIPSecBypassNetworks(fullClient.id, 'excluded'),
        ])
        formData.value.bypass_networks_string = (bypassResp?.networks || [])
          .map(n => n.network).join(', ')
        formData.value.excluded_networks_string = (excludedResp?.networks || [])
          .map(n => n.network).join(', ')
      } catch (e) {
        console.warn('Failed to load bypass/excluded networks:', e)
      }

      originalData.value = { ...formData.value }

      // Load available certificates
      await fetchAvailableCerts()
    } catch (err) {
      console.error('Failed to load client data:', err)
      formError.value = 'Failed to load client data'
    } finally {
      loading.value = false
    }
  }
}, { immediate: true })

async function fetchAvailableCerts() {
  try {
    const casResponse = await getIPSecCAs()
    const cas = casResponse.cas || casResponse.certificate_authorities || []
    const allCerts = []
    for (const ca of cas) {
      try {
        const certsResponse = await getIPSecCertificates(ca.id)
        const certs = certsResponse.certificates || certsResponse || []
        for (const cert of certs) {
          if (cert.certificate_type === 'client' && !cert.revoked) {
            allCerts.push(cert)
          }
        }
      } catch (e) {
        // Skip CA if certs can't be loaded
      }
    }
    availableCerts.value = allCerts
  } catch (error) {
    console.warn('Failed to fetch certificates:', error)
  }
}

function handleClose() {
  formError.value = ''
  emit('close')
}

// Diff-and-apply for bypass/excluded networks. Lists current entries server-side,
// computes which strings to delete and which to add, executes the diff. We
// don't update entries in place — the table model has no stable client-side
// key for that, and a delete/add round-trip is idempotent enough for UI scale
// (typically <30 entries per connection).
async function syncIPSecNetworkType(connectionId, networkType, desiredString) {
  const desired = (desiredString || '')
    .split(',')
    .map(s => s.trim())
    .filter(Boolean)

  let currentEntries = []
  try {
    const resp = await listIPSecBypassNetworks(connectionId, networkType)
    currentEntries = resp?.networks || []
  } catch (e) {
    console.warn(`Failed to list current ${networkType} networks:`, e)
    return
  }

  const currentByCidr = new Map(currentEntries.map(e => [e.network, e.id]))
  const desiredSet = new Set(desired)

  // Delete entries that are no longer in the desired list
  for (const [cidr, id] of currentByCidr.entries()) {
    if (!desiredSet.has(cidr)) {
      try {
        await deleteIPSecBypassNetwork(connectionId, id)
      } catch (e) {
        console.error(`Failed to delete ${networkType} network ${cidr}:`, e)
      }
    }
  }

  // Add entries that are new
  for (const cidr of desired) {
    if (!currentByCidr.has(cidr)) {
      try {
        await addIPSecBypassNetwork(connectionId, { network: cidr }, networkType)
      } catch (e) {
        console.error(`Failed to add ${networkType} network ${cidr}:`, e)
      }
    }
  }
}

async function handleSubmit() {
  if (!props.client) return
  saving.value = true
  formError.value = ''
  try {
    const payload = {}
    const orig = originalData.value || {}
    if (formData.value.connection_name !== orig.connection_name) {
      payload.connection_name = formData.value.connection_name
    }
    if (formData.value.device_type !== orig.device_type) {
      payload.device_type = formData.value.device_type
    }
    if (formData.value.remote_address !== orig.remote_address) {
      payload.remote_address = formData.value.remote_address
    }
    if (formData.value.remote_id !== orig.remote_id) {
      payload.remote_id = formData.value.remote_id
    }
    if (formData.value.remote_cert_id !== orig.remote_cert_id) {
      payload.remote_cert_id = formData.value.remote_cert_id
    }
    if (formData.value.peer_networks_string !== orig.peer_networks_string) {
      const networks = formData.value.peer_networks_string
        ? formData.value.peer_networks_string.split(',').map(s => s.trim()).filter(Boolean)
        : []
      payload.peer_networks = networks
    }
    if (formData.value.server_networks_string !== orig.server_networks_string) {
      const networks = formData.value.server_networks_string
        ? formData.value.server_networks_string.split(',').map(s => s.trim()).filter(Boolean)
        : []
      payload.server_networks = networks
    }

    if (Object.keys(payload).length > 0) {
      await updateIPSecConnection(props.client.id, payload)
      showToast(`Client "${formData.value.connection_name}" updated`, 'success')
    }

    // Sync bypass + excluded networks if changed.
    // We always reload current state and compute a delete/add diff per type.
    // This avoids accumulating stale entries when the user edits the comma-list.
    if (formData.value.bypass_networks_string !== orig.bypass_networks_string) {
      await syncIPSecNetworkType(props.client.id, 'bypass', formData.value.bypass_networks_string)
    }
    if (formData.value.excluded_networks_string !== orig.excluded_networks_string) {
      await syncIPSecNetworkType(props.client.id, 'excluded', formData.value.excluded_networks_string)
    }

    emit('updated')
  } catch (error) {
    console.error('Failed to update IPSec client:', error)
    formError.value = error.message || 'Failed to update client'
    showToast(`Failed to update: ${formError.value}`, 'error')
  } finally {
    saving.value = false
  }
}
</script>
