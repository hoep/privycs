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
                  <svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
                </span>
                <div>
                  <span class="k"><span class="br">[</span> OPENVPN · EXPERT MODE <span class="br">]</span></span>
                  <DialogTitle as="h2" class="dh-title">OpenVPN Expert Configuration</DialogTitle>
                  <p class="dh-sub">Configure all OpenVPN interface settings in a single view.</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="closeModal">
                  <XMarkIcon />
                </button>
              </div>

              <form @submit.prevent="handleSubmit" class="grid">
                <div class="main">
                  <!-- Page tabs -->
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Configuration</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Advanced Options</button>
                  </div>

                  <!-- PAGE 1: basics / role / mode / network -->
                  <div v-show="page === 0" class="pg">
                  <!-- TOP: basics | role | mode -->
                  <div class="sec">
                    <div class="top3">
                      <!-- Column 1: Basic Settings -->
                      <div>
                        <div class="nf">
                          <label class="flabel">Target Agent</label>
                          <Menu v-slot="{ open: ddOpen }" as="div" class="dd" :class="{ open: ddOpen, chosen: !!selectedAgent }">
                            <MenuButton class="dd-btn">
                              <span class="dd-val">{{ agentLabel(selectedAgent) || 'Select an agent' }}</span>
                              <ChevronDownIcon class="dd-ar" aria-hidden="true" />
                            </MenuButton>
                            <transition
                              enter-active-class="transition ease-out duration-100"
                              enter-from-class="transform opacity-0 scale-95"
                              enter-to-class="transform opacity-100 scale-100"
                              leave-active-class="transition ease-in duration-75"
                              leave-from-class="transform opacity-100 scale-100"
                              leave-to-class="transform opacity-0 scale-95"
                            >
                              <MenuItems class="dd-menu" role="listbox">
                                <MenuItem v-for="agent in sortedAgents" :key="agent.id" v-slot="{ active }">
                                  <div
                                    role="option"
                                    class="dd-opt"
                                    :class="{ sel: formData.agent_id === agent.id, 'dd-active': active }"
                                    @click="selectAgent(agent)"
                                  >
                                    <span class="dd-dot" :class="{ off: agent.status !== 'connected' }"></span>
                                    <span><b>{{ agentLabel(agent) }}</b></span>
                                    <CheckIcon class="dd-ck" aria-hidden="true" />
                                  </div>
                                </MenuItem>
                              </MenuItems>
                            </transition>
                          </Menu>
                          <div class="fhint">Agent where this interface will be created</div>
                        </div>

                        <div class="nf">
                          <label class="flabel">Interface Name</label>
                          <input
                            v-model="formData.interface_name"
                            type="text"
                            class="inp mono"
                            :class="{ warn: nameConflictWarning }"
                            placeholder="ovpn0"
                            @input="checkNameConflict"
                          />
                          <div v-if="nameConflictWarning" class="fhint warn-text">{{ nameConflictWarning }}</div>
                          <div v-else class="fhint teal">Suggested: {{ suggestAvailableInterfaceName() }}</div>
                        </div>

                        <div v-if="formData.interface_mode !== 'client'" class="nf">
                          <label class="flabel">Listen Port</label>
                          <NumberInput
                            v-model="formData.port"
                            :min="1"
                            :max="65535"
                            placeholder="1194"
                            @update:modelValue="checkPortConflict"
                          />
                          <div v-if="portConflictWarning" class="fhint warn-text">{{ portConflictWarning }}</div>
                          <div v-else class="fhint teal">Suggested: {{ suggestAvailablePort() }}</div>
                        </div>

                        <div v-if="formData.interface_mode !== 'client'" class="nf" style="margin-bottom:0">
                          <label class="flabel">Protocol</label>
                          <ThemedSelect
                            v-model="formData.protocol"
                            :options="protocolOptions"
                          />
                        </div>
                      </div>

                      <!-- Column 2: Interface Role -->
                      <div>
                        <p class="col-h">Interface Role</p>
                        <p class="col-d">Select the primary purpose of this interface</p>
                        <div class="opts">
                          <div
                            v-for="role in roles"
                            :key="role.id"
                            class="oc"
                            :class="{ sel: formData.interface_role === role.id }"
                            @click="formData.interface_role = role.id"
                          >
                            <span class="radio"></span>
                            <h4>{{ role.name }}</h4>
                            <p>{{ role.description }}</p>
                          </div>
                        </div>

                        <!-- Overlay Provider Configuration -->
                        <div v-if="formData.interface_role === 'overlay_clients'" class="overlay-box">
                          <div class="ob-h"><AdjustmentsHorizontalIcon /> Overlay Provider Configuration</div>
                          <div class="nf">
                            <label class="flabel">Provider Interface <span class="req">*</span></label>
                            <ThemedSelect
                              v-model="formData.overlay_provider_interface_id"
                              :options="overlayProviderInterfaceOptions"
                            />
                            <div v-if="!overlayProviderError" class="fhint">Link to any overlay_providers interface</div>
                            <div v-else class="fhint err-text">{{ overlayProviderError }}</div>
                          </div>
                          <div class="nf" style="margin-bottom:0">
                            <label class="flabel">Routing Policy</label>
                            <ThemedSelect
                              v-model="formData.overlay_routing_policy"
                              :options="overlayRoutingPolicyOptions"
                            />
                            <div class="fhint">{{ overlayRoutingPolicies.find(p => p.id === formData.overlay_routing_policy)?.description }}</div>
                          </div>
                          <div v-if="overlayProviderInterfaces.length === 0" class="fhint err-text" style="display:flex;align-items:center;gap:7px;margin-top:10px;">
                            <XCircleIcon style="width:15px;height:15px;" /> No overlay provider interfaces found.
                          </div>
                        </div>
                      </div>

                      <!-- Column 3: Interface Mode -->
                      <div>
                        <p class="col-h">Interface Mode</p>
                        <p class="col-d">Select how this interface connects</p>
                        <div class="opts">
                          <div
                            v-for="mode in modes"
                            :key="mode.id"
                            class="oc"
                            :class="{ sel: formData.interface_mode === mode.id }"
                            @click="selectMode(mode.id)"
                          >
                            <span class="radio"></span>
                            <h4>{{ mode.name }}</h4>
                            <p>{{ mode.description }}</p>
                          </div>
                        </div>

                        <div v-if="formData.interface_role && formData.interface_mode" class="modeinfo">
                          <InformationCircleIcon />
                          <div>
                            <b>{{ getRoleModeLabel }}</b>
                            <p>{{ getRoleModeDescription }}</p>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- NETWORK -->
                  <div class="sec">
                    <div class="sec-t"><span class="n">//</span> Network Configuration</div>
                    <div class="net4">
                      <div class="nf" style="margin:0">
                        <label class="flabel">{{ formData.interface_mode === 'client' ? 'Internal Network (veth)' : 'Interface IP / Server Network' }}</label>
                        <input
                          v-model="formData.server_network"
                          type="text"
                          class="inp mono"
                          :class="{ err: serverNetworkError }"
                          placeholder="10.8.0.254/24"
                          @input="parseServerNetwork"
                        />
                        <div v-if="serverNetworkError" class="fhint err-text">{{ serverNetworkError }}</div>
                        <div v-else class="fhint">IP/CIDR notation</div>
                      </div>

                      <div class="nf" style="margin:0">
                        <label class="flabel">IPv6 Network <span class="opt">(Optional)</span></label>
                        <input
                          v-model="formData.server_network_ipv6"
                          type="text"
                          class="inp mono"
                          :class="{ err: serverNetworkIPv6Error }"
                          placeholder="fd00:vpn::1/64"
                          @input="parseServerNetworkIPv6"
                        />
                        <div v-if="serverNetworkIPv6Error" class="fhint err-text">{{ serverNetworkIPv6Error }}</div>
                        <div v-else class="fhint">IPv6 with prefix</div>
                      </div>

                      <div class="nf" style="margin:0">
                        <label class="flabel">DNS Servers</label>
                        <input v-model="formData.dns_servers" type="text" class="inp mono" placeholder="1.1.1.1, 8.8.8.8" />
                        <div class="fhint">Comma-separated</div>
                      </div>

                      <div class="nf" style="margin:0">
                        <label class="flabel">Push Routes</label>
                        <input v-model="formData.push_routes" type="text" class="inp mono" placeholder="192.168.1.0/24" />
                        <div class="fhint">Comma-separated CIDR</div>
                      </div>
                    </div>

                    <div v-if="networkInfo" class="ipbox">
                      <div class="c"><b>INTERFACE IP</b><span class="chip">{{ networkInfo.interfaceIP }}</span></div>
                      <div class="c"><b>NETWORK</b><span class="chip">{{ networkInfo.network }}</span></div>
                      <div class="c"><b>CLIENT RANGE</b><span class="chip">{{ networkInfo.clientRange }}</span></div>
                      <div class="c"><b>AVAILABLE IPS</b>{{ networkInfo.availableCount }}</div>
                    </div>
                  </div>

                  </div>

                  <!-- PAGE 2: advanced options -->
                  <div v-show="page === 1" class="pg">
                  <!-- ADVANCED -->
                  <div class="sec">
                    <div class="sec-t"><span class="n">//</span> Advanced Options</div>
                    <div>
                      <!-- Row 1: general -->
                      <div class="adv4" style="margin:0 0 22px;align-items:start">
                        <div style="grid-column:span 2">
                          <label class="flabel">Description</label>
                          <input v-model="formData.description" type="text" class="inp" placeholder="Interface description or notes" />
                          <div class="fhint">Optional notes for this interface</div>
                        </div>
                        <div>
                          <label class="flabel">Auto-Start</label>
                          <div class="tgwrap">
                            <span class="tg" :class="{ on: formData.autostart }" role="switch" :aria-checked="formData.autostart" @click="formData.autostart = !formData.autostart"></span>
                            <span class="sbx">{{ formData.autostart ? 'Start on boot' : 'Manual start' }}</span>
                          </div>
                        </div>
                        <div>
                          <label class="flabel">Tunnel MTU</label>
                          <NumberInput v-model="formData.tun_mtu" :min="576" :max="9000" placeholder="1500" />
                          <div class="fhint">Default: 1500</div>
                        </div>
                      </div>

                      <!-- Row 2: security -->
                      <div class="adv4" style="margin-bottom:22px">
                        <div>
                          <label class="flabel">Cipher</label>
                          <ThemedSelect v-model="formData.cipher" :options="cipherOptions" />
                          <div class="fhint">Data encryption</div>
                        </div>
                        <div>
                          <label class="flabel">Auth Digest</label>
                          <ThemedSelect v-model="formData.auth" :options="authOptions" />
                          <div class="fhint">HMAC authentication</div>
                        </div>
                        <div>
                          <label class="flabel">Compression</label>
                          <ThemedSelect v-model="formData.compression" :options="compressionOptions" />
                          <div class="fhint">LZ4 recommended</div>
                        </div>
                        <div>
                          <label class="flabel">Log Verbosity</label>
                          <ThemedSelect v-model="formData.verbosity" :options="verbosityOptions" />
                          <div class="fhint">0=silent, 9=debug</div>
                        </div>
                      </div>

                      <!-- Certificate authority: a new one, or one of this site -->
                      <div v-if="formData.interface_mode !== 'client'" class="adv4" style="margin-bottom:22px">
                        <div style="grid-column:span 2">
                          <label class="flabel">Certificate Authority</label>
                          <AppListbox v-model="formData.ca_id" :options="caOptions" />
                          <div class="fhint">Existing CAs of this site can be shared between its servers</div>
                        </div>
                      </div>

                      <!-- Row 3: connection -->
                      <div class="adv4">
                        <div>
                          <label class="flabel">Keepalive Interval</label>
                          <NumberInput v-model="formData.keepalive_interval" :min="1" :max="3600" placeholder="10" />
                          <div class="fhint">Ping every N seconds</div>
                        </div>
                        <div>
                          <label class="flabel">Keepalive Timeout</label>
                          <NumberInput v-model="formData.keepalive_timeout" :min="10" :max="3600" placeholder="60" />
                          <div class="fhint">Restart after N sec</div>
                        </div>
                        <div v-if="formData.interface_mode !== 'client'">
                          <label class="flabel">Max Clients</label>
                          <NumberInput v-model="formData.max_clients" :min="1" :max="10000" placeholder="100" />
                          <div class="fhint">Concurrent limit</div>
                        </div>
                        <div v-if="formData.interface_mode !== 'client'">
                          <label class="flabel">Client-to-Client</label>
                          <div class="tgwrap">
                            <span class="tg" :class="{ on: formData.client_to_client }" role="switch" :aria-checked="formData.client_to_client" @click="formData.client_to_client = !formData.client_to_client"></span>
                            <span class="sbx">Allow inter-client</span>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>
                  </div>
                </div>

                <!-- Live preview pane -->
                <div class="prev-pane">
                  <div class="prev-inner">
                    <div class="prev-t">
                      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M8 9l-4 3 4 3M16 9l4 3-4 3M13 6l-2 12"/></svg>
                      server.conf preview
                    </div>
                    <div class="prev-file">/etc/openvpn/<b>{{ previewFileName }}</b></div>
                    <div class="code"><pre v-html="serverConfHtml"></pre></div>
                    <div class="prev-meta">
                      <span v-for="chip in previewMeta" :key="chip.k" class="prev-chip">{{ chip.k }} <b>{{ chip.v }}</b></span>
                    </div>
                    <div class="prev-stat" :class="{ bad: !previewValid }">
                      <span class="pdot"></span> {{ previewValid ? 'Valid configuration · ready to apply' : 'Fix the highlighted field' }}
                    </div>
                  </div>
                </div>
              </form>

              <!-- Footer -->
              <div class="foot">
                <span class="left"><span class="teal">&#9679;</span> {{ formData.interface_name || 'ovpn0' }}</span>
                <div class="btns">
                  <button v-if="page === 0" type="button" class="btn btn-ghost" @click="closeModal">Cancel</button>
                  <button v-if="page === 1" type="button" class="btn btn-ghost" @click="page = 0">Back</button>
                  <button
                    v-if="page === 0"
                    type="button"
                    class="btn btn-primary"
                    :disabled="!isFormValid"
                    @click="page = 1"
                  >
                    Continue
                  </button>
                  <button
                    v-else
                    type="button"
                    class="btn btn-primary"
                    :disabled="!isFormValid || creating"
                    @click="handleSubmit"
                  >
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
import { tr } from '@/i18n'
import { ref, computed, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  CheckIcon,
  ChevronDownIcon,
  InformationCircleIcon,
  AdjustmentsHorizontalIcon,
  XCircleIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { createOpenVPNInterface, getOpenVPNCAs } from '@/services/openvpnApi'
import { apiRequest } from '@/config/api'
import ThemedSelect from '@/components/ui/ThemedSelect.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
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

const creating = ref(false)
const selectedAgent = ref(null)

// Agents shown in the Target Agent dropdown, sorted alphabetically by label.
const sortedAgents = computed(() =>
  [...(props.agents ?? [])].sort((a, b) =>
    String(agentLabel(a)).localeCompare(String(agentLabel(b)), undefined, { sensitivity: 'base', numeric: true })
  )
)

// Select options
const protocolOptions = [
  { value: 'udp', label: tr('UDP (Recommended)') },
  { value: 'tcp', label: tr('TCP') }
]

// Advanced option select arrays
const cipherOptions = [
  { value: 'AES-256-GCM', label: tr('AES-256-GCM (Recommended)') },
  { value: 'AES-128-GCM', label: tr('AES-128-GCM') },
  { value: 'AES-256-CBC', label: tr('AES-256-CBC') },
  { value: 'AES-128-CBC', label: tr('AES-128-CBC') },
  { value: 'CHACHA20-POLY1305', label: tr('ChaCha20-Poly1305') }
]

const authOptions = [
  { value: 'SHA256', label: tr('SHA256 (Recommended)') },
  { value: 'SHA384', label: tr('SHA384') },
  { value: 'SHA512', label: tr('SHA512') },
  { value: 'SHA1', label: tr('SHA1 (Legacy)') }
]

const compressionOptions = [
  { value: 'none', label: tr('None (Recommended)') },
  { value: 'lz4-v2', label: tr('LZ4 v2') },
  { value: 'lz4', label: tr('LZ4') },
  { value: 'lzo', label: tr('LZO (Legacy)') }
]

const verbosityOptions = [
  { value: 0, label: tr('0 - Silent') },
  { value: 1, label: tr('1 - Minimal') },
  { value: 2, label: tr('2 - Low') },
  { value: 3, label: tr('3 - Normal (Default)') },
  { value: 4, label: tr('4 - Detailed') },
  { value: 5, label: tr('5 - Debug') },
  { value: 6, label: tr('6 - Verbose Debug') }
]

// Form Data
const formData = ref({
  agent_id: '',
  interface_name: 'ovpn0',
  interface_role: 'server',
  interface_mode: 'server',
  port: 1194,
  protocol: 'udp',
  server_network: '10.8.0.254/24',
  server_network_ipv6: '',
  dns_servers: '',
  push_routes: '',
  overlay_provider_interface_id: null,
  overlay_routing_policy: 'lowest_latency',
  // Advanced options
  tun_mtu: 1500,
  description: '',
  autostart: true,
  compression: 'none',
  cipher: 'AES-256-GCM',
  auth: 'SHA256',
  keepalive_interval: 10,
  keepalive_timeout: 60,
  max_clients: 100,
  client_to_client: false,
  verbosity: 3,
  ca_id: 0 // 0 = the site makes a new CA
})

// Certificate authorities of the selected site
const siteCAs = ref([])
const caOptions = computed(() => [
  { value: 0, label: tr('Create a new CA') },
  ...siteCAs.value.map(ca => ({ value: ca.id, label: ca.name }))
])
watch(() => formData.value.agent_id, async (agentId) => {
  formData.value.ca_id = 0
  siteCAs.value = []
  if (!agentId) return
  try {
    const { cas } = await getOpenVPNCAs({ agent_id: agentId })
    if (formData.value.agent_id === agentId) siteCAs.value = cas || []
  } catch (error) {
    showToast(tr('Could not load the certificate authorities: {0}', [error.message]), 'error')
  }
})

// Two-page layout: 0 = Configuration (basics/role/mode/network), 1 = Advanced.
const page = ref(0)

// Overlay provider interfaces
const overlayProviderInterfaces = ref([])

// Validation state
const portConflictWarning = ref('')
const nameConflictWarning = ref('')
const serverNetworkError = ref('')
const serverNetworkIPv6Error = ref('')
const networkInfo = ref(null)
const networkInfoIPv6 = ref(null)

// Computed values — scoped by the currently-selected agent so collisions
// are evaluated only against interfaces on the same network namespace.
const usedPorts = computed(() => {
  const agentId = formData.value.agent_id
  return props.existingInterfaces
    .filter(iface => !agentId || iface.agent_id === agentId)
    .map(iface => iface.listen_port)
    .filter(port => port && port > 0)
})

const usedNames = computed(() => {
  const agentId = formData.value.agent_id
  return props.existingInterfaces
    .filter(iface => !agentId || iface.agent_id === agentId)
    .map(iface => iface.interface_name)
})

// Overlay-clients role MUST link to a provider interface.
const overlayProviderError = computed(() => {
  if (formData.value.interface_role !== 'overlay_clients') return ''
  if (!formData.value.overlay_provider_interface_id) {
    return tr('Overlay clients must link to a provider interface.')
  }
  return ''
})

const isFormValid = computed(() => {
  const hasRequiredFields = formData.value.agent_id &&
                           formData.value.interface_name &&
                           formData.value.interface_role &&
                           formData.value.interface_mode

  if (overlayProviderError.value) return false

  const isClientMode = formData.value.interface_mode === 'client'

  if (isClientMode) {
    return hasRequiredFields
  }

  return hasRequiredFields &&
         formData.value.port &&
         formData.value.server_network &&
         !serverNetworkError.value
})

const getRoleModeLabel = computed(() => {
  const role = roles.find(r => r.id === formData.value.interface_role)
  const mode = modes.find(m => m.id === formData.value.interface_mode)
  if (role && mode) {
    return `${role.name} - ${mode.name}`
  }
  return ''
})

const getRoleModeDescription = computed(() => {
  const { interface_role, interface_mode } = formData.value
  const descriptions = {
    'server-server': tr('OpenVPN server listening for client connections.'),
    'server-client': tr('OpenVPN client connecting to a remote server.'),
    'server-hybrid': tr('OpenVPN server that also acts as client.'),
    'routing-server': tr('Site-to-site VPN listening for connections.'),
    'routing-client': tr('Site-to-site VPN connecting to remote site.'),
    'routing-hybrid': tr('Site-to-site VPN with bidirectional connections.'),
    'overlay_providers-server': tr('VPN Provider server for external VPN services.'),
    'overlay_providers-client': tr('VPN Provider client connecting to external VPN.'),
    'overlay_providers-hybrid': tr('VPN Provider with bidirectional connectivity.'),
    'overlay_clients-server': tr('Server for clients routing through providers.'),
    'overlay_clients-client': tr('Client connecting to overlay infrastructure.'),
    'overlay_clients-hybrid': tr('Overlay client with hybrid connectivity.')
  }
  return descriptions[`${interface_role}-${interface_mode}`] || tr('Select a role and mode.')
})

// Overlay routing policies
const overlayRoutingPolicies = [
  { id: 'lowest_latency', name: tr('Lowest Latency'), description: tr('Route through provider with lowest latency') },
  { id: 'round_robin', name: tr('Round Robin'), description: tr('Rotate between healthy providers') },
  { id: 'geo_nearest', name: tr('Geo Nearest'), description: tr('Route based on client country') },
  { id: 'manual', name: tr('Manual'), description: tr('Use specific provider peer') }
]

const overlayProviderInterfaceOptions = computed(() => {
  const items = overlayProviderInterfaces.value
    .map(iface => ({ value: iface.id, label: iface.display_name }))
    .sort((a, b) =>
      String(a.label ?? '').localeCompare(String(b.label ?? ''), undefined, { sensitivity: 'base', numeric: true })
    )
  return [{ value: null, label: tr('Select provider interface...') }, ...items]
})

const overlayRoutingPolicyOptions = overlayRoutingPolicies.map(policy => ({
  value: policy.id,
  label: policy.name
}))

// Roles. `nat` drives the live preview's redirect-gateway block.
const roles = [
  {
    id: 'server',
    name: tr('VPN Server'),
    description: tr('Standard OpenVPN server for remote client access'),
    nat: true
  },
  {
    id: 'routing',
    name: tr('Site-to-Site'),
    description: tr('Connect remote networks with transparent routing'),
    nat: false
  },
  {
    id: 'overlay_providers',
    name: tr('VPN Provider'),
    description: tr('Interface for external VPN provider connections'),
    nat: false
  },
  {
    id: 'overlay_clients',
    name: tr('Overlay Clients'),
    description: tr('Server for clients routing through providers'),
    nat: true
  }
]

// Modes
const modes = [
  // Client and hybrid mode are not offered for OpenVPN interfaces: there is
  // no remote endpoint, client certificate or client unit behind them. A
  // connection to a remote OpenVPN server is an OpenVPN exit (.ovpn import).
  {
    id: 'server',
    name: tr('Server Mode'),
    description: tr('Listen for incoming connections. To connect to a remote OpenVPN server, add it as an OpenVPN exit.')
  }
]

// ---- Live server.conf preview --------------------------------------------
const isClientMode = computed(() => formData.value.interface_mode === 'client')

const previewFileName = computed(() => `${formData.value.interface_name || 'ovpn0'}.conf`)

const natEnabledForRole = computed(() => {
  const role = roles.find(r => r.id === formData.value.interface_role)
  return role ? role.nat : false
})

const previewValid = computed(() => !serverNetworkError.value && !serverNetworkIPv6Error.value)

const prefixToMask = (p) => {
  if (p < 0 || p > 32) return '255.255.255.0'
  const m = p === 0 ? 0 : (~((1 << (32 - p)) - 1)) >>> 0
  return [(m >>> 24) & 255, (m >>> 16) & 255, (m >>> 8) & 255, m & 255].join('.')
}

const esc = (s) => String(s).replace(/[&<>]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;' }[c]))

const serverConfHtml = computed(() => {
  const proto = formData.value.protocol && formData.value.protocol.startsWith('tcp') ? 'tcp' : 'udp'
  const port = formData.value.port || 1194
  const mtu = formData.value.tun_mtu || 1500
  const roleName = roles.find(r => r.id === formData.value.interface_role)?.name || tr('VPN Server')
  const modeName = modes.find(m => m.id === formData.value.interface_mode)?.name || tr('Server Mode')
  const cipher = formData.value.cipher || 'AES-256-GCM'
  const auth = formData.value.auth || 'SHA256'

  const cmt = (t) => `<span class="cmt">${esc(t)}</span>`
  const kv = (k, v) => `<span class="key">${esc(k)}</span> <span class="val">${esc(v)}</span>`
  const flag = (k) => `<span class="key">${esc(k)}</span>`

  const L = []
  L.push(cmt(`# ${roleName} · ${modeName}`))
  L.push(kv('dev', 'tun'))
  L.push(kv('proto', proto))
  if (!isClientMode.value) L.push(kv('port', String(port)))
  if (!isClientMode.value && networkInfo.value) {
    const netAddr = networkInfo.value.network.split('/')[0]
    L.push(kv('server', `${netAddr} ${prefixToMask(networkInfo.value.prefix)}`))
  }
  if (networkInfoIPv6.value) {
    L.push(kv('server-ipv6', networkInfoIPv6.value.network))
  }
  L.push(kv('tun-mtu', String(mtu)))
  const dnsList = (formData.value.dns_servers || '').split(',').map(s => s.trim()).filter(Boolean)
  if (!isClientMode.value && dnsList.length) {
    dnsList.forEach(d => L.push(kv('push', `"dhcp-option DNS ${d}"`)))
  }
  const routeList = (formData.value.push_routes || '').split(',').map(s => s.trim()).filter(Boolean)
  if (!isClientMode.value && routeList.length) {
    routeList.forEach(r => L.push(kv('push', `"route ${r.split('/')[0]}"`)))
  }
  L.push('')
  L.push(cmt('# crypto'))
  L.push(kv('cipher', cipher))
  L.push(kv('auth', auth))
  if (formData.value.compression && formData.value.compression !== 'none') {
    L.push(kv('compress', formData.value.compression))
  }
  if (natEnabledForRole.value && !isClientMode.value) {
    L.push('')
    L.push(cmt('# NAT'))
    L.push(kv('push', '"redirect-gateway def1"'))
  }
  L.push('')
  L.push(kv('keepalive', `${formData.value.keepalive_interval || 10} ${formData.value.keepalive_timeout || 60}`))
  if (!isClientMode.value) L.push(kv('max-clients', String(formData.value.max_clients || 100)))
  if (!isClientMode.value && formData.value.client_to_client) L.push(flag('client-to-client'))
  L.push(flag('persist-key'))
  L.push(flag('persist-tun'))
  return L.join('\n')
})

const previewMeta = computed(() => {
  const proto = formData.value.protocol && formData.value.protocol.startsWith('tcp') ? 'tcp' : 'udp'
  return [
    { k: 'proto', v: proto },
    { k: 'port', v: String(formData.value.port || 1194) },
    { k: 'role', v: (formData.value.interface_role || 'server').split('_')[0] },
    { k: 'nat', v: natEnabledForRole.value ? 'on' : 'off' }
  ]
})

// Helper functions
const agentLabel = (agent) => {
  if (!agent) return ''
  // /api/v1/agents has no `name` field — fall back through id/hostname/location.
  return agent.id || agent.hostname || agent.location || ''
}

const suggestAvailablePort = () => {
  let port = 1194
  while (usedPorts.value.includes(port) && port < 65535) {
    port++
  }
  return port <= 65535 ? port : 1194
}

const suggestAvailableInterfaceName = () => {
  let index = 0
  let name = `ovpn${index}`
  while (usedNames.value.includes(name) && index < 100) {
    index++
    name = `ovpn${index}`
  }
  return index < 100 ? name : 'ovpn0'
}

const checkPortConflict = () => {
  const port = formData.value.port
  if (!port || port < 1) {
    portConflictWarning.value = ''
    return
  }
  // Scope by selected agent — same-port-on-different-agent is fine
  // (separate Linux network namespaces). Cross-protocol entries are
  // included via the merged existingInterfaces array.
  const agentId = formData.value.agent_id
  const conflictingInterface = props.existingInterfaces
    .filter(iface => !agentId || iface.agent_id === agentId)
    .find(iface => iface.listen_port === port)
  if (conflictingInterface) {
    const proto = conflictingInterface.protocol ? ` (${conflictingInterface.protocol})` : ''
    portConflictWarning.value = tr('Port {0} is already in use by "{1}"{2}. Suggested: {3}', [port, conflictingInterface.interface_name, proto, suggestAvailablePort()])
  } else {
    portConflictWarning.value = ''
  }
}

const checkNameConflict = () => {
  const name = formData.value.interface_name
  if (!name || !name.trim()) {
    nameConflictWarning.value = ''
    return
  }
  if (usedNames.value.includes(name)) {
    nameConflictWarning.value = tr('Name "{0}" is already in use. Suggested: {1}', [name, suggestAvailableInterfaceName()])
  } else {
    nameConflictWarning.value = ''
  }
}

const selectAgent = (agent) => {
  selectedAgent.value = agent
  formData.value.agent_id = agent.id
}

const selectMode = (modeId) => {
  formData.value.interface_mode = modeId
  if (modeId === 'client') {
    formData.value.port = 0
  } else if (!formData.value.port || formData.value.port === 0) {
    formData.value.port = suggestAvailablePort()
  }
}

// Parse IPv4 CIDR
const parseServerNetwork = () => {
  const input = formData.value.server_network
  serverNetworkError.value = ''
  networkInfo.value = null

  if (!input) return

  const match = input.match(/^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})\/(\d{1,2})$/)
  if (!match) {
    serverNetworkError.value = tr('Invalid format. Use IP/CIDR notation (e.g., 10.8.0.254/24)')
    return
  }

  const octets = [parseInt(match[1]), parseInt(match[2]), parseInt(match[3]), parseInt(match[4])]
  const prefix = parseInt(match[5])

  if (octets.some(o => o < 0 || o > 255)) {
    serverNetworkError.value = tr('Invalid IP address')
    return
  }

  if (prefix < 8 || prefix > 30) {
    serverNetworkError.value = tr('Prefix must be between /8 and /30')
    return
  }

  const interfaceIP = octets.join('.')
  const mask = ~((1 << (32 - prefix)) - 1) >>> 0
  const ipInt = (octets[0] << 24) + (octets[1] << 16) + (octets[2] << 8) + octets[3]
  const networkInt = (ipInt & mask) >>> 0
  const broadcastInt = (networkInt | ~mask) >>> 0

  const networkIP = [
    (networkInt >>> 24) & 255,
    (networkInt >>> 16) & 255,
    (networkInt >>> 8) & 255,
    networkInt & 255
  ].join('.')

  const firstHost = networkInt + 1
  const lastHost = broadcastInt - 1
  const interfaceIPInt = ipInt >>> 0

  const formatIP = (int) => [
    (int >>> 24) & 255,
    (int >>> 16) & 255,
    (int >>> 8) & 255,
    int & 255
  ].join('.')

  let clientRange = ''
  const totalHosts = lastHost - firstHost + 1
  let availableCount = totalHosts - 1

  if (interfaceIPInt === firstHost) {
    clientRange = `${formatIP(firstHost + 1)} - ${formatIP(lastHost)}`
  } else if (interfaceIPInt === lastHost) {
    clientRange = `${formatIP(firstHost)} - ${formatIP(lastHost - 1)}`
  } else if (interfaceIPInt > firstHost && interfaceIPInt < lastHost) {
    clientRange = `${formatIP(firstHost)} - ${formatIP(lastHost)}`
    availableCount = totalHosts - 1
  } else {
    serverNetworkError.value = tr('Interface IP must be within the network range')
    return
  }

  networkInfo.value = {
    interfaceIP,
    network: `${networkIP}/${prefix}`,
    clientRange,
    availableCount,
    prefix
  }
}

