<template>
  <TransitionRoot as="template" :show="open">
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
        <div class="scrim" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-start justify-center p-4 sm:p-6">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="dlg">
              <!-- Header -->
              <div class="dh">
                <span class="gi">
                  <StrongSwanIcon />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> EDIT IPSEC INTERFACE <span class="br">]</span></span>
                  <DialogTitle as="h2" class="dh-title">Edit IPSec Interface</DialogTitle>
                  <p class="dh-sub">{{ interfaceData?.interface_name }}</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon />
                </button>
              </div>

              <!-- Interface info banner -->
              <div class="banner">
                <span class="bspan">Agent <b>{{ interfaceData?.agent_id }}</b></span>
                <span class="bspan">Type <b>{{ getTypeDisplayName(interfaceData?.interface_type) }}</b></span>
                <span class="bspan">IKE <b>v{{ interfaceData?.ike_version || 2 }}</b></span>
                <span class="bspan">Auth <b>{{ getAuthDisplayName(interfaceData?.auth_method) }}</b></span>
              </div>

              <div class="dlg-grid">
                <div class="form-pane">
                  <!-- Page tabs -->
                  <div class="tabs2">
                    <button
                      v-for="tab in tabs"
                      :key="tab.id"
                      type="button"
                      :class="{ active: activeTab === tab.id }"
                      @click="activeTab = tab.id"
                    >
                      {{ tab.name }}
                      <span v-if="tab.id === 'identity' && identityChanged" class="tdot"></span>
                    </button>
                  </div>

                  <!-- TAB: IDENTITY & NETWORK -->
                  <div v-show="activeTab === 'identity'" class="pane on">
                    <!-- Identity warning -->
                    <div class="infobox warn">
                      <span class="ii"><ExclamationTriangleIcon /></span>
                      <p><b>Critical:</b> Identities differentiate IPSec connections. Changing them restarts the interface.</p>
                    </div>

                    <div class="subh"><FingerPrintIcon /> IKE Identities</div>
                    <div class="f2">
                      <div class="nf" style="margin:0">
                        <label class="flabel">Local Identity <span class="req">*</span> <span class="kd">Key</span></label>
                        <input
                          v-model="formData.local_id"
                          type="text"
                          :class="['inp mono', identityChanged ? 'changed' : '']"
                          placeholder="user@provider.com"
                        />
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">
                          Remote Identity
                          <span v-if="requiresRemoteId" class="req">*</span>
                          <span class="kd">Key</span>
                        </label>
                        <input
                          v-model="formData.remote_id"
                          type="text"
                          :class="['inp mono', identityChanged ? 'changed' : '']"
                          :placeholder="requiresRemoteId ? 'vpn.provider.com (REQUIRED)' : '%any'"
                        />
                      </div>
                    </div>

                    <div v-if="identityChanged" class="infobox" style="margin-top:16px">
                      <span class="ii"><InformationCircleIcon /></span>
                      <p>Identity changed — interface will be restarted on save.</p>
                    </div>

                    <div class="subh mt"><GlobeAltIcon /> Network</div>
                    <div class="f2">
                      <div class="nf">
                        <label class="flabel">Remote Server Address <span class="req">*</span></label>
                        <input
                          v-model="formData.remote_addrs"
                          type="text"
                          class="inp mono"
                          placeholder="vpn.provider.com"
                        />
                        <div class="fhint">VPN server hostname or IP address</div>
                      </div>
                      <div class="nf">
                        <label class="flabel">Local Address (CIDR)</label>
                        <input
                          v-model="formData.address"
                          type="text"
                          class="inp mono"
                          placeholder="10.100.125.254/24"
                        />
                      </div>
                      <div class="nf">
                        <label class="flabel">Listen Port</label>
                        <NumberInput
                          v-model="formData.listen_port"
                          :min="1"
                          :max="65535"
                          placeholder="500"
                          :error="!!portError"
                          input-class="mono"
                          @change="checkPortConflict"
                        />
                        <div v-if="portError" class="fhint err-text">{{ portError }}</div>
                      </div>
                      <div class="nf">
                        <label class="flabel">Virtual IP Pool (IPv4)</label>
                        <input
                          v-model="formData.virtual_ip_pool"
                          type="text"
                          placeholder="10.100.125.0/24"
                          @blur="checkNetworkConflict"
                          :class="['inp mono', networkError ? 'bad' : '']"
                        />
                        <div v-if="networkError" class="fhint err-text">{{ networkError }}</div>
                      </div>
                      <div class="nf">
                        <label class="flabel">Virtual IP Pool (IPv6)</label>
                        <input
                          v-model="formData.virtual_ip_pool_ipv6"
                          type="text"
                          placeholder="fd0a:647e::/112"
                          @blur="checkNetworkConflict"
                          class="inp mono"
                        />
                        <div class="fhint">IPv6 pool for dual-stack (optional)</div>
                      </div>
                      <div class="nf">
                        <label class="flabel">Local Traffic Selectors</label>
                        <input
                          v-model="formData.local_ts"
                          type="text"
                          placeholder="0.0.0.0/0, ::/0"
                          class="inp mono"
                        />
                        <div class="fhint">Comma-separated CIDR ranges</div>
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">Remote Traffic Selectors</label>
                        <input
                          v-model="formData.remote_ts"
                          type="text"
                          placeholder="dynamic"
                          class="inp mono"
                        />
                        <div class="fhint">Client-side selectors (dynamic = pool)</div>
                      </div>
                    </div>
                  </div>

                  <!-- TAB: SECURITY -->
                  <div v-show="activeTab === 'security'" class="pane on">
                    <div class="subh"><LockClosedIcon /> Cryptographic Proposals</div>
                    <div class="f2">
                      <div class="nf" style="margin:0">
                        <label class="flabel">IKE Proposals</label>
                        <input
                          v-model="formData.ike_proposals_string"
                          type="text"
                          class="inp mono"
                          placeholder="aes256-sha256-modp2048"
                        />
                        <div class="fhint">Phase 1 encryption</div>
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">ESP Proposals</label>
                        <input
                          v-model="formData.esp_proposals_string"
                          type="text"
                          class="inp mono"
                          placeholder="aes256-sha256"
                        />
                        <div class="fhint">Phase 2 encryption</div>
                      </div>
                    </div>

                    <div class="subh mt"><SignalIcon /> SA Lifetimes</div>
                    <div class="f2">
                      <div class="nf" style="margin:0">
                        <label class="flabel">IKE Lifetime</label>
                        <input
                          v-model="formData.ike_lifetime"
                          type="text"
                          class="inp mono"
                          placeholder="4h"
                        />
                        <div class="fhint">Phase 1 SA rekey interval (e.g. 4h, 28800s)</div>
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">ESP Lifetime</label>
                        <input
                          v-model="formData.esp_lifetime"
                          type="text"
                          class="inp mono"
                          placeholder="1h"
                        />
                        <div class="fhint">Phase 2 SA rekey interval (e.g. 1h, 3600s)</div>
                      </div>
                    </div>

                    <div class="subh mt"><SignalIcon /> Dead Peer Detection</div>
                    <div class="f2">
                      <div class="nf" style="margin:0">
                        <label class="flabel">DPD Delay</label>
                        <input
                          v-model="formData.dpd_delay"
                          type="text"
                          class="inp mono"
                          placeholder="30s"
                        />
                        <div class="fhint">Interval between keepalives</div>
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">DPD Timeout</label>
                        <input
                          v-model="formData.dpd_timeout"
                          type="text"
                          class="inp mono"
                          placeholder="150s"
                        />
                        <div class="fhint">Time before peer is considered dead</div>
                      </div>
                    </div>

                    <div class="subh mt"><ShieldCheckIcon /> Post-Quantum Key (PPK)</div>
                    <div class="nf" style="margin:0">
                      <label class="flabel">PPK Mode <span class="kd">RFC 8784</span></label>
                      <AppListbox
                        v-model="ppkMode"
                        :options="ppkModeOptions"
                        :disabled="ppkLoading || ppkUnavailable"
                        data-testid="ppk-mode"
                      />
                      <div class="fhint">
                        Each client gets its own key, mixed into the key exchange so recorded traffic stays
                        protected even if the classical exchange is broken later.
                        <template v-if="ppkStatus">
                          {{ ppkStatus.clients_with_ppk }} of {{ ppkStatus.clients_total }} clients have a key.
                        </template>
                      </div>
                    </div>
                    <div v-if="ppkMode === 'required'" class="infobox warn" style="margin-top:12px">
                      <span class="ii"><ExclamationTriangleIcon /></span>
                      <p>
                        <b>Required</b> refuses every certificate client that does not use its key: Windows IKEv2
                        with a certificate, the native iOS/macOS profile, privycs-connect and app versions without
                        PPK support. Clients need a fresh profile first. EAP (username/password) logins cannot use
                        a PPK and stay classical.
                      </p>
                    </div>
                    <div v-else-if="ppkMode === 'optional' && ppkOriginal === 'off'" class="infobox" style="margin-top:12px">
                      <span class="ii"><InformationCircleIcon /></span>
                      <p>Clients use their key after downloading a fresh profile. Clients without one keep connecting.</p>
                    </div>
                  </div>

                  <!-- TAB: OPTIONS -->
                  <div v-show="activeTab === 'options'" class="pane on">
                    <div class="subh"><GlobeAltIcon /> DNS Configuration</div>
                    <div class="nf">
                      <label class="flabel">Push DNS Servers</label>
                      <input
                        v-model="formData.push_dns_string"
                        type="text"
                        class="inp mono"
                        placeholder="1.1.1.1, 8.8.8.8"
                      />
                      <div class="fhint">Comma-separated DNS servers pushed to clients</div>
                    </div>

                    <div class="subh mt"><Cog6ToothIcon /> IKE Options</div>
                    <div class="toggles col">
                      <div class="tgrow">
                        <span class="tg" :class="{ on: formData.mobike }" role="switch" :aria-checked="formData.mobike" @click="formData.mobike = !formData.mobike"></span>
                        <span class="tgl">MOBIKE <small>(IKEv2 Mobility and Multihoming)</small></span>
                      </div>
                      <div class="tgrow">
                        <span class="tg" :class="{ on: formData.encap }" role="switch" :aria-checked="formData.encap" @click="formData.encap = !formData.encap"></span>
                        <span class="tgl">Force UDP encapsulation <small>(NAT-T even without NAT)</small></span>
                      </div>
                    </div>

                    <div class="subh mt"><Cog6ToothIcon /> Startup Behavior</div>
                    <div class="ftcard" :class="{ on: formData.autostart }">
                      <span class="tg" :class="{ on: formData.autostart }" role="switch" :aria-checked="formData.autostart" @click="formData.autostart = !formData.autostart"></span>
                      <div class="ftb">
                        <b>Autostart on boot</b>
                        <p>Automatically initiate connection when system starts.</p>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="foot">
                <div class="left">
                  <p v-if="submitError" class="ferr">{{ submitError }}</p>
                  <span v-else-if="identityChanged" class="fwarn"><ExclamationTriangleIcon /> Will restart interface</span>
                  <span v-else><span class="teal">&#9679;</span> {{ interfaceData?.interface_name || 'interface' }}</span>
                </div>
                <div class="btns">
                  <button v-if="currentTabIndex === 0" type="button" class="btn btn-ghost" :disabled="saving" @click="$emit('close')">Cancel</button>
                  <button v-else type="button" class="btn btn-ghost" :disabled="saving" @click="goToPreviousTab"><ChevronLeftIcon /> Back</button>
                  <button v-if="currentTabIndex < tabs.length - 1" type="button" class="btn btn-primary" @click="goToNextTab">Continue <ChevronRightIcon /></button>
                  <button
                    v-else
                    type="button"
                    class="btn btn-primary"
                    :disabled="saving || !formData.local_id || (requiresRemoteId && !formData.remote_id)"
                    @click="handleSubmit"
                  >
                    <svg v-if="saving" class="animate-spin" style="width:16px;height:16px" fill="none" viewBox="0 0 24 24">
                      <circle style="opacity:.25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                      <path style="opacity:.75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
                    </svg>
                    <CheckIcon v-else />
                    {{ saving ? savingStatus || 'Saving...' : (identityChanged ? 'Save & Restart' : 'Save Changes') }}
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, reactive, computed, watch } from 'vue'
import { findPortConflict, isSameInterface } from '@/utils/interfaceConflicts'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  XMarkIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon,
  FingerPrintIcon,
  GlobeAltIcon,
  LockClosedIcon,
  SignalIcon,
  Cog6ToothIcon,
  CheckIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ShieldCheckIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import { updateIPSecInterface, getIPSecInterfacePPK, setIPSecInterfacePPK } from '@/services/ipsecApi'
