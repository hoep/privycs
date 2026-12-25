<template>
  <!-- WireGuard Peer Edit Modal — Headless UI Dialog reskinned to the
       console design system (paged .tabs2 layout). Focus trap, ESC handler,
       ARIA wiring all from @headlessui/vue. -->
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" aria-labelledby="modal-title" @close="handleClose">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay transition-opacity" aria-hidden="true" />
      </TransitionChild>

      <div class="fixed inset-0 z-50 overflow-y-auto">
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
              <!-- Header -->
              <div class="dlg-head">
                <span class="gi">
                  <PencilIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> EDIT PEER <span class="br">]</span></span>
                  <DialogTitle as="h3" id="modal-title">
                    Edit Peer
                  </DialogTitle>
                  <p class="sub">
                    Update peer configuration for {{ peer?.peer_name || peer?.connection_name || 'peer' }}
                  </p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="handleClose">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <!-- Loading State -->
              <div v-if="loading" class="flex items-center justify-center py-12">
                <div class="inline-block h-8 w-8 animate-spin rounded-full border-2 border-solid border-[var(--teal)] border-r-transparent"></div>
                <span class="ml-3" style="color:var(--fg-3)">Loading peer data...</span>
              </div>

              <!-- Form -->
              <form v-else @submit.prevent="handleSubmit">
                <div class="dlg-body">
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Identity</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Keys</button>
                    <button type="button" :class="{ active: page === 2 }" @click="page = 2">Network</button>
                    <button type="button" :class="{ active: page === 3 }" @click="page = 3">Connectivity</button>
                  </div>

                  <!-- Quick-glance status pill (Connected/Disconnected) + country chip. -->
                  <div
                    v-if="peer?.is_connected !== undefined || peer?.country_code"
                    class="flex items-center gap-2 p-3 rounded-md mb-4"
                    :class="peer?.is_connected ? 'bg-success-50 dark:bg-success-900/20' : 'bg-error-50 dark:bg-error-900/20'"
                  >
                    <span class="flex h-2 w-2 rounded-full" :class="peer?.is_connected ? 'bg-success-500' : 'bg-error-500'"></span>
                    <span class="text-sm font-medium" :class="peer?.is_connected ? 'text-success-700 dark:text-success-300' : 'text-error-700 dark:text-error-300'">
                      {{ peer?.is_connected ? 'Connected' : 'Disconnected' }}
                    </span>
                    <span v-if="peer?.country_code" class="ml-auto inline-flex items-center gap-1.5 text-xs" style="color:var(--fg-3)">
                      <FlagIcon :country-code="peer.country_code" :show-tooltip="false" size="sm" />
                      <span class="font-mono uppercase">{{ peer.country_code }}</span>
                    </span>
                  </div>

                  <!-- PAGE 1: Identity & Access -->
                  <div v-show="page === 0" class="pg">
                    <!-- Peer Name & Peer Type -->
                    <div class="f2">
                      <div>
                        <label class="flabel">
                          Peer Name <span class="opt">(Optional)</span>
                        </label>
                        <input
                          v-model="formData.peer_name"
                          type="text"
                          class="inp"
                          placeholder="John's Laptop"
                        />
                        <div v-if="isProviderInterface && peerNameByteCount > 0" class="fhint">
                          {{ peerNameByteCount }}/15 bytes
                        </div>
                        <div v-if="peerNameValidation.error" class="fhint fhint-err">
                          {{ peerNameValidation.error }}
                        </div>
                      </div>

                      <div>
                        <PeerTypeSelector
                          v-model="formData.peer_type"
                          label="Device Type"
                          :show-preview="false"
                        />
                      </div>
                    </div>

                    <!-- User Assignment (hide for provider interfaces) -->
                    <div v-if="!isProviderInterface" style="margin-top:18px">
                      <label class="flabel">
                        Assigned User <span class="opt">(Optional)</span>
                      </label>
                      <Listbox v-model="formData.user_id" as="div">
                        <div class="relative">
                          <ListboxButton class="sel selbtn">
                            <span class="truncate">{{ selectedUserLabel }}</span>
                            <ChevronUpDownIcon class="selchev" aria-hidden="true" />
                          </ListboxButton>
                          <transition
                            enter-active-class="transition ease-out duration-100"
                            enter-from-class="transform opacity-0 scale-95"
                            enter-to-class="transform opacity-100 scale-100"
                            leave-active-class="transition ease-in duration-75"
                            leave-from-class="transform opacity-100 scale-100"
                            leave-to-class="transform opacity-0 scale-95"
                          >
                            <ListboxOptions class="seldrop">
                              <ListboxOption :value="''" v-slot="{ active, selected }" as="template">
                                <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                  <span class="truncate italic">No user assigned</span>
                                  <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                                </li>
                              </ListboxOption>
                              <ListboxOption v-for="user in sortedUsers" :key="user.id" :value="user.id" v-slot="{ active, selected }" as="template">
                                <li :class="['selopt', active ? 'selopt-active' : '', selected ? 'selopt-sel' : '']">
                                  <span class="min-w-0">
                                    <span class="block truncate">{{ user.display_name || user.email }}</span>
                                    <span class="block text-xs truncate" :class="active ? 'opacity-70' : 'text-text-secondary'">
                                      {{ user.email }} - {{ user.role }}
                                    </span>
                                  </span>
                                  <CheckIcon v-if="selected" class="selopt-check" aria-hidden="true" />
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                    </div>

                    <AccessUntilField v-if="!isProviderInterface" id="peer-access-until" v-model="formData.expires_local" style="margin-top:18px" />

                    <!-- Tunnel Type Selector -->
                    <div v-if="!isProviderInterface" style="margin-top:18px">
                      <div class="flabel">Tunnel Type</div>
                      <div class="opt-col" style="flex-direction:row">
                        <div
                          :class="['ocard', formData.tunnel_type === 'full' ? 'sel' : '']"
                          style="flex:1"
                          @click="selectTunnelType('full')"
                        >
                          <span class="radio"></span>
                          <h4>Full Tunnel</h4>
                          <p>Route all traffic through VPN (0.0.0.0/0)</p>
                        </div>

                        <div
                          :class="['ocard', formData.tunnel_type === 'split' ? 'sel' : '']"
                          style="flex:1"
                          @click="selectTunnelType('split')"
                        >
                          <span class="radio"></span>
                          <h4>Split Tunnel</h4>
                          <p>Route specific networks only</p>
                        </div>
                      </div>
                    </div>

                    <!-- Overlay Client Info (for overlay_clients interfaces) -->
                    <div v-if="isOverlayClientInterface" class="rounded-lg border border-info-200 dark:border-info-800 bg-info-50 dark:bg-info-900/20 p-4" style="margin-top:18px">
                      <div class="flex items-start">
                        <GlobeAltIcon class="h-5 w-5 text-info-500 mt-0.5" />
                        <div class="ml-3">
                          <h4 class="text-sm font-medium text-info-800 dark:text-info-400">VPN Exit Routing Client</h4>
                          <p class="mt-1 text-xs text-info-700 dark:text-info-300">
                            This peer is on an overlay clients interface and will be routed through VPN exit points.
                            Traffic routing is managed via the VPN Exit Routing configuration.
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- PAGE 2: Keys -->
                  <div v-show="page === 1" class="pg">
                    <!-- Keys Section (Read-only for edit mode) -->
                    <div>
                      <label class="flabel">Public Key</label>
                      <div class="flex items-center gap-2">
                        <input
                          :value="peer?.public_key || peer?.identifier"
                          type="text"
                          readonly
                          class="inp mono opacity-70 cursor-not-allowed"
                        />
                        <AppTooltip text="Copy public key">
                          <button
                            type="button"
                            @click="copyPublicKey"
                            class="inline-flex items-center rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3 py-2.5 text-sm font-medium text-text-secondary hover:text-text transition-colors"
                          >
                            <ClipboardDocumentIcon class="h-4 w-4" />
                          </button>
                        </AppTooltip>
                      </div>
                      <div class="fhint">Public key cannot be changed after creation</div>
                    </div>

                    <!-- WireGuard Interface IPs -->
                    <div class="f2" style="margin-top:18px">
                      <div>
                        <label class="flabel">Interface IP (IPv4)</label>
                        <input
                          v-model="formData.wg_interface_ip"
                          type="text"
                          class="inp mono"
                          placeholder="10.0.0.2/32"
                        />
                      </div>
                      <div>
                        <label class="flabel">Interface IP (IPv6)</label>
                        <input
                          v-model="formData.wg_interface_ipv6"
                          type="text"
                          class="inp mono"
                          placeholder="fd00::2/128"
                        />
                      </div>
                    </div>

                    <!-- Endpoint (for provider interfaces) -->
                    <div v-if="isProviderInterface" style="margin-top:18px">
                      <label class="flabel">Endpoint</label>
                      <input
                        v-model="formData.endpoint"
                        type="text"
                        class="inp mono"
                        placeholder="vpn.example.com:51820"
                      />
                      <div class="fhint">VPN provider server endpoint (hostname:port or IP:port)</div>
                    </div>
                  </div>

                  <!-- PAGE 3: Network -->
                  <div v-show="page === 2" class="pg">
                    <!-- Network Selector for Split Tunnel (routing interfaces) -->
                    <NetworkSelector
                      v-if="formData.tunnel_type === 'split' && isRoutingInterface"
                      v-model:serverNetworks="formData.server_networks"
                      v-model:peerNetworks="formData.peer_networks"
                      serverLabel="Server Networks"
                      peerLabel="Networks Behind Peer"
                      serverHelpText="Networks accessible through the VPN server. Added to the peer's AllowedIPs so traffic for these networks is routed through the WireGuard tunnel."
                      peerHelpText="Networks that exist behind this peer (e.g., a branch office LAN). Added to the server's routing table so traffic for these networks is sent through this peer's tunnel."
                    />

                    <!-- Allowed IPs — editable in BOTH full and split tunnel modes. -->
                    <div v-if="(isServerOrStandardInterface || isOverlayClientInterface) && !isProviderInterface">
                      <div class="flex items-center justify-between mb-1.5">
                        <AppTooltip text="The [Peer] AllowedIPs string the client's downloaded .conf file contains — what the client routes through the tunnel. Edit to change which networks are tunneled. Saved to peer.server_networks; the runtime config generator combines this with the v0.8.1.185 ::/0 default-claim to produce the final .conf value.">
                          <label class="flabel" style="margin-bottom:0">
                            Allowed IPs (in client .conf)
                          </label>
                        </AppTooltip>
                        <button
                          type="button"
                          @click="showAllowedIpsGenerator = true"
                          class="inline-flex items-center gap-2 rounded-md bg-[var(--teal)] px-3 py-1.5 text-xs font-semibold text-white shadow-sm hover:opacity-90 transition-colors"
                        >
                          Generate
                        </button>
                      </div>
                      <textarea
                        :value="formData.allowed_ips"
                        @input="setAllowedIps($event.target.value)"
                        rows="3"
                        class="inp mono"
                        placeholder="0.0.0.0/0, ::/0"
                      ></textarea>
                      <div class="fhint">
                        Edit to change which networks the client routes through the tunnel.
                        An empty value or "0.0.0.0/0, ::/0" yields full tunnel; specific
                        networks switch the peer to split tunnel automatically.
                        Cryptokey routing IPs (peer's own host IPs) come from the IPv4/IPv6 fields on the Keys page.
                      </div>
                    </div>

                    <!-- Full Tunnel Info -->
                    <div v-if="formData.tunnel_type === 'full' && !isProviderInterface" class="rounded-lg border border-info-200 dark:border-info-800 bg-info-50 dark:bg-info-900/20 p-4" style="margin-top:18px">
                      <div class="flex items-start">
                        <GlobeAltIcon class="h-5 w-5 text-info-500 mt-0.5" />
                        <div class="ml-3">
                          <h4 class="text-sm font-medium text-info-800 dark:text-info-400">Full Tunnel Mode</h4>
                          <p class="mt-1 text-xs text-info-700 dark:text-info-300">
                            {{ isOverlayClientInterface
                              ? 'All traffic from this peer will be routed through the VPN overlay exit provider (0.0.0.0/0, ::/0). Switch to Split Tunnel to define specific networks.'
                              : 'All traffic from this peer will be routed through the VPN server (0.0.0.0/0, ::/0).'
                            }}
                          </p>
                        </div>
                      </div>
                    </div>

                    <!-- AmneziaWG per-peer Jc/Jmin/Jmax override -->
                    <div style="margin-top:18px">
                      <PeerObfuscationOverrideSection
                        v-if="interfaceData?.obfuscation_enabled"
                        v-model="formData.obfuscation_overrides"
                        :parent-defaults="interfaceData?.obfuscation_config || {}"
                      />
                    </div>
                  </div>

                  <!-- PAGE 4: Connectivity -->
                  <div v-show="page === 3" class="pg">
                    <!-- Bypass Networks (only for overlay_clients interfaces, hidden when split tunnel shows AllowedIPs) -->
                    <BypassNetworkSelector
                      v-if="isOverlayClientInterface && formData.tunnel_type === 'full'"
                      v-model="formData.bypass_networks"
                    />

                    <!-- Excluded Networks (overlay_clients interfaces only) -->
                    <ExcludedNetworkSelector
                      v-if="isOverlayClientInterface"
                      v-model="formData.excluded_networks"
                      label="Excluded Networks"
                      helpText="Networks excluded from the VPN tunnel via CIDR subtraction. Traffic for these networks uses the client's local gateway instead of the VPN."
                    />

                    <!-- DNS Only flag (overlay routing exclusion) -->
                    <div v-if="isProviderInterface" class="flex items-start gap-3 p-3 rounded-md bg-surface-secondary">
                      <AppSwitch
                        v-model="formData.dns_only"
                        label="DNS Only"
                        description="Exclude this exit from standard overlay routing (geo, latency, round-robin, failover). It will still be available for DNS routing policies."
                      />
                    </div>

                    <!-- Persistent Keepalive -->
                    <div style="margin-top:18px">
                      <label class="flabel">Persistent Keepalive (seconds)</label>
                      <div class="flex items-center gap-3">
                        <NumberInput
                          v-model="formData.persistent_keepalive"
                          :min="0"
                          :max="65535"
                          placeholder="25"
                          class="w-32"
                        />
                        <button
                          type="button"
                          @click="formData.persistent_keepalive = 25"
                          class="text-xs hover:opacity-80"
                          style="color:var(--teal)"
                        >
                          Set recommended (25s)
                        </button>
                      </div>
                      <div class="fhint">0 to disable, 25 recommended for NAT traversal</div>
                    </div>

                    <p
                      v-if="!isOverlayClientInterface && !isProviderInterface"
                      class="text-[11.5px] text-[var(--fg-4)] py-2"
                    >
                      No additional connectivity options for this interface type. Persistent keepalive applies to all peers.
                    </p>
                  </div>

                  <!-- Error Message (always visible) -->
                  <div v-if="formError" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4 mt-4">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400 flex-shrink-0" aria-hidden="true" />
                      <div class="ml-3">
                        <p class="text-sm text-error-700 dark:text-error-400">{{ formError }}</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Action Buttons -->
                <div class="dlg-foot">
                  <span class="foot-hint">step {{ page + 1 }} of 4</span>
                  <div class="foot-btns">
                    <button v-if="page === 0" type="button" @click="handleClose" class="btn btn-ghost">Cancel</button>
                    <button v-else type="button" @click="page--" class="btn btn-ghost">Back</button>
                    <button
                      v-if="page < 3"
                      type="button"
                      @click="page++"
                      class="btn btn-primary"
                    >
                      Continue
                    </button>
                    <button
                      v-else
                      type="submit"
                      :disabled="saving || loading || loadFailed || !peerNameValidation.valid"
                      class="btn btn-primary"
                      :class="(saving || loading || loadFailed || !peerNameValidation.valid) ? 'btn-disabled' : ''"
                    >
                      <span v-if="saving" class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-solid border-current border-r-transparent"></span>
                      {{ saving ? 'Saving...' : 'Save Changes' }}
                    </button>
                  </div>
                </div>
              </form>

              <!-- Allowed IPs Generator Modal — rendered as a CHILD of this
                   DialogPanel so HeadlessUI's outside-click check treats
                   clicks inside the generator as inside this panel. -->
              <AllowedIpsGeneratorModal
                :open="showAllowedIpsGenerator"
                :initial-allowed-ips="formData.allowed_ips"
                :tunnel-type="formData.tunnel_type"
                @close="showAllowedIpsGenerator = false"
                @apply="handleAllowedIpsGenerated"
              />
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { tr } from '@/i18n'
import AccessUntilField from '@/components/vpn/AccessUntilField.vue'
import { expiryChange, toLocalInput } from '@/utils/accessUntil.js'
import { ref, computed, watch } from 'vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild,
  Listbox,
  ListboxButton,
  ListboxOption,
  ListboxOptions,
} from '@headlessui/vue'
import {
  PencilIcon,
  XMarkIcon,
  ExclamationCircleIcon,
  GlobeAltIcon,
  ClipboardDocumentIcon,
  ChevronUpDownIcon,
  UsersIcon
} from '@heroicons/vue/24/outline'
import { CheckIcon } from '@heroicons/vue/20/solid'
import { apiRequest } from '@/config/api'
import { listPeerBypassNetworks, replacePeerBypassNetworks, listPeerExcludedNetworks, replacePeerExcludedNetworks } from '@/services/overlayClientRoutingApi'
import PeerTypeSelector from '@/components/peers/PeerTypeSelector.vue'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '@/components/peers/ExcludedNetworkSelector.vue'
import PeerObfuscationOverrideSection from '@/components/peers/PeerObfuscationOverrideSection.vue'
import AllowedIpsGeneratorModal from '@/components/peers/AllowedIpsGeneratorModal.vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import { useToast } from '@/composables/useToast'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  peer: {
    type: Object,
    default: null
  },
  interfaceRole: {
    type: String,
    default: ''
  }
})

