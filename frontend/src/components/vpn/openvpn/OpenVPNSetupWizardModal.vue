<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="closeWizard">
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
              <div class="wiz-head">
                <span class="gi">
                  <svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
                </span>
                <div>
                  <span class="k"><span class="br">[</span> OPENVPN · SETUP WIZARD <span class="br">]</span></span>
                  <h2 class="wiz-title">Create OpenVPN Interface</h2>
                  <p class="wiz-sub">Guided 3-step setup with a live server.conf preview.</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="closeWizard">
                  <XMarkIcon />
                </button>
              </div>

              <!-- Rail -->
              <div ref="railEl" class="rail">
                <div
                  v-for="(step, stepIdx) in steps"
                  :key="step.id"
                  class="rstep"
                  :class="{ active: stepIdx === currentStep, done: stepIdx < currentStep }"
                  @click="stepIdx <= currentStep && goToStep(stepIdx)"
                >
                  <span class="dot">
                    <CheckIcon v-if="stepIdx < currentStep" />
                    <template v-else>{{ stepIdx + 1 }}</template>
                  </span>
                  <span class="lab">{{ step.name }}</span>
                </div>
                <div class="rline" :style="railLineStyle"></div>
                <div class="rline fill" :style="railFillStyle"></div>
              </div>

              <!-- Grid: form pane + live preview pane -->
              <div class="dlg-grid">
                <div class="form-pane">
                  <!-- Step 1: Role & Mode -->
                  <div v-if="currentStep === 0" class="pane on">
                    <div class="step-h">
                      <h3>Select Interface Role &amp; Mode</h3>
                      <p>Choose the primary purpose and connection type for this OpenVPN interface.</p>
                    </div>

                    <div class="lab-s">Interface Role</div>
                    <div class="role-grid">
                      <div
                        v-for="role in roles"
                        :key="role.id"
                        class="ocard"
                        :class="{ sel: formData.interface_role === role.id }"
                        @click="formData.interface_role = role.id"
                      >
                        <span class="chk"><CheckIcon /></span>
                        <div class="ci" :style="{ background: role.iconBg, color: role.iconColor }">
                          <component :is="role.icon" />
                        </div>
                        <h4>{{ role.name }}</h4>
                        <p>{{ role.description }}</p>
                      </div>
                    </div>

                    <div class="lab-s">Interface Mode</div>
                    <div class="mode-grid">
                      <div
                        v-for="mode in modes"
                        :key="mode.id"
                        class="ocard mode"
                        :class="{ sel: formData.interface_mode === mode.id }"
                        @click="formData.interface_mode = mode.id"
                      >
                        <span class="chk"><CheckIcon /></span>
                        <h4>{{ mode.name }}</h4>
                        <p>{{ mode.description }}</p>
                      </div>
                    </div>

                    <!-- Role + Mode Combination Info -->
                    <div v-if="formData.interface_role && formData.interface_mode" class="combo">
                      <div class="ch"><InformationCircleIcon /> Configuration: {{ getRoleModeLabel }}</div>
                      <p>{{ getRoleModeDescription }}</p>
                    </div>

                    <!-- Overlay Provider Configuration (overlay_clients role) -->
                    <div v-if="formData.interface_role === 'overlay_clients'" class="combo overlay">
                      <div class="ch"><AdjustmentsHorizontalIcon /> Overlay Provider Configuration</div>

                      <div class="nf">
                        <label class="flabel">Provider Interface <span class="req">*</span></label>
                        <ThemedSelect
                          v-model="formData.overlay_provider_interface_id"
                          :options="overlayProviderInterfaceOptions"
                          placeholder="Select provider interface..."
                        />
                        <div v-if="!overlayProviderError" class="fhint">Link to any overlay_providers interface (WireGuard or OpenVPN)</div>
                        <div v-else class="fhint err-text">{{ overlayProviderError }}</div>
                      </div>

                      <div class="nf">
                        <label class="flabel">Routing Policy</label>
                        <ThemedSelect
                          v-model="formData.overlay_routing_policy"
                          :options="overlayRoutingPolicyOptions"
                          placeholder="Select routing policy..."
                        />
                        <div class="fhint">{{ overlayRoutingPolicies.find(p => p.id === formData.overlay_routing_policy)?.description }}</div>
                      </div>

                      <div v-if="overlayProviderInterfaces.length === 0" class="fhint err-text" style="display:flex;align-items:center;gap:7px;">
                        <XCircleIcon style="width:15px;height:15px;" />
                        No overlay provider interfaces found. Create a WireGuard or OpenVPN interface with overlay_providers role first.
                      </div>
                    </div>
                  </div>

                  <!-- Step 2: Basic Configuration -->
                  <div v-if="currentStep === 1" class="pane on">
                    <div class="step-h">
                      <h3>Basic Configuration</h3>
                      <p>Configure the fundamental interface settings.</p>
                    </div>

                    <!-- Agent (Headless UI dropdown, restyled .dd) -->
                    <div class="nf">
                      <label class="flabel">Target Agent <span class="req">*</span></label>
                      <Menu v-slot="{ open: ddOpen }" as="div" class="dd" :class="{ open: ddOpen, chosen: !!selectedAgent }">
                        <MenuButton class="dd-btn">
                          <span class="dd-val">{{ agentLabel(selectedAgent) || 'Select Agent' }}</span>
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
                      <div v-if="!formData.agent_id" class="fhint"><span class="teal">Agent selection required</span></div>
                      <div v-else class="fhint"><span class="ok">&#10003; {{ agentLabel(selectedAgent) }}</span></div>
                    </div>

                    <div class="nf2">
                      <div class="nf">
                        <label class="flabel">Interface Name <span class="req">*</span></label>
                        <input
                          v-model="formData.interface_name"
                          type="text"
                          class="inp mono"
                          :class="{ warn: nameConflictWarning }"
                          placeholder="ovpn0"
                          @input="checkNameConflict"
                        />
                        <div v-if="nameConflictWarning" class="fhint warn-text">{{ nameConflictWarning }}</div>
                        <div v-else class="fhint">Format: ovpn0, ovpn1, etc.</div>
                      </div>

                      <div v-if="!isClientMode" class="nf">
                        <label class="flabel">Listen Port <span class="req">*</span></label>
                        <NumberInput
                          v-model="formData.port"
                          :min="1"
                          :max="65535"
                          placeholder="1194"
                          @update:modelValue="checkPortConflict"
                        />
                        <div v-if="portConflictWarning" class="fhint warn-text">{{ portConflictWarning }}</div>
                        <div v-else class="fhint">Default 1194 (UDP) / 443 (TCP)</div>
                      </div>
                    </div>

                    <div class="nf2">
                      <div v-if="!isClientMode" class="nf">
                        <label class="flabel">Protocol</label>
                        <ThemedSelect
                          v-model="formData.protocol"
                          :options="protocolOptions"
                          placeholder="Select protocol"
                        />
                      </div>
                      <div class="nf">
                        <label class="flabel">Tunnel MTU</label>
                        <NumberInput
                          v-model="formData.tun_mtu"
                          :min="576"
                          :max="9000"
                          placeholder="1500"
                        />
                        <div class="fhint">1500 bytes default</div>
                      </div>
                    </div>

                    <!-- Server Network -->
                    <div class="nf">
                      <label class="flabel">
                        {{ isClientMode ? 'Internal Network (veth)' : 'Interface IP / Server Network' }}
                        <span v-if="!isClientMode" class="req">*</span>
                      </label>
                      <input
                        v-model="formData.server_network"
                        type="text"
                        class="inp mono"
                        :class="{ err: serverNetworkError }"
                        placeholder="10.8.0.254/24"
                        @input="parseServerNetwork"
                      />
                      <div v-if="serverNetworkError" class="fhint err-text">{{ serverNetworkError }}</div>
                      <div v-else-if="networkInfo" class="ipbox">
                        <div class="ih"><InformationCircleIcon /> Network details</div>
                        <div class="r">Interface IP: <span class="chip">{{ networkInfo.interfaceIP }}</span></div>
                        <div class="r">Network: <span class="chip">{{ networkInfo.network }}</span></div>
                        <div class="r">Client IP Range: <span class="chip">{{ networkInfo.clientRange }}</span></div>
                        <div class="r">Available IPs: <b>{{ networkInfo.availableCount }}</b></div>
                      </div>
                      <div v-else class="fhint">Enter the interface IP with CIDR notation (e.g. 10.8.0.254/24).</div>
                    </div>

                    <!-- IPv6 Server Network -->
                    <div class="nf">
                      <label class="flabel">IPv6 Interface IP / Server Network</label>
                      <input
                        v-model="formData.server_network_ipv6"
                        type="text"
                        class="inp mono"
                        :class="{ err: serverNetworkIPv6Error }"
                        placeholder="fd00:vpn::1/64"
                        @input="parseServerNetworkIPv6"
                      />
                      <div v-if="serverNetworkIPv6Error" class="fhint err-text">{{ serverNetworkIPv6Error }}</div>
                      <div v-else-if="networkInfoIPv6" class="ipbox">
                        <div class="ih"><InformationCircleIcon /> IPv6 details</div>
                        <div class="r">Interface IPv6: <span class="chip">{{ networkInfoIPv6.interfaceIP }}</span></div>
                        <div class="r">Network: <span class="chip">{{ networkInfoIPv6.network }}</span></div>
                      </div>
                      <div v-else class="fhint">Optional: IPv6 interface address with prefix (e.g. fd00:vpn::1/64)</div>
                    </div>
                  </div>

                  <!-- Step 3: Routing & Options -->
                  <div v-if="currentStep === 2" class="pane on">
                    <div class="step-h">
                      <h3>Routing &amp; Options</h3>
                      <p>Configure pushed routes, DNS, and connection options.</p>
                    </div>

                    <div class="nf2">
                      <div class="nf">
                        <label class="flabel">DNS Servers</label>
                        <input
                          v-model="formData.dns_servers"
                          type="text"
                          class="inp mono"
                          placeholder="1.1.1.1, 8.8.8.8"
                        />
                        <div class="fhint">Comma-separated DNS server IPs to push to clients</div>
                      </div>
                      <div class="nf">
                        <label class="flabel">Push Routes</label>
                        <input
                          v-model="formData.push_routes"
                          type="text"
                          class="inp mono"
                          placeholder="192.168.1.0/24, 10.0.0.0/8"
                        />
                        <div class="fhint">Comma-separated routes to push to clients</div>
                      </div>
                    </div>

                    <div class="nf2">
                      <div class="nf">
                        <label class="flabel">Description</label>
                        <input
                          v-model="formData.description"
                          type="text"
                          class="inp"
                          placeholder="Optional notes"
                        />
                        <div class="fhint">Interface notes</div>
                      </div>
                      <div class="nf">
                        <label class="flabel">Auto-Start on boot</label>
                        <div class="autorow">
                          <span
                            class="tg"
                            :class="{ on: formData.autostart }"
                            role="switch"
                            :aria-checked="formData.autostart"
                            @click="formData.autostart = !formData.autostart"
                          ></span>
                          <b>{{ formData.autostart ? 'Enabled — start with the system' : 'Disabled' }}</b>
                        </div>
                        <div class="fhint">Start on boot</div>
                      </div>
                    </div>

                    <div v-if="!isClientMode" class="nf2">
                      <div class="nf">
                        <label class="flabel">TLS Protection</label>
                        <ThemedSelect
                          v-model="formData.tls_mode"
                          :options="tlsModeOptions"
                          placeholder="Select TLS protection"
                        />
                        <div v-if="!agentSupportsV2" class="fhint">tls-crypt-v2 hidden: this agent's OpenVPN is below 2.5.</div>
                        <div v-else class="fhint">TLS-Crypt-v2: per-client keys, best obfuscation; needs OpenVPN &ge; 2.5 clients.</div>
                      </div>
                    </div>

                    <!-- Obfuscation / Stealth (TCP-443) — uses already-wired protocol+port fields -->
                    <div v-if="!isClientMode" class="divider"></div>
                    <div v-if="!isClientMode" class="obf" :class="{ on: formData.obfuscation }">
                      <div class="obf-head">
                        <div class="obf-tt">
                          <ShieldCheckIcon />
                          <div>
                            <div class="obf-title">Stealth Mode <span class="obf-tag">DPI bypass</span></div>
                            <div class="obf-desc">Disguise the tunnel as ordinary HTTPS traffic — forces TCP transport on port 443 so deep-packet inspection and port blocks see only a normal TLS connection.</div>
                          </div>
                        </div>
                        <span
                          class="tg"
                          :class="{ on: formData.obfuscation }"
                          role="switch"
                          :aria-checked="formData.obfuscation"
                          @click="toggleObfuscation"
                        ></span>
                      </div>
                      <div v-if="formData.obfuscation" class="obf-params">
                        <span class="prev-chip">proto <b>tcp</b></span>
                        <span class="prev-chip">port <b>443</b></span>
                        <span class="prev-chip">tls <b>on</b></span>
                      </div>
                    </div>
                  </div>

                  <!-- Step 4: Review -->
                  <div v-if="currentStep === 3" class="pane on">
                    <div class="step-h">
                      <h3>Review Configuration</h3>
                      <p>Verify your settings before creating the interface.</p>
                    </div>

                    <div class="rev">
                      <div class="r">
                        <div class="k">Role &amp; Mode</div>
                        <div class="v">{{ getRoleModeLabel }}</div>
                      </div>
                      <div class="r">
                        <div class="k">Agent</div>
                        <div class="v">{{ agentLabel(selectedAgent) || '—' }}</div>
                      </div>
                      <div class="r">
                        <div class="k">Interface Name</div>
                        <div class="v">{{ formData.interface_name || '—' }}</div>
                      </div>
                      <div v-if="!isClientMode" class="r">
                        <div class="k">Listen Port</div>
                        <div class="v">{{ formData.protocol.toUpperCase() }}:{{ formData.port }}</div>
                      </div>
                      <div class="r">
                        <div class="k">Server Network (IPv4)</div>
                        <div class="v">
                          {{ formData.server_network || '—' }}
                          <span v-if="networkInfo" class="dim"> (Interface: {{ networkInfo.interfaceIP }})</span>
                        </div>
                      </div>
                      <div v-if="formData.server_network_ipv6" class="r">
                        <div class="k">Server Network (IPv6)</div>
                        <div class="v">
                          {{ formData.server_network_ipv6 }}
                          <span v-if="networkInfoIPv6" class="dim"> (Interface: {{ networkInfoIPv6.interfaceIP }})</span>
                        </div>
                      </div>
                      <div v-if="formData.dns_servers" class="r">
                        <div class="k">DNS Servers</div>
                        <div class="v">{{ formData.dns_servers }}</div>
                      </div>
                      <div v-if="formData.push_routes" class="r">
                        <div class="k">Push Routes</div>
                        <div class="v">{{ formData.push_routes }}</div>
                      </div>
                      <div class="r">
                        <div class="k">MTU</div>
                        <div class="v">{{ formData.tun_mtu || 1500 }} bytes</div>
                      </div>
                      <div v-if="!isClientMode" class="r">
                        <div class="k">Stealth Mode</div>
                        <div class="v"><span class="badge">{{ formData.obfuscation ? 'Enabled (HTTPS / TCP 443)' : 'Disabled' }}</span></div>
                      </div>
                      <div class="r">
                        <div class="k">Auto-Start</div>
                        <div class="v"><span class="badge">{{ formData.autostart ? 'Enabled' : 'Disabled' }}</span></div>
                      </div>
                      <div v-if="formData.description" class="r">
                        <div class="k">Description</div>
                        <div class="v">{{ formData.description }}</div>
                      </div>
                      <template v-if="formData.interface_role === 'overlay_clients'">
                        <div class="r">
                          <div class="k">Provider Interface</div>
                          <div class="v">{{ overlayProviderInterfaces.find(i => i.id === formData.overlay_provider_interface_id)?.display_name || 'Not selected' }}</div>
                        </div>
                        <div class="r">
                          <div class="k">Routing Policy</div>
                          <div class="v">{{ overlayRoutingPolicies.find(p => p.id === formData.overlay_routing_policy)?.name || formData.overlay_routing_policy }}</div>
                        </div>
                      </template>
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
                      <span class="pdot"></span> {{ previewValid ? 'Valid configuration' : 'Fix the highlighted field' }}
                    </div>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="foot">
                <span class="left">step <b>{{ currentStep + 1 }}</b> of {{ steps.length }} · {{ steps[currentStep]?.name }}</span>
                <div class="btns">
                  <button v-if="currentStep === 0" type="button" class="btn btn-ghost" @click="closeWizard">Cancel</button>
                  <button v-if="currentStep > 0" type="button" class="btn btn-ghost" @click="previousStep">Back</button>
                  <button
                    v-if="currentStep < steps.length - 1"
                    type="button"
                    class="btn btn-primary"
                    :disabled="!canProceed"
                    @click="nextStep"
                  >
                    Continue
                  </button>
                  <button
                    v-else
                    type="button"
                    class="btn btn-primary"
                    :disabled="creating"
                    @click="createInterface"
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
import { ref, computed, watch, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { Dialog, DialogPanel, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  CheckIcon,
  InformationCircleIcon,
  ChevronDownIcon,
  ServerIcon,
  ShareIcon,
  GlobeAltIcon,
  CloudIcon,
  AdjustmentsHorizontalIcon,
  XCircleIcon,
  XMarkIcon,
  ShieldCheckIcon
} from '@heroicons/vue/24/outline'
import { createOpenVPNInterface } from '@/services/openvpnApi'
import { apiRequest } from '@/config/api'
import { supportsTLSCryptV2 } from '@/utils/openvpnVersion'
import ThemedSelect from '@/components/ui/ThemedSelect.vue'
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

// Steps. The configuration form is split across two steps (basic settings, then
// routing/options starting at DNS) so neither pane needs scrolling.
const steps = [
  { id: 'role-mode', name: tr('Role & Mode') },
  { id: 'config', name: tr('Configuration') },
  { id: 'options', name: tr('Routing & Options') },
  { id: 'review', name: tr('Review') }
]

const currentStep = ref(0)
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

// Whether the selected agent's OpenVPN supports tls-crypt-v2 (>= 2.5).
// Defaults to true so we never false-block; only positively-detected old
// agents have the option hidden. Complements the agent-side backstop.
const agentSupportsV2 = ref(true)

const tlsModeOptions = computed(() => {
  const opts = [
    { value: 'none', label: tr('None') },
    { value: 'tls-auth', label: tr('TLS-Auth') },
    { value: 'tls-crypt', label: tr('TLS-Crypt') },
    { value: 'tls-crypt-v2', label: tr('TLS-Crypt-v2') }
  ]
  return agentSupportsV2.value ? opts : opts.filter(o => o.value !== 'tls-crypt-v2')
})

// Form Data
const formData = ref({
  agent_id: '',
  interface_name: 'ovpn0',
  interface_role: '',
  interface_mode: 'server', // the only mode OpenVPN interfaces support
  port: 1194,
  protocol: 'udp',
  server_network: '10.8.0.254/24',
  server_network_ipv6: '',
  dns_servers: '',
  push_routes: '',
  tls_mode: 'tls-crypt-v2',
  overlay_provider_interface_id: null,
  overlay_routing_policy: 'lowest_latency',
  // Essential advanced options
  tun_mtu: 1500,
  description: '',
  autostart: true,
  // Stealth Mode (DPI bypass): when enabled the interface runs over TCP on
  // port 443 so it is indistinguishable from ordinary HTTPS. Uses only the
  // already-wired protocol + listen_port fields — no extra backend payload.
  obfuscation: false
})

// Snapshot of protocol/port before Stealth Mode was toggled on, so disabling
// it restores the operator's previous transport choice instead of guessing.
const preObfuscation = ref({ protocol: 'udp', port: 1194 })

// Overlay provider interfaces
const overlayProviderInterfaces = ref([])

// Port conflict warning
const portConflictWarning = ref('')

// Name conflict warning
const nameConflictWarning = ref('')

// Network validation state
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

const isClientMode = computed(() => {
  return formData.value.interface_mode === 'client'
})

// Overlay-clients role MUST link to a provider interface. Used both as
// an inline error and as a step-progression gate.
const overlayProviderError = computed(() => {
  if (formData.value.interface_role !== 'overlay_clients') return ''
  if (!formData.value.overlay_provider_interface_id) {
    return tr('Overlay clients must link to a provider interface.')
  }
  return ''
})

const canProceed = computed(() => {
  if (currentStep.value === 0) {
    if (!formData.value.interface_role || !formData.value.interface_mode) return false
    // overlay_clients role can't advance without a provider link.
    if (overlayProviderError.value) return false
    return true
  }
  if (currentStep.value === 1) {
    if (isClientMode.value) {
      return formData.value.agent_id && formData.value.interface_name
    }
    return formData.value.agent_id &&
           formData.value.interface_name &&
           formData.value.port &&
           formData.value.server_network
  }
  return true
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
    'server-server': tr('OpenVPN server listening for client connections. Clients route all traffic through the VPN.'),
    'server-client': tr('OpenVPN client connecting to a remote server. Unusual configuration for server role.'),
    'server-hybrid': tr('OpenVPN server that also acts as client to another server. Useful for cascading VPNs.'),
    'routing-server': tr('Site-to-site VPN listening for connections. Routes between local and remote networks.'),
    'routing-client': tr('Site-to-site VPN connecting to remote site. Establishes network-to-network tunnel.'),
    'routing-hybrid': tr('Site-to-site VPN with bidirectional connections. Both sites can initiate the tunnel.'),
    'overlay_providers-server': tr('VPN Provider server listening for connections from external VPN services.'),
    'overlay_providers-client': tr('VPN Provider client connecting to external VPN services.'),
    'overlay_providers-hybrid': tr('VPN Provider with bidirectional connectivity.'),
    'overlay_clients-server': tr('Server for end-users whose traffic routes through overlay providers.'),
    'overlay_clients-client': tr('Client connecting to overlay routing infrastructure.'),
    'overlay_clients-hybrid': tr('Overlay client with hybrid connectivity to provider interfaces.')
  }
  return descriptions[`${interface_role}-${interface_mode}`] || tr('Select a role and mode to see configuration details.')
})