import { useToast } from '@/composables/useToast'
import { cidrOverlap } from '@/composables/useInterfaceValidation.js'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  interfaceData: {
    type: Object,
    default: null
  },
  // Cross-protocol existing interfaces (WG + OpenVPN + IPSec). Used for
  // port and CIDR overlap detection — backend rejects with 409/400 but
  // we surface the conflict inline before submit.
  existingInterfaces: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close', 'saved'])

const toast = useToast()
const saving = ref(false)
const savingStatus = ref('')
const activeTab = ref('identity')

// Inline submit error (from backend or pre-submit validation).
const submitError = ref('')
const portError = ref('')
const networkError = ref('')

// Cross-protocol port conflict check (excluding self, same agent only).
const checkPortConflict = () => {
  portError.value = ''
  const port = parseInt(formData.listen_port)
  if (!port || port < 1) return
  const agentId = props.interfaceData?.agent_id
  const conflict = findPortConflict(props.existingInterfaces, {
    port, agentId, protocol: 'ipsec', id: props.interfaceData?.id,
  })
  if (conflict) {
    portError.value = `Port ${port} is already in use by "${conflict.interface_name}" (${conflict.protocol || 'unknown'}) on the same agent.`
  }
}

// Cross-protocol CIDR overlap check (virtual_ip_pool + address).
const checkNetworkConflict = () => {
  networkError.value = ''
  const checkSubnets = [formData.virtual_ip_pool, formData.virtual_ip_pool_ipv6, formData.address].filter(Boolean)
  if (checkSubnets.length === 0) return
  const agentId = props.interfaceData?.agent_id
  const selfId = props.interfaceData?.id
  for (const iface of props.existingInterfaces) {
    if (isSameInterface(iface, 'ipsec', selfId)) continue
    if (agentId && iface.agent_id !== agentId) continue
    const candidates = []
    if (Array.isArray(iface.address)) candidates.push(...iface.address)
    if (iface.server_network) candidates.push(iface.server_network)
    if (iface.virtual_ip_pool) candidates.push(iface.virtual_ip_pool)
    if (iface.virtual_ip_pool_ipv6) candidates.push(iface.virtual_ip_pool_ipv6)
    for (const ours of checkSubnets) {
      for (const c of candidates) {
        if (c && cidrOverlap(ours, c)) {
          networkError.value = `Network ${ours} overlaps with "${iface.interface_name}" (${iface.protocol || 'unknown'}) using ${c}.`
          return
        }
      }
    }
  }
}

