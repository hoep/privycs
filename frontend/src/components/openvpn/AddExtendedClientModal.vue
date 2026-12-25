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
              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <UserPlusIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> OPENVPN CLIENT <span class="br">]</span></span>
                  <DialogTitle as="h3">Add OpenVPN Client (Extended)</DialogTitle>
                  <p class="sub">Full configuration options for OpenVPN client</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <form @submit.prevent="saveClient">
                <div class="dlg-body">
                  <!-- Page tabs -->
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Identity</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Network</button>
                    <button type="button" :class="{ active: page === 2 }" @click="page = 2">Connectivity</button>
                  </div>

                  <!-- PAGE 1: Identity -->
                  <div v-show="page === 0" class="pg" style="display:flex;flex-direction:column;gap:18px">
                    <!-- Template-First Mode: Select Template First -->
                    <div v-if="isTemplateFirstMode && templates.length > 0" style="padding:14px 16px;border:1px solid var(--line-teal);border-radius:11px;background:rgba(0,205,171,.08)">
                      <label class="flabel" style="color:var(--teal)">
                        Select Template <span class="req">*</span>
                      </label>
                      <p class="fhint" style="color:var(--teal);opacity:.85;margin-top:2px;margin-bottom:10px">Choose a template to auto-fill configuration</p>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn" style="border-color:var(--teal);border-width:2px">
                          <span class="truncate">{{ selectedTemplate ? selectedTemplate.template_name : 'Select a template to start' }}</span>
                          <ChevronDownIcon class="selchev" style="color:var(--teal)" aria-hidden="true" />
                        </MenuButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform scale-100"
                        >
                          <MenuItems class="seldrop">
                            <MenuItem v-for="template in sortedTemplates" :key="template.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="applyTemplateAndExitFirstMode(template)"
                                :class="['selopt', active ? 'selopt-active' : '']"
                                style="flex-direction:column;align-items:flex-start;gap:2px"
                              >
                                <span class="truncate" style="font-weight:600">{{ template.template_name }}</span>
                                <span class="truncate" style="font-size:11px;color:var(--fg-4)">
                                  {{ template.interface_name || 'Any Interface' }} - {{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
                                </span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <!-- No templates available in template-first mode -->
                    <div v-else-if="isTemplateFirstMode && templates.length === 0" style="padding:14px 16px;border:1px solid var(--warn-fg);border-radius:11px;background:rgba(245,158,11,.08);text-align:center">
                      <p class="fhint" style="color:var(--warn-fg);font-size:13px">No templates available</p>
                      <p class="fhint" style="margin-top:4px">Create a template first or continue with manual configuration</p>
                      <button type="button" @click="isTemplateFirstMode = false" class="fhint" style="color:var(--teal);margin-top:8px;cursor:pointer;background:transparent;border:0;padding:0">
                        Continue without template
                      </button>
                    </div>

                    <!-- Row 1: Client Name & Device Type -->
                    <div class="f2">
                      <div>
                        <label class="flabel">
                          Client Name <span class="req">*</span>
                        </label>
                        <input
                          v-model="formData.client_name"
                          type="text"
                          required
                          class="inp"
                          placeholder="John's Laptop"
                        />
                        <div class="fhint">Friendly name for this client</div>
                      </div>

                      <div>
                        <label class="flabel">Device Type</label>
                        <Menu as="div" class="relative">
                          <MenuButton class="sel selbtn">
                            <span class="flex items-center" style="gap:8px;min-width:0">
                              <PeerAvatar :peer-type="formData.client_type" size="sm" />
                              <span class="truncate">{{ getClientTypeLabel(formData.client_type) }}</span>
                            </span>
                            <ChevronDownIcon class="selchev" aria-hidden="true" />
                          </MenuButton>
                          <transition
                            enter-active-class="transition ease-out duration-100"
                            enter-from-class="transform opacity-0 scale-95"
                            enter-to-class="transform scale-100"
                          >
                            <MenuItems class="seldrop">
                              <MenuItem v-for="type in clientTypes" :key="type.value" v-slot="{ active }">
                                <button
                                  type="button"
                                  @click="formData.client_type = type.value"
                                  :class="['selopt', active ? 'selopt-active' : '']"
                                >
                                  <span class="flex items-center" style="gap:8px;min-width:0">
                                    <PeerAvatar :peer-type="type.value" size="sm" />
                                    <span class="truncate">{{ type.label }}</span>
                                  </span>
                                </button>
                              </MenuItem>
                            </MenuItems>
                          </transition>
                        </Menu>
                      </div>
                    </div>

                    <!-- Row 2: Interface Selection -->
                    <div>
                      <label class="flabel">
                        Interface <span class="req">*</span>
                      </label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate">{{ selectedInterfaceName || 'Select Interface' }}</span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform scale-100"
                        >
                          <MenuItems class="seldrop">
                            <MenuItem v-for="iface in sortedInterfaces" :key="iface.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="selectInterface(iface)"
                                :class="['selopt', active ? 'selopt-active' : '']"
                              >
                                <span class="truncate">{{ iface.interface_name }}</span>
                                <span class="truncate" style="font-size:11px;color:var(--fg-4)">{{ iface.interface_role || 'standard' }}</span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <!-- Row 3: Template Selection -->
                    <div v-if="availableTemplates.length > 0">
                      <label class="flabel">
                        Use Template <span class="opt">(Optional)</span>
                      </label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate">{{ selectedTemplate ? selectedTemplate.template_name : 'No template (manual)' }}</span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform scale-100"
                        >
                          <MenuItems class="seldrop">
                            <MenuItem v-slot="{ active }">
                              <button
                                type="button"
                                @click="clearTemplate"
                                :class="['selopt', active ? 'selopt-active' : '']"
                                style="font-style:italic"
                              >
                                No template (manual configuration)
                              </button>
                            </MenuItem>
                            <MenuItem v-for="template in sortedAvailableTemplates" :key="template.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="applyTemplate(template)"
                                :class="['selopt', active ? 'selopt-active' : '']"
                                style="flex-direction:column;align-items:flex-start;gap:2px"
                              >
                                <span class="truncate">{{ template.template_name }}</span>
                                <span class="truncate" style="font-size:11px;color:var(--fg-4)">
                                  {{ template.tunnel_type === 'full' ? 'Full tunnel' : 'Split tunnel' }}
                                </span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <!-- Row 4: User Assignment -->
                    <div>
                      <label class="flabel">
                        Assigned User <span class="opt">(Optional)</span>
                      </label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate">{{ selectedUserLabel || 'No user assigned' }}</span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform scale-100"
                        >
                          <MenuItems class="seldrop">
                            <MenuItem v-slot="{ active }">
                              <button
                                type="button"
                                @click="formData.user_id = ''"
                                :class="['selopt', active ? 'selopt-active' : '']"
                                style="font-style:italic"
                              >
                                No user assigned
                              </button>
                            </MenuItem>
                            <MenuItem v-for="user in sortedUsers" :key="user.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="formData.user_id = user.id"
                                :class="['selopt', active ? 'selopt-active' : '']"
                                style="flex-direction:column;align-items:flex-start;gap:2px"
                              >
                                <span class="truncate">{{ user.display_name || user.email }}</span>
                                <span v-if="user.role" class="truncate" style="font-size:11px;color:var(--fg-4)">{{ user.role }}</span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <!-- Access Duration -->
                    <div>
                      <label class="flabel">
                        Access Duration <span class="opt">(Optional)</span>
                      </label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate">{{ selectedDurationLabel }}</span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform scale-100"
                        >
                          <MenuItems class="seldrop">
                            <MenuItem v-slot="{ active }">
                              <button type="button" @click="formData.expires_in_hours = 0" :class="['selopt', active ? 'selopt-active' : '']">
                                Permanent (no expiry)
                              </button>
                            </MenuItem>
                            <MenuItem v-for="opt in durationOptions" :key="opt.value" v-slot="{ active }">
                              <button type="button" @click="formData.expires_in_hours = opt.value" :class="['selopt', active ? 'selopt-active' : '']">
                                {{ opt.label }}
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                      <div class="fhint">Client will be automatically disconnected after this duration</div>
                    </div>
                  </div>

                  <!-- PAGE 2: Network -->
                  <div v-show="page === 1" class="pg" style="display:flex;flex-direction:column;gap:18px">
                    <!-- IP Addresses Section -->
                    <div style="padding:16px;border:1px solid var(--line);border-radius:12px;background:var(--surface-2)">
                      <div class="sec-t" style="font-size:14px;margin-bottom:14px">Client IP Address</div>

                      <div class="f2">
                        <div>
                          <label class="flabel">
                            IP Address (IPv4) <span class="req">*</span>
                          </label>
                          <input
                            v-model="formData.static_ip"
                            type="text"
                            required
                            class="inp mono"
                            :placeholder="suggestedIP || '10.8.0.50'"
                          />
                          <div class="fhint">Client's IPv4 address in the VPN tunnel</div>
                        </div>

                        <div v-if="selectedInterfaceHasIPv6">
                          <label class="flabel">
                            IP Address (IPv6) <span class="opt">(Optional)</span>
                          </label>
                          <input
                            v-model="formData.static_ip_ipv6"
                            type="text"
                            class="inp mono"
                            :placeholder="suggestedIPv6 || 'fd00::2'"
                          />
                          <div class="fhint">Client's IPv6 address in the VPN tunnel</div>
                        </div>
                      </div>

                      <!-- Network info box -->
                      <div v-if="selectedInterfaceNetwork" class="fhint" style="margin-top:14px;padding:8px 10px;border-radius:8px;background:rgba(0,205,171,.08);color:var(--teal)">
                        <span style="font-weight:600">Network:</span> {{ selectedInterfaceNetwork }} | <span style="font-weight:600">Next Free:</span> {{ suggestedIP }}
                      </div>
                    </div>

                    <!-- Persistent Tunnel Toggle -->
                    <div style="display:flex;align-items:center;justify-content:space-between">
                      <div>
                        <div class="flabel" style="margin-bottom:2px">Persistent Tunnel</div>
                        <div class="fhint" style="margin-top:0">Keep connection active when device sleeps</div>
                      </div>
                      <AppSwitch v-model="formData.persistent_tunnel" size="md" />
                    </div>
                  </div>

                  <!-- PAGE 3: Connectivity -->
                  <div v-show="page === 2" class="pg" style="display:flex;flex-direction:column;gap:18px">
                    <!-- Network Selector for non-overlay_clients interfaces (routing, standard) -->
                    <NetworkSelector
                      v-if="!isOverlayClientInterface"
                      v-model:serverNetworks="formData.server_networks"
                      v-model:peerNetworks="formData.peer_networks"
                      serverLabel="Push Routes"
                      peerLabel="Networks Behind Peer"
                      serverHelpText="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask')."
                      peerHelpText="Networks that exist behind this client (e.g., a branch office LAN). The server routes traffic for these networks through this client's tunnel."
                    />

                    <!-- Bypass Networks (only for overlay_clients interfaces) -->
                    <BypassNetworkSelector
                      v-if="isOverlayClientInterface"
                      v-model="formData.bypass_networks"
                      label="Bypass Networks"
                      helpText="Networks that bypass the overlay/privacy tunnel and go directly to the ISP. Used for streaming services or geo-dependent content."
                    />

                    <!-- Excluded Networks (overlay_clients interfaces, or set by the template) -->
                    <ExcludedNetworkSelector
                      v-if="isOverlayClientInterface || selectedTemplate?.excluded_networks?.length"
                      v-model="formData.excluded_networks"
                      :vpn-subnet="selectedInterfaceNetwork"
                      label="Excluded Networks"
                      helpText="Networks routed via the client's local gateway, bypassing the VPN."
                    />

                    <!-- Push Routes with Calculator (for overlay_clients interfaces) -->
                    <div v-if="isOverlayClientInterface">
                      <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:8px">
                        <AppTooltip text="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask').">
                          <label class="flabel" style="margin-bottom:0">Push Routes</label>
                        </AppTooltip>
                        <button type="button" @click.stop="showCalculator = true" class="fhint" style="display:inline-flex;align-items:center;gap:4px;color:var(--teal);cursor:pointer;background:transparent;border:0;padding:0">
                          <CalculatorIcon class="h-4 w-4" />
                          Calculator
                        </button>
                      </div>
                      <textarea
                        v-model="formData.server_networks"
                        rows="3"
                        placeholder="route 192.168.1.0 255.255.255.0&#10;route 10.0.0.0 255.0.0.0"
                        class="inp mono"
                      ></textarea>
                      <div class="fhint">Client-specific routes (one per line, format: route &lt;network&gt; &lt;netmask&gt;)</div>
                    </div>
                  </div>

                  <!-- Error Message -->
                  <div v-if="formError" class="fhint fhint-err" style="display:flex;gap:8px;align-items:flex-start;margin-top:18px;padding:12px 14px;border:1px solid var(--warn-fg);border-radius:11px;background:rgba(245,158,11,.08)">
                    <ExclamationCircleIcon style="width:18px;height:18px;flex:none" aria-hidden="true" />
                    <span>{{ formError }}</span>
                  </div>
                </div>

                <!-- ================= FOOTER ================= -->
                <div class="dlg-foot">
                  <span class="foot-hint">step {{ page + 1 }} of 3</span>
                  <div class="foot-btns">
                    <button v-if="page === 0" type="button" @click="$emit('close')" class="btn btn-ghost">Cancel</button>
                    <button v-else type="button" @click="page--" class="btn btn-ghost">Back</button>
                    <button
                      v-if="page < 2"
                      type="button"
                      @click="page++"
                      class="btn btn-primary"
                    >
                      Continue
                    </button>
                    <button
                      v-else
                      type="submit"
                      :disabled="saving || !isFormValid"
                      class="btn btn-primary"
                      :class="(saving || !isFormValid) ? 'btn-disabled' : ''"
                    >
                      <span v-if="saving" class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-solid border-current border-r-transparent"></span>
                      {{ saving ? 'Creating...' : 'Create Client' }}
                    </button>
                  </div>
                </div>
              </form>

              <!-- Push Routes Calculator Modal — rendered as a CHILD of this
                   DialogPanel (not a sibling of the outer Dialog) so HeadlessUI's
                   parent.panel.contains(target) check returns true for clicks
                   inside the calculator. -->
              <AllowedIpsGeneratorModal
                :open="showCalculator"
                mode="openvpn"
                @close="showCalculator = false"
                @apply="applyCalculatorRoutes"
                @apply-excluded="applyCalculatorExcluded"
              />
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { ChevronDownIcon, ExclamationCircleIcon, XMarkIcon, UserPlusIcon } from '@heroicons/vue/24/outline'
import { CalculatorIcon } from '@heroicons/vue/24/solid'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '@/components/peers/ExcludedNetworkSelector.vue'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import AllowedIpsGeneratorModal from '@/components/peers/AllowedIpsGeneratorModal.vue'
import { apiRequest } from '@/config/api'
import { getOpenVPNInterfaces, createOpenVPNClient } from '@/services/openvpnApi'
import { listClientTemplates } from '@/services/openvpnClientTemplatesApi'
import { replacePeerBypassNetworks, replacePeerExcludedNetworks } from '@/services/overlayClientRoutingApi'
import { useToast } from '@/composables/useToast'
import { getAllPeerTypes } from '@/utils/peerTypeIcons.js'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'

interface OpenVPNInterface {
  id: number | string
  interface_name: string
  interface_role?: string
  interface_type?: string
  server_network?: string
  server_network_ipv6?: string
}

interface User {
  id: string
  email: string
  display_name?: string
  role?: string
}

interface ClientTemplate {
  id: number
  template_name: string
  client_type?: string
  tunnel_type?: string
  interface_id?: number | string
  push_routes?: string[]
  iroute?: string[]
  bypass_networks?: string[]
  excluded_networks?: string[]
}

const props = defineProps<{
  open: boolean
  users: User[]
  templateFirstMode?: boolean
}>()

// Local template-first mode state
const isTemplateFirstMode = ref(false)

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'created'): void
}>()

