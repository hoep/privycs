<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex min-h-screen items-center justify-center p-4">
      <div class="fixed inset-0 bg-black/60" @click="closeIfIdle"></div>
      <div class="relative rounded-2xl bg-surface border border-border shadow-2xl w-full max-w-4xl">
        <!-- Header (console modal design) -->
        <div class="px-6 pt-5 pb-4 border-b border-border flex items-start justify-between">
          <div>
            <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ NEW SITE-TO-SITE LINK ]</div>
            <h3 class="text-[17px] font-semibold text-text">Quick Site-to-Site Link</h3>
            <p class="text-[13px] text-text-secondary mt-1">Connect two sites in seconds</p>
          </div>
          <div class="flex items-center space-x-3">
            <!-- Step Indicator -->
            <div class="flex items-center space-x-1">
              <span v-for="s in 3" :key="s" :class="[
                'w-2 h-2 rounded-full transition-colors',
                step >= s ? 'bg-primary-600' : 'bg-surface-tertiary'
              ]"></span>
            </div>
            <button v-if="step < 4" @click="close" class="text-text-secondary hover:text-text transition-colors">
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>
        </div>

        <!-- Step 1: Select Sites -->
        <div v-if="step === 1" class="p-6 space-y-5">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Site A -->
            <div>
              <label class="block text-sm font-medium text-text mb-2">Site A</label>
              <Menu as="div" class="relative">
                <MenuButton class="inline-flex w-full justify-between rounded-lg bg-surface px-4 py-2.5 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary transition-colors">
                  <div class="flex items-center space-x-2">
                    <span class="w-2 h-2 rounded-full bg-success-500"></span>
                    <span>{{ selectedAgentA?.agent_id || 'Select agent...' }}</span>
                  </div>
                  <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" />
                </MenuButton>
                <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                  <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left rounded-lg bg-surface border border-border shadow-lg max-h-60 overflow-y-auto">
                    <div class="py-1">
                      <MenuItem v-for="agent in availableAgentsForA" :key="agent.agent_id" v-slot="{ active }">
                        <button @click="form.site_a.agent_id = agent.agent_id"
                          :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center justify-between px-4 py-2 text-sm w-full text-left']">
                          <div class="flex items-center space-x-2">
                            <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'h-4 w-4']" />
                            <span class="font-medium">{{ agent.agent_id }}</span>
                          </div>
                          <span class="text-xs text-text-tertiary font-mono">{{ agent.public_ip }}</span>
                        </button>
                      </MenuItem>
                    </div>
                  </MenuItems>
                </transition>
              </Menu>
              <p v-if="selectedAgentA?.public_ip" class="mt-1 text-xs text-text-tertiary font-mono">{{ selectedAgentA.public_ip }}</p>
            </div>

            <!-- Site B -->
            <div>
              <label class="block text-sm font-medium text-text mb-2">Site B</label>
              <Menu as="div" class="relative">
                <MenuButton class="inline-flex w-full justify-between rounded-lg bg-surface px-4 py-2.5 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary transition-colors">
                  <div class="flex items-center space-x-2">
                    <span class="w-2 h-2 rounded-full bg-success-500"></span>
                    <span>{{ selectedAgentB?.agent_id || 'Select agent...' }}</span>
                  </div>
                  <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" />
                </MenuButton>
                <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                  <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left rounded-lg bg-surface border border-border shadow-lg max-h-60 overflow-y-auto">
                    <div class="py-1">
                      <MenuItem v-for="agent in availableAgentsForB" :key="agent.agent_id" v-slot="{ active }">
                        <button @click="form.site_b.agent_id = agent.agent_id"
                          :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center justify-between px-4 py-2 text-sm w-full text-left']">
                          <div class="flex items-center space-x-2">
                            <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'h-4 w-4']" />
                            <span class="font-medium">{{ agent.agent_id }}</span>
                          </div>
                          <span class="text-xs text-text-tertiary font-mono">{{ agent.public_ip }}</span>
                        </button>
                      </MenuItem>
                    </div>
                  </MenuItems>
                </transition>
              </Menu>
              <p v-if="selectedAgentB?.public_ip" class="mt-1 text-xs text-text-tertiary font-mono">{{ selectedAgentB.public_ip }}</p>
            </div>
          </div>

          <div v-if="form.site_a.agent_id && form.site_b.agent_id && form.site_a.agent_id === form.site_b.agent_id"
            class="p-3 bg-error-50 dark:bg-error-900/10 border border-error-200 dark:border-error-800 rounded-lg text-sm text-error-700 dark:text-error-300">
            Cannot link an agent to itself. Select two different agents.
          </div>

          <div class="flex justify-end">
            <button @click="step = 2" :disabled="!canProceedStep1"
              :class="[canProceedStep1 ? 'bg-primary-600 text-white hover:bg-primary-700' : 'bg-surface-tertiary text-text-tertiary cursor-not-allowed',
              'px-4 py-2 rounded-lg text-sm font-medium transition-colors']">
              Next
            </button>
          </div>
        </div>

        <!-- Step 2: Configure Networks -->
        <div v-if="step === 2" class="p-6 space-y-5">
          <div>
            <label class="block text-sm font-medium text-text mb-1">Link Name</label>
            <input v-model="form.link_name" type="text" placeholder="e.g. HQ-to-Branch"
              class="w-full px-3 py-2 bg-surface border border-border rounded-lg text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500 focus:border-primary-500" />
          </div>

          <!-- Keepalive + MTU -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-text mb-1">Persistent Keepalive (seconds)</label>
              <NumberInput v-model="form.persistent_keepalive" :min="0" :max="65535" input-class="w-full" />
            </div>
            <div>
              <label class="block text-sm font-medium text-text mb-1">MTU</label>
              <NumberInput v-model="form.mtu" :min="576" :max="9000" input-class="w-full" />
            </div>
          </div>

          <!-- Server/Client Selector -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Tunnel Role</label>
            <p class="text-xs text-text-secondary mb-3">
              The server side listens on a WireGuard port; the client side dials out.
              Choose the site that has a stable public IP or reachable endpoint as the server.
            </p>
            <div class="grid grid-cols-2 gap-3">
              <button
                type="button"
                @click="form.server_side = 'a'"
                :class="[
                  'flex flex-col items-center p-4 rounded-lg border-2 transition-colors text-left',
                  form.server_side === 'a'
                    ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                    : 'border-border bg-surface hover:bg-surface-tertiary'
                ]"
              >
                <div class="flex items-center space-x-2 mb-2">
                  <ArrowDownTrayIcon :class="['h-5 w-5', form.server_side === 'a' ? 'text-primary-600 dark:text-primary-400' : 'text-text-secondary']" />
                  <span :class="['text-sm font-semibold', form.server_side === 'a' ? 'text-primary-700 dark:text-primary-300' : 'text-text']">
                    Site A — Server
                  </span>
                </div>
                <p class="text-xs text-text-secondary">{{ selectedAgentA?.hostname || 'Site A' }} listens</p>
                <p class="text-xs text-text-tertiary">{{ selectedAgentA?.public_ip || '' }}</p>
              </button>

              <button
                type="button"
                @click="form.server_side = 'b'"
                :class="[
                  'flex flex-col items-center p-4 rounded-lg border-2 transition-colors text-left',
                  form.server_side === 'b'
                    ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                    : 'border-border bg-surface hover:bg-surface-tertiary'
                ]"
              >
                <div class="flex items-center space-x-2 mb-2">
                  <ArrowDownTrayIcon :class="['h-5 w-5', form.server_side === 'b' ? 'text-primary-600 dark:text-primary-400' : 'text-text-secondary']" />
                  <span :class="['text-sm font-semibold', form.server_side === 'b' ? 'text-primary-700 dark:text-primary-300' : 'text-text']">
                    Site B — Server
                  </span>
                </div>
                <p class="text-xs text-text-secondary">{{ selectedAgentB?.hostname || 'Site B' }} listens</p>
                <p class="text-xs text-text-tertiary">{{ selectedAgentB?.public_ip || '' }}</p>
              </button>
            </div>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Site A Networks -->
            <div class="p-4 bg-surface-secondary rounded-lg space-y-3">
              <div class="flex items-center space-x-2">
                <h4 class="text-sm font-semibold text-text">{{ selectedAgentA?.hostname || 'Site A' }}</h4>
                <span v-if="form.server_side === 'a'" class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300">Server</span>
                <span v-else class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium bg-surface-tertiary text-text-secondary">Client</span>
              </div>
              <div>
                <label class="block text-xs font-medium text-text-secondary mb-1">Tunnel Address (CIDR)</label>
                <input v-model="form.site_a.tunnel_address" type="text" placeholder="10.100.50.254/24"
                  class="w-full px-3 py-1.5 bg-surface border border-border rounded text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
                <p class="mt-1 text-xs text-text-tertiary">
                  This gateway's IP within the shared tunnel network (e.g. 10.100.50.254/24).
                  Both sites must use the same /prefix.
                </p>
              </div>
              <NetworkSelector
                v-model:serverNetworks="form.site_a.lan_networks_str"
                v-model:peerNetworks="siteADummy"
                :hidePeerSection="true"
                serverLabel="Networks behind this site"
                serverHelpText="LAN networks reachable through this site that remote agents should route here."
              />
            </div>

            <!-- Site B Networks -->
            <div class="p-4 bg-surface-secondary rounded-lg space-y-3">
              <div class="flex items-center space-x-2">
                <h4 class="text-sm font-semibold text-text">{{ selectedAgentB?.hostname || 'Site B' }}</h4>
                <span v-if="form.server_side === 'b'" class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300">Server</span>
                <span v-else class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium bg-surface-tertiary text-text-secondary">Client</span>
              </div>
              <div>
                <label class="block text-xs font-medium text-text-secondary mb-1">Tunnel Address (CIDR)</label>
                <input v-model="form.site_b.tunnel_address" type="text" placeholder="10.100.50.253/24"
                  class="w-full px-3 py-1.5 bg-surface border border-border rounded text-text text-sm ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-500" />
                <p class="mt-1 text-xs text-text-tertiary">
                  This gateway's IP within the shared tunnel network (e.g. 10.100.50.253/24).
                  Must be in the same network as Site A's address.
                </p>
              </div>
              <NetworkSelector
                v-model:serverNetworks="form.site_b.lan_networks_str"
                v-model:peerNetworks="siteBDummy"
                :hidePeerSection="true"
                serverLabel="Networks behind this site"
                serverHelpText="LAN networks reachable through this site that remote agents should route here."
              />
            </div>
          </div>

          <!-- Tunnel address validation error -->
          <div v-if="tunnelAddressError" class="p-3 bg-error-50 dark:bg-error-900/10 border border-error-200 dark:border-error-800 rounded-lg text-sm text-error-700 dark:text-error-300">
            {{ tunnelAddressError }}
          </div>

          <div class="flex justify-between">
            <button @click="step = 1" class="px-4 py-2 border border-border rounded-lg text-text text-sm hover:bg-surface-tertiary transition-colors">
              Back
            </button>
            <button @click="step = 3" :disabled="!canProceedStep2"
              :class="[canProceedStep2 ? 'bg-primary-600 text-white hover:bg-primary-700' : 'bg-surface-tertiary text-text-tertiary cursor-not-allowed',
              'px-4 py-2 rounded-lg text-sm font-medium transition-colors']">
              Next
            </button>
          </div>
        </div>

        <!-- Step 3: Review & Deploy -->
        <div v-if="step === 3" class="p-6 space-y-5">
          <div class="text-center mb-4">
            <h4 class="text-base font-semibold text-text">{{ form.link_name || 'Site-to-Site Link' }}</h4>
          </div>

          <!-- Visual Link Diagram -->
          <div class="flex items-center justify-center space-x-4 py-4">
            <!-- Site A card -->
            <div class="text-center p-4 bg-surface-secondary rounded-lg min-w-[140px]">
              <ServerIcon class="h-8 w-8 text-primary-600 dark:text-primary-400 mx-auto mb-2" />
              <p class="text-sm font-semibold text-text">{{ selectedAgentA?.hostname }}</p>
              <p class="text-xs text-text-secondary font-mono">{{ form.site_a.tunnel_address }}</p>
              <p class="text-xs text-text-tertiary font-mono">{{ selectedAgentA?.public_ip }}</p>
              <span v-if="form.server_side === 'a'" class="mt-1 inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300">Server</span>
              <span v-else class="mt-1 inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium bg-surface-tertiary text-text-secondary">Client</span>
            </div>
            <div class="flex flex-col items-center">
              <ArrowsRightLeftIcon class="h-8 w-8 text-success-500" />
              <span class="text-xs text-text-tertiary mt-1">WireGuard</span>
            </div>
            <!-- Site B card -->
            <div class="text-center p-4 bg-surface-secondary rounded-lg min-w-[140px]">
              <ServerIcon class="h-8 w-8 text-primary-600 dark:text-primary-400 mx-auto mb-2" />
              <p class="text-sm font-semibold text-text">{{ selectedAgentB?.hostname }}</p>
              <p class="text-xs text-text-secondary font-mono">{{ form.site_b.tunnel_address }}</p>
              <p class="text-xs text-text-tertiary font-mono">{{ selectedAgentB?.public_ip }}</p>
              <span v-if="form.server_side === 'b'" class="mt-1 inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300">Server</span>
              <span v-else class="mt-1 inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium bg-surface-tertiary text-text-secondary">Client</span>
            </div>
          </div>

          <!-- Tunnel network note -->
          <div class="p-3 bg-surface-secondary rounded-lg text-xs text-text-secondary text-center">
            Shared tunnel network: <span class="font-mono text-text">{{ derivedTunnelNetwork }}</span>
          </div>

          <!-- Routing Summary -->
          <div class="grid grid-cols-2 gap-4 text-xs">
            <div class="p-3 bg-surface-secondary rounded-lg">
              <p class="font-medium text-text-secondary mb-1">{{ selectedAgentA?.hostname }} routes to:</p>
              <p v-for="n in parseCIDRList(form.site_b.lan_networks_str)" :key="n" class="font-mono text-text">{{ n }}</p>
              <p v-if="!parseCIDRList(form.site_b.lan_networks_str).length" class="text-text-tertiary italic">No LAN networks specified</p>
            </div>
            <div class="p-3 bg-surface-secondary rounded-lg">
              <p class="font-medium text-text-secondary mb-1">{{ selectedAgentB?.hostname }} routes to:</p>
              <p v-for="n in parseCIDRList(form.site_a.lan_networks_str)" :key="n" class="font-mono text-text">{{ n }}</p>
              <p v-if="!parseCIDRList(form.site_a.lan_networks_str).length" class="text-text-tertiary italic">No LAN networks specified</p>
            </div>
          </div>

          <div class="flex justify-between">
            <button @click="step = 2" class="px-4 py-2 border border-border rounded-lg text-text text-sm hover:bg-surface-tertiary transition-colors">
              Back
            </button>
            <button @click="deploy" class="px-4 py-2 bg-primary-600 text-white rounded-lg text-sm font-medium hover:bg-primary-700 transition-colors">
              Deploy Link
            </button>
          </div>
        </div>

        <!-- Step 4: Deploying -->
        <div v-if="step === 4" class="p-6 space-y-5">
          <!-- Progress -->
          <div>
            <div class="flex items-center justify-between mb-1">
              <span class="text-sm font-medium text-text">{{ deployLabel }}</span>
            </div>
            <div class="h-2.5 bg-surface-tertiary rounded-full overflow-hidden">
              <div class="h-full rounded-full transition-all duration-500"
                :class="deployStatus === 'error' ? 'bg-error-500' : deployStatus === 'connected' ? 'bg-success-500' : deployStatus === 'pending' ? 'bg-warning-500' : 'bg-primary-600'"
                :style="{ width: deployProgress + '%' }"></div>
            </div>
          </div>

          <!-- Steps -->
          <div class="space-y-2">
            <div v-for="ds in deploySteps" :key="ds.id" class="flex items-center space-x-3 py-1.5">
              <CheckCircleIcon v-if="ds.done" class="h-5 w-5 text-success-500 flex-shrink-0" />
              <ArrowPathIcon v-else-if="ds.active" class="h-5 w-5 text-primary-500 animate-spin flex-shrink-0" />
              <XCircleIcon v-else-if="ds.error" class="h-5 w-5 text-error-500 flex-shrink-0" />
              <div v-else class="h-5 w-5 rounded-full border-2 border-border flex-shrink-0"></div>
              <span :class="[
                ds.active ? 'text-text font-medium' : ds.done ? 'text-success-600 dark:text-success-400' : ds.error ? 'text-error-600' : 'text-text-tertiary',
                'text-sm'
              ]">{{ ds.label }}</span>
            </div>
          </div>

          <!-- Error Message -->
          <div v-if="deployError" class="p-3 bg-error-50 dark:bg-error-900/10 border border-error-200 dark:border-error-800 rounded-lg">
            <p class="text-sm text-error-700 dark:text-error-300">{{ deployError }}</p>
          </div>

          <!-- Done Button -->
          <div v-if="deployStatus === 'connected' || deployStatus === 'pending' || deployStatus === 'error'" class="flex justify-end">
            <button @click="close"
              :class="[
                deployStatus === 'error' ? 'bg-error-600 hover:bg-error-700' : 'bg-success-600 hover:bg-success-700',
                'px-4 py-2 text-white rounded-lg text-sm font-medium transition-colors'
              ]">
              {{ deployStatus === 'error' ? 'Close' : 'Done' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, computed, onMounted, watch } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  XMarkIcon,
  ChevronUpDownIcon,
  ServerIcon,
  ArrowsRightLeftIcon,
  CheckCircleIcon,
  ArrowPathIcon,
  XCircleIcon,
  ArrowDownTrayIcon
} from '@heroicons/vue/24/outline'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import {
  createQuickLink, getAvailableAgents, suggestSubnet, getLink,
  type AvailableAgent
} from '@/services/siteToSiteApi'