// Overlay routing policies
const overlayRoutingPolicies = [
  { id: 'lowest_latency', name: tr('Lowest Latency'), description: tr('Route through provider with lowest latency') },
  { id: 'round_robin', name: tr('Round Robin'), description: tr('Rotate between healthy providers') },
  { id: 'geo_nearest', name: tr('Geo Nearest'), description: tr('Route based on client country') },
  { id: 'manual', name: tr('Manual'), description: tr('Use specific provider peer') }
]

const overlayProviderInterfaceOptions = computed(() => {
  return overlayProviderInterfaces.value
    .map(iface => ({
      value: iface.id,
      label: iface.display_name
    }))
    .sort((a, b) =>
      String(a.label ?? '').localeCompare(String(b.label ?? ''), undefined, { sensitivity: 'base', numeric: true })
    )
})

const overlayRoutingPolicyOptions = overlayRoutingPolicies.map(policy => ({
  value: policy.id,
  label: policy.name
}))

// Roles — NAT-enabled roles drive the live preview's routing block.
const roles = [
  {
    id: 'server',
    name: tr('VPN Server'),
    description: tr('Standard OpenVPN server for remote client access'),
    icon: ServerIcon,
    iconBg: 'rgba(0,205,171,.1)',
    iconColor: 'var(--teal)',
    nat: true
  },
  {
    id: 'routing',
    name: tr('Site-to-Site'),
    description: tr('Connect remote networks and offices with transparent routing'),
    icon: ShareIcon,
    iconBg: 'rgba(0,205,171,.1)',
    iconColor: 'var(--teal)',
    nat: false
  },
  {
    id: 'overlay_providers',
    name: tr('VPN Provider'),
    description: tr('Interface for external VPN provider connections.'),
    icon: GlobeAltIcon,
    iconBg: 'rgba(234,126,32,.14)',
    iconColor: '#EA7E20',
    nat: false
  },
  {
    id: 'overlay_clients',
    name: tr('Overlay Clients'),
    description: tr('Server for clients that route through external VPN providers.'),
    icon: CloudIcon,
    iconBg: 'rgba(0,205,171,.1)',
    iconColor: 'var(--teal)',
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
const previewFileName = computed(() => `${formData.value.interface_name || 'ovpn0'}.conf`)

const natEnabledForRole = computed(() => {
  const role = roles.find(r => r.id === formData.value.interface_role)
  return role ? role.nat : false
})

const previewValid = computed(() => !serverNetworkError.value && !serverNetworkIPv6Error.value)

// Convert a CIDR prefix length into a dotted netmask for the `server` directive.
const prefixToMask = (p) => {
  if (p < 0 || p > 32) return '255.255.255.0'
  const m = p === 0 ? 0 : (~((1 << (32 - p)) - 1)) >>> 0
  return [(m >>> 24) & 255, (m >>> 16) & 255, (m >>> 8) & 255, m & 255].join('.')
}

const esc = (s) => String(s).replace(/[&<>]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;' }[c]))

const serverConfHtml = computed(() => {
  const proto = formData.value.protocol && formData.value.protocol.startsWith('tcp') ? 'tcp' : 'udp'
  const port = formData.value.port || (proto === 'tcp' ? 443 : 1194)
  const mtu = formData.value.tun_mtu || 1500
  const roleName = roles.find(r => r.id === formData.value.interface_role)?.name || tr('VPN Server')
  const modeName = modes.find(m => m.id === formData.value.interface_mode)?.name || tr('Server Mode')

  const cmt = (t) => `<span class="cmt">${esc(t)}</span>`
  const kv = (k, v) => `<span class="key">${esc(k)}</span> <span class="val">${esc(v)}</span>`
  const flag = (k) => `<span class="key">${esc(k)}</span>`

  const L = []
  L.push(cmt(`# ${roleName} · ${modeName}`))
  if (formData.value.obfuscation) L.push(cmt('# stealth: disguised as HTTPS'))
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
  L.push('')
  L.push(cmt('# crypto'))
  L.push(kv('cipher', 'AES-256-GCM'))
  L.push(kv('auth', 'SHA256'))
  L.push(kv('tls-version-min', '1.2'))
  if (formData.value.obfuscation) L.push(kv('tls-crypt', 'tls-crypt.key'))
  if (natEnabledForRole.value && !isClientMode.value) {
    L.push('')
    L.push(cmt('# NAT / routing'))
    L.push(kv('push', '"redirect-gateway def1"'))
  }
  const dnsList = (formData.value.dns_servers || '').split(',').map(s => s.trim()).filter(Boolean)
  if (!isClientMode.value && dnsList.length) {
    L.push('')
    L.push(cmt('# pushed DNS'))
    dnsList.forEach(d => L.push(kv('push', `"dhcp-option DNS ${d}"`)))
  }
  L.push('')
  L.push(kv('keepalive', '10 120'))
  L.push(flag('persist-key'))
  L.push(flag('persist-tun'))
  return L.join('\n')
})

const previewMeta = computed(() => {
  const proto = formData.value.protocol && formData.value.protocol.startsWith('tcp') ? 'tcp' : 'udp'
  const port = formData.value.port || (proto === 'tcp' ? 443 : 1194)
  return [
    { k: 'proto', v: proto },
    { k: 'port', v: String(port) },
    { k: 'role', v: (formData.value.interface_role || 'server').split('_')[0] },
    { k: 'stealth', v: formData.value.obfuscation ? 'on' : 'off' }
  ]
})

// Stealth Mode toggle: snapshot the current transport on enable, restore on
// disable. Stealth == OpenVPN over TCP/443 (looks like HTTPS).
const toggleObfuscation = () => {
  formData.value.obfuscation = !formData.value.obfuscation
  if (formData.value.obfuscation) {
    preObfuscation.value = { protocol: formData.value.protocol, port: formData.value.port }
    formData.value.protocol = 'tcp'
    formData.value.port = 443
  } else {
    formData.value.protocol = preObfuscation.value.protocol || 'udp'
    formData.value.port = preObfuscation.value.port || suggestAvailablePort()
  }
  checkPortConflict()
}

// Helper functions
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
  // Scope conflict check by selected agent — distinct agents have
  // separate network stacks so port reuse is allowed across agents.
  // Cross-protocol entries are included (props.existingInterfaces is the
  // merged WG+OpenVPN+IPSec list when invoked through UnifiedAddInterfaceModal).
  const agentId = formData.value.agent_id
  const conflictingInterface = props.existingInterfaces
    .filter(iface => !agentId || iface.agent_id === agentId)
    .find(iface => iface.listen_port === port)
  if (conflictingInterface) {
    const suggestedPort = suggestAvailablePort()
    const proto = conflictingInterface.protocol ? ` (${conflictingInterface.protocol})` : ''
    portConflictWarning.value = tr('Port {0} is already in use by "{1}"{2}. Suggested: {3}', [port, conflictingInterface.interface_name, proto, suggestedPort])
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
    const suggestedName = suggestAvailableInterfaceName()
    nameConflictWarning.value = tr('Name "{0}" is already in use. Suggested: {1}', [name, suggestedName])
  } else {
    nameConflictWarning.value = ''
  }
}

// Parse IPv4 CIDR and calculate network info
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
    serverNetworkError.value = tr('Invalid IP address. Each octet must be 0-255')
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
    clientRange = `${formatIP(firstHost)} - ${formatIP(interfaceIPInt - 1)}, ${formatIP(interfaceIPInt + 1)} - ${formatIP(lastHost)}`
  } else {
    serverNetworkError.value = tr('Interface IP must be within the network range')
    return
  }

  networkInfo.value = {
    interfaceIP,
    network: `${networkIP}/${prefix}`,
    clientRange,
    availableCount,
    firstHost: formatIP(firstHost),
    lastHost: formatIP(lastHost),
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
    serverNetworkIPv6Error.value = tr('Invalid format. Use IPv6/prefix notation (e.g., fd00:vpn::1/64)')
    return
  }

  const ipv6 = match[1]
  const prefix = parseInt(match[2])

  if (prefix < 48 || prefix > 126) {
    serverNetworkIPv6Error.value = tr('Prefix must be between /48 and /126 for VPN use')
    return
  }

  if (!ipv6.includes(':')) {
    serverNetworkIPv6Error.value = tr('Invalid IPv6 address format')
    return
  }

  const parts = ipv6.split('::')
  let networkPrefix = ipv6
  if (parts.length === 2) {
    networkPrefix = parts[0] || '0'
  }

  networkInfoIPv6.value = {
    interfaceIP: ipv6,
    network: `${networkPrefix}::/${prefix}`,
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
    overlayProviderInterfaces.value = []
  }
}