const { showToast } = useToast()

// Get all peer types for client type selection
const allPeerTypes = getAllPeerTypes()

// Access duration options
const durationOptions = [
  { value: 1, label: tr('1 hour') },
  { value: 4, label: tr('4 hours') },
  { value: 8, label: tr('8 hours') },
  { value: 24, label: tr('24 hours') },
  { value: 168, label: tr('7 days') },
  { value: 720, label: tr('30 days') },
]

// Form state
const showCalculator = ref(false)
const formData = ref({
  client_name: '',
  client_type: 'laptop',
  interface_id: '',
  user_id: '',
  static_ip: '',
  static_ip_ipv6: '',
  persistent_tunnel: true,
  server_networks: '',
  peer_networks: '',
  bypass_networks: '',
  excluded_networks: '',
  expires_in_hours: 0,
})

const selectedDurationLabel = computed(() => {
  if (!formData.value.expires_in_hours) return tr('Permanent (no expiry)')
  const opt = durationOptions.find(o => o.value === formData.value.expires_in_hours)
  return opt ? opt.label : tr('{0} hours', [formData.value.expires_in_hours])
})

const saving = ref(false)
const formError = ref('')
// Multi-page layout: 0 = Identity, 1 = Network, 2 = Routing.
const page = ref(0)
const interfaces = ref<OpenVPNInterface[]>([])
const templates = ref<ClientTemplate[]>([])
const selectedTemplate = ref<ClientTemplate | null>(null)
const suggestedIP = ref('')
// IPv6 next-free suggestion. Populated by suggestNextAvailableIP() after the
// IPv4 path completes. Bound to the IPv6 input's placeholder AND auto-filled
// into formData.static_ip_ipv6 so the create payload carries it without the
// user typing — same UX as IPv4. Without this, the IPv6 toggle was hint-only
// and clients shipped with NULL assigned_ip_ipv6 in the DB even on dual-stack
// interfaces.
const suggestedIPv6 = ref('')