// Parse IPv6 CIDR
const parseServerNetworkIPv6 = () => {
  const input = formData.value.server_network_ipv6
  serverNetworkIPv6Error.value = ''
  networkInfoIPv6.value = null

  if (!input) return

  const match = input.match(/^([a-fA-F0-9:]+)\/(\d{1,3})$/)
  if (!match) {
    serverNetworkIPv6Error.value = tr('Invalid format. Use IPv6/prefix notation')
    return
  }

  const ipv6 = match[1]
  const prefix = parseInt(match[2])

  if (prefix < 48 || prefix > 126) {
    serverNetworkIPv6Error.value = tr('Prefix must be between /48 and /126')
    return
  }

  if (!ipv6.includes(':')) {
    serverNetworkIPv6Error.value = tr('Invalid IPv6 address format')
    return
  }

  networkInfoIPv6.value = {
    interfaceIP: ipv6,
    network: `${ipv6}/${prefix}`,
    prefix
  }
}

// Fetch overlay provider interfaces
const fetchOverlayProviderInterfaces = async () => {
  try {
    const allProviders = []

    // Fetch WireGuard overlay provider interfaces
    try {
      const { getProviderInterfaces } = await import('@/services/overlayApi.js')
      const wgData = await getProviderInterfaces()
      const wgInterfaces = (wgData.interfaces || []).map(iface => ({
        ...iface,
        vpn_type: 'wireguard',
        display_name: `${iface.interface_name} (${iface.agent_id}) [WireGuard]`
      }))
      allProviders.push(...wgInterfaces)
    } catch (err) {
      console.warn('Failed to fetch WireGuard overlay providers:', err)
    }

    // Fetch OpenVPN overlay provider interfaces
    try {
      const ovpnResponse = await apiRequest('/api/v1/openvpn/interfaces')
      const ovpnInterfacesList = ovpnResponse?.interfaces || []
      if (Array.isArray(ovpnInterfacesList)) {
        const ovpnInterfaces = ovpnInterfacesList
          .filter(iface => iface.interface_role === 'overlay_providers')
          .map(iface => ({
            ...iface,
            vpn_type: 'openvpn',
            display_name: `${iface.interface_name} (${iface.agent_id}) [OpenVPN]`
          }))
        allProviders.push(...ovpnInterfaces)
      }
    } catch (err) {
      console.warn('Failed to fetch OpenVPN overlay providers:', err)
    }

    overlayProviderInterfaces.value = allProviders
  } catch (err) {
    console.error('Failed to fetch overlay provider interfaces:', err)
  }
}