// Helper function to map interface_role to valid interface_type
const getInterfaceTypeFromRole = (role, mode) => {
  const typeMapping = {
    'server': 'server',
    'client': 'client',
    'routing': 'p2p',
    'overlay': mode === 'client' ? 'client' : 'server',
    'overlay_providers': 'server',
    'overlay_clients': 'server'
  }
  return typeMapping[role] || 'server'
}

// Methods
// The /api/v1/agents payload keys agents by `id` (with a `hostname`/`location`)
// and has NO `name` field — so render a robust label instead of agent.name,
// which would be undefined and show a blank row in the picker.
const agentLabel = (agent) => {
  if (!agent) return ''
  return agent.id || agent.hostname || agent.location || ''
}

const selectAgent = (agent) => {
  selectedAgent.value = agent
  formData.value.agent_id = agent.id
}

// Probe the selected agent's OpenVPN version and hide tls-crypt-v2 when it is
// positively below 2.5. On any error the option stays available (the agent
// backstop still enforces the real requirement).
const checkAgentOpenVPNVersion = async (agentId) => {
  if (!agentId) {
    agentSupportsV2.value = true
    return
  }
  try {
    const status = await apiRequest(`/api/v1/admin/agent/${agentId}/vpn-software/status`)
    agentSupportsV2.value = supportsTLSCryptV2(status?.openvpn?.version)
  } catch (err) {
    console.warn('Failed to fetch OpenVPN version for agent:', err)
    agentSupportsV2.value = true
  }
}