const props = defineProps<{
  isOpen: boolean
}>()

const emit = defineEmits(['close', 'created'])

const step = ref(1)
const agents = ref<AvailableAgent[]>([])

// Throwaway dummy refs — NetworkSelector requires a peerNetworks binding but
// the peer-half is unused in the S2S context.
const siteADummy = ref('')
const siteBDummy = ref('')

// Parse a comma-separated CIDR string into a clean string array.
const parseCIDRList = (raw: string): string[] =>
  (raw || '').split(',').map(s => s.trim()).filter(s => s.length > 0)

// Parse a CIDR string such as "10.100.50.254/24" into its network address
// ("10.100.50.0") and prefix length (24).  Returns null when unparseable.
interface ParsedCIDR {
  networkAddr: string
  prefix: number
  hostIp: string
}

const parseCIDR = (cidr: string): ParsedCIDR | null => {
  const match = cidr.trim().match(/^(\d{1,3}(?:\.\d{1,3}){3})\/(\d{1,2})$/)
  if (!match) return null
  const parts = match[1].split('.').map(Number)
  const prefix = parseInt(match[2], 10)
  if (parts.some(p => p > 255) || prefix > 32) return null

  const ipInt = (parts[0] << 24) | (parts[1] << 16) | (parts[2] << 8) | parts[3]
  const mask = prefix === 0 ? 0 : (~0 << (32 - prefix)) >>> 0
  const networkInt = (ipInt & mask) >>> 0
  const networkAddr = [
    (networkInt >>> 24) & 0xff,
    (networkInt >>> 16) & 0xff,
    (networkInt >>> 8) & 0xff,
    networkInt & 0xff
  ].join('.')
  return { networkAddr, prefix, hostIp: match[1] }
}