// Helper function to map interface_role to valid interface_type
const getInterfaceTypeFromRole = (role, mode) => {
  const typeMapping = {
    'server': 'server',
    'client': 'client',
    'routing': 'p2p',
    'overlay_providers': 'server',
    'overlay_clients': 'server'
  }
  return typeMapping[role] || 'server'
}

const closeModal = () => {
  emit('close')
}

const handleSubmit = async () => {
  if (!isFormValid.value) return

  const clientMode = formData.value.interface_mode === 'client'

  if (!clientMode && serverNetworkError.value) {
    showToast(tr('Please fix the server network configuration'), 'error')
    return
  }

  try {
    creating.value = true

    const push_dns = (!clientMode && formData.value.dns_servers)
      ? formData.value.dns_servers.split(',').map(s => s.trim()).filter(s => s)
      : []

    const push_routes = (!clientMode && formData.value.push_routes)
      ? formData.value.push_routes.split(',').map(s => s.trim()).filter(s => s)
      : []

    let payload = {
      agent_id: formData.value.agent_id,
      interface_name: formData.value.interface_name,
      interface_type: getInterfaceTypeFromRole(formData.value.interface_role, formData.value.interface_mode),
      interface_role: formData.value.interface_role,
      interface_mode: formData.value.interface_mode,
      device_type: 'tun',
      topology: 'subnet',
      // Advanced options
      tun_mtu: formData.value.tun_mtu || 1500,
      description: formData.value.description || '',
      autostart: formData.value.autostart,
      compress: formData.value.compression || 'none',
      cipher: formData.value.cipher || 'AES-256-GCM',
      auth_digest: formData.value.auth || 'SHA256',
      keepalive_interval: formData.value.keepalive_interval || 10,
      keepalive_timeout: formData.value.keepalive_timeout || 60,
      max_clients: formData.value.max_clients || 100,
      client_to_client: formData.value.client_to_client || false,
      log_verbosity: formData.value.verbosity || 3
    }

    if (!clientMode) {
      payload.listen_port = formData.value.port
      payload.protocol = formData.value.protocol
      payload.server_network = formData.value.server_network
      if (formData.value.ca_id) {
        payload.ca_id = formData.value.ca_id
      }
      if (formData.value.server_network_ipv6) {
        payload.server_network_ipv6 = formData.value.server_network_ipv6
      }
      if (push_dns.length > 0) {
        payload.push_dns = push_dns
      }
      if (push_routes.length > 0) {
        payload.push_routes = push_routes
      }
    } else {
      if (formData.value.server_network) {
        payload.server_network = formData.value.server_network
      }
      if (formData.value.server_network_ipv6) {
        payload.server_network_ipv6 = formData.value.server_network_ipv6
      }
    }

    if (formData.value.interface_role === 'overlay_clients') {
      const selectedProvider = overlayProviderInterfaces.value.find(
        i => i.id === formData.value.overlay_provider_interface_id
      )
      payload.overlay_provider_interface_id = formData.value.overlay_provider_interface_id
      payload.overlay_provider_vpn_type = selectedProvider?.vpn_type || null
      payload.overlay_routing_policy = formData.value.overlay_routing_policy
    }

    const response = await createOpenVPNInterface(payload)

    showToast(tr('OpenVPN interface "{0}" created successfully', [formData.value.interface_name]), 'success')
    emit('complete', response)
    closeModal()
  } catch (error) {
    console.error('Failed to create OpenVPN interface:', error)
    showToast(tr('Failed to create interface: {0}', [(error.message || tr('Unknown error'))]), 'error')
  } finally {
    creating.value = false
  }
}