watch(() => formData.value.agent_id, (agentId) => {
  checkAgentOpenVPNVersion(agentId)
})

watch(agentSupportsV2, (supported) => {
  if (!supported && formData.value.tls_mode === 'tls-crypt-v2') {
    formData.value.tls_mode = 'tls-crypt'
  }
})

const nextStep = () => {
  if (canProceed.value && currentStep.value < steps.length - 1) {
    currentStep.value++
  }
}

const previousStep = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

// Allow jumping back to an already-visited step by clicking the rail.
const goToStep = (stepIdx) => {
  if (stepIdx <= currentStep.value) {
    currentStep.value = stepIdx
  }
}

// ---- Rail progress line geometry --------------------------------------------
const railEl = ref(null)
const railWidth = ref(0)
const RAIL_INSET = 60

const measureRail = () => {
  if (railEl.value) {
    railWidth.value = railEl.value.clientWidth
  }
}

onMounted(() => {
  measureRail()
  window.addEventListener('resize', measureRail)
})
onBeforeUnmount(() => {
  window.removeEventListener('resize', measureRail)
})

const railLineStyle = computed(() => ({
  left: `${RAIL_INSET}px`,
  right: `${RAIL_INSET}px`
}))

const railFillStyle = computed(() => {
  const lastIdx = steps.length - 1
  const usable = Math.max(railWidth.value - RAIL_INSET * 2, 0)
  const frac = lastIdx > 0 ? currentStep.value / lastIdx : 0
  return {
    left: `${RAIL_INSET}px`,
    width: `${usable * frac}px`
  }
})