// Client types using peer types system
const clientTypes = computed(() => allPeerTypes)

const getClientTypeLabel = (type: string) => {
  const found = allPeerTypes.find(t => t.value === type)
  return found ? found.label : tr('Other')
}

// Computed
const selectedInterfaceName = computed(() => {
  if (!formData.value.interface_id) return ''
  const iface = interfaces.value.find(i => String(i.id) === formData.value.interface_id)
  return iface?.interface_name || ''
})

const selectedUserLabel = computed(() => {
  if (!formData.value.user_id) return ''
  const user = props.users.find(u => u.id === formData.value.user_id)
  return user ? (user.display_name || user.email) : ''
})

const availableTemplates = computed(() => {
  if (!formData.value.interface_id) return templates.value
  return templates.value.filter(t => !t.interface_id || String(t.interface_id) === formData.value.interface_id)
})

const localeSort = (a: string, b: string) =>
  String(a).localeCompare(String(b), undefined, { sensitivity: 'base', numeric: true })

const sortedTemplates = computed(() =>
  [...(templates.value ?? [])].sort((a, b) => localeSort(a.template_name, b.template_name))
)

const sortedAvailableTemplates = computed(() =>
  [...(availableTemplates.value ?? [])].sort((a, b) => localeSort(a.template_name, b.template_name))
)