// Post-quantum PPK mode (separate endpoint; saved together with the form).
const ppkModeOptions = [
  { value: 'off', label: 'Off' },
  { value: 'optional', label: 'Optional (clients without a key still connect)' },
  { value: 'required', label: 'Required (clients without a key are refused)' }
]
const ppkMode = ref('off')
const ppkOriginal = ref('off')
const ppkStatus = ref(null)
const ppkLoading = ref(false)
const ppkUnavailable = ref(false)

async function loadPPK(id) {
  ppkStatus.value = null
  ppkUnavailable.value = false
  if (!id) return
  ppkLoading.value = true
  try {
    const status = await getIPSecInterfacePPK(id)
    ppkStatus.value = status
    ppkMode.value = status?.mode || 'off'
    ppkOriginal.value = ppkMode.value
  } catch (error) {
    console.error('Failed to load PPK mode:', error)
    ppkUnavailable.value = true
  } finally {
    ppkLoading.value = false
  }
}

// Applies a changed PPK mode. Returns a warning text when the mode was stored
// but could not be applied to the running interface yet.
async function savePPKMode() {
  if (ppkUnavailable.value || ppkMode.value === ppkOriginal.value) return ''
  const result = await setIPSecInterfacePPK(props.interfaceData.id, ppkMode.value)
  ppkOriginal.value = ppkMode.value
  return result?.apply_error ? `PPK mode saved but not applied yet: ${result.apply_error}` : ''
}