const emit = defineEmits(['close', 'updated'])

const { showToast } = useToast()
// Name an exit was renamed to during this edit (see save)
const renamedExitTo = ref('')
const loading = ref(false)
// Without the current values a save would overwrite what the dialog never saw.
const loadFailed = ref(false)
// The peer as the gateway has it, and the network lists loaded with it.
const loadedPeer = ref(null)
const loadedLists = ref({ tunnel_type: 'full', bypass_networks: '', excluded_networks: '' })
const saving = ref(false)
const formError = ref('')
// Paged (.tabs2) layout: 0 = Identity, 1 = Keys, 2 = Network, 3 = Connectivity.
const page = ref(0)
const showAllowedIpsGenerator = ref(false)
const handleAllowedIpsGenerated = (generatedIPs) => {
  setAllowedIps(generatedIPs)
  showAllowedIpsGenerator.value = false
}

const FULL_TUNNEL = '0.0.0.0/0, ::/0'
const splitList = (value) => String(value || '').split(/[\n,]/).map(v => v.trim()).filter(Boolean)
const isFullTunnel = (value) => splitList(value).every(c => c === '0.0.0.0/0' || c === '::/0')

// Tunnel type and Allowed IPs are the same setting: keep them in step.
const setAllowedIps = (value) => {
  formData.value.allowed_ips = value
  formData.value.tunnel_type = isFullTunnel(value) ? 'full' : 'split'
}
const selectTunnelType = (type) => {
  formData.value.tunnel_type = type
  if (type === 'full') formData.value.allowed_ips = FULL_TUNNEL
  else if (isFullTunnel(formData.value.allowed_ips)) formData.value.allowed_ips = ''
}
const users = ref([])
const interfaceData = ref(null)