const closeWizard = () => {
  currentStep.value = 0
  selectedAgent.value = null
  formData.value = {
    agent_id: '',
    interface_name: suggestAvailableInterfaceName(),
    interface_role: '',
    interface_mode: 'server',
    port: suggestAvailablePort(),
    protocol: 'udp',
    server_network: '10.8.0.254/24',
    server_network_ipv6: '',
    dns_servers: '',
    push_routes: '',
    overlay_provider_interface_id: null,
    overlay_routing_policy: 'lowest_latency',
    tun_mtu: 1500,
    description: '',
    autostart: true,
    obfuscation: false
  }
  serverNetworkError.value = ''
  serverNetworkIPv6Error.value = ''
  networkInfo.value = null
  networkInfoIPv6.value = null
  portConflictWarning.value = ''
  nameConflictWarning.value = ''
  emit('close')
}

const createInterface = async () => {
  if (!isClientMode.value && serverNetworkError.value) {
    showToast(tr('Please fix the server network configuration'), 'error')
    return
  }

  try {
    creating.value = true

    const push_dns = (!isClientMode.value && formData.value.dns_servers)
      ? formData.value.dns_servers.split(',').map(s => s.trim()).filter(s => s)
      : []

    const push_routes = (!isClientMode.value && formData.value.push_routes)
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
      // Essential advanced options
      tun_mtu: formData.value.tun_mtu || 1500,
      description: formData.value.description || '',
      autostart: formData.value.autostart
    }

    if (!isClientMode.value) {
      payload.listen_port = formData.value.port
      payload.protocol = formData.value.protocol
      payload.server_network = formData.value.server_network
      if (formData.value.server_network_ipv6) {
        payload.server_network_ipv6 = formData.value.server_network_ipv6
      }
      if (push_dns.length > 0) {
        payload.push_dns = push_dns
      }
      if (push_routes.length > 0) {
        payload.push_routes = push_routes
      }
      payload.tls_mode = formData.value.tls_mode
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
    closeWizard()
  } catch (error) {
    console.error('Failed to create OpenVPN interface:', error)
    showToast(tr('Failed to create interface: {0}', [(error.message || tr('Unknown error'))]), 'error')
  } finally {
    creating.value = false
  }
}