// Initialize on modal open
watch(() => props.open, (isOpen) => {
  if (isOpen) {
    page.value = 0
    formData.value.port = suggestAvailablePort()
    formData.value.interface_name = suggestAvailableInterfaceName()
    parseServerNetwork()
    fetchOverlayProviderInterfaces()
    selectedAgent.value = null
  }
}, { immediate: true })
</script>

<style scoped>
/* Console "expert" reskin. Most design tokens (--teal, --line, --card, etc.)
   come from the global admin-kit theme. These three are not globally defined,
   so they are hardcoded here per the design spec. */
.dlg {
  --surface-3: rgba(127, 127, 127, .10);
  --ink-2: #0c1418;
  --teal-2: #19e0bd;
}

/* ===== SCRIM ===== */
.scrim {
  position: fixed;
  inset: 0;
  background: rgba(4, 8, 11, .7);
  backdrop-filter: blur(4px);
}

/* ===== DIALOG ===== */
.dlg {
  position: relative;
  z-index: 1;
  width: 1300px;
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
.dh {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  padding: 24px 34px;
  border-bottom: 1px solid var(--line);
  position: relative;
}
.dh::before {
  content: "";
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  background: linear-gradient(90deg, var(--teal), transparent 70%);
  opacity: .7;
}
.dh .gi {
  width: 48px;
  height: 48px;
  border-radius: 13px;
  background: rgba(234, 126, 32, .14);
  color: #EA7E20;
  display: flex;
  align-items: center;
  justify-content: center;
  flex: none;
}
.dh .gi :deep(svg) { width: 28px; height: 28px; }
.dh .k {
  font-family: var(--mono);
  font-size: 11px;
  letter-spacing: .16em;
  text-transform: uppercase;
  color: var(--teal);
  display: block;
  margin-bottom: 7px;
}
.dh .k .br { color: var(--fg-4); }
.dh-title {
  font-size: 21px;
  font-weight: 700;
  letter-spacing: -.015em;
  margin: 0;
  line-height: 1.15;
  color: var(--fg);
}
.dh-sub {
  font-size: 13.5px;
  color: var(--fg-2);
  margin: 5px 0 0;
}
.dh .x {
  position: absolute;
  top: 22px;
  right: 24px;
  width: 36px;
  height: 36px;
  border-radius: 10px;
  border: 1px solid var(--line-2);
  background: transparent;
  color: var(--fg-3);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
}
.dh .x:hover { border-color: var(--line-teal); color: var(--teal); }
.dh .x :deep(svg) { width: 17px; height: 17px; }

/* ===== GRID ===== */
.grid { display: grid; grid-template-columns: 1fr 360px; min-height: 0; }
.main { padding: 22px 34px 26px; min-width: 0; max-height: 84vh; overflow-y: auto; }
.prev-pane { border-left: 1px solid var(--line); background: var(--surface-2); }

/* page tabs */
.tabs2 {
  display: inline-flex;
  gap: 4px;
  padding: 4px;
  border: 1px solid var(--line-2);
  border-radius: 12px;
  background: var(--surface-2);
  margin-bottom: 4px;
}
.tabs2 button {
  font-family: var(--sans);
  font-size: 13px;
  font-weight: 600;
  color: var(--fg-3);
  background: transparent;
  border: 0;
  border-radius: 9px;
  padding: 8px 16px;
  cursor: pointer;
  transition: .2s;
}
.tabs2 button:hover { color: var(--fg); }
.tabs2 button.active { color: var(--ink-2); background: var(--teal); }

/* section */
.sec { padding-top: 26px; margin-top: 26px; border-top: 1px solid var(--line); }
.pg > .sec:first-child { padding-top: 22px; margin-top: 0; border-top: 0; }
.sec-t {
  font-size: 16px;
  font-weight: 700;
  letter-spacing: -.01em;
  margin: 0 0 18px;
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--fg);
}
.sec-t .n { font-family: var(--mono); font-size: 11px; color: var(--teal); font-weight: 600; }

