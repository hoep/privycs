<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="closeModal">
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
                  <span class="k"><span class="br">[</span> IPSEC / IKEV2 · EXPERT MODE <span class="br">]</span></span>
                  <h2 class="dh-title">Create IPSec/IKEv2 Interface</h2>
                  <p class="dh-sub">Full strongSwan configuration in a single view.</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="closeModal">
                  <XMarkIcon />
                </button>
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
                    </button>
                  </div>

                  <!-- TAB: BASIC & IDENTITY -->
                  <div v-show="activeTab === 'basic'" class="pane on">
                    <div class="f2">
                      <div class="nf">
                        <label class="flabel">Agent <span class="req">*</span></label>
                        <ThemedSelect v-model="formData.agent_id" :options="agentOptions" placeholder="Select agent..." />
                      </div>
                      <div class="nf">
                        <label class="flabel">Interface Name <span class="req">*</span></label>
                        <input v-model="formData.interface_name" type="text" class="inp mono" placeholder="e.g., vpn-provider-us" />
                      </div>
                      <div class="nf">
                        <label class="flabel">Interface Type <span class="req">*</span></label>
                        <ThemedSelect v-model="formData.interface_type" :options="interfaceTypeOptions" placeholder="Select type..." />
                      </div>
                      <div class="nf">
                        <label class="flabel">IKE Version</label>
                        <ThemedSelect v-model="formData.ike_version" :options="ikeVersionOptions" placeholder="Select version..." />
                      </div>
                    </div>

                    <!-- Overlay Client Parent Selection -->
                    <div v-if="formData.interface_type === 'overlay_clients'" class="overlay-box">
                      <div class="ob-h"><GlobeAltIcon /> Parent Overlay Provider <span class="req">*</span></div>
                      <p class="ob-d">Select the overlay provider interface that will route traffic from this client.</p>

                      <div v-if="loadingOverlayProviders" class="fhint" style="display:flex;align-items:center;gap:8px;">
                        <svg class="animate-spin" style="width:16px;height:16px;color:var(--teal)" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                          <circle style="opacity:.25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path style="opacity:.75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
                        </svg>
                        Loading overlay providers...
                      </div>

                      <div v-else-if="overlayProviderInterfaces.length === 0" class="fhint err-text" style="display:flex;align-items:center;gap:7px;">
                        <ExclamationTriangleIcon style="width:15px;height:15px;" />
                        No overlay provider interfaces found. Create a WireGuard, OpenVPN, or IPSec overlay provider first.
                      </div>

                      <p v-if="!formData.overlay_provider_interface_id && overlayProviderInterfaces.length > 0 && !loadingOverlayProviders" class="fhint err-text">
                        Overlay clients must link to a provider interface.
                      </p>
                      <div v-if="overlayProviderInterfaces.length > 0 && !loadingOverlayProviders" class="ob-list">
                        <div
                          v-for="provider in overlayProviderInterfaces"
                          :key="`${provider.vpn_type}-${provider.id}`"
                          class="ob-item"
                          :class="{ sel: isSelectedOverlayParent(provider) }"
                          @click="selectOverlayParent(provider)"
                        >
                          <span class="ob-badge" :style="vpnTypeBadgeStyle(provider.vpn_type)">{{ getVpnTypeShort(provider.vpn_type) }}</span>
                          <div class="ob-meta">
                            <b>{{ provider.name || provider.interface_name }}</b>
                            <small>{{ provider.agent_id }} — {{ getVpnTypeName(provider.vpn_type) }}</small>
                          </div>
                          <CheckCircleIcon v-if="isSelectedOverlayParent(provider)" class="ob-check" />
                        </div>
                      </div>
                    </div>

                    <div class="subh mt"><FingerPrintIcon /> IKE Identities</div>
                    <div class="infobox">
                      <span class="ii"><InformationCircleIcon /></span>
                      <p>
                        <b>Local Identity</b> and <b>Remote Identity</b> are the key fields strongSwan uses to differentiate IPSec connections.
                        <span v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'"> Both are required for {{ formData.interface_type === 'overlay_providers' ? 'Overlay Provider' : 'Site-to-Site' }} connections.</span>
                      </p>
                    </div>

                    <div class="f2">
                      <div class="nf" style="margin:0">
                        <label class="flabel">Local Identity <span class="req">*</span> <span class="kd">Differentiator</span></label>
                        <input v-model="formData.local_id" type="text" class="inp mono" placeholder="user@provider.com" />
                        <div class="fhint">Must be unique per interface</div>
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">
                          Remote Identity
                          <span v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'" class="req">*</span>
                          <span v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'" class="kd">Differentiator</span>
                        </label>
                        <input v-model="formData.remote_id" type="text" class="inp mono" :placeholder="(formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site') ? 'vpn.provider.com (REQUIRED)' : 'Optional'" />
                        <div v-if="formData.interface_type === 'overlay_providers' || formData.interface_type === 'site_to_site'" class="fhint warn-text">Required for server verification</div>
                        <div v-else class="fhint">%any for Road Warrior</div>
                      </div>
                    </div>
                  </div>

                  <!-- TAB: NETWORK -->
                  <div v-show="activeTab === 'network'" class="pane on">
                    <div v-if="formData.interface_type === 'roadwarrior' || formData.interface_type === 'overlay_clients'" class="nf">
                      <label class="flabel">Server VPN Address</label>
                      <input v-model="formData.address" type="text" class="inp mono" placeholder="e.g., 10.100.125.254/24" />
                      <div class="fhint">Server's IP in CIDR. Defines gateway (10.100.125.254) and client pool (.0/24)</div>
                    </div>

                    <div v-if="formData.interface_type === 'roadwarrior' || formData.interface_type === 'overlay_clients'" class="f2">
                      <div class="nf">
                        <label class="flabel">IPv6 Virtual IP Pool</label>
                        <input v-model="formData.virtual_ip_pool_ipv6" type="text" class="inp mono" :placeholder="suggestedV6Pool || 'fd00::/112 (auto-derived)'" />
                        <div class="fhint">Clients lease a v6 address at connect. Blank = auto-derive from IPv4 pool.</div>
                      </div>
                      <div class="nf">
                        <label class="flabel">DNS Servers (pushed)</label>
                        <input v-model="formData.push_dns" type="text" class="inp mono" placeholder="10.100.10.150, 2001:db8::1" />
                        <div class="fhint">Comma-separated. Blank = agent default DNS.</div>
                      </div>
                    </div>

                    <div class="f2">
                      <div class="nf">
                        <label class="flabel">Local Addresses</label>
                        <input v-model="formData.local_addrs" type="text" class="inp mono" placeholder="%any (default)" />
                        <div class="fhint">Comma-separated IPs or %any</div>
                      </div>
                      <div class="nf">
                        <label class="flabel">Remote Addresses <span class="req">*</span></label>
                        <input v-model="formData.remote_addrs" type="text" class="inp mono" placeholder="vpn.provider.com" />
                        <div class="fhint">Gateway hostname or IP</div>
                      </div>
                      <div class="nf">
                        <label class="flabel">Local IKE Port</label>
                        <NumberInput v-model="formData.local_port" input-class="mono" placeholder="500" />
                      </div>
                      <div class="nf">
                        <label class="flabel">Remote IKE Port</label>
                        <NumberInput v-model="formData.remote_port" input-class="mono" placeholder="500" />
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">Local Traffic Selector</label>
                        <input v-model="formData.local_ts" type="text" class="inp mono" placeholder="0.0.0.0/0" />
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">Remote Traffic Selector</label>
                        <input v-model="formData.remote_ts" type="text" class="inp mono" placeholder="0.0.0.0/0" />
                      </div>
                    </div>

                    <div class="ftcard" :class="{ on: formData.encap }">
                      <span class="tg" :class="{ on: formData.encap }" role="switch" :aria-checked="formData.encap" @click="formData.encap = !formData.encap"></span>
                      <div class="ftb">
                        <b>Force UDP encapsulation (NAT-T)</b>
                        <p>Enable for networks with NAT devices between peers — forces UDP on port 4500.</p>
                      </div>
                    </div>
                  </div>

                  <!-- TAB: AUTHENTICATION -->
                  <div v-show="activeTab === 'auth'" class="pane on">
                    <div class="nf">
                      <label class="flabel">Authentication Method <span class="req">*</span></label>
                      <ThemedSelect v-model="formData.auth_method" :options="authMethodOptions" placeholder="Select method..." />
                    </div>

                    <div v-if="formData.auth_method === 'psk'" class="nf" style="margin:0">
                      <label class="flabel">Pre-Shared Key <span class="req">*</span></label>
                      <div class="pwrap">
                        <input v-model="formData.psk" :type="showPsk ? 'text' : 'password'" class="inp mono" placeholder="Enter PSK" />
                        <span class="eye" @click="showPsk = !showPsk">
                          <EyeIcon v-if="!showPsk" />
                          <EyeSlashIcon v-else />
                        </span>
                      </div>
                      <div class="fhint">The shared secret key for IKE authentication</div>
                    </div>

                    <div v-if="formData.auth_method === 'eap-mschapv2'" class="f2" style="margin:0">
                      <div class="nf" style="margin:0">
                        <label class="flabel">EAP Username <span class="req">*</span></label>
                        <input v-model="formData.eap_identity" type="text" class="inp mono" placeholder="VPN username" />
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">EAP Password <span class="req">*</span></label>
                        <div class="pwrap">
                          <input v-model="formData.eap_secret" :type="showEapSecret ? 'text' : 'password'" class="inp mono" placeholder="VPN password" />
                          <span class="eye" @click="showEapSecret = !showEapSecret">
                            <EyeIcon v-if="!showEapSecret" />
                            <EyeSlashIcon v-else />
                          </span>
                        </div>
                      </div>
                    </div>

                    <div v-if="formData.auth_method === 'pubkey'" class="f2" style="margin:0">
                      <div class="nf" style="margin:0">
                        <label class="flabel">CA Certificate <span class="req">*</span></label>
                        <ThemedSelect v-model="formData.ca_cert_id" :options="caOptions" placeholder="Select CA..." />
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">Local Certificate</label>
                        <ThemedSelect v-model="formData.local_cert_id" :options="certificateOptions" placeholder="Select certificate..." />
                        <div v-if="!formData.local_cert_id && formData.ca_cert_id" class="fhint teal">Auto-create "{{ formData.interface_name || 'interface' }}-cert" on submit</div>
                      </div>
                    </div>

                    <div v-if="formData.auth_method === 'eap-tls'" class="infobox" style="margin:0">
                      <span class="ii"><InformationCircleIcon /></span>
                      <p>EAP-TLS requires certificate-based authentication. Ensure both local and CA certificates are configured in the PKI management section.</p>
                    </div>
                  </div>

                  <!-- TAB: SECURITY & OPTIONS -->
                  <div v-show="activeTab === 'security'" class="pane on">
                    <div class="subh"><LockClosedIcon /> Cryptographic Settings</div>
                    <div class="f2">
                      <div class="nf">
                        <label class="flabel">IKE Proposals</label>
                        <input v-model="formData.ike_proposals" type="text" class="inp mono" placeholder="aes256gcm16-sha384-ecp384" />
                        <div class="fhint">Comma-separated cipher suites</div>
                      </div>
                      <div class="nf">
                        <label class="flabel">ESP Proposals</label>
                        <input v-model="formData.esp_proposals" type="text" class="inp mono" placeholder="aes256gcm16-sha384" />
                        <div class="fhint">Comma-separated cipher suites</div>
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">IKE Lifetime</label>
                        <input v-model="formData.ike_lifetime" type="text" class="inp mono" placeholder="4h" />
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">ESP Lifetime</label>
                        <input v-model="formData.esp_lifetime" type="text" class="inp mono" placeholder="1h" />
                      </div>
                    </div>

                    <div class="subh mt"><SignalIcon /> Dead Peer Detection (DPD)</div>
                    <div class="f3">
                      <div class="nf" style="margin:0">
                        <label class="flabel">DPD Delay</label>
                        <input v-model="formData.dpd_delay" type="text" class="inp mono" placeholder="30s" />
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">DPD Timeout</label>
                        <input v-model="formData.dpd_timeout" type="text" class="inp mono" placeholder="120s" />
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">DPD Action</label>
                        <ThemedSelect v-model="formData.dpd_action" :options="dpdActionOptions" placeholder="Select..." />
                      </div>
                    </div>

                    <div class="subh mt"><Cog6ToothIcon /> Actions &amp; Options</div>
                    <div class="f3">
                      <div class="nf" style="margin:0">
                        <label class="flabel">Start Action</label>
                        <ThemedSelect v-model="formData.start_action" :options="startActionOptions" placeholder="Select..." />
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">Close Action</label>
                        <ThemedSelect v-model="formData.close_action" :options="closeActionOptions" placeholder="Select..." />
                      </div>
                      <div class="nf" style="margin:0">
                        <label class="flabel">Rekey Time</label>
                        <input v-model="formData.rekey_time" type="text" class="inp mono" placeholder="4h" />
                      </div>
                    </div>

                    <div class="toggles">
                      <div class="tgrow">
                        <span class="tg" :class="{ on: formData.mobike }" role="switch" :aria-checked="formData.mobike" @click="formData.mobike = !formData.mobike"></span>
                        <span class="tgl">Enable MOBIKE</span>
                      </div>
                      <div class="tgrow">
                        <span class="tg" :class="{ on: formData.autostart }" role="switch" :aria-checked="formData.autostart" @click="formData.autostart = !formData.autostart"></span>
                        <span class="tgl">Auto-start on boot</span>
                      </div>
                    </div>

                    <div class="ftcard" :class="{ on: formData.pq_safe }">
                      <span class="tg" :class="{ on: formData.pq_safe }" role="switch" :aria-checked="formData.pq_safe" @click="formData.pq_safe = !formData.pq_safe"></span>
                      <div class="ftb">
                        <b>PQ-Safe (Post-Quantum Resistant)</b>
                        <p>Generates a 256-bit RFC 8784 Postquantum Preshared Key (PPK) and mixes it into every IKE_AUTH exchange. The tunnel stays confidential against future quantum attacks as long as either the classical (EC)DH agreement or the PPK remains unbroken.</p>
                        <p v-if="formData.pq_safe" class="ftwarn">Starts in <b>optional</b> mode: every client gets its own key in its profile; clients that cannot use it (Windows IKEv2, the native iOS/macOS profile) still connect without it. Switch to <b>required</b> in the interface settings once all clients have a fresh profile.</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Live preview pane -->
                <div class="prev-pane">
                  <div class="prev-inner">
                    <div class="prev-t">
                      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M8 9l-4 3 4 3M16 9l4 3-4 3M13 6l-2 12"/></svg>
                      swanctl.conf preview
                    </div>
                    <div class="prev-file">/etc/swanctl/conf.d/<b>{{ previewFileName }}</b></div>
                    <div class="code"><pre v-html="swanctlHtml"></pre></div>
                    <div class="prev-meta">
                      <span v-for="chip in previewMeta" :key="chip.k" class="prev-chip">{{ chip.k }} <b>{{ chip.v }}</b></span>
                    </div>
                    <div class="prev-stat" :class="{ bad: !canCreate }">
                      <span class="pdot"></span> {{ canCreate ? 'Valid configuration' : 'Required fields missing' }}
                    </div>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="foot">
                <span class="left"><span class="teal">&#9679;</span> {{ formData.interface_name || 'new connection' }}</span>
                <div class="btns">
                  <button v-if="currentTabIndex === 0" type="button" class="btn btn-ghost" :disabled="creating" @click="closeModal">Cancel</button>
                  <button v-else type="button" class="btn btn-ghost" :disabled="creating" @click="goToPreviousTab"><ChevronLeftIcon /> Back</button>
                  <button v-if="currentTabIndex < tabs.length - 1" type="button" class="btn btn-primary" @click="goToNextTab">Continue <ChevronRightIcon /></button>
                  <button v-else type="button" class="btn btn-primary" :disabled="!canCreate || creating" @click="createInterface">
                    <CheckIcon /> {{ creating ? 'Creating...' : 'Create Interface' }}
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
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  XMarkIcon,
  EyeIcon,
  EyeSlashIcon,
  GlobeAltIcon,
  ExclamationTriangleIcon,
  CheckCircleIcon,
  CheckIcon,
  InformationCircleIcon,
  FingerPrintIcon,
  LockClosedIcon,
  SignalIcon,
  Cog6ToothIcon,
  ChevronLeftIcon,
  ChevronRightIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import { createIPSecInterface, getIPSecCAs, getIPSecCertificates, issueIPSecCertificate } from '@/services/ipsecApi'
