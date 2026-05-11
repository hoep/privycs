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
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="relative transform overflow-hidden rounded-xl bg-surface shadow-xl transition-all w-full max-w-2xl flex flex-col">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border flex items-center justify-between flex-shrink-0">
                <div class="flex items-center space-x-3">
                  <div class="w-10 h-10 bg-info-600 rounded-lg flex items-center justify-center">
                    <StrongSwanIcon class="w-6 h-6 text-white" />
                  </div>
                  <div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      Edit IPSec Interface
                    </DialogTitle>
                    <p class="text-sm text-text-secondary">{{ interfaceData?.interface_name }}</p>
                  </div>
                </div>
                <button
                  type="button"
                  class="rounded-md text-text-tertiary hover:text-text-secondary transition-colors"
                  @click="$emit('close')"
                >
                  <XMarkIcon class="h-6 w-6" />
                </button>
              </div>

              <!-- Interface Info Banner -->
              <div class="px-6 py-3 bg-surface-secondary/50 border-b border-border">
                <div class="flex items-center justify-between text-xs">
                  <div class="flex items-center space-x-4">
                    <span class="text-text-secondary">Agent: <span class="text-text font-medium">{{ interfaceData?.agent_id }}</span></span>
                    <span class="text-text-secondary">Type: <span class="text-text font-medium">{{ getTypeDisplayName(interfaceData?.interface_type) }}</span></span>
                  </div>
                  <div class="flex items-center space-x-4">
                    <span class="text-text-secondary">IKE: <span class="text-text font-medium">v{{ interfaceData?.ike_version || 2 }}</span></span>
                    <span class="text-text-secondary">Auth: <span class="text-text font-medium">{{ getAuthDisplayName(interfaceData?.auth_method) }}</span></span>
                  </div>
                </div>
              </div>

              <!-- Tabs -->
              <div class="border-b border-border">
                <nav class="grid grid-cols-3 px-6" aria-label="Tabs">
                  <button
                    v-for="(tab, index) in tabs"
                    :key="tab.id"
                    @click="activeTab = tab.id"
                    :class="[
                      'min-h-[48px] py-3 flex items-center justify-center gap-2 text-sm font-medium border-b-2 -mb-px transition-colors',
                      activeTab === tab.id
                        ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                        : 'border-transparent text-text-secondary hover:text-text hover:border-border'
                    ]"
                  >
                    <component :is="tab.icon" class="h-4 w-4 flex-shrink-0" />
                    <span>{{ tab.name }}</span>
                    <span :class="['w-2 h-2 rounded-full flex-shrink-0', tab.id === 'identity' && identityChanged ? 'bg-warning-500' : 'bg-transparent']"></span>
                  </button>
                </nav>
              </div>

              <!-- Tab Content - Fixed height to prevent modal jumping -->
              <form @submit.prevent="handleSubmit" class="flex-1">
                <div class="p-6 h-[400px] overflow-y-auto">
                  <!-- Tab 1: Identity & Network -->
                  <div v-show="activeTab === 'identity'" class="space-y-5">
                    <!-- Identity Warning Box -->
                    <div class="rounded-lg border border-warning-200 dark:border-warning-800 bg-warning-50 dark:bg-warning-900/20 p-3">
                      <div class="flex items-start space-x-2">
                        <ExclamationTriangleIcon class="h-5 w-5 text-warning-600 dark:text-warning-400 mt-0.5 flex-shrink-0" />
                        <p class="text-xs text-warning-700 dark:text-warning-400">
                          <strong>Critical:</strong> Identities differentiate IPSec connections. Changing them restarts the interface.
                        </p>
                      </div>
                    </div>

                    <!-- Identity Fields -->
                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="block text-sm font-medium text-text mb-1.5">
                          Local Identity <span class="text-error-500">*</span>
                          <span class="ml-1 px-1 py-0.5 text-xs bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-400 rounded">Key</span>
                        </label>
                        <input
                          v-model="formData.local_id"
                          type="text"
                          placeholder="user@provider.com"
                          :class="[
                            'w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm',
                            identityChanged ? 'ring-2 ring-warning-500' : ''
                          ]"
                        />
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-text mb-1.5">
                          Remote Identity
                          <span v-if="requiresRemoteId" class="text-error-500">*</span>
                          <span class="ml-1 px-1 py-0.5 text-xs bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-400 rounded">Key</span>
                        </label>
                        <input
                          v-model="formData.remote_id"
                          type="text"
                          :placeholder="requiresRemoteId ? 'vpn.provider.com (REQUIRED)' : '%any'"
                          :class="[
                            'w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm',
                            identityChanged ? 'ring-2 ring-warning-500' : ''
                          ]"
                        />
                      </div>
                    </div>

                    <!-- Identity Change Notice -->
                    <div v-if="identityChanged" class="rounded-lg border border-info-200 dark:border-info-800 bg-info-50 dark:bg-info-900/20 p-3">
                      <div class="flex items-center space-x-2">
                        <InformationCircleIcon class="h-4 w-4 text-info-600 flex-shrink-0" />
                        <p class="text-xs text-info-700 dark:text-info-400">
                          Identity changed - interface will be restarted on save
                        </p>
                      </div>
                    </div>

                    <!-- Network Fields -->
                    <div class="pt-3 border-t border-border">
                      <h4 class="text-sm font-medium text-text mb-3">Network</h4>
                      <div class="grid grid-cols-2 gap-4">
                        <div>
                          <label class="block text-sm font-medium text-text mb-1.5">Remote Server Address <span class="text-error-500">*</span></label>
                          <input
                            v-model="formData.remote_addrs"
                            type="text"
                            placeholder="vpn.provider.com"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                          />
                          <p class="mt-1 text-xs text-text-tertiary">VPN server hostname or IP address</p>
                        </div>
                        <div>
                          <label class="block text-sm font-medium text-text mb-1.5">Local Address (CIDR)</label>
                          <input
                            v-model="formData.address"
                            type="text"
                            placeholder="10.100.125.254/24"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                          />
                        </div>
                        <div>
                          <label class="block text-sm font-medium text-text mb-1.5">Listen Port</label>
                          <input
                            v-model.number="formData.listen_port"
                            type="number"
                            min="1"
                            max="65535"
                            placeholder="500"
                            @blur="checkPortConflict"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                            :class="{'ring-2 ring-error-500': portError}"
                          />
                          <p v-if="portError" class="mt-1 text-xs text-error-500">{{ portError }}</p>
                        </div>
                        <div>
                          <label class="block text-sm font-medium text-text mb-1.5">Virtual IP Pool (IPv4)</label>
                          <input
                            v-model="formData.virtual_ip_pool"
                            type="text"
                            placeholder="10.100.125.0/24"
                            @blur="checkNetworkConflict"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm font-mono"
                            :class="{'ring-2 ring-error-500': networkError}"
                          />
                          <p v-if="networkError" class="mt-1 text-xs text-error-500">{{ networkError }}</p>
                        </div>
                        <div>
                          <label class="block text-sm font-medium text-text mb-1.5">Virtual IP Pool (IPv6)</label>
                          <input
                            v-model="formData.virtual_ip_pool_ipv6"
                            type="text"
                            placeholder="fd0a:647e::/112"
                            @blur="checkNetworkConflict"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm font-mono"
                          />
                          <p class="mt-1 text-xs text-text-tertiary">IPv6 pool for dual-stack (optional)</p>
                        </div>
                        <div>
                          <label class="block text-sm font-medium text-text mb-1.5">Local Traffic Selectors</label>
                          <input
                            v-model="formData.local_ts"
                            type="text"
                            placeholder="0.0.0.0/0, ::/0"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm font-mono"
                          />
                          <p class="mt-1 text-xs text-text-tertiary">Comma-separated CIDR ranges</p>
                        </div>
                        <div>
                          <label class="block text-sm font-medium text-text mb-1.5">Remote Traffic Selectors</label>
                          <input
                            v-model="formData.remote_ts"
                            type="text"
                            placeholder="dynamic"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm font-mono"
                          />
                          <p class="mt-1 text-xs text-text-tertiary">Client-side selectors (dynamic = pool)</p>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Tab 2: Security -->
                  <div v-show="activeTab === 'security'" class="space-y-5">
                    <!-- IKE/ESP Proposals -->
                    <div>
                      <h4 class="text-sm font-medium text-text mb-3">Cryptographic Proposals</h4>
                      <div class="grid grid-cols-2 gap-4">
                        <div>
                          <label class="block text-sm font-medium text-text mb-1.5">IKE Proposals</label>
                          <input
                            v-model="formData.ike_proposals_string"
                            type="text"
                            placeholder="aes256-sha256-modp2048"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm font-mono"
                          />
                          <p class="mt-1 text-xs text-text-tertiary">Phase 1 encryption</p>
                        </div>
                        <div>
                          <label class="block text-sm font-medium text-text mb-1.5">ESP Proposals</label>
                          <input
                            v-model="formData.esp_proposals_string"
                            type="text"
                            placeholder="aes256-sha256"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm font-mono"
                          />
                          <p class="mt-1 text-xs text-text-tertiary">Phase 2 encryption</p>
                        </div>
                      </div>
                    </div>

                    <!-- Lifetimes -->
                    <div class="pt-3 border-t border-border">
                      <h4 class="text-sm font-medium text-text mb-3">SA Lifetimes</h4>
                      <div class="grid grid-cols-2 gap-4">
                        <div>
                          <label class="block text-sm font-medium text-text mb-1.5">IKE Lifetime</label>
                          <input
                            v-model="formData.ike_lifetime"
                            type="text"
                            placeholder="4h"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                          />
                          <p class="mt-1 text-xs text-text-tertiary">Phase 1 SA rekey interval (e.g. 4h, 28800s)</p>
                        </div>
                        <div>
                          <label class="block text-sm font-medium text-text mb-1.5">ESP Lifetime</label>
                          <input
                            v-model="formData.esp_lifetime"
                            type="text"
                            placeholder="1h"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                          />
                          <p class="mt-1 text-xs text-text-tertiary">Phase 2 SA rekey interval (e.g. 1h, 3600s)</p>
                        </div>
                      </div>
                    </div>

                    <!-- DPD Configuration -->
                    <div class="pt-3 border-t border-border">
                      <h4 class="text-sm font-medium text-text mb-3">Dead Peer Detection</h4>
                      <div class="grid grid-cols-2 gap-4">
                        <div>
                          <label class="block text-sm font-medium text-text mb-1.5">DPD Delay</label>
                          <input
                            v-model="formData.dpd_delay"
                            type="text"
                            placeholder="30s"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                          />
                          <p class="mt-1 text-xs text-text-tertiary">Interval between keepalives</p>
                        </div>
                        <div>
                          <label class="block text-sm font-medium text-text mb-1.5">DPD Timeout</label>
                          <input
                            v-model="formData.dpd_timeout"
                            type="text"
                            placeholder="150s"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                          />
                          <p class="mt-1 text-xs text-text-tertiary">Time before peer is considered dead</p>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Tab 3: Options -->
                  <div v-show="activeTab === 'options'" class="space-y-5">
                    <!-- DNS Configuration -->
                    <div>
                      <h4 class="text-sm font-medium text-text mb-3">DNS Configuration</h4>
                      <div>
                        <label class="block text-sm font-medium text-text mb-1.5">Push DNS Servers</label>
                        <input
                          v-model="formData.push_dns_string"
                          type="text"
                          placeholder="1.1.1.1, 8.8.8.8"
                          class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                        />
                        <p class="mt-1 text-xs text-text-tertiary">Comma-separated DNS servers pushed to clients</p>
                      </div>
                    </div>

                    <!-- IKE Options -->
                    <div class="pt-3 border-t border-border">
                      <h4 class="text-sm font-medium text-text mb-3">IKE Options</h4>
                      <div class="space-y-3">
                        <label class="flex items-center cursor-pointer">
                          <input
                            v-model="formData.mobike"
                            type="checkbox"
                            class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-500"
                          />
                          <span class="ml-3 text-sm text-text">MOBIKE</span>
                          <span class="ml-2 text-xs text-text-tertiary">(IKEv2 Mobility and Multihoming)</span>
                        </label>
                        <label class="flex items-center cursor-pointer">
                          <input
                            v-model="formData.encap"
                            type="checkbox"
                            class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-500"
                          />
                          <span class="ml-3 text-sm text-text">Force UDP encapsulation</span>
                          <span class="ml-2 text-xs text-text-tertiary">(NAT-T even without NAT)</span>
                        </label>
                      </div>
                    </div>

                    <!-- Startup Options -->
                    <div class="pt-3 border-t border-border">
                      <h4 class="text-sm font-medium text-text mb-3">Startup Behavior</h4>
                      <label class="flex items-center cursor-pointer">
                        <input
                          v-model="formData.autostart"
                          type="checkbox"
                          class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-500"
                        />
                        <span class="ml-3 text-sm text-text">Autostart on boot</span>
                      </label>
                      <p class="mt-1 ml-7 text-xs text-text-tertiary">Automatically initiate connection when system starts</p>
                    </div>
                  </div>
                </div>
              </form>

              <!-- Footer -->
              <div class="px-6 py-4 border-t border-border flex-shrink-0 bg-surface-secondary/30">
                <p v-if="submitError" class="mb-2 text-sm text-error-500">{{ submitError }}</p>
                <div class="flex items-center justify-between">
                  <!-- Left side: Cancel or Back -->
                  <div>
                    <button
                      v-if="currentTabIndex === 0"
                      type="button"
                      @click="$emit('close')"
                      :disabled="saving"
                      class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-lg hover:bg-surface-secondary disabled:opacity-50 transition-colors"
                    >
                      Cancel
                    </button>
                    <button
                      v-else
                      type="button"
                      @click="goToPreviousTab"
                      :disabled="saving"
                      class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-lg hover:bg-surface-secondary disabled:opacity-50 transition-colors flex items-center gap-2"
                    >
                      <ChevronLeftIcon class="h-4 w-4" />
                      Back
                    </button>
                  </div>

                  <!-- Center: Warning if identity changed -->
                  <div v-if="identityChanged" class="flex items-center text-xs text-warning-600 dark:text-warning-400">
                    <ExclamationTriangleIcon class="h-4 w-4 mr-1" />
                    Will restart interface
                  </div>

                  <!-- Right side: Continue or Save -->
                  <div>
                    <button
                      v-if="currentTabIndex < tabs.length - 1"
                      type="button"
                      @click="goToNextTab"
                      class="px-4 py-2 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 rounded-lg transition-colors flex items-center gap-2"
                    >
                      Continue
                      <ChevronRightIcon class="h-4 w-4" />
                    </button>
                    <button
                      v-else
                      type="submit"
                      @click="handleSubmit"
                      :disabled="saving || !formData.local_id || (requiresRemoteId && !formData.remote_id)"
                      :class="[
                        'px-4 py-2 text-sm font-medium text-white rounded-lg disabled:opacity-50 transition-colors flex items-center',
                        identityChanged ? 'bg-warning-600 hover:bg-warning-700' : 'bg-primary-600 hover:bg-primary-700'
                      ]"
                    >
                      <svg v-if="saving" class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      {{ saving ? savingStatus || 'Saving...' : (identityChanged ? 'Save & Restart' : 'Save Changes') }}
                    </button>
                  </div>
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
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  XMarkIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon,
  FingerPrintIcon,
  ShieldCheckIcon,
  Cog6ToothIcon,
  ChevronLeftIcon,
  ChevronRightIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import { updateIPSecInterface } from '@/services/ipsecApi'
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
  const selfId = props.interfaceData?.id
  const conflict = props.existingInterfaces.find(i =>
    i.listen_port === port &&
    i.id !== selfId &&
    (!agentId || i.agent_id === agentId)
  )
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
    if (iface.id === selfId) continue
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

// Tab definitions
const tabs = [
  { id: 'identity', name: 'Identity & Network', icon: FingerPrintIcon },
  { id: 'security', name: 'Security', icon: ShieldCheckIcon },
  { id: 'options', name: 'Options', icon: Cog6ToothIcon }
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

    toast.success(identityChanged.value ? 'Interface updated and restarted' : 'Interface updated')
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