/* top 3 cols */
.top3 { display: grid; grid-template-columns: 1fr 1.05fr 1.05fr; gap: 26px; }
.col-h { font-size: 14.5px; font-weight: 700; margin: 0 0 4px; color: var(--fg); }
.col-d { font-size: 12px; color: var(--fg-3); margin: 0 0 14px; }

/* form */
.nf { margin-bottom: 18px; }
.flabel { display: block; font-size: 13px; font-weight: 600; color: var(--fg); margin-bottom: 8px; }
.flabel .opt { color: var(--fg-4); font-weight: 400; }
.flabel .req { color: #f87171; }
.fhint { font-family: var(--mono); font-size: 11px; color: var(--fg-4); margin-top: 7px; }
.fhint.teal { color: var(--teal); }
.fhint.err-text { color: var(--danger-fg); }
.fhint.warn-text { color: var(--warn-fg); }
.inp {
  width: 100%;
  font-family: var(--sans);
  font-size: 14.5px;
  color: var(--fg);
  background: var(--surface-2);
  border: 1px solid var(--line-2);
  border-radius: 11px;
  padding: 12px 14px;
  outline: none;
  transition: .2s;
}
.inp.mono { font-family: var(--mono); font-size: 13.5px; }
.inp::placeholder { color: var(--fg-4); }
.inp:focus { border-color: var(--teal); box-shadow: 0 0 0 3px rgba(0, 205, 171, .16); }
.inp.err { border-color: var(--danger-fg); box-shadow: 0 0 0 3px rgba(238, 66, 61, .14); }
.inp.warn { border-color: var(--warn-fg); }

/* radio option cards */
.opts { display: flex; flex-direction: column; gap: 10px; }
.oc {
  position: relative;
  border: 1px solid var(--line-2);
  border-radius: 13px;
  background: var(--surface-2);
  padding: 14px 16px 14px 46px;
  cursor: pointer;
  transition: .2s;
}
.oc:hover { border-color: var(--line-teal); }
.oc.sel {
  border-color: var(--teal);
  background: rgba(0, 205, 171, .07);
  box-shadow: 0 0 0 1px var(--teal);
}
.oc .radio {
  position: absolute;
  left: 15px;
  top: 15px;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  border: 2px solid var(--line-2);
  transition: .2s;
}
.oc.sel .radio { border-color: var(--teal); }
.oc.sel .radio::after { content: ""; position: absolute; inset: 3px; border-radius: 50%; background: var(--teal); }
.oc h4 { font-size: 14px; font-weight: 600; margin: 0 0 4px; color: var(--fg); }
.oc p { font-size: 12px; line-height: 1.4; color: var(--fg-3); margin: 0; }
.modeinfo {
  border: 1px solid var(--line-teal);
  border-radius: 13px;
  background: rgba(0, 205, 171, .06);
  padding: 14px 16px;
  margin-top: 14px;
  display: flex;
  gap: 11px;
}
.modeinfo :deep(svg) { width: 16px; height: 16px; color: var(--teal); flex: none; margin-top: 2px; }
.modeinfo b { font-size: 13px; font-weight: 600; color: var(--teal); display: block; margin-bottom: 3px; }
.modeinfo p { font-size: 12.5px; color: var(--fg-2); margin: 0; line-height: 1.45; }

/* overlay box */
.overlay-box {
  margin-top: 14px;
  border: 1px solid var(--line-teal);
  border-radius: 13px;
  background: rgba(0, 205, 171, .05);
  padding: 14px 16px;
}
.overlay-box .ob-h {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--fg);
  margin-bottom: 12px;
}
.overlay-box .ob-h :deep(svg) { width: 16px; height: 16px; color: var(--teal); }