const form = ref({
  link_name: '',
  server_side: 'a' as 'a' | 'b',
  persistent_keepalive: 25,
  mtu: 1420,
  site_a: { agent_id: '', tunnel_address: '', lan_networks_str: '' },
  site_b: { agent_id: '', tunnel_address: '', lan_networks_str: '' }
})

// Validate that both tunnel addresses parse as CIDRs, share the same network,
// and have different host IPs.
const tunnelAddressError = computed((): string => {
  const a = form.value.site_a.tunnel_address.trim()
  const b = form.value.site_b.tunnel_address.trim()
  if (!a || !b) return ''
  const pa = parseCIDR(a)
  const pb = parseCIDR(b)
  if (!pa) return tr('Site A tunnel address is not a valid CIDR (e.g. 10.100.50.254/24).')
  if (!pb) return tr('Site B tunnel address is not a valid CIDR (e.g. 10.100.50.253/24).')
  if (pa.prefix !== pb.prefix) return tr('Prefix lengths differ (/{0} vs /{1}). Both sides must use the same tunnel network.', [pa.prefix, pb.prefix])
  if (pa.networkAddr !== pb.networkAddr) return tr('Network addresses differ ({0}/{1} vs {2}/{3}). Both tunnel addresses must be in the same network.', [pa.networkAddr, pa.prefix, pb.networkAddr, pb.prefix])
  if (pa.hostIp === pb.hostIp) return tr('Both sites have the same host IP. Each gateway needs a distinct IP within the tunnel network.')
  return ''
})