// Peer name validation constants (for overlay_providers)
const PEER_NAME_MAX_BYTES = 15
const PEER_NAME_FORBIDDEN_CHARS = /[\/\s\0]/
const PEER_NAME_FORBIDDEN_START = /^[0-9]/

const formData = ref({
  peer_name: '',
  peer_type: 'client',
  user_id: '',
  expires_local: '',
  wg_interface_ip: '',
  wg_interface_ipv6: '',
  tunnel_type: 'full',
  server_networks: '',
  peer_networks: '',
  allowed_ips: '',
  endpoint: '',
  persistent_keepalive: 25,
  bypass_networks: '',
  excluded_networks: '',
  // dns_only flags an exit/peer as participating only in DNS routing policies,
  // excluded from overlay routing (geo, latency, round-robin, failover).
  // Required for parity with the row badge in UnifiedExitPointsView.
  dns_only: false,
  // AmneziaWG per-peer override of Jc/Jmin/Jmax. Loaded from peer data
  // on mount; null means inherit parent interface defaults.
  obfuscation_overrides: null,
})

// Computed: Interface role checks
const isProviderInterface = computed(() => {
  return props.interfaceRole === 'overlay_providers' || interfaceData.value?.interface_role === 'overlay_providers'
})

const isOverlayClientInterface = computed(() => {
  return props.interfaceRole === 'overlay_clients' || interfaceData.value?.interface_role === 'overlay_clients'
})