import { getProviderInterfaces } from '@/services/overlayApi'
import ThemedSelect from '@/components/ui/ThemedSelect.vue'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  agents: {
    type: Array,
    default: () => []
  },
  existingInterfaces: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close', 'complete'])

const { showToast } = useToast()

// Tab Navigation
const tabs = [
  { id: 'basic', name: 'Basic & Identity' },
  { id: 'network', name: 'Network' },
  { id: 'auth', name: 'Authentication' },
  { id: 'security', name: 'Security & Options' }
]

const activeTab = ref('basic')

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

const creating = ref(false)
const showPsk = ref(false)
const showEapSecret = ref(false)

// Data for certificates
const certificates = ref([])
const cas = ref([])

// Overlay provider interfaces (for parent selection)
const overlayProviderInterfaces = ref([])
const loadingOverlayProviders = ref(false)

// Form Data with all options
const formData = ref({
  agent_id: '',
  interface_name: '',
  interface_type: 'roadwarrior',
  ike_version: 2,
  address: '', // Server VPN address in CIDR (e.g., 10.100.125.254/24)
  virtual_ip_pool_ipv6: '', // optional; blank => backend auto-derives ULA /112
  push_dns: '', // optional comma-separated DNS servers pushed to clients
  local_addrs: '',
  remote_addrs: '',
  local_port: null,
  remote_port: null,
  local_ts: '',
  remote_ts: '',
  encap: false,
  auth_method: 'psk',
  local_id: '',
  remote_id: '',
  psk: '',
  eap_identity: '',
  eap_secret: '',
  local_cert_id: '',
  ca_cert_id: '',
  ike_proposals: '',
  esp_proposals: '',
  ike_lifetime: '',
  esp_lifetime: '',
  dpd_delay: '',
  dpd_timeout: '',
  dpd_action: 'restart',
  start_action: 'none',
  close_action: 'none',
  rekey_time: '',
  mobike: true,
  autostart: false,
  // Overlay client specific
  overlay_provider_interface_id: null,
  overlay_provider_vpn_type: null,
  // Post-quantum safe (RFC 8784 PPK). Default OFF. When on, the interface
  // starts in "optional" mode: clients without PPK support still connect.
  pq_safe: false
})