// The shared tunnel network derived from Site A's address (used in the summary).
const derivedTunnelNetwork = computed((): string => {
  const pa = parseCIDR(form.value.site_a.tunnel_address.trim())
  if (!pa) return '—'
  return `${pa.networkAddr}/${pa.prefix}`
})

// Deploy state
const deployStatus = ref('')
const deployProgress = ref(0)
const deployLabel = ref('Preparing...')
const deployError = ref('')
const deploySteps = ref([
  { id: 'keys_a', label: tr('Generating keys on Site A'), done: false, active: false, error: false },
  { id: 'keys_b', label: tr('Generating keys on Site B'), done: false, active: false, error: false },
  { id: 'iface_a', label: tr('Creating interface on Site A'), done: false, active: false, error: false },
  { id: 'iface_b', label: tr('Creating interface on Site B'), done: false, active: false, error: false },
  { id: 'peer_a', label: tr('Adding peer on Site A'), done: false, active: false, error: false },
  { id: 'peer_b', label: tr('Adding peer on Site B'), done: false, active: false, error: false },
  { id: 'verify', label: tr('Verifying handshake'), done: false, active: false, error: false }
])

const selectedAgentA = computed(() => agents.value.find(a => a.agent_id === form.value.site_a.agent_id))
const selectedAgentB = computed(() => agents.value.find(a => a.agent_id === form.value.site_b.agent_id))