const isRoutingInterface = computed(() => {
  return props.interfaceRole === 'routing' || interfaceData.value?.interface_role === 'routing'
})

const isServerOrStandardInterface = computed(() => {
  const role = props.interfaceRole || interfaceData.value?.interface_role
  return role === 'server' || role === 'standard' || !role
})

// Alphabetically sorted user dropdown (A->Z, case-insensitive) by visible label.
const sortedUsers = computed(() =>
  [...(users.value ?? [])].sort((a, b) =>
    String(a.display_name || a.email || '').localeCompare(String(b.display_name || b.email || ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

// Computed: User label
const selectedUserLabel = computed(() => {
  if (!formData.value.user_id) return tr('No user assigned')
  const user = users.value.find(u => u.id === formData.value.user_id)
  return user ? (user.display_name || user.email) : tr('Unknown user')
})

// Computed: Peer name validation (strict only for overlay_providers)
const peerNameValidation = computed(() => {
  const name = formData.value.peer_name
  if (!name || name.trim() === '') {
    return { valid: true, error: '' }
  }

  if (!isProviderInterface.value) {
    return { valid: true, error: '' }
  }

  if (PEER_NAME_FORBIDDEN_CHARS.test(name)) {
    return { valid: false, error: tr('Name cannot contain / (slash), spaces or special characters') }
  }

  if (PEER_NAME_FORBIDDEN_START.test(name)) {
    return { valid: false, error: tr('Name should not start with a number') }
  }

  const byteLength = new TextEncoder().encode(name).length
  if (byteLength > PEER_NAME_MAX_BYTES) {
    return {
      valid: false,
      error: tr('Name too long: {0}/{1} bytes (max 15 bytes for Linux interface names)', [byteLength, PEER_NAME_MAX_BYTES])
    }
  }

  return { valid: true, error: '' }
})

const peerNameByteCount = computed(() => {
  const name = formData.value.peer_name
  if (!name) return 0
  return new TextEncoder().encode(name).length
})

// Load data when modal opens
watch(() => props.open, async (isOpen) => {
  if (isOpen && props.peer) {
    page.value = 0
    loading.value = true
    loadFailed.value = false
    formError.value = ''
    renamedExitTo.value = ''
    try {
      // The list the dialog was opened from may be old and lacks fields.
      const peer = await apiRequest(`/api/v1/peers/${props.peer.id}`)
      loadedPeer.value = peer

      try {
        const userData = await apiRequest('/api/v1/users')
        users.value = userData.users || []
      } catch (err) {
        console.warn('Could not load users:', err)
      }

      // Load interface data if we have interface_id
      if (peer.interface_id) {
        try {
          const interfaceResponse = await apiRequest(`/api/v1/interfaces/${peer.interface_id}`)
          interfaceData.value = interfaceResponse
        } catch (err) {
          console.warn('Could not load interface data:', err)
        }
      }

      // The address fields hold the peer's own addresses only. A router may
      // have none; the networks behind it are listed separately.
      const hosts = splitList(Array.isArray(peer.allowed_ips) ? peer.allowed_ips.join(',') : peer.allowed_ips)
        .concat(splitList(peer.wg_interface_ip))
        .filter(ip => !ip.includes('/') || ip.endsWith(ip.includes(':') ? '/128' : '/32'))
      const [ipv4 = ''] = hosts.filter(ip => !ip.includes(':'))
      const [ipv6 = ''] = hosts.filter(ip => ip.includes(':'))

      // server_networks is what the client routes through the VPN; empty or
      // 0.0.0.0/0, ::/0 means everything.
      const isRouting = interfaceData.value?.interface_role === 'routing' || props.interfaceRole === 'routing'
      const isSplitTunnel = !isFullTunnel(peer.server_networks) || (isRouting && !!splitList(peer.peer_networks).length)

      const next = {
        peer_name: peer.peer_name || '',
        peer_type: peer.peer_type || 'client',
        user_id: peer.user_id || '',
        expires_local: toLocalInput(peer.expires_at),
        wg_interface_ip: ipv4,
        wg_interface_ipv6: ipv6,
        tunnel_type: isSplitTunnel ? 'split' : 'full',
        server_networks: peer.server_networks || '',
        peer_networks: peer.peer_networks || '',
        allowed_ips: isSplitTunnel ? (peer.server_networks || '') : FULL_TUNNEL,
        endpoint: peer.endpoint || '',
        persistent_keepalive: peer.persistent_keepalive ?? 25,
        bypass_networks: '',
        excluded_networks: '',
        dns_only: peer.dns_only === true,
        // AWG per-peer override Jc/Jmin/Jmax (null if peer inherits).
        obfuscation_overrides: peer.obfuscation_overrides || null,
      }

      if (isOverlayClientInterface.value) {
        const bypassData = await listPeerBypassNetworks(peer.id, 'wireguard')
        next.bypass_networks = (bypassData?.networks || []).map(n => n.network).join(', ')
      }
      const excludedData = await listPeerExcludedNetworks(peer.id, 'wireguard')
      next.excluded_networks = (excludedData?.networks || []).map(n => n.network).join(', ')

      formData.value = next
      loadedLists.value = {
        tunnel_type: next.tunnel_type,
        expires_local: next.expires_local,
        bypass_networks: next.bypass_networks,
        excluded_networks: next.excluded_networks,
      }
    } catch (err) {
      console.error('Failed to load data:', err)
      loadFailed.value = true
      formError.value = tr('The current settings could not be loaded, so nothing can be saved: {0}', [err.message])
    } finally {
      loading.value = false
    }
  }
}, { immediate: true })

const copyPublicKey = async () => {
  const publicKey = props.peer?.public_key || props.peer?.identifier
  if (!publicKey) return
  try {
    await navigator.clipboard.writeText(publicKey)
    showToast(tr('Public key copied to clipboard'), 'success')
  } catch (err) {
    // Fallback for HTTP
    const textArea = document.createElement('textarea')
    textArea.value = publicKey
    document.body.appendChild(textArea)
    textArea.select()
    document.execCommand('copy')
    document.body.removeChild(textArea)
    showToast(tr('Public key copied to clipboard'), 'success')
  }
}

const handleClose = () => {
  formError.value = ''
  emit('close')
}

const handleSubmit = async () => {
  if (!props.peer?.id || loadFailed.value) return

  if (!peerNameValidation.value.valid) {
    formError.value = peerNameValidation.value.error
    return
  }

  const split = formData.value.tunnel_type === 'split'
  if (split && !isRoutingInterface.value && !isProviderInterface.value && !splitList(formData.value.allowed_ips).length) {
    formError.value = tr('Split tunnel needs at least one network in Allowed IPs')
    return
  }

  saving.value = true
  formError.value = ''

  try {
    // Build allowed_ips array
    const allowedIps = []
    if (formData.value.wg_interface_ip) {
      allowedIps.push(...formData.value.wg_interface_ip.split(',').map(ip => ip.trim()).filter(ip => ip))
    }
    if (formData.value.wg_interface_ipv6) {
      allowedIps.push(...formData.value.wg_interface_ipv6.split(',').map(ip => ip.trim()).filter(ip => ip))
    }

    const updateData = {
      peer_name: formData.value.peer_name,
      peer_type: formData.value.peer_type,
      user_id: formData.value.user_id || null,
      persistent_keepalive: formData.value.persistent_keepalive || 0,
      allowed_ips: allowedIps,
      dns_only: formData.value.dns_only === true,
      ...expiryChange(formData.value.expires_local, loadedLists.value.expires_local)
    }

    // Add endpoint for provider interfaces
    if (isProviderInterface.value && formData.value.endpoint) {
      updateData.endpoint = formData.value.endpoint
    }

    // server_networks is the client-side [Peer] AllowedIPs. It is not part of
    // allowed_ips, which the site uses to decide what belongs to this peer.
    if (isRoutingInterface.value) {
      if (split) {
        updateData.server_networks = formData.value.server_networks || ''
        updateData.peer_networks = formData.value.peer_networks || ''
      } else if (loadedLists.value.tunnel_type === 'split') {
        updateData.server_networks = FULL_TUNNEL
        updateData.peer_networks = ''
      }
    } else if (!isProviderInterface.value) {
      updateData.server_networks = split ? splitList(formData.value.allowed_ips).join(', ') : ''
    }

    // AWG per-peer override Jc/Jmin/Jmax — sent only when non-null so
    // omission stores SQL NULL (peer inherits parent interface). Server
    // UnmarshalJSON rejects any non-allowed AWG field at decode time.
    if (formData.value.obfuscation_overrides) {
      updateData.obfuscation_overrides = formData.value.obfuscation_overrides
    } else {
      // Explicit null clears any existing override on this peer.
      updateData.obfuscation_overrides = null
    }

    // An exit's name is its namespace and interface name on the site: the
    // general update refuses to change it, the rename endpoint renames both
    // on the agent first. An omitted name keeps the (renamed) stored one.
    const originalName = loadedPeer.value?.peer_name || props.peer.peer_name || props.peer.connection_name || ''
    const newName = (formData.value.peer_name || '').trim()
    if (props.peer.peer_type === 'vpn_exit' && newName && newName !== originalName) {
      // A retry after a failed update must not rename to the same name again.
      if (renamedExitTo.value !== newName) {
        await apiRequest(`/api/v1/peers/${props.peer.id}/rename`, {
          method: 'PUT',
          body: JSON.stringify({ new_peer_name: newName })
        })
        renamedExitTo.value = newName
      }
      delete updateData.peer_name
    }

    const updateResult = await apiRequest(`/api/v1/peers/${props.peer.id}`, {
      method: 'PUT',
      body: JSON.stringify(updateData)
    })

    // Handle bypass networks for overlay clients.
    //
    // The form holds the DESIRED SET, so it is sent as one PUT and the gateway
    // diffs it. Reading the current set here and applying the difference one
    // request at a time cost an agent push per difference -- each single-network
    // call pushes the peer's complete set and waits for the agent.
    //
    // The CIDR is the identity throughout: an earlier version of the removal loop
    // passed the row id, the backend saw `network: <numeric>`, matched no row, and
    // delete-from-edit-modal silently no-op'd so the entries reappeared next time
    // the modal opened. Sending the desired set removes that class of mistake --
    // there is no per-row addressing left to get wrong.
    if (isOverlayClientInterface.value && formData.value.bypass_networks !== loadedLists.value.bypass_networks) {
      const newNetworks = splitList(formData.value.bypass_networks)
      const result = await replacePeerBypassNetworks(props.peer.id, 'wireguard', newNetworks)
      if (result?.success === false) {
        throw new Error(result?.message || tr('Failed to update bypass networks'))
      }
    }

    // Excluded networks only exist in a full tunnel: a split tunnel drops them.
    // One PUT with the desired set -- see the bypass block above.
    const excluded = split ? '' : formData.value.excluded_networks
    if (excluded !== loadedLists.value.excluded_networks) {
      const newExclNetworks = splitList(excluded)
      const result = await replacePeerExcludedNetworks(props.peer.id, 'wireguard', newExclNetworks)
      if (result?.success === false) {
        throw new Error(result?.message || tr('Failed to update excluded networks'))
      }
    }

    // The gateway says whether the change reached the site.
    showToast(updateResult?.message || tr('{0} updated', [formData.value.peer_name || tr('Peer')]), 'success')
    emit('updated')
    emit('close')
  } catch (err) {
    console.error('Failed to update peer:', err)
    formError.value = err.message || tr('Failed to update peer')
    showToast(tr('Failed to update: {0}', [formError.value]), 'error')
  } finally {
    saving.value = false
  }
}
</script>