/* network 4-col */
.net4 { display: grid; grid-template-columns: repeat(4, 1fr); gap: 18px; }
.ipbox {
  border: 1px solid var(--line-teal);
  border-radius: 14px;
  background: rgba(0, 205, 171, .05);
  padding: 16px 20px;
  margin-top: 18px;
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 14px;
}
.ipbox .c { font-family: var(--mono); font-size: 12.5px; color: var(--fg-3); }
.ipbox .c b { display: block; color: var(--fg-2); font-weight: 500; font-size: 11px; margin-bottom: 5px; letter-spacing: .04em; }
.ipbox .chip { color: var(--teal); background: rgba(0, 205, 171, .12); border-radius: 6px; padding: 3px 8px; display: inline-block; }

/* advanced */
.adv4 { display: grid; grid-template-columns: repeat(4, 1fr); gap: 20px; }
.tgwrap { display: flex; flex-direction: column; gap: 9px; }
.tgwrap .sbx { font-family: var(--mono); font-size: 11px; color: var(--fg-4); }
.tg {
  width: 46px;
  height: 26px;
  border-radius: 9999px;
  background: var(--surface-3);
  position: relative;
  cursor: pointer;
  transition: .2s;
  border: 1px solid var(--line);
  flex: none;
}
.tg.on { background: var(--teal); border-color: var(--teal); }
.tg::after {
  content: "";
  position: absolute;
  top: 2px;
  left: 2px;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: #fff;
  transition: .2s;
  box-shadow: 0 1px 3px rgba(0, 0, 0, .4);
}
.tg.on::after { left: 22px; }

