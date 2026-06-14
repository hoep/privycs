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
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-start justify-between">
                  <div>
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ EDIT IPSEC CONNECTION ]</div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      Edit IPSec Client: {{ client?.connection_name }}
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">Update identity, certificate and routing for this IPSec connection</p>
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

              <!-- Loading State -->
              <div v-if="loading" class="flex items-center justify-center py-12">
                <ArrowPathIcon class="h-8 w-8 animate-spin text-[var(--teal)]" />
                <span class="ml-3" style="color:var(--fg-3)">Loading client data...</span>
              </div>

              <form v-else @submit.prevent="handleSubmit">
                <div class="px-6 pt-5">
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Basic &amp; Identity</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Certificate</button>
                    <button type="button" :class="{ active: page === 2 }" @click="page = 2">Networks</button>
                  </div>
                </div>

                <div class="px-6 pb-5 max-h-[75vh] overflow-y-auto">
                  <!-- PAGE 1: Basic & Identity -->
                  <div v-show="page === 0" class="space-y-4">
                    <!-- Connection Name -->
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Connection Name</label>
                      <div class="mt-1">
                        <input
                          v-model="formData.connection_name"
                          type="text"
                          placeholder="e.g., Alices-iPhone"
                          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                        />
                      </div>
                    </div>

                    <!-- Device Type -->
                    <PeerTypeSelector
                      v-model="formData.device_type"
                      label="Device Type"
                      :show-preview="false"
                    />

                    <!-- Remote Address -->
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Remote Address</label>
                      <div class="mt-1">
                        <input
                          v-model="formData.remote_address"
                          type="text"
                          placeholder="%any (dynamic IP)"
                          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                        />
                      </div>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Use %any for mobile clients with dynamic IPs.</p>
                    </div>

                    <!-- Remote ID (Client Identity) -->
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Remote ID (Client Identity)</label>
                      <div class="mt-1">
                        <input
                          v-model="formData.remote_id"
                          type="text"
                          placeholder="e.g., client@vpn.example.com or CN from certificate"
                          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                        />
                      </div>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">The identity the client uses to authenticate (often the certificate CN).</p>
                    </div>
                  </div>

                  <!-- PAGE 2: Certificate -->
                  <div v-show="page === 1" class="space-y-4">
                    <!-- Client Certificate -->
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Client Certificate</label>
                      <div class="mt-1">
                        <AppListbox
                          v-model="formData.remote_cert_id"
                          :options="[
                            { value: null, label: 'Auto-detect (latest client cert)' },
                            ...availableCerts.map(c => ({ value: c.id, label: `${c.common_name} (${c.certificate_type})` })),
                          ]"
                          placeholder="Auto-detect"
                        />
                      </div>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Assign a specific client certificate for mobile profile generation.</p>
                    </div>
                  </div>

                  <!-- PAGE 3: Networks -->
                  <div v-show="page === 2" class="space-y-4">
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

                    <p v-if="!isRoutingLike && !isOverlayClient" class="text-[11.5px] text-[var(--fg-4)] py-2">No network options for this configuration.</p>
                  </div>

                  <!-- Error Message (always visible) -->
                  <div v-if="formError" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4 mt-4">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400 flex-shrink-0" />
                      <p class="ml-3 text-sm text-error-700 dark:text-error-400">{{ formError }}</p>
                    </div>
                  </div>
                </div>

                <!-- Action Buttons -->
                <div class="px-6 py-4 border-t border-border flex items-center justify-between gap-3">
                  <span class="text-[11.5px] font-mono text-[var(--fg-4)]">step {{ page + 1 }} of 3</span>
                  <div class="flex gap-3">
                    <button v-if="page === 0" type="button" @click="handleClose" class="btn btn-ghost btn-sm">Cancel</button>
                    <button v-else type="button" @click="page--" class="btn btn-ghost btn-sm">Back</button>
                    <button
                      v-if="page < 2"
                      type="button"
                      @click="page++"
                      class="btn btn-primary btn-sm"
                    >
                      Continue
                    </button>
                    <button
                      v-else
                      type="submit"
                      :disabled="saving"
                      class="btn btn-primary btn-sm"
                      :style="saving ? 'opacity:.5;cursor:not-allowed' : ''"
                    >
                      <ArrowPathIcon v-if="saving" class="h-4 w-4 mr-2 animate-spin" />
                      {{ saving ? 'Saving...' : 'Save Changes' }}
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
import { ref, computed, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import { XMarkIcon, ExclamationCircleIcon, ArrowPathIcon } from '@heroicons/vue/24/outline'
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
// Multi-page layout: 0 = Basic & Identity, 1 = Certificate, 2 = Networks.
const page = ref(0)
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
    page.value = 0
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

<style scoped>
.tabs2 { display: inline-flex; gap: 4px; padding: 4px; border: 1px solid var(--line-2); border-radius: 12px; background: var(--surface-2); margin-bottom: 18px; flex-wrap: wrap; }
.tabs2 button { font-family: var(--sans); font-size: 13px; font-weight: 600; color: var(--fg-3); background: transparent; border: 0; border-radius: 9px; padding: 8px 16px; cursor: pointer; transition: .2s; }
.tabs2 button:hover { color: var(--fg); }
.tabs2 button.active { color: #04231d; background: var(--teal); }
</style>
