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
        <div class="fixed inset-0 bg-overlay transition-opacity" />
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
            <DialogPanel class="dlg dlg--lg">
              <!-- Header -->
              <div class="dlg-head">
                <span class="gi">
                  <StrongSwanIcon />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> EDIT IPSEC CONNECTION <span class="br">]</span></span>
                  <DialogTitle as="h3">Edit IPSec Client: {{ client?.connection_name }}</DialogTitle>
                  <p class="sub">Update identity, certificate and routing for this IPSec connection</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="handleClose">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <!-- Loading State -->
              <div v-if="loading" class="dlg-body" style="display:flex;align-items:center;justify-content:center;padding:48px 30px">
                <ArrowPathIcon class="h-8 w-8 animate-spin" style="color:var(--teal)" />
                <span class="ml-3" style="color:var(--fg-3)">Loading client data...</span>
              </div>

              <form v-else @submit.prevent="handleSubmit">
                <div class="dlg-body">
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Basic &amp; Identity</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Certificate</button>
                    <button type="button" :class="{ active: page === 2 }" @click="page = 2">Networks</button>
                  </div>

                  <!-- PAGE 1: Basic & Identity -->
                  <div v-show="page === 0" class="space-y-4">
                    <!-- Connection Name -->
                    <div>
                      <label class="flabel">Connection Name</label>
                      <input
                        v-model="formData.connection_name"
                        type="text"
                        placeholder="e.g., My-iPhone"
                        class="inp"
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
                      <label class="flabel">Remote Address</label>
                      <input
                        v-model="formData.remote_address"
                        type="text"
                        placeholder="%any (dynamic IP)"
                        class="inp mono"
                      />
                      <div class="fhint">Use %any for mobile clients with dynamic IPs.</div>
                    </div>

                    <!-- Remote ID (Client Identity) -->
                    <div>
                      <label class="flabel">Remote ID (Client Identity)</label>
                      <input
                        v-model="formData.remote_id"
                        type="text"
                        placeholder="e.g., client@vpn.example.com or CN from certificate"
                        class="inp mono"
                      />
                      <div class="fhint">The identity the client uses to authenticate (often the certificate CN).</div>
                    </div>
                  </div>

                  <!-- PAGE 2: Certificate -->
                  <div v-show="page === 1" class="space-y-4">
                    <!-- Client Certificate -->
                    <div>
                      <label class="flabel">Client Certificate</label>
                      <AppListbox
                        v-model="formData.remote_cert_id"
                        :options="[
                          { value: null, label: 'Auto-detect (latest client cert)' },
                          ...availableCerts.map(c => ({ value: c.id, label: `${c.common_name} (${c.certificate_type})` })),
                        ]"
                        placeholder="Auto-detect"
                      />
                      <div class="fhint">Assign a specific client certificate for mobile profile generation.</div>
                    </div>

                    <!-- Post-quantum PPK (only when the interface has PPKs on) -->
                    <div v-if="ppkMode && ppkMode !== 'off'" data-testid="ppk-section">
                      <label class="flabel">Post-Quantum Key (PPK)</label>
                      <button
                        type="button"
                        class="btn btn-ghost inline-flex items-center gap-2"
                        :disabled="ppkRotating"
                        data-testid="ppk-rotate"
                        @click="rotatePPK"
                      >
                        <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': ppkRotating }" />
                        Issue new key
                      </button>
                      <div class="fhint">
                        Replaces this client's key, e.g. after a lost device. The client needs a fresh profile
                        afterwards; until then it connects without the key ({{ ppkMode === 'required' ? 'refused, mode is required' : 'classical only' }}).
                      </div>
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

                    <p v-if="!isRoutingLike && !isOverlayClient" class="fhint" style="padding:8px 0">No network options for this configuration.</p>
                  </div>

                  <!-- Error Message (always visible) -->
                  <div
                    v-if="formError"
                    class="flex items-start gap-3 rounded-xl px-4 py-3"
                    style="background:rgba(238,66,61,.1);border:1px solid rgba(238,66,61,.3);margin-top:20px"
                    role="alert"
                  >
                    <ExclamationCircleIcon class="h-5 w-5 flex-none mt-0.5" style="color:var(--danger-fg)" />
                    <p style="color:var(--danger-fg);margin:0;font-size:13px">{{ formError }}</p>
                  </div>
                </div>

                <!-- Action Buttons -->
                <div class="dlg-foot">
                  <span class="foot-hint">step {{ page + 1 }} of 3</span>
                  <div class="foot-btns">
                    <button v-if="page === 0" type="button" class="btn btn-ghost" @click="handleClose">Cancel</button>
                    <button v-else type="button" class="btn btn-ghost" @click="page--">Back</button>
                    <button
                      v-if="page < 2"
                      type="button"
                      class="btn btn-primary"
                      @click="page++"
                    >
                      Continue
                    </button>
                    <button
                      v-else
                      type="submit"
                      class="btn btn-primary"
                      :disabled="saving"
                      :class="saving ? 'btn-disabled' : ''"
                    >
                      <ArrowPathIcon v-if="saving" class="h-4 w-4 animate-spin" />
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
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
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
  getIPSecInterfacePPK,
  rotateIPSecConnectionPPK,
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

// Post-quantum PPK of the client's interface; null = unknown / not shown.
const ppkMode = ref(null)
const ppkRotating = ref(false)
const ppkConnectionId = ref(null)

async function loadPPKMode(interfaceId) {
  ppkMode.value = null
  if (!interfaceId) return
  try {
    const status = await getIPSecInterfacePPK(interfaceId)
    ppkMode.value = status?.mode || 'off'
  } catch (e) {
    console.warn('Could not load PPK mode:', e)
  }
}

async function rotatePPK() {
  if (!ppkConnectionId.value) return
  ppkRotating.value = true
  try {
    const result = await rotateIPSecConnectionPPK(ppkConnectionId.value)
    if (result?.apply_error) {
      showToast(`New key stored but not applied yet: ${result.apply_error}`, 'warning')
    } else {
      showToast('New key issued. The client needs a fresh profile.', 'success')
    }
  } catch (e) {
    showToast(e?.message || 'Failed to issue a new key', 'error')
  } finally {
    ppkRotating.value = false
  }
}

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

      ppkConnectionId.value = fullClient.id || null
      loadPPKMode(fullClient.interface_id)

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