/* ===== PREVIEW PANE ===== */
.prev-inner {
  position: sticky;
  top: 0;
  padding: 24px;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  max-height: 84vh;
}
.prev-t {
  font-family: var(--mono);
  font-size: 11px;
  letter-spacing: .12em;
  text-transform: uppercase;
  color: var(--teal);
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}
.prev-t svg { width: 14px; height: 14px; }
.prev-file { font-family: var(--mono); font-size: 11px; color: var(--fg-4); margin-bottom: 12px; }
.prev-file b { color: var(--fg-2); font-weight: 500; }
/* Code block: theme-aware. The mock used `body.light` overrides which never
   fire in this app (it toggles a `.dark` class), so the preview would stay
   dark in light mode. Here the surface + syntax colors flip with `.dark`. */
.code {
  flex: 1;
  border: 1px solid var(--line);
  border-radius: 13px;
  background: #f1f6f5;
  padding: 16px;
  overflow: auto;
  min-height: 360px;
}
.dark .code { background: var(--ink-2); }
.code pre {
  margin: 0;
  font-family: var(--mono);
  font-size: 12px;
  line-height: 1.7;
  color: #3a4d54;
  white-space: pre-wrap;
  word-break: break-word;
}
.dark .code pre { color: #c3d1d8; }
.code :deep(.sect) { color: #EA7E20; font-weight: 600; }
.code :deep(.cmt) { color: var(--fg-4); }
.code :deep(.key) { color: var(--fg-3); }
.code :deep(.val) { color: var(--fg); }
.prev-meta { display: flex; gap: 8px; margin-top: 14px; flex-wrap: wrap; }
.prev-chip {
  font-family: var(--mono);
  font-size: 10.5px;
  color: var(--fg-2);
  background: var(--surface-3);
  border: 1px solid var(--line);
  border-radius: 7px;
  padding: 4px 9px;
}
.prev-chip b { color: var(--teal); font-weight: 600; }
.prev-stat {
  display: flex;
  align-items: center;
  gap: 9px;
  margin-top: 14px;
  font-family: var(--mono);
  font-size: 11.5px;
  color: var(--ok-fg);
}
.prev-stat.bad { color: var(--danger-fg); }
.prev-stat .pdot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--ok-fg);
  box-shadow: 0 0 8px var(--ok-fg);
}
.prev-stat.bad .pdot { background: var(--danger-fg); box-shadow: 0 0 8px var(--danger-fg); }