const sortedInterfaces = computed(() =>
  [...(interfaces.value ?? [])].sort((a, b) => localeSort(a.interface_name, b.interface_name))
)

const sortedUsers = computed(() =>
  [...(props.users ?? [])].sort((a, b) => localeSort(a.display_name || a.email, b.display_name || b.email))
)

const isOverlayClientInterface = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = interfaces.value.find(i => String(i.id) === formData.value.interface_id)
  return iface?.interface_role === 'overlay_clients'
})

const selectedInterfaceNetwork = computed(() => {
  if (!formData.value.interface_id) return ''
  const iface = interfaces.value.find(i => String(i.id) === formData.value.interface_id)
  return iface?.server_network || ''
})

const selectedInterfaceHasIPv6 = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = interfaces.value.find(i => String(i.id) === formData.value.interface_id)
  return Boolean(iface?.server_network_ipv6)
})

const isFormValid = computed(() => {
  if (!formData.value.interface_id) return false
  if (!formData.value.client_name || formData.value.client_name.length < 3) return false
  if (!formData.value.static_ip) return false
  return true
})

// Watch for interface changes to suggest next available IP
watch(() => formData.value.interface_id, async (newInterfaceId) => {
  if (newInterfaceId) {
    await suggestNextAvailableIP(newInterfaceId)
  }
})