const availableAgentsForA = computed(() =>
  agents.value
    .filter(a => a.agent_id !== form.value.site_b.agent_id)
    .sort((a, b) => String(a.agent_id).localeCompare(String(b.agent_id), undefined, { sensitivity: 'base', numeric: true }))
)
const availableAgentsForB = computed(() =>
  agents.value
    .filter(a => a.agent_id !== form.value.site_a.agent_id)
    .sort((a, b) => String(a.agent_id).localeCompare(String(b.agent_id), undefined, { sensitivity: 'base', numeric: true }))
)

const canProceedStep1 = computed(() =>
  form.value.site_a.agent_id && form.value.site_b.agent_id && form.value.site_a.agent_id !== form.value.site_b.agent_id
)

const canProceedStep2 = computed(() =>
  form.value.link_name.trim() !== '' &&
  form.value.site_a.tunnel_address.trim() !== '' &&
  form.value.site_b.tunnel_address.trim() !== '' &&
  tunnelAddressError.value === ''
)

const resetState = () => {
  step.value = 1
  form.value = {
    link_name: '',
    server_side: 'a',
    persistent_keepalive: 25,
    mtu: 1420,
    site_a: { agent_id: '', tunnel_address: '', lan_networks_str: '' },
    site_b: { agent_id: '', tunnel_address: '', lan_networks_str: '' }
  }
  siteADummy.value = ''
  siteBDummy.value = ''
  deployStatus.value = ''
  deployProgress.value = 0
  deployLabel.value = 'Preparing...'
  deployError.value = ''
  deploySteps.value.forEach(s => { s.done = false; s.active = false; s.error = false })
}