// Tab definitions
const tabs = [
  { id: 'identity', name: 'Identity & Network' },
  { id: 'security', name: 'Security' },
  { id: 'options', name: 'Options' }
]

// Tab navigation
const currentTabIndex = computed(() => tabs.findIndex(t => t.id === activeTab.value))

const goToNextTab = () => {
  const nextIndex = currentTabIndex.value + 1
  if (nextIndex < tabs.length) {
    activeTab.value = tabs[nextIndex].id
  }
}

const goToPreviousTab = () => {
  const prevIndex = currentTabIndex.value - 1
  if (prevIndex >= 0) {
    activeTab.value = tabs[prevIndex].id
  }
}

// Store original identity values to detect changes
const originalIdentity = reactive({
  local_id: '',
  remote_id: ''
})

const formData = reactive({
  address: '',
  remote_addrs: '',
  listen_port: 500,
  local_id: '',
  remote_id: '',
  virtual_ip_pool: '',
  virtual_ip_pool_ipv6: '',
  local_ts: '',
  remote_ts: '',
  push_dns_string: '',
  ike_proposals_string: '',
  esp_proposals_string: '',
  ike_lifetime: '',
  esp_lifetime: '',
  dpd_delay: '',
  dpd_timeout: '',
  mobike: true,
  encap: false,
  autostart: false
})