// Reset form when modal opens
watch(() => props.open, async (isOpen) => {
  if (isOpen) {
    page.value = 0
    isTemplateFirstMode.value = props.templateFirstMode || false
    resetForm()
    await loadData()
  }
})

onMounted(async () => {
  if (props.open) {
    page.value = 0
    isTemplateFirstMode.value = props.templateFirstMode || false
    resetForm()
    await loadData()
  }
})

// Methods
const resetForm = () => {
  formData.value = {
    client_name: '',
    client_type: 'laptop',
    interface_id: '',
    user_id: '',
    static_ip: '',
    static_ip_ipv6: '',
    persistent_tunnel: true,
    server_networks: '',
    peer_networks: '',
    bypass_networks: '',
    excluded_networks: '',
    expires_in_hours: 0,
  }
  formError.value = ''
  selectedTemplate.value = null
  suggestedIP.value = ''
  suggestedIPv6.value = ''
}

// Exit template-first mode after template is applied
const applyTemplateAndExitFirstMode = (template: ClientTemplate) => {
  applyTemplate(template)
  isTemplateFirstMode.value = false
}

const selectInterface = (iface: OpenVPNInterface) => {
  formData.value.interface_id = String(iface.id)
}

const loadData = async () => {
  try {
    const [ifacesResponse, templatesResponse] = await Promise.all([
      getOpenVPNInterfaces(),
      listClientTemplates()
    ])
    // API returns { interfaces: [...] } for interfaces - filter for server type
    if (ifacesResponse && ifacesResponse.interfaces) {
      interfaces.value = ifacesResponse.interfaces.filter((i: OpenVPNInterface) => i.interface_type === 'server')
    } else {
      interfaces.value = []
    }

    // API returns { data: [...] } for templates
    templates.value = templatesResponse?.data || []
  } catch (error) {
    console.error('Failed to load data:', error)
  }
}