/* footer */
.foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 18px 34px;
  border-top: 1px solid var(--line);
  background: var(--surface-2);
}
.foot .left { font-family: var(--mono); font-size: 11.5px; color: var(--fg-4); }
.foot .left .teal { color: var(--teal); }
.foot .btns { display: flex; gap: 12px; }
.btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-family: var(--sans);
  font-weight: 600;
  font-size: 14px;
  border: 0;
  cursor: pointer;
  border-radius: 11px;
  padding: 11px 22px;
  transition: .2s;
}
.btn-ghost { background: transparent; color: var(--fg); border: 1px solid var(--line-2); }
.btn-ghost:hover { border-color: var(--line-teal); }
.btn-primary {
  background: var(--teal);
  color: var(--ink-2);
  box-shadow: 0 10px 24px -10px rgba(0, 205, 171, .6);
}
.btn-primary:hover { background: var(--teal-2); transform: translateY(-1px); }
.btn-primary:disabled { opacity: .45; cursor: not-allowed; box-shadow: none; transform: none; }
.btn :deep(svg) { width: 16px; height: 16px; }

/* ===== HEADLESS DROPDOWN (.dd) ===== */
.dd { position: relative; }
.dd-btn {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  font-family: var(--sans);
  font-size: 14.5px;
  color: var(--fg);
  background: var(--surface-2);
  border: 1px solid var(--line-2);
  border-radius: 11px;
  padding: 12px 14px;
  cursor: pointer;
  transition: .2s;
  text-align: left;
}
.dd-btn:hover { border-color: var(--line-teal); }
.dd.open .dd-btn { border-color: var(--teal); box-shadow: 0 0 0 3px rgba(0, 205, 171, .16); }
.dd-val { color: var(--fg-4); font-family: var(--mono); font-size: 13.5px; }
.dd.chosen .dd-val { color: var(--fg); }
.dd-ar { width: 15px; height: 15px; color: var(--fg-3); flex: none; transition: transform .2s; }
.dd.open .dd-ar { transform: rotate(180deg); color: var(--teal); }
.dd-menu {
  position: absolute;
  top: calc(100% + 8px);
  left: 0;
  right: 0;
  z-index: 30;
  background: var(--card);
  border: 1px solid var(--line-2);
  border-radius: 13px;
  padding: 6px;
  box-shadow: 0 24px 50px -20px rgba(0, 0, 0, .85), 0 0 0 1px rgba(0, 205, 171, .04);
  max-height: 280px;
  overflow: auto;
}
.dd-opt {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 11px 12px;
  border-radius: 9px;
  cursor: pointer;
  transition: .15s;
}
.dd-opt:hover,
.dd-opt.dd-active { background: rgba(0, 205, 171, .08); }
.dd-opt .dd-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--ok-fg);
  box-shadow: 0 0 6px var(--ok-fg);
  flex: none;
}
.dd-opt .dd-dot.off { background: var(--fg-4); box-shadow: none; }
.dd-opt b { font-family: var(--mono); font-size: 13px; font-weight: 600; color: var(--fg); display: block; }
.dd-opt .dd-ck { width: 16px; height: 16px; color: var(--teal); margin-left: auto; flex: none; opacity: 0; transition: .15s; }
.dd-opt.sel { background: rgba(0, 205, 171, .1); }
.dd-opt.sel .dd-ck { opacity: 1; }

@media (max-width: 1080px) {
  .grid { grid-template-columns: 1fr; }
  .prev-pane { border-left: 0; border-top: 1px solid var(--line); }
  .prev-inner { position: static; }
  .top3, .net4, .adv4 { grid-template-columns: 1fr 1fr; }
  .ipbox { grid-template-columns: 1fr 1fr; }
}
@media (max-width: 620px) {
  .top3, .net4, .adv4, .ipbox { grid-template-columns: 1fr; }
}
</style>