// Check if identity fields have changed (requires interface restart)
const identityChanged = computed(() => {
  return formData.local_id !== originalIdentity.local_id ||
         formData.remote_id !== originalIdentity.remote_id
})

// Check if remote_id is required based on interface type
const requiresRemoteId = computed(() => {
  const interfaceType = props.interfaceData?.interface_type
  return interfaceType === 'overlay_providers' || interfaceType === 'site_to_site'
})

// Watch for interface data changes to populate form
watch(() => props.interfaceData, (data) => {
  // Clear stale inline errors whenever the edited interface swaps.
  submitError.value = ''
  portError.value = ''
  networkError.value = ''
  if (data) {
    formData.address = data.address || ''
    // remote_addrs comes as array from API, convert to string for editing
    formData.remote_addrs = Array.isArray(data.remote_addrs) ? data.remote_addrs.join(', ') : (data.remote_addrs || '')
    formData.listen_port = data.listen_port || 500
    formData.local_id = data.local_id || ''
    formData.remote_id = data.remote_id || ''
    formData.virtual_ip_pool = data.virtual_ip_pool || ''
    formData.virtual_ip_pool_ipv6 = data.virtual_ip_pool_ipv6 || ''
    formData.local_ts = Array.isArray(data.local_ts) ? data.local_ts.join(', ') : (data.local_ts || '')
    formData.remote_ts = Array.isArray(data.remote_ts) ? data.remote_ts.join(', ') : (data.remote_ts || '')
    formData.push_dns_string = Array.isArray(data.push_dns) ? data.push_dns.join(', ') : ''
    formData.ike_proposals_string = Array.isArray(data.ike_proposals) ? data.ike_proposals.join(', ') : ''
    formData.esp_proposals_string = Array.isArray(data.esp_proposals) ? data.esp_proposals.join(', ') : ''
    formData.ike_lifetime = data.ike_lifetime || ''
    formData.esp_lifetime = data.esp_lifetime || ''
    formData.dpd_delay = data.dpd_delay || ''
    formData.dpd_timeout = data.dpd_timeout || ''
    formData.mobike = data.mobike ?? true
    formData.encap = data.encap ?? false
    formData.autostart = data.autostart || false

    // Store original identity values
    originalIdentity.local_id = data.local_id || ''
    originalIdentity.remote_id = data.remote_id || ''
    loadPPK(data.id)
  }
}, { immediate: true })

// Reset tab when modal opens
watch(() => props.open, (isOpen) => {
  if (isOpen) {
    activeTab.value = 'identity'
  }
})

function getTypeDisplayName(type) {
  const names = {
    roadwarrior: 'Road Warrior',
    site_to_site: 'Site-to-Site',
    'site-to-site': 'Site-to-Site',
    overlay_exit: 'Overlay Exit',
    overlay_providers: 'Overlay Provider',
    overlay_clients: 'Overlay Client'
  }
  return names[type] || type
}

function getAuthDisplayName(method) {
  const names = {
    psk: 'PSK',
    pubkey: 'Certificate',
    'eap-mschapv2': 'EAP-MSCHAPv2',
    'eap-tls': 'EAP-TLS',
    'eap-radius': 'EAP-RADIUS'
  }
  return names[method] || method
}