const applyTemplate = (template: ClientTemplate) => {
  selectedTemplate.value = template
  if (template.client_type) formData.value.client_type = template.client_type
  if (template.interface_id) formData.value.interface_id = String(template.interface_id)
  formData.value.server_networks = (template.push_routes || []).join(', ')
  formData.value.peer_networks = (template.iroute || []).join(', ')
  formData.value.bypass_networks = (template.bypass_networks || []).join(', ')
  formData.value.excluded_networks = (template.excluded_networks || []).join(', ')
}

const clearTemplate = () => {
  selectedTemplate.value = null
}

const suggestNextAvailableIP = async (interfaceId: string) => {
  try {
    const iface = interfaces.value.find(i => String(i.id) === interfaceId)
    if (!iface?.server_network || typeof iface.server_network !== 'string') return

    // Parse the network CIDR (e.g., 10.8.0.0/24)
    const networkMatch = iface.server_network.match(/^(\d+\.\d+\.\d+)\.(\d+)\/(\d+)$/)
    if (!networkMatch) return

    const networkPrefix = networkMatch[1]
    const usedIPs = new Set<number>()
    usedIPs.add(1) // .1 is typically the server

    // Fetch existing OpenVPN clients to find used IPs.
    // Field-name precedence (in this order, FIRST non-empty wins):
    //   assigned_ip   — what convertOpenVPNClientToResponse emits for
    //                   the configured static IP on the row (the
    //                   field that actually appears in this endpoint's
    //                   response shape; lives in OpenVPNClientResponse.AssignedIP)
    //   virtual_address — the runtime push (only set while the client
    //                   is connected; falls back to the configured IP otherwise)
    //   static_ip     — historical alias from older response shapes;
    //                   kept as last-resort fallback so any cached
    //                   payload from a third-party caller still works
    //
    // Pre-fix this list was `client.static_ip || client.virtual_address`
    // — `static_ip` is NOT what the gateway returns, so every client's
    // IP came back empty, the usedIPs set stayed at just `.1` (server),
    // and the next-free loop suggested `.2` every time, then the create
    // endpoint returned 409 Conflict if `.2` was already allocated.
    // User-reported in Issue #7 as the residual bug after v0.8.1.161
    // added the GET endpoint.
    try {
      const clients = await apiRequest(`/api/v1/openvpn/interfaces/${interfaceId}/clients`)
      if (clients) {
        const clientList = Array.isArray(clients) ? clients : (clients?.clients || [])
        clientList.forEach((client: any) => {
          const ip = client.assigned_ip || client.virtual_address || client.static_ip || ''
          const m = ip.match(new RegExp(`^${networkPrefix.replace(/\./g, '\\.')}\\.(\\d+)`))
          if (m) usedIPs.add(parseInt(m[1]))
        })
      }
    } catch (e) {
      // Fallback: just suggest .2 if API fails
    }

    // Find next available IP (start from .2)
    let chosenLastOctet = 0
    for (let i = 2; i <= 254; i++) {
      if (!usedIPs.has(i)) {
        suggestedIP.value = `${networkPrefix}.${i}`
        formData.value.static_ip = suggestedIP.value
        chosenLastOctet = i
        break
      }
    }

    // IPv6 next-free, derived from the same last-octet so v4 and v6 line up
    // 1:1 (matches what the gateway derives in buildOpenVPNCCDIPv6Fields and
    // the new server-side auto-derive in HandleCreateOpenVPNClient). Only
    // fires when the parent interface has server_network_ipv6 configured.
    suggestedIPv6.value = ''
    if (chosenLastOctet > 0 && iface.server_network_ipv6) {
      const v6Cidr = iface.server_network_ipv6
      // Strip "/<prefix>" suffix and split on "::" to get the network base.
      const [v6Addr] = v6Cidr.split('/')
      const colonIdx = v6Addr.indexOf('::')
      if (colonIdx >= 0) {
        // Build "<prefix>::<lastOctet-as-hex>" by reusing the IPv4 last
        // octet; this matches the deterministic mapping the backend uses.
        const v6Prefix = v6Addr.substring(0, colonIdx)
        const candidate = `${v6Prefix}::${chosenLastOctet.toString(16)}`
        suggestedIPv6.value = candidate
        formData.value.static_ip_ipv6 = candidate
      }
    }
  } catch (error) {
    console.error('Failed to suggest IP:', error)
  }
}