// Initialize on open
watch(() => props.open, (isOpen) => {
  if (isOpen) {
    formData.value.port = suggestAvailablePort()
    formData.value.interface_name = suggestAvailableInterfaceName()
    parseServerNetwork()
    fetchOverlayProviderInterfaces()
    nextTick(measureRail)
  }
}, { immediate: true })
</script>

<style scoped>
/* Console "wizard" reskin. Most design tokens (--teal, --line, --card, etc.)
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
  width: 1120px;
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
.wiz-head {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  padding: 24px 36px;
  border-bottom: 1px solid var(--line);
  position: relative;
}
.wiz-head::before {
  content: "";
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  background: linear-gradient(90deg, var(--teal), transparent 70%);
  opacity: .7;
}
.wiz-head .gi {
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
.wiz-head .gi :deep(svg) { width: 28px; height: 28px; }
.wiz-head .k {
  font-family: var(--mono);
  font-size: 11px;
  letter-spacing: .16em;
  text-transform: uppercase;
  color: var(--teal);
  display: block;
  margin-bottom: 7px;
}
.wiz-head .k .br { color: var(--fg-4); }
.wiz-title {
  font-size: 21px;
  font-weight: 700;
  letter-spacing: -.015em;
  margin: 0;
  line-height: 1.15;
  color: var(--fg);
}
.wiz-sub {
  font-size: 13.5px;
  color: var(--fg-2);
  margin: 5px 0 0;
  line-height: 1.5;
}
.wiz-head .x {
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
.wiz-head .x:hover { border-color: var(--line-teal); color: var(--teal); }
.wiz-head .x :deep(svg) { width: 17px; height: 17px; }

/* ===== RAIL ===== */
.rail {
  position: relative;
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  padding: 24px 60px 20px;
  border-bottom: 1px solid var(--line);
}
.rstep {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 9px;
  z-index: 2;
  flex: 1;
  cursor: pointer;
}
.rstep .dot {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  border: 2px solid var(--line-2);
  background: var(--card);
  display: flex;
  align-items: center;
  justify-content: center;
  font-family: var(--mono);
  font-size: 13px;
  font-weight: 600;
  color: var(--fg-4);
  transition: .3s;
}
.rstep .lab {
  font-size: 13px;
  color: var(--fg-4);
  font-weight: 500;
  transition: .3s;
}
.rstep.active .dot {
  border-color: var(--teal);
  color: var(--teal);
  box-shadow: 0 0 0 4px rgba(0, 205, 171, .14);
}
.rstep.active .lab { color: var(--fg); }
.rstep.done .dot {
  border-color: var(--teal);
  background: var(--teal);
  color: var(--ink-2);
}
.rstep.done .lab { color: var(--fg-2); }
.rstep .dot :deep(svg) { width: 17px; height: 17px; }
.rline {
  position: absolute;
  top: 41px;
  height: 2px;
  background: var(--line-2);
  z-index: 1;
  transition: .4s;
}
.rline.fill { background: var(--teal); }