// The status poll; cleared when the dialog closes (it kept running).
let activePoll: ReturnType<typeof setInterval> | null = null
const stopPolling = () => {
  if (activePoll) clearInterval(activePoll)
  activePoll = null
}

const close = () => {
  stopPolling()
  resetState()
  emit('close')
}

const closeIfIdle = () => {
  if (step.value < 4 || deployStatus.value === 'connected' || deployStatus.value === 'pending' || deployStatus.value === 'error') close()
}

const simulateProgress = (stepIdx: number, pct: number, label: string) => {
  deploySteps.value.forEach((s, i) => {
    if (i < stepIdx) { s.done = true; s.active = false }
    else if (i === stepIdx) { s.active = true; s.done = false }
    else { s.active = false; s.done = false }
  })
  deployProgress.value = pct
  deployLabel.value = label
}

const deploy = async () => {
  step.value = 4
  deployStatus.value = 'deploying'
  simulateProgress(0, 5, tr('Generating keys on Site A...'))

  try {
    const response = await createQuickLink({
      site_a: {
        agent_id: form.value.site_a.agent_id,
        tunnel_address: form.value.site_a.tunnel_address.trim(),
        lan_networks: parseCIDRList(form.value.site_a.lan_networks_str)
      },
      site_b: {
        agent_id: form.value.site_b.agent_id,
        tunnel_address: form.value.site_b.tunnel_address.trim(),
        lan_networks: parseCIDRList(form.value.site_b.lan_networks_str)
      },
      server_side: form.value.server_side,
      link_name: form.value.link_name.trim(),
      persistent_keepalive: form.value.persistent_keepalive,
      mtu: form.value.mtu
    })

    const linkId = response.link_id
    simulateProgress(1, 15, tr('Generating keys on Site B...'))

    // Poll for status. While the backend still reports "deploying" the wait
    // goes on (both sides can take over 200 s); "no handshake yet" is only
    // reported once deployment itself has finished.
    let attempts = 0
    const maxAttempts = 30
    const maxDeployingAttempts = 180 // 6 minutes
    stopPolling()
    const pollInterval = setInterval(async () => {
      attempts++
      try {
        const link = await getLink(linkId)

        if (link.status === 'connected') {
          clearInterval(pollInterval)
          deploySteps.value.forEach(s => { s.done = true; s.active = false })
          deployProgress.value = 100
          deployLabel.value = tr('Site-to-site link established')
          deployStatus.value = 'connected'
          emit('created')
        } else if (link.status === 'error') {
          clearInterval(pollInterval)
          deployError.value = link.error_message || tr('Deployment failed')
          deployStatus.value = 'error'
          const activeStep = deploySteps.value.find(s => s.active)
          if (activeStep) { activeStep.error = true; activeStep.active = false }
        } else if (link.status === 'deploying') {
          // Simulate progress through steps
          const progress = Math.min(90, 15 + (attempts * 3))
          const stepIdx = Math.min(6, Math.floor(attempts / 3))
          const labels = [tr('Generating keys...'), tr('Creating interfaces...'), tr('Creating interfaces...'), tr('Adding peers...'), tr('Adding peers...'), tr('Verifying handshake...'), 'Verifying...']
          simulateProgress(stepIdx, progress, labels[stepIdx] || 'Deploying...')
        }

        if (link.status === 'deploying' && attempts < maxDeployingAttempts) {
          return
        }
        if (attempts >= maxAttempts) {
          // Interfaces and peers are in place, but the sites have not reached
          // each other yet. Say so: this used to tick "Verifying handshake"
          // and report success for a tunnel that never came up.
          clearInterval(pollInterval)
          const last = deploySteps.value.length - 1
          deploySteps.value.forEach((s, i) => { s.done = i < last; s.active = false })
          deployProgress.value = 90
          deployLabel.value = tr('Link deployed, no handshake yet. It turns connected in the list once the sites reach each other.')
          deployStatus.value = 'pending'
          emit('created')
        }
      } catch {
        // Ignore poll errors, keep trying
      }
    }, 2000)
    activePoll = pollInterval

  } catch (err: any) {
    deployError.value = err.message || tr('Failed to start deployment')
    deployStatus.value = 'error'
  }
}

const loadData = async () => {
  try {
    const [agentsList, suggestedSubnet] = await Promise.all([
      getAvailableAgents(),
      suggestSubnet().catch(() => '') // the agent list must not depend on it
    ])
    agents.value = agentsList

    // Derive two host IPs within the suggested network for pre-fill convenience.
    // e.g. suggested "10.100.50.0/24" -> site_a gets 10.100.50.254/24, site_b gets 10.100.50.253/24
    const slashIdx = suggestedSubnet.indexOf('/')
    const ipPart = slashIdx >= 0 ? suggestedSubnet.slice(0, slashIdx) : suggestedSubnet
    const prefix = slashIdx >= 0 ? suggestedSubnet.slice(slashIdx + 1) : '24'
    const octets = ipPart.split('.')
    if (octets.length === 4) {
      const base = octets.slice(0, 3).join('.')
      form.value.site_a.tunnel_address = `${base}.254/${prefix}`
      form.value.site_b.tunnel_address = `${base}.253/${prefix}`
    }
  } catch (err) {
    console.error('Failed to load wizard data:', err)
  }
}

watch(() => props.isOpen, (open) => {
  if (open) {
    resetState()
    loadData()
  }
})

onMounted(() => {
  if (props.isOpen) loadData()
})
</script>
