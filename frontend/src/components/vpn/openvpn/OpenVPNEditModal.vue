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
                  <svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
                </span>
                <div>
                  <span class="k"><span class="br">[</span> EDIT OPENVPN INTERFACE <span class="br">]</span></span>
                  <DialogTitle as="h2" class="dh-title">Edit OpenVPN Interface</DialogTitle>
                  <p class="dh-sub">{{ interfaceData?.interface_name || 'Update interface configuration.' }}</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon />
                </button>
              </div>

              <form @submit.prevent="handleSubmit" class="grid">
                <div class="main">
                  <!-- Page tabs -->
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Basic</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Network</button>
                    <button type="button" :class="{ active: page === 2 }" @click="page = 2">Security</button>
                    <button type="button" :class="{ active: page === 3 }" @click="page = 3">Advanced</button>
                  </div>

                  <!-- PAGE 0: Basic -->
                  <div v-show="page === 0" class="pg">
                    <div class="sec">
                      <div class="sec-t"><span class="n">//</span> Basic Settings</div>
                      <div class="f2">
                        <!-- Protocol -->
                        <div class="nf" style="margin:0">
                          <label class="flabel">Protocol <span class="req">*</span></label>
                          <Listbox v-model="formData.protocol">
                            <div class="lb">
                              <ListboxButton class="lb-btn">
                                <span class="lb-val">{{ getProtocolLabel(formData.protocol) }}</span>
                                <ChevronUpDownIcon class="lb-ar" aria-hidden="true" />
                              </ListboxButton>
                              <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                                <ListboxOptions class="lb-menu">
                                  <ListboxOption
                                    v-for="opt in protocolOptions"
                                    :key="opt.value"
                                    :value="opt.value"
                                    v-slot="{ active, selected }"
                                    as="template"
                                  >
                                    <li class="lb-opt" :class="{ 'lb-active': active, sel: selected }">
                                      <span>{{ opt.label }}</span>
                                      <CheckIcon v-if="selected" class="lb-ck" aria-hidden="true" />
                                    </li>
                                  </ListboxOption>
                                </ListboxOptions>
                              </transition>
                            </div>
                          </Listbox>
                          <div class="fhint">Transport protocol</div>
                        </div>

                        <!-- Listen Port -->
                        <div class="nf" style="margin:0">
                          <label class="flabel">Listen Port <span class="req">*</span></label>
                          <div class="stepper">
                            <input
                              v-model.number="formData.listen_port"
                              type="number"
                              min="1"
                              max="65535"
                              required
                              placeholder="1194"
                              class="inp mono"
                              :class="{ err: portError }"
                              @blur="checkPortConflict"
                            />
                            <div class="step-ctrl">
                              <button type="button" class="step-btn" @click="formData.listen_port = Math.min(65535, (formData.listen_port || 1194) + 1); checkPortConflict()">
                                <ChevronUpIcon />
                              </button>
                              <button type="button" class="step-btn" @click="formData.listen_port = Math.max(1, (formData.listen_port || 1194) - 1); checkPortConflict()">
                                <ChevronDownIcon />
                              </button>
                            </div>
                          </div>
                          <div v-if="!portError" class="fhint">Port 1-65535</div>
                          <div v-else class="fhint err-text">{{ portError }}</div>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- PAGE 1: Network -->
                  <div v-show="page === 1" class="pg">
                    <div class="sec">
                      <div class="sec-t"><span class="n">//</span> Network Configuration</div>
                      <div class="f2">
                        <!-- Server Network IPv4 -->
                        <div class="nf" style="margin:0">
                          <label class="flabel">Server Network IPv4 <span class="req">*</span></label>
                          <input
                            v-model="formData.subnet"
                            type="text"
                            required
                            placeholder="10.8.0.254/24"
                            class="inp mono"
                            :class="{ err: networkError }"
                            @blur="checkNetworkConflict"
                          />
                          <div v-if="!networkError" class="fhint">IPv4 interface IP with CIDR</div>
                          <div v-else class="fhint err-text">{{ networkError }}</div>
                        </div>

                        <!-- Server Network IPv6 -->
                        <div class="nf" style="margin:0">
                          <label class="flabel">Server Network IPv6 <span class="opt">(Optional)</span></label>
                          <input
                            v-model="formData.server_network_ipv6"
                            type="text"
                            placeholder="fd00:vpn::1/64"
                            class="inp mono"
                            :class="{ err: formData.server_network_ipv6 && !isValidIPv6CIDR(formData.server_network_ipv6) }"
                          />
                          <div v-if="!formData.server_network_ipv6 || isValidIPv6CIDR(formData.server_network_ipv6)" class="fhint">Gateway-IP form, e.g. <code>fd00:vpn::1/64</code>. Leave empty to disable IPv6.</div>
                          <div v-else class="fhint err-text">Invalid IPv6 CIDR. Use <code>&lt;addr&gt;/&lt;prefix&gt;</code> with a private-range (<code>fc00::/7</code>) address.</div>
                        </div>
                      </div>

                      <!-- DNS Servers -->
                      <div class="nf" style="margin-top:18px">
                        <label class="flabel">DNS Servers</label>
                        <input
                          v-model="formData.dns"
                          type="text"
                          placeholder="8.8.8.8, 8.8.4.4"
                          class="inp mono"
                        />
                        <div class="fhint">Comma-separated DNS servers</div>
                      </div>

                      <!-- Push Routes -->
                      <div class="nf" style="margin:0">
                        <label class="flabel">Push Routes</label>
                        <textarea
                          v-model="formData.push_routes"
                          rows="3"
                          placeholder="192.168.1.0/24&#10;10.0.0.0/8"
                          class="inp mono"
                        ></textarea>
                        <div class="fhint">One route per line (CIDR notation)</div>
                      </div>
                    </div>
                  </div>

                  <!-- PAGE 2: Security -->
                  <div v-show="page === 2" class="pg">
                    <div class="sec">
                      <div class="sec-t"><span class="n">//</span> Security &amp; Crypto</div>
                      <div class="f2">
                        <!-- Cipher -->
                        <div class="nf" style="margin:0">
                          <label class="flabel">Cipher</label>
                          <Listbox v-model="formData.cipher">
                            <div class="lb">
                              <ListboxButton class="lb-btn">
                                <span class="lb-val">{{ formData.cipher || 'Select' }}</span>
                                <ChevronUpDownIcon class="lb-ar" aria-hidden="true" />
                              </ListboxButton>
                              <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                                <ListboxOptions class="lb-menu">
                                  <ListboxOption v-for="opt in cipherOptions" :key="opt" :value="opt" v-slot="{ active, selected }" as="template">
                                    <li class="lb-opt" :class="{ 'lb-active': active, sel: selected }">
                                      <span>{{ opt }}</span>
                                      <CheckIcon v-if="selected" class="lb-ck" aria-hidden="true" />
                                    </li>
                                  </ListboxOption>
                                </ListboxOptions>
                              </transition>
                            </div>
                          </Listbox>
                          <div class="fhint">Data encryption</div>
                        </div>

                        <!-- Auth Digest -->
                        <div class="nf" style="margin:0">
                          <label class="flabel">Auth Digest</label>
                          <Listbox v-model="formData.auth_digest">
                            <div class="lb">
                              <ListboxButton class="lb-btn">
                                <span class="lb-val">{{ formData.auth_digest || 'Select' }}</span>
                                <ChevronUpDownIcon class="lb-ar" aria-hidden="true" />
                              </ListboxButton>
                              <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                                <ListboxOptions class="lb-menu">
                                  <ListboxOption v-for="opt in authDigestOptions" :key="opt" :value="opt" v-slot="{ active, selected }" as="template">
                                    <li class="lb-opt" :class="{ 'lb-active': active, sel: selected }">
                                      <span>{{ opt }}</span>
                                      <CheckIcon v-if="selected" class="lb-ck" aria-hidden="true" />
                                    </li>
                                  </ListboxOption>
                                </ListboxOptions>
                              </transition>
                            </div>
                          </Listbox>
                          <div class="fhint">HMAC authentication</div>
                        </div>

                        <!-- TLS Protection -->
                        <div class="nf" style="margin:0">
                          <label class="flabel">TLS Protection</label>
                          <Listbox v-model="formData.tls_mode">
                            <div class="lb">
                              <ListboxButton class="lb-btn">
                                <span class="lb-val">{{ getTlsModeLabel(formData.tls_mode) }}</span>
                                <ChevronUpDownIcon class="lb-ar" aria-hidden="true" />
                              </ListboxButton>
                              <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                                <ListboxOptions class="lb-menu">
                                  <ListboxOption v-for="opt in tlsModeOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }" as="template">
                                    <li class="lb-opt" :class="{ 'lb-active': active, sel: selected }">
                                      <span>{{ opt.label }}</span>
                                      <CheckIcon v-if="selected" class="lb-ck" aria-hidden="true" />
                                    </li>
                                  </ListboxOption>
                                </ListboxOptions>
                              </transition>
                            </div>
                          </Listbox>
                          <div v-if="props.interfaceData?.tls_mode && formData.tls_mode !== props.interfaceData.tls_mode" class="fhint warn-text">
                            Changing the TLS protection makes existing client profiles stop working until they are downloaded again.
                          </div>
                          <div v-if="!agentSupportsV2" class="fhint">tls-crypt-v2 hidden: this agent's OpenVPN is below 2.5.</div>
                          <div v-else class="fhint">TLS-Crypt-v2: per-client keys, best obfuscation; needs OpenVPN &ge; 2.5 clients.</div>
                        </div>

                        <!-- Compression -->
                        <div class="nf" style="margin:0">
                          <label class="flabel">Compression</label>
                          <Listbox v-model="formData.compress">
                            <div class="lb">
                              <ListboxButton class="lb-btn">
                                <span class="lb-val">{{ getCompressionLabel(formData.compress) }}</span>
                                <ChevronUpDownIcon class="lb-ar" aria-hidden="true" />
                              </ListboxButton>
                              <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                                <ListboxOptions class="lb-menu">
                                  <ListboxOption v-for="opt in compressionOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }" as="template">
                                    <li class="lb-opt" :class="{ 'lb-active': active, sel: selected }">
                                      <span>{{ opt.label }}</span>
                                      <CheckIcon v-if="selected" class="lb-ck" aria-hidden="true" />
                                    </li>
                                  </ListboxOption>
                                </ListboxOptions>
                              </transition>
                            </div>
                          </Listbox>
                          <div class="fhint">LZ4 recommended</div>
                        </div>

                        <!-- Verbosity -->
                        <div class="nf" style="margin:0">
                          <label class="flabel">Log Verbosity</label>
                          <Listbox v-model="formData.log_verbosity">
                            <div class="lb">
                              <ListboxButton class="lb-btn">
                                <span class="lb-val">{{ getVerbosityLabel(formData.log_verbosity) }}</span>
                                <ChevronUpDownIcon class="lb-ar" aria-hidden="true" />
                              </ListboxButton>
                              <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                                <ListboxOptions class="lb-menu">
                                  <ListboxOption v-for="opt in verbosityOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }" as="template">
                                    <li class="lb-opt" :class="{ 'lb-active': active, sel: selected }">
                                      <span>{{ opt.label }}</span>
                                      <CheckIcon v-if="selected" class="lb-ck" aria-hidden="true" />
                                    </li>
                                  </ListboxOption>
                                </ListboxOptions>
                              </transition>
                            </div>
                          </Listbox>
                          <div class="fhint">0=silent, 9=debug</div>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- PAGE 3: Advanced -->
                  <div v-show="page === 3" class="pg">
                    <div class="sec">
                      <div class="sec-t"><span class="n">//</span> Advanced Options</div>

                      <!-- Row 1: General -->
                      <div class="f2" style="margin-bottom:22px;align-items:start">
                        <div class="nf" style="margin:0">
                          <label class="flabel">Description</label>
                          <input
                            v-model="formData.description"
                            type="text"
                            placeholder="Interface notes"
                            class="inp"
                          />
                          <div class="fhint">Optional notes for this interface</div>
                        </div>
                        <div class="nf" style="margin:0">
                          <label class="flabel">Tunnel MTU</label>
                          <div class="stepper">
                            <input
                              v-model.number="formData.tun_mtu"
                              type="number"
                              min="576"
                              max="9000"
                              placeholder="1500"
                              class="inp mono"
                            />
                            <div class="step-ctrl">
                              <button type="button" class="step-btn" @click="formData.tun_mtu = Math.min(9000, (formData.tun_mtu || 1500) + 10)">
                                <ChevronUpIcon />
                              </button>
                              <button type="button" class="step-btn" @click="formData.tun_mtu = Math.max(576, (formData.tun_mtu || 1500) - 10)">
                                <ChevronDownIcon />
                              </button>
                            </div>
                          </div>
                          <div class="fhint">Default: 1500</div>
                        </div>
                      </div>

                      <!-- Row 2: Connection -->
                      <div class="adv3" style="margin-bottom:22px">
                        <div class="nf" style="margin:0">
                          <label class="flabel">Keepalive Interval</label>
                          <div class="stepper">
                            <input
                              v-model.number="formData.keepalive_interval"
                              type="number"
                              min="1"
                              max="3600"
                              placeholder="10"
                              class="inp mono"
                            />
                            <div class="step-ctrl">
                              <button type="button" class="step-btn" @click="formData.keepalive_interval = Math.min(3600, (formData.keepalive_interval || 10) + 5)">
                                <ChevronUpIcon />
                              </button>
                              <button type="button" class="step-btn" @click="formData.keepalive_interval = Math.max(1, (formData.keepalive_interval || 10) - 5)">
                                <ChevronDownIcon />
                              </button>
                            </div>
                          </div>
                          <div class="fhint">Ping every N seconds</div>
                        </div>
                        <div class="nf" style="margin:0">
                          <label class="flabel">Keepalive Timeout</label>
                          <div class="stepper">
                            <input
                              v-model.number="formData.keepalive_timeout"
                              type="number"
                              min="10"
                              max="3600"
                              placeholder="120"
                              class="inp mono"
                            />
                            <div class="step-ctrl">
                              <button type="button" class="step-btn" @click="formData.keepalive_timeout = Math.min(3600, (formData.keepalive_timeout || 120) + 10)">
                                <ChevronUpIcon />
                              </button>
                              <button type="button" class="step-btn" @click="formData.keepalive_timeout = Math.max(10, (formData.keepalive_timeout || 120) - 10)">
                                <ChevronDownIcon />
                              </button>
                            </div>
                          </div>
                          <div class="fhint">Restart after N sec</div>
                        </div>
                        <div class="nf" style="margin:0">
                          <label class="flabel">Max Clients</label>
                          <div class="stepper">
                            <input
                              v-model.number="formData.max_clients"
                              type="number"
                              min="1"
                              max="10000"
                              placeholder="100"
                              class="inp mono"
                            />
                            <div class="step-ctrl">
                              <button type="button" class="step-btn" @click="formData.max_clients = Math.min(10000, (formData.max_clients || 100) + 10)">
                                <ChevronUpIcon />
                              </button>
                              <button type="button" class="step-btn" @click="formData.max_clients = Math.max(1, (formData.max_clients || 100) - 10)">
                                <ChevronDownIcon />
                              </button>
                            </div>
                          </div>
                          <div class="fhint">Concurrent limit</div>
                        </div>
                      </div>

                      <!-- Row 3: Toggles -->
                      <div class="f2">
                        <div class="nf" style="margin:0">
                          <label class="flabel">Auto-Start</label>
                          <div class="tgwrap">
                            <span class="tg" :class="{ on: formData.autostart }" role="switch" :aria-checked="formData.autostart" @click="formData.autostart = !formData.autostart"></span>
                            <span class="sbx">{{ formData.autostart ? 'Start on boot' : 'Manual start' }}</span>
                          </div>
                        </div>
                        <div class="nf" style="margin:0">
                          <label class="flabel">Client-to-Client</label>
                          <div class="tgwrap">
                            <span class="tg" :class="{ on: formData.client_to_client }" role="switch" :aria-checked="formData.client_to_client" @click="formData.client_to_client = !formData.client_to_client"></span>
                            <span class="sbx">Allow inter-client</span>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Inline submit error -->
                  <p v-if="submitError" class="submit-err">{{ submitError }}</p>
                </div>
              </form>

              <!-- Footer -->
              <div class="foot">
                <span class="left"><span class="teal">&#9679;</span> {{ interfaceData?.interface_name || 'ovpn0' }}</span>
                <div class="btns">
                  <button type="button" class="btn btn-ghost" @click="$emit('close')">Cancel</button>
                  <button
                    type="button"
                    class="btn btn-primary"
                    :disabled="saving || !!portError || !!networkError"
                    @click="handleSubmit"
                  >
                    <CheckIcon /> {{ saving ? 'Saving...' : 'Save Changes' }}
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
import { findPortConflict, isSameInterface } from '@/utils/interfaceConflicts'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Listbox, ListboxButton, ListboxOptions, ListboxOption } from '@headlessui/vue'
import { XMarkIcon, ChevronDownIcon, ChevronUpIcon, ChevronUpDownIcon, CheckIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { supportsTLSCryptV2 } from '@/utils/openvpnVersion'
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
  // we surface the conflict inline before submit for a better UX.
  existingInterfaces: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close', 'updated'])

const saving = ref(false)
// Inline submit errors (from backend or pre-submit validation).
const submitError = ref('')
const portError = ref('')
const networkError = ref('')

// Tabbed layout: 0 = Basic, 1 = Network, 2 = Security, 3 = Advanced.
const page = ref(0)

// Cross-protocol port conflict check (excluding self).
const checkPortConflict = () => {
  portError.value = ''
  const port = parseInt(formData.value.listen_port)
  if (!port || port < 1) return
  const agentId = props.interfaceData?.agent_id
  const conflict = findPortConflict(props.existingInterfaces, {
    port, agentId, protocol: 'openvpn', id: props.interfaceData?.id,
  })
  if (conflict) {
    portError.value = tr('Port {0} is already in use by "{1}" ({2}) on the same agent.', [port, conflict.interface_name, conflict.protocol || tr('unknown')])
  }
}

// Cross-protocol CIDR overlap check (excluding self).
const checkNetworkConflict = () => {
  networkError.value = ''
  const subnet = formData.value.subnet
  if (!subnet) return
  const agentId = props.interfaceData?.agent_id
  const selfId = props.interfaceData?.id
  for (const iface of props.existingInterfaces) {
    if (isSameInterface(iface, 'openvpn', selfId)) continue
    if (agentId && iface.agent_id !== agentId) continue
    const candidates = []
    if (Array.isArray(iface.address)) candidates.push(...iface.address)
    if (iface.server_network) candidates.push(iface.server_network)
    if (iface.virtual_ip_pool) candidates.push(iface.virtual_ip_pool)
    for (const c of candidates) {
      if (c && cidrOverlap(subnet, c)) {
        networkError.value = tr('Network {0} overlaps with "{1}" ({2}) using {3}.', [subnet, iface.interface_name, iface.protocol || tr('unknown'), c])
        return
      }
    }
  }
}
const formData = ref({
  protocol: 'udp',
  listen_port: 1194,
  subnet: '',
  server_network_ipv6: '',
  dns: '',
  push_routes: '',
  // Advanced options
  tun_mtu: '',
  description: '',
  autostart: true,
  cipher: 'AES-256-GCM',
  auth_digest: 'SHA256',
  tls_mode: 'tls-crypt-v2',
  compress: 'none',
  keepalive_interval: 10,
  keepalive_timeout: 120,
  max_clients: 100,
  client_to_client: false,
  log_verbosity: 3
})

// Option arrays for Listbox components
const protocolOptions = [
  { value: 'udp', label: tr('UDP (Recommended)') },
  { value: 'tcp', label: tr('TCP') }
]

const cipherOptions = ['AES-256-GCM', 'AES-128-GCM', 'AES-256-CBC', 'CHACHA20-POLY1305']
const authDigestOptions = ['SHA256', 'SHA384', 'SHA512']
// Whether the edited interface's agent supports tls-crypt-v2 (>= 2.5).
// Defaults to true so an interface that is already tls-crypt-v2 is never
// stripped unless the agent is positively detected below 2.5.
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
const compressionOptions = [
  { value: 'none', label: tr('None') },
  { value: 'lz4-v2', label: tr('LZ4 v2') },
  { value: 'lz4', label: tr('LZ4') },
  { value: 'lzo', label: tr('LZO') }
]
const verbosityOptions = [
  { value: 0, label: tr('0 - Silent') },
  { value: 1, label: tr('1 - Minimal') },
  { value: 3, label: tr('3 - Normal') },
  { value: 5, label: tr('5 - Debug') }
]

// Label helper functions
const getProtocolLabel = (val) => protocolOptions.find(o => o.value === val)?.label || val
const getCompressionLabel = (val) => compressionOptions.find(o => o.value === val)?.label || val
const getVerbosityLabel = (val) => verbosityOptions.find(o => o.value === val)?.label || val
const getTlsModeLabel = (val) => tlsModeOptions.value.find(o => o.value === val)?.label || val

// Lightweight IPv6 CIDR validator. Accepts any IPv6 address form (gateway-IP
// form like fd00::1/64, network form fd00::/64, or Privycs-WG max-host form
// fd00::ffff:ffff:ffff:ffff/64) and requires the prefix be between 8 and
// 128. Private-range hint (fc00::/7) is a soft suggestion — the validator
// accepts any valid CIDR, the backend's validateSubnetNotLocal does the
// hard rejection for overlap with public ranges bound to the gateway's
// own interfaces.
const isValidIPv6CIDR = (s) => {
  if (!s) return true
  const m = String(s).match(/^([0-9a-fA-F:]+)\/(\d{1,3})$/)
  if (!m) return false
  const prefix = parseInt(m[2], 10)
  if (prefix < 8 || prefix > 128) return false
  const addr = m[1]
  // Reject obvious malformations; IPv6 must contain at least one colon.
  if (!addr.includes(':')) return false
  // Reject pure IPv4 masquerading as IPv6.
  if (/^\d+\.\d+\.\d+\.\d+$/.test(addr)) return false
  return true
}

// Watch interface data changes to populate the form. Watching interfaceData
// (not just props.open) ensures the form repopulates when the parent swaps
// the edited interface or loads data asynchronously after the modal opened.
// Matches the IPSec modal pattern.
watch(() => props.interfaceData, (iface) => {
  // Clear stale inline errors whenever the edited interface swaps.
  submitError.value = ''
  portError.value = ''
  networkError.value = ''
  page.value = 0
  if (!iface) return

  formData.value = {
    protocol: iface.protocol || 'udp',
    listen_port: iface.listen_port || 1194,
    subnet: iface.server_network || '',
    server_network_ipv6: iface.server_network_ipv6 || '',
    dns: Array.isArray(iface.push_dns) ? iface.push_dns.join(', ') : (iface.push_dns || ''),
    push_routes: Array.isArray(iface.push_routes) ? iface.push_routes.join('\n') : (iface.push_routes || ''),
    // Advanced options - read from interface data
    // 0/unset = OpenVPN default; show it empty (placeholder) instead of 1420.
    tun_mtu: iface.tun_mtu || '',
    description: iface.description || '',
    autostart: iface.autostart ?? true,
    cipher: iface.cipher || 'AES-256-GCM',
    auth_digest: iface.auth_digest || 'SHA256',
    tls_mode: iface.tls_mode || 'tls-crypt-v2',
    compress: iface.compress || 'none',
    keepalive_interval: iface.keepalive_interval || 10,
    keepalive_timeout: iface.keepalive_timeout || 120,
    max_clients: iface.max_clients || 100,
    client_to_client: iface.client_to_client || false,
    log_verbosity: iface.log_verbosity ?? 3
  }
}, { immediate: true, deep: true })

// Probe the edited interface's agent OpenVPN version. tls-crypt-v2 is only
// hidden/reset when the agent is positively below 2.5 — an already-configured
// tls-crypt-v2 interface on a supporting (or unknown) agent is left untouched.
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

watch(() => props.interfaceData?.agent_id, (agentId) => {
  agentSupportsV2.value = true
  checkAgentOpenVPNVersion(agentId)
}, { immediate: true })

watch(agentSupportsV2, (supported) => {
  if (!supported && formData.value.tls_mode === 'tls-crypt-v2') {
    formData.value.tls_mode = 'tls-crypt'
  }
})

const handleSubmit = async () => {
  if (!props.interfaceData?.id) return

  // Pre-submit cross-protocol conflict checks. Backend will reject too
  // (409 for port, 400 for CIDR overlap), but surfacing inline avoids the
  // generic save-failure toast and lets the user fix the form in place.
  submitError.value = ''
  checkPortConflict()
  checkNetworkConflict()
  if (portError.value || networkError.value) {
    submitError.value = tr('Please resolve the conflicts above before saving.')
    return
  }

  saving.value = true
  try {
    const payload = {
      protocol: formData.value.protocol,
      listen_port: parseInt(formData.value.listen_port),
      server_network: formData.value.subnet,
      server_network_ipv6: formData.value.server_network_ipv6 || '',
      push_dns: formData.value.dns ? formData.value.dns.split(',').map(d => d.trim()).filter(d => d) : [],
      push_routes: formData.value.push_routes ? formData.value.push_routes.split(/[\n,]/).map(r => r.trim()).filter(r => r) : [],
      // Advanced options
      tun_mtu: Number(formData.value.tun_mtu) || 0,
      description: formData.value.description || '',
      autostart: formData.value.autostart,
      cipher: formData.value.cipher || 'AES-256-GCM',
      auth_digest: formData.value.auth_digest || 'SHA256',
      tls_mode: formData.value.tls_mode || 'tls-crypt-v2',
      compress: formData.value.compress || 'none',
      keepalive_interval: formData.value.keepalive_interval || 10,
      keepalive_timeout: formData.value.keepalive_timeout || 120,
      max_clients: formData.value.max_clients || 100,
      client_to_client: formData.value.client_to_client || false,
      log_verbosity: formData.value.log_verbosity ?? 3
    }

    await apiRequest(`/api/v1/openvpn/interfaces/${props.interfaceData.id}`, {
      method: 'PUT',
      body: JSON.stringify(payload)
    })

    emit('updated')
    emit('close')
  } catch (err) {
    console.error('Failed to update OpenVPN interface:', err)
    submitError.value = err?.message || tr('Failed to save changes. Please check the server logs.')
  } finally {
    saving.value = false
  }
}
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
  width: 920px;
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
.grid { display: grid; grid-template-columns: 1fr; min-height: 0; }
.main { padding: 22px 34px 26px; min-width: 0; max-height: 78vh; overflow-y: auto; }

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

/* form */
.nf { margin-bottom: 18px; }
.flabel { display: block; font-size: 13px; font-weight: 600; color: var(--fg); margin-bottom: 8px; }
.flabel .opt { color: var(--fg-4); font-weight: 400; }
.flabel .req { color: #f87171; }
.fhint { font-family: var(--mono); font-size: 11px; color: var(--fg-4); margin-top: 7px; }
.fhint.teal { color: var(--teal); }
.fhint.err-text { color: var(--danger-fg); }
.fhint.warn-text { color: var(--warn-fg); }
.fhint code { color: var(--fg-2); }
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
textarea.inp { resize: vertical; line-height: 1.5; }

/* number stepper (chevron controls) */
.stepper { position: relative; display: flex; align-items: center; }
.stepper .inp { padding-right: 40px; }
.step-ctrl {
  position: absolute;
  right: 1px;
  top: 1px;
  bottom: 1px;
  display: flex;
  flex-direction: column;
  border-left: 1px solid var(--line-2);
  border-radius: 0 10px 10px 0;
  overflow: hidden;
}
.step-btn {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  background: transparent;
  border: 0;
  color: var(--fg-3);
  cursor: pointer;
  transition: .15s;
}
.step-btn:hover { background: rgba(0, 205, 171, .1); color: var(--teal); }
.step-btn + .step-btn { border-top: 1px solid var(--line-2); }
.step-btn :deep(svg) { width: 12px; height: 12px; }

/* two/three column grids */
.f2 { display: grid; grid-template-columns: 1fr 1fr; gap: 18px; }
.adv3 { display: grid; grid-template-columns: repeat(3, 1fr); gap: 18px; }

/* toggles */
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

/* inline submit error */
.submit-err {
  margin: 18px 0 0;
  font-family: var(--mono);
  font-size: 12px;
  color: var(--danger-fg);
}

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

/* ===== HEADLESS LISTBOX (.lb) ===== */
.lb { position: relative; }
.lb-btn {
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
.lb-btn:hover { border-color: var(--line-teal); }
.lb-btn:focus { outline: none; border-color: var(--teal); box-shadow: 0 0 0 3px rgba(0, 205, 171, .16); }
.lb-val { color: var(--fg); font-family: var(--mono); font-size: 13.5px; }
.lb-ar { width: 15px; height: 15px; color: var(--fg-3); flex: none; }
.lb-menu {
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
  list-style: none;
  margin: 0;
}
.lb-opt {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 11px;
  padding: 11px 12px;
  border-radius: 9px;
  cursor: pointer;
  transition: .15s;
  font-family: var(--mono);
  font-size: 13px;
  color: var(--fg);
}
.lb-opt:hover,
.lb-opt.lb-active { background: rgba(0, 205, 171, .08); }
.lb-opt.sel { background: rgba(0, 205, 171, .1); }
.lb-opt .lb-ck { width: 16px; height: 16px; color: var(--teal); flex: none; }

@media (max-width: 720px) {
  .f2, .adv3 { grid-template-columns: 1fr; }
}
</style>