// Select options
const agentOptions = computed(() => {
  return props.agents.map(agent => ({
    value: agent.agent_id || agent.id,
    label: agent.agent_id || agent.id
  }))
})

const interfaceTypeOptions = [
  { value: 'roadwarrior', label: 'Road Warrior (Remote Access)' },
  { value: 'site_to_site', label: 'Site-to-Site' },
  { value: 'overlay_providers', label: 'Overlay Provider' },
  { value: 'overlay_clients', label: 'Overlay Client' }
]

const ikeVersionOptions = [
  { value: 2, label: 'IKEv2 (Recommended)' },
  { value: 1, label: 'IKEv1 (Legacy)' }
]

const authMethodOptions = [
  { value: 'psk', label: 'Pre-Shared Key (PSK)' },
  { value: 'pubkey', label: 'X.509 Certificate' },
  { value: 'eap-mschapv2', label: 'EAP-MSCHAPv2' },
  { value: 'eap-tls', label: 'EAP-TLS' }
]

const dpdActionOptions = [
  { value: 'restart', label: 'Restart' },
  { value: 'clear', label: 'Clear' },
  { value: 'trap', label: 'Trap' },
  { value: 'none', label: 'None' }
]

const startActionOptions = [
  { value: 'none', label: 'None' },
  { value: 'trap', label: 'Trap (on-demand)' },
  { value: 'start', label: 'Start (immediate)' }
]