const applyCalculatorRoutes = (routes: string) => {
  formData.value.server_networks = routes
  showCalculator.value = false
}

const applyCalculatorExcluded = (excluded: string) => {
  formData.value.excluded_networks = excluded
}

const splitList = (text: string) => (text || '').split(/[\n,]/).map(v => v.trim()).filter(v => v)

const saveClient = async () => {
  if (!isFormValid.value) return

  saving.value = true
  formError.value = ''

  try {
    const payload: Record<string, any> = {
      client_name: formData.value.client_name,
      client_type: formData.value.client_type,
      user_id: formData.value.user_id || undefined,
      expires_at: formData.value.expires_in_hours > 0
        ? new Date(Date.now() + formData.value.expires_in_hours * 3600000).toISOString()
        : undefined,
      static_ip: formData.value.static_ip || undefined,
      static_ip_ipv6: formData.value.static_ip_ipv6 || undefined,
      persistent_tunnel: formData.value.persistent_tunnel
    }

    const pushRoutes = splitList(formData.value.server_networks)
    if (pushRoutes.length) payload.push_routes = pushRoutes
    const iroutes = splitList(formData.value.peer_networks)
    if (iroutes.length && !isOverlayClientInterface.value) payload.iroutes = iroutes

    const created = await createOpenVPNClient(formData.value.interface_id, payload)

    // These belong to the client's routing and need its id. The client exists by
    // now, so a failure is reported instead of offering "Create" again.
    if (created?.id) {
      const bypass = isOverlayClientInterface.value ? splitList(formData.value.bypass_networks) : []
      const excluded = splitList(formData.value.excluded_networks)
      try {
        if (bypass.length) await replacePeerBypassNetworks(created.id, 'openvpn', bypass)
        if (excluded.length) await replacePeerExcludedNetworks(created.id, 'openvpn', excluded)
      } catch (err: any) {
        showToast(tr('{0} was created, but its bypass or excluded networks were not saved: {1}. Edit the client to set them.', [payload.client_name, err.message]), 'error', 15000)
      }
    }

    emit('created')
  } catch (error: any) {
    console.error('Save client failed:', error)
    formError.value = error.message || tr('Failed to create client')
  } finally {
    saving.value = false
  }
}
</script>