/* ===== GRID ===== */
.dlg-grid { display: grid; grid-template-columns: 1fr 350px; }
.form-pane { padding: 26px 36px; min-width: 0; max-height: 72vh; overflow-y: auto; }
.prev-pane { border-left: 1px solid var(--line); background: var(--surface-2); }
.step-h h3 {
  font-size: 21px;
  font-weight: 700;
  letter-spacing: -.015em;
  margin: 0;
  color: var(--fg);
}
.step-h p {
  font-size: 13.5px;
  color: var(--fg-2);
  margin: 7px 0 24px;
}
.pane.on { animation: fade .35s ease; }
@keyframes fade {
  from { opacity: 0; transform: translateY(10px); }
  to { opacity: 1; transform: none; }
}

/* role / mode cards */
.lab-s {
  font-size: 14px;
  font-weight: 700;
  margin: 0 0 13px;
  color: var(--fg);
}
.role-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; margin-bottom: 26px; }
.mode-grid { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 14px; margin-bottom: 26px; }
.ocard {
  position: relative;
  border: 1px solid var(--line-2);
  border-radius: 14px;
  background: var(--surface-2);
  padding: 18px;
  cursor: pointer;
  transition: .2s;
}
.ocard:hover { border-color: var(--line-teal); }
.ocard.sel {
  border-color: var(--teal);
  background: rgba(0, 205, 171, .07);
  box-shadow: 0 0 0 1px var(--teal);
}
.ocard .ci {
  width: 42px;
  height: 42px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 13px;
}
.ocard .ci :deep(svg) { width: 23px; height: 23px; }
.ocard h4 {
  font-size: 15.5px;
  font-weight: 600;
  margin: 0 0 5px;
  color: var(--fg);
}
.ocard p {
  font-size: 12.5px;
  line-height: 1.45;
  color: var(--fg-3);
  margin: 0;
}
.ocard .chk {
  position: absolute;
  top: 14px;
  right: 14px;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: var(--teal);
  color: var(--ink-2);
  display: none;
  align-items: center;
  justify-content: center;
}
.ocard.sel .chk { display: flex; }
.ocard .chk :deep(svg) { width: 13px; height: 13px; }

/* role+mode combo + overlay box */
.combo {
  border: 1px solid var(--line-teal);
  border-radius: 14px;
  background: rgba(0, 205, 171, .05);
  padding: 16px 18px;
  margin-bottom: 18px;
}
.combo .ch {
  display: flex;
  align-items: center;
  gap: 9px;
  font-size: 14px;
  font-weight: 600;
  color: var(--fg);
  margin-bottom: 6px;
}
.combo .ch :deep(svg) { width: 17px; height: 17px; color: var(--teal); }
.combo p { font-size: 13px; color: var(--fg-2); margin: 0; line-height: 1.5; }
.combo.overlay { margin-top: 18px; }
.combo.overlay .nf { margin-top: 14px; margin-bottom: 0; }
.combo.overlay .nf + .nf { margin-top: 16px; }