const closeActionOptions = [
  { value: 'none', label: 'None' },
  { value: 'trap', label: 'Trap' },
  { value: 'restart', label: 'Restart' }
]

const certificateOptions = computed(() => {
  return certificates.value.map(cert => ({
    value: cert.id,
    label: `${cert.common_name} (${cert.ca_name || cert.issuer_cn || 'self-signed'})`
  }))
})

const caOptions = computed(() => {
  return cas.value.map(ca => ({
    value: ca.id,
    label: `${ca.name} (${ca.common_name})`
  }))
})

// Tab validation
const isTabValid = (tabId) => {
  switch (tabId) {
    case 'basic':
      if (!formData.value.agent_id || !formData.value.interface_name || !formData.value.local_id) return false
      if ((formData.value.interface_type === 'overlay_providers' || formData.value.interface_type === 'site_to_site') && !formData.value.remote_id) return false
      if (formData.value.interface_type === 'overlay_clients' && !formData.value.overlay_provider_interface_id) return false
      return true
    case 'network':
      return !!formData.value.remote_addrs
    case 'auth':
      if (!formData.value.auth_method) return false
      if (formData.value.auth_method === 'psk' && !formData.value.psk) return false
      if (formData.value.auth_method === 'pubkey' && !formData.value.local_cert_id && !formData.value.ca_cert_id) return false
      if (formData.value.auth_method === 'eap-mschapv2' && (!formData.value.eap_identity || !formData.value.eap_secret)) return false
      return true
    case 'security':
      return true // Security tab has no required fields
    default:
      return true
  }
}

// Overall Validation
const canCreate = computed(() => {
  return isTabValid('basic') && isTabValid('network') && isTabValid('auth')
})

