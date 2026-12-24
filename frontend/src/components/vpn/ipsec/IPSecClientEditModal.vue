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
                      <div v-if="identityChanged" class="fhint" style="color:var(--warn-fg)" data-testid="identity-hint">
                        {{ originalData.remote_cert_id ? 'A new identity gets a new certificate. ' : '' }}The client needs a fresh profile; the old one stops working.
                      </div>
                    </div>

                    <!-- Access expiry -->
                    <div>
                      <label class="flabel" for="ipsec-access-until">Access until</label>
                      <div class="flex items-center" style="gap:8px">
                        <input
                          id="ipsec-access-until"
                          v-model="formData.expires_local"
                          type="datetime-local"
                          class="inp mono"
                        />
                        <button
                          v-if="formData.expires_local"
                          type="button"
                          class="btn btn-ghost"
                          @click="formData.expires_local = ''"
                        >
                          No expiry
                        </button>
                      </div>
                      <div class="fhint">{{ accessExpired ? 'The access has expired. Set a later time to let the client in again.' : 'Leave empty for permanent access.' }}</div>
                    </div>
                  </div>

                  <!-- PAGE 2: Certificate -->
                  <div v-show="page === 1" class="space-y-4">
                    <!-- Client Certificate -->
                    <div>
                      <label class="flabel">Client Certificate</label>
                      <AppListbox
                        v-model="formData.remote_cert_id"
                        :options="availableCerts.map(c => ({ value: c.id, label: certificateLabel(c) }))"
                        placeholder="No certificate assigned"
                      />
                      <div class="fhint">The certificate this client signs in with. With another one the client needs a fresh profile.</div>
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
                      :disabled="saving || !originalData"
                      :class="saving || !originalData ? 'btn-disabled' : ''"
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
  getIPSecConnection,
  getIPSecInterface,
  addIPSecNetworks,
  listIPSecBypassNetworks,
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
  expires_local: '',
  peer_networks_string: '',
  server_networks_string: '',
  bypass_networks_string: '',
  excluded_networks_string: '',
})

const identityChanged = computed(() =>
  !!originalData.value?.remote_id && formData.value.remote_id.trim() !== originalData.value.remote_id)
const accessExpired = computed(() =>
  !!formData.value.expires_local && new Date(formData.value.expires_local) <= new Date())

// The value a datetime-local input takes: local time without a zone.
function toLocalInput(iso) {
  if (!iso) return ''
  const d = new Date(iso)
  return new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 16)
}

function certificateLabel(cert) {
  return `${cert.common_name} (valid until ${new Date(cert.expires_at).toLocaleDateString()})`
}

watch(() => props.open, async (isOpen) => {
  if (isOpen && props.client) {
    page.value = 0
    loading.value = true
    formError.value = ''
    originalData.value = null
    try {
      // The client object may come from the unified API (missing IPSec-specific fields
      // like remote_id, remote_address, remote_cert_id, device_type).
      // Hydrate by fetching the full connection from the IPSec-specific API.
      let fullClient = props.client
      if (!('expires_at' in props.client) && props.client.id) {
        fullClient = await getIPSecConnection(props.client.id)
      }

      ppkConnectionId.value = fullClient.id || null
      loadPPKMode(fullClient.interface_id)

      formData.value = {
        connection_name: fullClient.connection_name || fullClient.name || '',
        device_type: fullClient.device_type || fullClient.peer_type || fullClient.client_type || 'mobile',
        remote_address: fullClient.remote_address || '%any',
        remote_id: fullClient.remote_id || '',
        remote_cert_id: fullClient.remote_cert_id || null,
        expires_local: toLocalInput(fullClient.expires_at),
        peer_networks_string: Array.isArray(fullClient.peer_networks) ? fullClient.peer_networks.join(',') : '',
        server_networks_string: Array.isArray(fullClient.server_networks) ? fullClient.server_networks.join(',') : '',
        bypass_networks_string: '',
        excluded_networks_string: '',
      }

      // Bypass and excluded networks. If they cannot be read, the dialog must
      // not show an empty list: saving it would remove what is stored.
      const [bypassResp, excludedResp] = await Promise.all([
        listIPSecBypassNetworks(fullClient.id, 'bypass'),
        listIPSecBypassNetworks(fullClient.id, 'excluded'),
      ])
      formData.value.bypass_networks_string = (bypassResp?.networks || [])
        .map(n => n.network).join(', ')
      formData.value.excluded_networks_string = (excludedResp?.networks || [])
        .map(n => n.network).join(', ')

      originalData.value = { ...formData.value }

      // Load available certificates
      await fetchAvailableCerts(fullClient)
    } catch (err) {
      console.error('Failed to load client data:', err)
      originalData.value = null
      formError.value = `Failed to load client data: ${err.message || err}`
    } finally {
      loading.value = false
    }
  }
}, { immediate: true })