/* form */
.nf { margin-bottom: 22px; }
.flabel {
  display: block;
  font-size: 13px;
  font-weight: 600;
  color: var(--fg);
  margin-bottom: 8px;
}
.flabel .req { color: #f87171; }
.fhint {
  font-family: var(--mono);
  font-size: 11px;
  color: var(--fg-4);
  margin-top: 7px;
}
.fhint .teal { color: var(--teal); }
.fhint .ok { color: var(--ok-fg); }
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
.nf2 { display: grid; grid-template-columns: 1fr 1fr; gap: 18px; }

/* IP info box */
.ipbox {
  border: 1px solid var(--line-teal);
  border-radius: 14px;
  background: rgba(0, 205, 171, .05);
  padding: 16px 18px;
  margin-top: 8px;
  font-family: var(--mono);
  font-size: 13px;
  line-height: 2;
}
.ipbox .ih {
  display: flex;
  align-items: center;
  gap: 9px;
  color: var(--teal);
  font-weight: 600;
  margin-bottom: 6px;
}
.ipbox .ih :deep(svg) { width: 16px; height: 16px; }
.ipbox .r { color: var(--fg-3); }
.ipbox .r b { color: var(--fg-2); font-weight: 500; }
.ipbox .chip { color: var(--teal); background: rgba(0, 205, 171, .12); border-radius: 6px; padding: 2px 8px; }

/* toggles */
.tg {
  width: 44px;
  height: 25px;
  border-radius: 9999px;
  background: var(--surface-3);
  position: relative;
  cursor: pointer;
  transition: .2s;
  border: 1px solid var(--line);
  flex: none;
  display: inline-block;
  vertical-align: middle;
}
.tg.on { background: var(--teal); border-color: var(--teal); }
.tg::after {
  content: "";
  position: absolute;
  top: 2px;
  left: 2px;
  width: 19px;
  height: 19px;
  border-radius: 50%;
  background: #fff;
  transition: .2s;
  box-shadow: 0 1px 3px rgba(0, 0, 0, .4);
}
.tg.on::after { left: 21px; }
.autorow { display: flex; align-items: center; gap: 12px; }
.autorow b { font-size: 14px; color: var(--fg); }
.divider { height: 1px; background: var(--line); margin: 4px 0 22px; }

/* obfuscation / stealth section */
.obf {
  border: 1px solid var(--line-2);
  border-radius: 14px;
  background: var(--surface-2);
  padding: 18px 20px;
  transition: .2s;
}
.obf.on { border-color: var(--line-teal); background: rgba(0, 205, 171, .05); }
.obf-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; }
.obf-tt { display: flex; align-items: flex-start; gap: 12px; }
.obf-tt :deep(svg) { width: 22px; height: 22px; color: var(--teal); flex: none; margin-top: 1px; }
.obf-title { font-size: 14.5px; font-weight: 600; color: var(--fg); display: flex; align-items: center; gap: 9px; }
.obf-tag {
  font-family: var(--mono);
  font-size: 10px;
  font-weight: 600;
  letter-spacing: .06em;
  text-transform: uppercase;
  color: var(--teal);
  background: rgba(0, 205, 171, .12);
  border: 1px solid var(--line-teal);
  border-radius: 6px;
  padding: 2px 7px;
}
.obf-desc { font-size: 12.5px; color: var(--fg-3); margin-top: 5px; line-height: 1.5; max-width: 52ch; }
.obf-params { display: flex; gap: 8px; margin-top: 14px; flex-wrap: wrap; }

/* review table */
.rev {
  border: 1px solid var(--line);
  border-radius: 16px;
  overflow: hidden;
  background: var(--surface-2);
}
.rev .r {
  display: grid;
  grid-template-columns: 220px 1fr;
  border-bottom: 1px solid var(--line);
}
.rev .r:last-child { border-bottom: 0; }
.rev .k {
  padding: 15px 22px;
  font-size: 14px;
  font-weight: 600;
  color: var(--fg-2);
}
.rev .v {
  padding: 15px 22px;
  font-family: var(--mono);
  font-size: 14px;
  color: var(--fg);
}
.rev .v .dim { color: var(--fg-4); }
.rev .v .badge {
  font-family: var(--mono);
  font-size: 11px;
  font-weight: 600;
  color: var(--teal);
  background: rgba(0, 205, 171, .12);
  border: 1px solid var(--line-teal);
  border-radius: 7px;
  padding: 4px 10px;
}

/* ===== PREVIEW PANE ===== */
.prev-inner {
  position: sticky;
  top: 0;
  padding: 24px;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  max-height: 72vh;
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
/* Code block: theme-aware. The mockup hardcoded a dark surface even in light
   mode — here it flips with the app's .dark class so light mode is readable. */
.code {
  flex: 1;
  border: 1px solid var(--line);
  border-radius: 13px;
  background: #eef4f3;
  padding: 16px;
  overflow: auto;
  min-height: 280px;
}
.dark .code { background: var(--ink-2); }
.code pre {
  margin: 0;
  font-family: var(--mono);
  font-size: 12px;
  line-height: 1.75;
  color: #2c3c44;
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
  padding: 18px 36px;
  border-top: 1px solid var(--line);
  background: var(--surface-2);
}
.foot .left {
  font-family: var(--mono);
  font-size: 11.5px;
  color: var(--fg-4);
}
.foot .left b { color: var(--teal); }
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
  z-index: 20;
  background: var(--card);
  border: 1px solid var(--line-2);
  border-radius: 13px;
  padding: 6px;
  box-shadow: 0 24px 50px -20px rgba(0, 0, 0, .85), 0 0 0 1px rgba(0, 205, 171, .04);
  max-height: 260px;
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

@media (max-width: 980px) {
  .dlg-grid { grid-template-columns: 1fr; }
  .prev-pane { border-left: 0; border-top: 1px solid var(--line); }
  .prev-inner { position: static; }
  .role-grid, .mode-grid, .nf2 { grid-template-columns: 1fr; }
}
</style>