// ---- Live swanctl.conf preview --------------------------------------------
const authMap = { 'psk': 'psk', 'pubkey': 'pubkey', 'eap-mschapv2': 'eap-mschapv2', 'eap-tls': 'eap-tls' }

const getTypeLabel = (t) => (interfaceTypeOptions.find(o => o.value === t)?.label) || t

const previewFileName = computed(() => `${(formData.value.interface_name || 'conn').trim() || 'conn'}.conf`)

const esc = (s) => String(s).replace(/[&<>]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;' }[c]))

const swanctlHtml = computed(() => {
  const name = (formData.value.interface_name || 'conn').trim() || 'conn'
  const ike = formData.value.ike_version === 1 ? '1' : '2'
  const lid = (formData.value.local_id || '').trim()
  const rid = (formData.value.remote_id || '').trim() || '%any'
  const remote = (formData.value.remote_addrs || '').trim() || '%any'
  const local = (formData.value.local_addrs || '').trim() || '%any'
  const lts = (formData.value.local_ts || '').trim() || '0.0.0.0/0'
  const rts = (formData.value.remote_ts || '').trim() || '0.0.0.0/0'
  const am = authMap[formData.value.auth_method] || 'psk'
  const pq = formData.value.pq_safe
  const mob = formData.value.mobike
  const ikeProp = (formData.value.ike_proposals || '').trim() || 'aes256gcm16-sha384-ecp384'
  const espProp = (formData.value.esp_proposals || '').trim() || 'aes256gcm16-sha384'

  const cmt = (t) => `<span class="cmt">${esc(t)}</span>`
  const sect = (t) => `<span class="sect">${esc(t)}</span>`
  const kv = (pad, k, v, tail) => `${pad}<span class="key">${esc(k)}</span> = <span class="val">${esc(v)}</span>${tail ? '  ' + cmt(tail) : ''}`

  const L = []
  L.push(cmt(`# ${getTypeLabel(formData.value.interface_type)} · IKEv${ike}${pq ? ' · PQ-safe' : ''}`))
  L.push(sect('connections {'))
  L.push('  ' + sect(`${name} {`))
  L.push(kv('    ', 'version', ike))
  L.push(kv('    ', 'local_addrs', local))
  L.push(kv('    ', 'remote_addrs', remote))
  if (mob) L.push(kv('    ', 'mobike', 'yes'))
  if (pq) L.push(kv('    ', 'ppk_id', `${name}-ppk`, '# RFC 8784'))
  L.push(kv('    ', 'proposals', ikeProp))
  L.push('    ' + sect('local {'))
  L.push(kv('      ', 'auth', am))
  L.push(kv('      ', 'id', lid || '<local-id>'))
  L.push('    ' + sect('}'))
  L.push('    ' + sect('remote {'))
  L.push(kv('      ', 'auth', am))
  L.push(kv('      ', 'id', rid))
  L.push('    ' + sect('}'))
  L.push('    ' + sect('children {'))
  L.push('      ' + sect(`${name} {`))
  L.push(kv('        ', 'local_ts', lts))
  L.push(kv('        ', 'remote_ts', rts))
  L.push(kv('        ', 'esp_proposals', espProp))
  if (formData.value.encap) L.push(kv('        ', 'encap', 'yes', '# force NAT-T'))
  L.push('      ' + sect('}'))
  L.push('    ' + sect('}'))
  L.push('  ' + sect('}'))
  L.push(sect('}'))
  return L.join('\n')
})

const previewMeta = computed(() => [
  { k: 'ike', v: `ikev${formData.value.ike_version === 1 ? 1 : 2}` },
  { k: 'auth', v: authMap[formData.value.auth_method] || 'psk' },
  { k: 'mobike', v: formData.value.mobike ? 'on' : 'off' },
  { k: 'pq', v: formData.value.pq_safe ? 'on' : 'off' }
])

// Suggested IPv6 ULA pool derived from the IPv4 server address, mirroring the
// gateway's GenerateIPv6PoolFromIPv4 (hex octets):
//   10.100.126.0/24 -> fd0a:647e:0000::/112
const suggestedV6Pool = computed(() => {
  const m = (formData.value.address || '').match(/^(\d+)\.(\d+)\.(\d+)\.\d+\/\d+$/)
  if (!m) return ''
  const hx = n => parseInt(n).toString(16).padStart(2, '0')
  return `fd${hx(m[1])}:${hx(m[2])}${hx(m[3])}:0000::/112`
})

// Methods
const closeModal = () => {
  activeTab.value = 'basic'
  showPsk.value = false
  showEapSecret.value = false
  overlayProviderInterfaces.value = []
  formData.value = {
    agent_id: '',
    interface_name: '',
    interface_type: 'roadwarrior',
    ike_version: 2,
    address: '',
    virtual_ip_pool_ipv6: '',
    push_dns: '',
    local_addrs: '',
    remote_addrs: '',
    local_port: null,
    remote_port: null,
    local_ts: '',
    remote_ts: '',
    encap: false,
    auth_method: 'psk',
    local_id: '',
    remote_id: '',
    psk: '',
    eap_identity: '',
    eap_secret: '',
    local_cert_id: '',
    ca_cert_id: '',
    ike_proposals: '',
    esp_proposals: '',
    ike_lifetime: '',
    esp_lifetime: '',
    dpd_delay: '',
    dpd_timeout: '',
    dpd_action: 'restart',
    start_action: 'none',
    close_action: 'none',
    rekey_time: '',
    mobike: true,
    autostart: false,
    overlay_provider_interface_id: null,
    overlay_provider_vpn_type: null,
    pq_safe: false
  }
  emit('close')
}

const createInterface = async () => {
  try {
    creating.value = true

    // Auto-create certificate if pubkey auth with CA but no cert selected
    if (formData.value.auth_method === 'pubkey' && formData.value.ca_cert_id && !formData.value.local_cert_id) {
      try {
        const certName = `${formData.value.interface_name}-cert`
        showToast(`Auto-creating certificate "${certName}"...`, 'info')
        const certResponse = await issueIPSecCertificate(formData.value.ca_cert_id, {
          common_name: certName,
          cert_type: 'client',
          validity_days: 365
        })
        const newCert = certResponse.certificate || certResponse
        formData.value.local_cert_id = newCert.id
        certificates.value = [...certificates.value, newCert]
      } catch (certError) {
        console.error('Failed to auto-create certificate:', certError)
        showToast('Failed to auto-create certificate: ' + (certError.message || 'Unknown error'), 'error')
        creating.value = false
        return
      }
    }

    // Build request payload with all provided values
    const payload = {
      agent_id: formData.value.agent_id,
      interface_name: formData.value.interface_name,
      interface_type: formData.value.interface_type,
      ike_version: formData.value.ike_version,
      auth_method: formData.value.auth_method,
      local_id: formData.value.local_id,
      mobike: formData.value.mobike,
      autostart: formData.value.autostart,
      pq_safe: formData.value.pq_safe
    }

    // Network settings
    if (formData.value.address) {
      payload.address = formData.value.address
    }
    if (formData.value.virtual_ip_pool_ipv6 && formData.value.virtual_ip_pool_ipv6.trim()) {
      payload.virtual_ip_pool_ipv6 = formData.value.virtual_ip_pool_ipv6.trim()
    }
    if (formData.value.push_dns && formData.value.push_dns.trim()) {
      payload.push_dns = formData.value.push_dns.split(/[\s,]+/).map(s => s.trim()).filter(Boolean)
    }
    if (formData.value.local_addrs) {
      payload.local_addrs = formData.value.local_addrs.split(',').map(s => s.trim())
    }
    if (formData.value.remote_addrs) {
      payload.remote_addrs = formData.value.remote_addrs.split(',').map(s => s.trim())
    }
    if (formData.value.local_port) payload.local_port = formData.value.local_port
    if (formData.value.remote_port) payload.remote_port = formData.value.remote_port
    if (formData.value.local_ts) {
      payload.local_ts = formData.value.local_ts.split(',').map(s => s.trim())
    }
    if (formData.value.remote_ts) {
      payload.remote_ts = formData.value.remote_ts.split(',').map(s => s.trim())
    }
    if (formData.value.encap) payload.encap = true
    if (formData.value.remote_id) payload.remote_id = formData.value.remote_id

    // Authentication
    if (formData.value.auth_method === 'psk') {
      payload.psk = formData.value.psk
    } else if (formData.value.auth_method === 'pubkey') {
      // API expects local_certs and ca_certs as arrays
      if (formData.value.local_cert_id) {
        payload.local_certs = [formData.value.local_cert_id]
      }
      if (formData.value.ca_cert_id) {
        payload.ca_certs = [formData.value.ca_cert_id]
      }
    } else if (formData.value.auth_method === 'eap-mschapv2') {
      payload.eap_identity = formData.value.eap_identity
      payload.eap_secret = formData.value.eap_secret
    }

    // Crypto settings
    if (formData.value.ike_proposals) {
      payload.ike_proposals = formData.value.ike_proposals.split(',').map(s => s.trim())
    }
    if (formData.value.esp_proposals) {
      payload.esp_proposals = formData.value.esp_proposals.split(',').map(s => s.trim())
    }
    if (formData.value.ike_lifetime) payload.ike_lifetime = formData.value.ike_lifetime
    if (formData.value.esp_lifetime) payload.esp_lifetime = formData.value.esp_lifetime

    // DPD and actions
    if (formData.value.dpd_delay) payload.dpd_delay = formData.value.dpd_delay
    if (formData.value.dpd_timeout) payload.dpd_timeout = formData.value.dpd_timeout
    if (formData.value.dpd_action) payload.dpd_action = formData.value.dpd_action
    if (formData.value.start_action) payload.start_action = formData.value.start_action
    if (formData.value.close_action) payload.close_action = formData.value.close_action
    if (formData.value.rekey_time) payload.rekey_time = formData.value.rekey_time

    // Overlay client specific - add parent provider reference
    if (formData.value.interface_type === 'overlay_clients' && formData.value.overlay_provider_interface_id) {
      payload.overlay_provider_interface_id = formData.value.overlay_provider_interface_id
      payload.overlay_provider_vpn_type = formData.value.overlay_provider_vpn_type
    }

    const response = await createIPSecInterface(payload)

    showToast(`IPSec interface "${formData.value.interface_name}" created successfully`, 'success')
    emit('complete', response)
    closeModal()
  } catch (error) {
    console.error('Failed to create IPSec interface:', error)
    showToast('Failed to create interface: ' + (error.message || 'Unknown error'), 'error')
  } finally {
    creating.value = false
  }
}

// Fetch CAs and certificates
const fetchCAsAndCerts = async () => {
  try {
    const caResponse = await getIPSecCAs()
    cas.value = caResponse.cas || []

    if (cas.value.length > 0) {
      const allCerts = []
      for (const ca of cas.value) {
        try {
          const certResponse = await getIPSecCertificates(ca.id)
          allCerts.push(...(certResponse.certificates || []))
        } catch (err) {
          console.warn(`Failed to fetch certificates for CA ${ca.id}:`, err)
        }
      }
      certificates.value = allCerts
    }
  } catch (error) {
    console.warn('Failed to fetch CAs:', error)
  }
}

// Load overlay provider interfaces from all protocols
const loadOverlayProviders = async () => {
  loadingOverlayProviders.value = true
  try {
    const response = await getProviderInterfaces()
    overlayProviderInterfaces.value = response.interfaces || response || []
  } catch (error) {
    console.warn('Failed to load overlay provider interfaces:', error)
    overlayProviderInterfaces.value = []
  } finally {
    loadingOverlayProviders.value = false
  }
}

// Overlay provider selection helpers
const selectOverlayParent = (provider) => {
  formData.value.overlay_provider_interface_id = provider.id
  formData.value.overlay_provider_vpn_type = provider.vpn_type
}

const isSelectedOverlayParent = (provider) => {
  return formData.value.overlay_provider_interface_id === provider.id &&
         formData.value.overlay_provider_vpn_type === provider.vpn_type
}

// Protocol badge tint for the overlay-parent picker rows.
const vpnTypeBadgeStyle = (vpnType) => {
  switch (vpnType) {
    case 'wireguard':
      return { background: 'rgba(136,23,26,.85)' }
    case 'openvpn':
      return { background: 'rgba(234,126,32,.9)' }
    case 'ipsec':
      return { background: 'rgba(37,99,235,.9)' }
    default:
      return { background: 'var(--fg-4)' }
  }
}

const getVpnTypeShort = (vpnType) => {
  switch (vpnType) {
    case 'wireguard':
      return 'WG'
    case 'openvpn':
      return 'OV'
    case 'ipsec':
      return 'IP'
    default:
      return '?'
  }
}

const getVpnTypeName = (vpnType) => {
  switch (vpnType) {
    case 'wireguard':
      return 'WireGuard Overlay Provider'
    case 'openvpn':
      return 'OpenVPN Overlay Provider'
    case 'ipsec':
      return 'IPSec Overlay Provider'
    default:
      return 'Unknown Type'
  }
}

// Watch interface type changes to load overlay providers
watch(() => formData.value.interface_type, (newType) => {
  // Auto-set remote_addrs for server-type interfaces
  if (newType === 'roadwarrior' || newType === 'overlay_clients') {
    formData.value.remote_addrs = '%any'
  } else if (formData.value.remote_addrs === '%any') {
    formData.value.remote_addrs = ''
  }

  if (newType === 'overlay_clients') {
    loadOverlayProviders()
  } else {
    formData.value.overlay_provider_interface_id = null
    formData.value.overlay_provider_vpn_type = null
  }
})

// Initialize on open
watch(() => props.open, (isOpen) => {
  if (isOpen) {
    fetchCAsAndCerts()
    // Load overlay providers if overlay_clients is already selected
    if (formData.value.interface_type === 'overlay_clients') {
      loadOverlayProviders()
    }
  }
}, { immediate: true })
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
  width: 1200px;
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

/* ===== PAGE TABS (pill segmented control, matches WG/OpenVPN expert) ===== */
.tabs2 { display: inline-flex; gap: 4px; padding: 4px; border: 1px solid var(--line-2); border-radius: 12px; background: var(--surface-2); margin-bottom: 22px; max-width: 100%; flex-wrap: wrap; }
.tabs2 button { font-family: var(--sans); font-size: 13px; font-weight: 600; color: var(--fg-3); background: transparent; border: 0; border-radius: 9px; padding: 8px 16px; cursor: pointer; transition: .2s; white-space: nowrap; }
.tabs2 button:hover { color: var(--fg); }
.tabs2 button.active { color: var(--ink-2); background: var(--teal); }

/* ===== GRID ===== */
.dlg-grid { display: grid; grid-template-columns: 1fr 340px; }
.form-pane { padding: 26px 32px; min-width: 0; min-height: 360px; max-height: 78vh; overflow-y: auto; }
.prev-pane { border-left: 1px solid var(--line); background: var(--surface-2); }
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

/* toggles */
.tgrow { display: flex; align-items: center; gap: 11px; }
.tgrow .tgl { font-size: 14px; font-weight: 600; color: var(--fg); }
.tg { width: 44px; height: 25px; border-radius: 9999px; background: var(--surface-3); position: relative; cursor: pointer; transition: .2s; border: 1px solid var(--line); flex: none; }
.tg.on { background: var(--teal); border-color: var(--teal); }
.tg::after { content: ""; position: absolute; top: 2px; left: 2px; width: 19px; height: 19px; border-radius: 50%; background: #fff; transition: .2s; box-shadow: 0 1px 3px rgba(0, 0, 0, .4); }
.tg.on::after { left: 21px; }
.toggles { display: flex; gap: 34px; align-items: center; margin-top: 8px; }
.ftcard { display: flex; align-items: flex-start; gap: 14px; border: 1px solid var(--line); border-radius: 14px; background: var(--surface-2); padding: 15px 18px; margin-top: 20px; }
.ftcard.on { border-color: var(--line-teal); background: rgba(0, 205, 171, .05); }
.ftcard .ftb b { font-size: 14px; font-weight: 600; color: var(--fg); }
.ftcard .ftb p { font-size: 12px; color: var(--fg-3); margin: 5px 0 0; line-height: 1.5; }
.ftcard .ftb .ftwarn { color: var(--warn-fg); border: 1px solid rgba(245, 158, 11, .3); background: rgba(245, 158, 11, .08); border-radius: 8px; padding: 8px 10px; margin-top: 10px; }
.ftcard .ftb .ftwarn b { color: var(--warn-fg); }

/* overlay parent box */
.overlay-box { border: 1px solid var(--line-teal); border-radius: 14px; background: rgba(0, 205, 171, .05); padding: 16px 18px; margin-bottom: 20px; }
.overlay-box .ob-h { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; font-size: 13px; font-weight: 600; color: var(--fg); margin-bottom: 6px; }
.overlay-box .ob-h :deep(svg) { width: 16px; height: 16px; color: var(--teal); }
.overlay-box .ob-h .req { color: #f05252; }
.overlay-box .ob-d { font-size: 12px; color: var(--fg-3); margin: 0 0 12px; line-height: 1.5; }
.ob-list { display: flex; flex-direction: column; gap: 8px; margin-top: 8px; max-height: 200px; overflow-y: auto; }
.ob-item { display: flex; align-items: center; gap: 11px; border: 1px solid var(--line-2); border-radius: 11px; background: var(--surface-2); padding: 11px 13px; cursor: pointer; transition: .2s; }
.ob-item:hover { border-color: var(--line-teal); }
.ob-item.sel { border-color: var(--teal); background: rgba(0, 205, 171, .08); box-shadow: 0 0 0 1px var(--teal); }
.ob-badge { width: 30px; height: 30px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-family: var(--mono); font-size: 10px; font-weight: 700; color: #fff; flex: none; }
.ob-meta { min-width: 0; }
.ob-meta b { display: block; font-size: 13px; font-weight: 600; color: var(--fg); }
.ob-meta small { font-size: 11px; color: var(--fg-3); }
.ob-check { width: 18px; height: 18px; color: var(--teal); margin-left: auto; flex: none; }

/* ===== PREVIEW PANE ===== */
.prev-inner { position: sticky; top: 0; padding: 22px; box-sizing: border-box; display: flex; flex-direction: column; max-height: 78vh; }
.prev-t { font-family: var(--mono); font-size: 11px; letter-spacing: .12em; text-transform: uppercase; color: var(--teal); display: flex; align-items: center; gap: 8px; margin-bottom: 6px; }
.prev-t svg { width: 14px; height: 14px; }
.prev-file { font-family: var(--mono); font-size: 11px; color: var(--fg-4); margin-bottom: 12px; }
.prev-file b { color: var(--fg-2); font-weight: 500; }
/* Code block: theme-aware (the mock used `body.light` overrides that never
   fire in this app). Light surface by default, flips to dark under .dark. */
.code { flex: 1; border: 1px solid var(--line); border-radius: 13px; background: #eef4f3; padding: 15px; overflow: auto; min-height: 360px; }
.dark .code { background: var(--ink-2); }
.code pre { margin: 0; font-family: var(--mono); font-size: 11.5px; line-height: 1.65; color: #33474d; white-space: pre-wrap; word-break: break-word; }
.dark .code pre { color: #c3d1d8; }
.code :deep(.sect) { color: var(--teal); font-weight: 600; }
.code :deep(.cmt) { color: var(--fg-4); }
.code :deep(.key) { color: var(--fg-3); }
.code :deep(.val) { color: var(--fg); }
.prev-meta { display: flex; gap: 8px; margin-top: 12px; flex-wrap: wrap; }
.prev-chip { font-family: var(--mono); font-size: 10.5px; color: var(--fg-2); background: var(--surface-3); border: 1px solid var(--line); border-radius: 7px; padding: 4px 9px; }
.prev-chip b { color: var(--teal); font-weight: 600; }
.prev-stat { display: flex; align-items: center; gap: 9px; margin-top: 12px; font-family: var(--mono); font-size: 11.5px; color: var(--ok-fg); }
.prev-stat.bad { color: var(--warn-fg); }
.prev-stat .pdot { width: 7px; height: 7px; border-radius: 50%; background: var(--ok-fg); box-shadow: 0 0 8px var(--ok-fg); }
.prev-stat.bad .pdot { background: var(--warn-fg); box-shadow: 0 0 8px var(--warn-fg); }

/* footer */
.foot { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 16px 32px; border-top: 1px solid var(--line); background: var(--surface-2); }
.foot .left { font-family: var(--mono); font-size: 11.5px; color: var(--fg-4); }
.foot .left .teal { color: var(--teal); }
.foot .btns { display: flex; gap: 12px; }
.btn { display: inline-flex; align-items: center; gap: 8px; font-family: var(--sans); font-weight: 600; font-size: 14px; border: 0; cursor: pointer; border-radius: 11px; padding: 11px 22px; transition: .2s; }
.btn-ghost { background: transparent; color: var(--fg); border: 1px solid var(--line-2); }
.btn-ghost:hover { border-color: var(--line-teal); }
.btn-ghost:disabled { opacity: .5; cursor: not-allowed; }
.btn-primary { background: var(--teal); color: var(--ink-2); box-shadow: 0 10px 24px -10px rgba(0, 205, 171, .6); }
.btn-primary:hover { background: var(--teal-2); transform: translateY(-1px); }
.btn-primary:disabled { opacity: .45; cursor: not-allowed; box-shadow: none; transform: none; }
.btn :deep(svg) { width: 16px; height: 16px; }

@media (max-width: 1000px) {
  .dlg-grid { grid-template-columns: 1fr; }
  .prev-pane { border-left: 0; border-top: 1px solid var(--line); }
  .prev-inner { position: static; }
}
@media (max-width: 620px) {
  .f2, .f3 { grid-template-columns: 1fr; }
}
</style>