async function handleSubmit() {
  submitError.value = ''
  if (!props.interfaceData?.id) {
    submitError.value = 'No interface selected'
    return
  }

  if (!formData.local_id) {
    submitError.value = 'Local Identity is required'
    activeTab.value = 'identity'
    return
  }

  if (requiresRemoteId.value && !formData.remote_id) {
    submitError.value = 'Remote Identity is required for this interface type'
    activeTab.value = 'identity'
    return
  }

  // Pre-submit cross-protocol port/CIDR overlap checks. Backend will
  // reject these too, but inline surfacing is cleaner UX.
  checkPortConflict()
  checkNetworkConflict()
  if (portError.value || networkError.value) {
    submitError.value = 'Please resolve the conflicts above before saving.'
    activeTab.value = 'identity'
    return
  }

  saving.value = true
  savingStatus.value = ''

  try {
    const updateData = {
      address: formData.address || null,
      listen_port: formData.listen_port,
      local_id: formData.local_id || null,
      remote_id: formData.remote_id || null,
      virtual_ip_pool: formData.virtual_ip_pool || null,
      virtual_ip_pool_ipv6: formData.virtual_ip_pool_ipv6 || null,
      ike_lifetime: formData.ike_lifetime || null,
      esp_lifetime: formData.esp_lifetime || null,
      dpd_delay: formData.dpd_delay || null,
      dpd_timeout: formData.dpd_timeout || null,
      mobike: formData.mobike,
      encap: formData.encap,
      autostart: formData.autostart
    }

    // Convert remote_addrs string to array
    if (formData.remote_addrs) {
      updateData.remote_addrs = formData.remote_addrs.split(',').map(s => s.trim()).filter(Boolean)
    }
    if (formData.push_dns_string) {
      updateData.push_dns = formData.push_dns_string.split(',').map(s => s.trim()).filter(Boolean)
    }
    if (formData.ike_proposals_string) {
      updateData.ike_proposals = formData.ike_proposals_string.split(',').map(s => s.trim()).filter(Boolean)
    }
    if (formData.esp_proposals_string) {
      updateData.esp_proposals = formData.esp_proposals_string.split(',').map(s => s.trim()).filter(Boolean)
    }
    if (formData.local_ts) {
      updateData.local_ts = formData.local_ts.split(',').map(s => s.trim()).filter(Boolean)
    }
    if (formData.remote_ts) {
      updateData.remote_ts = formData.remote_ts.split(',').map(s => s.trim()).filter(Boolean)
    }

    if (identityChanged.value) {
      updateData.restart_required = true
      updateData.identity_changed = true
      savingStatus.value = 'Restarting...'
    }

    await updateIPSecInterface(props.interfaceData.id, updateData)
    const ppkWarning = await savePPKMode()

    toast.success(identityChanged.value ? 'Interface updated and restarted' : 'Interface updated')
    if (ppkWarning) toast.warning(ppkWarning)
    emit('saved')
    emit('close')
  } catch (error) {
    console.error('Failed to update interface:', error)
    // Inline error rather than only a toast — backend 400/409 messages
    // are actionable and the user needs them next to the form.
    submitError.value = error?.message || 'Failed to save changes. Please check server logs.'
  } finally {
    saving.value = false
    savingStatus.value = ''
  }
}
</script>

<style scoped>
/* Console "expert" reskin. Most design tokens come from the global admin-kit
   theme; these three are not globally defined, so declared locally per spec. */
.dlg {
  --surface-3: rgba(127, 127, 127, .10);
  --ink-2: #0c1418;
  --teal-2: #19e0bd;
}

/* ===== SCRIM ===== */
.scrim { position: fixed; inset: 0; background: rgba(4, 8, 11, .7); backdrop-filter: blur(4px); }

/* ===== DIALOG ===== */
.dlg {
  position: relative;
  z-index: 1;
  width: 880px;
  max-width: 100%;
  border: 1px solid var(--line-2);
  border-radius: 22px;
  background: var(--card);
  box-shadow: 0 50px 120px -40px rgba(0, 0, 0, .9), 0 0 0 1px rgba(0, 205, 171, .05);
  overflow: hidden;
  display: flex;
  flex-direction: column;
  text-align: left;
}