// The certificates this client can sign in with: valid client certificates of
// the interface's CA.
async function fetchAvailableCerts(client) {
  availableCerts.value = []
  if (!client.interface_id) return
  try {
    const iface = await getIPSecInterface(client.interface_id)
    if (!iface?.ca_id) return
    const response = await getIPSecCertificates(iface.ca_id, { limit: 1000 })
    availableCerts.value = (response?.certificates || []).filter(cert =>
      cert.certificate_type === 'client' && !cert.revoked_at &&
      (new Date(cert.expires_at) > new Date() || cert.id === client.remote_cert_id))
  } catch (error) {
    console.warn('Failed to fetch certificates:', error)
  }
}

function handleClose() {
  formError.value = ''
  emit('close')
}

// Bring the stored bypass or excluded networks in line with the wanted list.
// Entries have no key the client knows, so changes are deletes and adds.
// Returns what could not be saved.
async function syncIPSecNetworkType(connectionId, networkType, desiredString) {
  const desired = new Set((desiredString || '').split(',').map(s => s.trim()).filter(Boolean))
  const current = (await listIPSecBypassNetworks(connectionId, networkType))?.networks || []
  const failed = []
  for (const entry of current) {
    if (desired.has(entry.network)) continue
    try {
      await deleteIPSecBypassNetwork(connectionId, entry.id)
    } catch (e) {
      console.error(`Failed to delete ${networkType} network ${entry.network}:`, e)
      failed.push(`${entry.network} (${e.message || 'not removed'})`)
    }
  }
  const stored = new Set(current.map(e => e.network))
  return failed.concat(await addIPSecNetworks(connectionId, [...desired].filter(n => !stored.has(n)), networkType))
}

async function handleSubmit() {
  // Without the stored values nothing says what the user changed.
  if (!props.client || !originalData.value) return
  saving.value = true
  formError.value = ''
  try {
    const payload = {}
    const orig = originalData.value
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
    if (formData.value.expires_local !== orig.expires_local) {
      if (formData.value.expires_local) {
        payload.expires_at = new Date(formData.value.expires_local).toISOString()
      } else {
        payload.clear_expiry = true
      }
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
      const result = await updateIPSecConnection(props.client.id, payload)
      if (result?.warning) {
        showToast(`Client "${formData.value.connection_name}" updated, but: ${result.warning}`, 'warning', 10000)
      } else if (payload.remote_id !== undefined || payload.remote_cert_id !== undefined) {
        showToast(`Client "${formData.value.connection_name}" updated. It needs a fresh profile.`, 'success')
      } else {
        showToast(`Client "${formData.value.connection_name}" updated`, 'success')
      }
    }

    // Sync bypass + excluded networks if changed.
    const failed = []
    if (formData.value.bypass_networks_string !== orig.bypass_networks_string) {
      failed.push(...await syncIPSecNetworkType(props.client.id, 'bypass', formData.value.bypass_networks_string))
    }
    if (formData.value.excluded_networks_string !== orig.excluded_networks_string) {
      failed.push(...await syncIPSecNetworkType(props.client.id, 'excluded', formData.value.excluded_networks_string))
    }
    if (failed.length > 0) {
      // Keep the dialog open; what was saved is the new starting point.
      originalData.value = { ...formData.value, bypass_networks_string: null, excluded_networks_string: null }
      throw new Error(`Not all networks were saved: ${failed.join(', ')}`)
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