/* ===== HEADER ===== */
.dh { display: flex; align-items: flex-start; gap: 16px; padding: 22px 32px; border-bottom: 1px solid var(--line); position: relative; }
.dh::before { content: ""; position: absolute; top: 0; left: 0; right: 0; height: 2px; background: linear-gradient(90deg, var(--teal), transparent 70%); opacity: .7; }
.dh .gi { width: 46px; height: 46px; border-radius: 13px; background: var(--teal); color: #04231d; display: flex; align-items: center; justify-content: center; flex: none; }
.dh .gi :deep(svg) { width: 28px; height: 28px; }
.dh .k { font-family: var(--mono); font-size: 11px; letter-spacing: .16em; text-transform: uppercase; color: var(--teal); display: block; margin-bottom: 6px; }
.dh .k .br { color: var(--fg-4); }
.dh-title { font-size: 20px; font-weight: 700; letter-spacing: -.015em; margin: 0; line-height: 1.2; color: var(--fg); }
.dh-sub { font-size: 13px; color: var(--fg-2); margin: 4px 0 0; }
.dh .x { position: absolute; top: 20px; right: 22px; width: 36px; height: 36px; border-radius: 10px; border: 1px solid var(--line-2); background: transparent; color: var(--fg-3); cursor: pointer; display: flex; align-items: center; justify-content: center; }
.dh .x:hover { border-color: var(--line-teal); color: var(--teal); }
.dh .x :deep(svg) { width: 17px; height: 17px; }

/* ===== INFO BANNER ===== */
.banner { display: flex; flex-wrap: wrap; gap: 8px 22px; padding: 12px 32px; border-bottom: 1px solid var(--line); background: var(--surface-2); }
.banner .bspan { font-family: var(--mono); font-size: 11px; color: var(--fg-3); }
.banner .bspan b { color: var(--fg); font-weight: 600; }

/* ===== PAGE TABS (pill segmented control, matches WG/OpenVPN expert) ===== */
.tabs2 { display: inline-flex; gap: 4px; padding: 4px; border: 1px solid var(--line-2); border-radius: 12px; background: var(--surface-2); margin-bottom: 22px; max-width: 100%; flex-wrap: wrap; }
.tabs2 button { display: inline-flex; align-items: center; gap: 7px; font-family: var(--sans); font-size: 13px; font-weight: 600; color: var(--fg-3); background: transparent; border: 0; border-radius: 9px; padding: 8px 16px; cursor: pointer; transition: .2s; white-space: nowrap; }
.tabs2 button:hover { color: var(--fg); }
.tabs2 button.active { color: var(--ink-2); background: var(--teal); }
.tabs2 button .tdot { width: 7px; height: 7px; border-radius: 50%; background: var(--warn-fg); flex: none; }

/* ===== GRID ===== */
.dlg-grid { display: grid; grid-template-columns: 1fr; }
.form-pane { padding: 26px 32px; min-width: 0; min-height: 360px; max-height: 70vh; overflow-y: auto; }
.pane.on { animation: fade .3s ease; }
@keyframes fade { from { opacity: .5; transform: translateY(6px); } to { opacity: 1; transform: none; } }

/* form */
.f2 { display: grid; grid-template-columns: 1fr 1fr; gap: 18px 22px; margin-bottom: 18px; }
.f3 { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 18px 22px; margin-bottom: 18px; }
.nf { margin-bottom: 18px; }
.flabel { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; font-size: 13px; font-weight: 600; color: var(--fg); margin-bottom: 8px; }
.flabel .req { color: #f05252; }
.flabel .kd { font-family: var(--mono); font-size: 10px; font-weight: 600; color: #f5b942; background: rgba(245, 158, 11, .14); border: 1px solid rgba(245, 158, 11, .3); border-radius: 6px; padding: 2px 7px; }
.fhint { font-family: var(--mono); font-size: 11px; color: var(--fg-4); margin-top: 7px; }
.fhint.teal { color: var(--teal); }
.fhint.err-text { color: var(--danger-fg); }
.fhint.warn-text { color: var(--warn-fg); }
.inp {
  width: 100%;
  font-family: var(--sans);
  font-size: 14px;
  color: var(--fg);
  background: var(--surface-2);
  border: 1px solid var(--line-2);
  border-radius: 11px;
  padding: 11px 14px;
  outline: none;
  transition: .2s;
}
.inp.mono { font-family: var(--mono); font-size: 13px; }
.inp::placeholder { color: var(--fg-4); }
.inp:focus { border-color: var(--teal); box-shadow: 0 0 0 3px rgba(0, 205, 171, .16); }
.inp.changed { border-color: var(--warn-fg); box-shadow: 0 0 0 3px rgba(245, 158, 11, .16); }
.inp.bad { border-color: var(--danger-fg); box-shadow: 0 0 0 3px rgba(240, 82, 82, .16); }

/* password field */
.pwrap { position: relative; }
.pwrap .eye { position: absolute; right: 12px; top: 50%; transform: translateY(-50%); width: 19px; height: 19px; color: var(--fg-3); cursor: pointer; }
.pwrap .eye :deep(svg) { width: 19px; height: 19px; }

/* sub headers */
.subh { display: flex; align-items: center; gap: 9px; font-size: 14px; font-weight: 700; margin: 6px 0 16px; color: var(--fg); }
.subh :deep(svg) { width: 18px; height: 18px; color: var(--teal); }
.subh.mt { margin-top: 26px; padding-top: 24px; border-top: 1px solid var(--line); }

/* info box */
.infobox { border: 1px solid var(--line-teal); border-radius: 13px; background: rgba(0, 205, 171, .05); padding: 13px 16px; margin-bottom: 20px; display: flex; gap: 11px; align-items: flex-start; }
.infobox .ii { width: 18px; height: 18px; color: var(--teal); flex: none; margin-top: 1px; }
.infobox .ii :deep(svg) { width: 18px; height: 18px; }
.infobox p { font-size: 13px; line-height: 1.5; color: var(--teal); margin: 0; }
.infobox p b { color: var(--fg); }
.infobox.warn { border-color: rgba(245, 158, 11, .3); background: rgba(245, 158, 11, .08); }
.infobox.warn .ii { color: var(--warn-fg); }
.infobox.warn p { color: var(--warn-fg); }
.infobox.warn p b { color: var(--fg); }

/* toggles */
.tgrow { display: flex; align-items: center; gap: 11px; }
.tgrow .tgl { font-size: 14px; font-weight: 600; color: var(--fg); }
.tgrow .tgl small { font-family: var(--mono); font-size: 11px; font-weight: 400; color: var(--fg-4); margin-left: 6px; }
.tg { width: 44px; height: 25px; border-radius: 9999px; background: var(--surface-3); position: relative; cursor: pointer; transition: .2s; border: 1px solid var(--line); flex: none; }
.tg.on { background: var(--teal); border-color: var(--teal); }
.tg::after { content: ""; position: absolute; top: 2px; left: 2px; width: 19px; height: 19px; border-radius: 50%; background: #fff; transition: .2s; box-shadow: 0 1px 3px rgba(0, 0, 0, .4); }
.tg.on::after { left: 21px; }
.toggles { display: flex; gap: 34px; align-items: center; margin-top: 8px; }
.toggles.col { flex-direction: column; align-items: flex-start; gap: 16px; }
.ftcard { display: flex; align-items: flex-start; gap: 14px; border: 1px solid var(--line); border-radius: 14px; background: var(--surface-2); padding: 15px 18px; margin-top: 8px; }
.ftcard.on { border-color: var(--line-teal); background: rgba(0, 205, 171, .05); }
.ftcard .ftb b { font-size: 14px; font-weight: 600; color: var(--fg); }
.ftcard .ftb p { font-size: 12px; color: var(--fg-3); margin: 5px 0 0; line-height: 1.5; }
.ftcard .ftb .ftwarn { color: var(--warn-fg); border: 1px solid rgba(245, 158, 11, .3); background: rgba(245, 158, 11, .08); border-radius: 8px; padding: 8px 10px; margin-top: 10px; }
.ftcard .ftb .ftwarn b { color: var(--warn-fg); }

/* footer */
.foot { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 16px 32px; border-top: 1px solid var(--line); background: var(--surface-2); }
.foot .left { font-family: var(--mono); font-size: 11.5px; color: var(--fg-4); min-width: 0; }
.foot .left .teal { color: var(--teal); }
.foot .left .ferr { color: var(--danger-fg); margin: 0; }
.foot .left .fwarn { display: inline-flex; align-items: center; gap: 6px; color: var(--warn-fg); }
.foot .left .fwarn :deep(svg) { width: 14px; height: 14px; }
.foot .btns { display: flex; gap: 12px; flex: none; }
.btn { display: inline-flex; align-items: center; gap: 8px; font-family: var(--sans); font-weight: 600; font-size: 14px; border: 0; cursor: pointer; border-radius: 11px; padding: 11px 22px; transition: .2s; }
.btn-ghost { background: transparent; color: var(--fg); border: 1px solid var(--line-2); }
.btn-ghost:hover { border-color: var(--line-teal); }
.btn-ghost:disabled { opacity: .5; cursor: not-allowed; }
.btn-primary { background: var(--teal); color: var(--ink-2); box-shadow: 0 10px 24px -10px rgba(0, 205, 171, .6); }
.btn-primary:hover { background: var(--teal-2); transform: translateY(-1px); }
.btn-primary:disabled { opacity: .45; cursor: not-allowed; box-shadow: none; transform: none; }
.btn :deep(svg) { width: 16px; height: 16px; }

@media (max-width: 620px) {
  .f2, .f3 { grid-template-columns: 1fr; }
}
</style>
