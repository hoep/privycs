<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div class="pt-2">
      <div class="py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn/openvpn/interfaces"
              class="p-2 hover:bg-surface-tertiary rounded-lg transition-colors"
            >
              <svg class="h-5 w-5 text-text-tertiary" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M10.5 19.5L3 12m0 0l7.5-7.5M3 12h18" />
              </svg>
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <span class="ekg">// CREATE OPENVPN INTERFACE</span>
              <h1 class="text-2xl font-semibold text-text">
                  Create OpenVPN Interface
                </h1>
                <p class="text-sm text-text-secondary">
                  Configure a new OpenVPN server or client interface
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Progress Steps -->
    <div class="py-8">
      <nav aria-label="Progress">
        <ol role="list" class="flex items-center justify-center">
          <li v-for="(step, index) in steps" :key="step.name" :class="index !== steps.length - 1 ? 'pr-8 sm:pr-20' : ''" class="relative">
            <template v-if="currentStep > index + 1">
              <div class="absolute inset-0 flex items-center" aria-hidden="true">
                <div class="h-0.5 w-full bg-primary-600"></div>
              </div>
              <span class="relative flex h-8 w-8 items-center justify-center rounded-full bg-primary-600">
                <CheckIcon class="h-5 w-5 text-white" />
              </span>
            </template>
            <template v-else-if="currentStep === index + 1">
              <div class="absolute inset-0 flex items-center" aria-hidden="true">
                <div class="h-0.5 w-full bg-surface-tertiary"></div>
              </div>
              <span class="relative flex h-8 w-8 items-center justify-center rounded-full border-2 border-primary-600 bg-surface">
                <span class="h-2.5 w-2.5 rounded-full bg-primary-600"></span>
              </span>
            </template>
            <template v-else>
              <div class="absolute inset-0 flex items-center" aria-hidden="true">
                <div class="h-0.5 w-full bg-surface-tertiary"></div>
              </div>
              <span class="relative flex h-8 w-8 items-center justify-center rounded-full border-2 border-border bg-surface">
                <span class="h-2.5 w-2.5 rounded-full bg-transparent"></span>
              </span>
            </template>
            <span class="absolute top-10 left-1/2 transform -translate-x-1/2 w-max text-xs font-medium" :class="[currentStep >= index + 1 ? 'text-primary-600 dark:text-primary-400' : 'text-text-secondary', currentStep === index + 1 ? '' : 'hidden sm:block']">
              {{ step.name }}
            </span>
          </li>
        </ol>
      </nav>
    </div>

    <!-- Step Content -->
    <div class="max-w-4xl mx-auto px-6 pb-12">
      <div class="bg-surface rounded-xl shadow-sm border border-border p-8">

        <!-- Step 1: Role & Mode Selection -->
        <div v-if="currentStep === 1" class="space-y-8">
          <div>
            <h2 class="text-lg font-semibold text-text mb-2">Select Interface Role & Mode</h2>
            <p class="text-sm text-text-secondary">Choose the primary purpose and connection type for this OpenVPN interface</p>
          </div>

          <!-- Role Selection -->
          <div>
            <label class="text-base font-semibold text-text mb-4 block">Interface Role</label>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <button
                v-for="role in roles"
                :key="role.id"
                type="button"
                @click="formData.interface_role = role.id"
                :class="[
                  'p-6 rounded-lg border-2 transition-all text-left',
                  formData.interface_role === role.id
                    ? 'border-primary-600 bg-primary-50 dark:bg-primary-900/20'
                    : 'border-border hover:border-[var(--line-teal)] hover:border-[var(--line-teal)]'
                ]"
              >
                <div class="flex items-start space-x-4">
                  <div :class="['p-2 rounded-lg', role.iconBg]">
                    <component :is="role.icon" class="h-6 w-6" :class="role.iconColor" />
                  </div>
                  <div class="flex-1">
                    <h3 class="font-semibold text-text">{{ role.name }}</h3>
                    <p class="text-sm text-text-secondary mt-1">{{ role.description }}</p>
                  </div>
                </div>
              </button>
            </div>
          </div>

          <!-- Mode Selection -->
          <div>
            <label class="text-base font-semibold text-text mb-4 block">Interface Mode</label>
            <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
              <button
                v-for="mode in modes"
                :key="mode.id"
                type="button"
                @click="formData.interface_mode = mode.id"
                :class="[
                  'p-6 rounded-lg border-2 transition-all text-left',
                  formData.interface_mode === mode.id
                    ? 'border-primary-600 bg-primary-50 dark:bg-primary-900/20'
                    : 'border-border hover:border-[var(--line-teal)] hover:border-[var(--line-teal)]'
                ]"
              >
                <h3 class="font-semibold text-text">{{ mode.name }}</h3>
                <p class="text-sm text-text-secondary mt-2">{{ mode.description }}</p>
              </button>
            </div>
          </div>

          <!-- Role + Mode Combination Info -->
          <div v-if="formData.interface_role && formData.interface_mode" class="rounded-lg border border-primary-200 dark:border-primary-800 bg-primary-50 dark:bg-primary-900/20 p-4">
            <div class="flex items-start space-x-3">
              <InformationCircleIcon class="h-5 w-5 text-primary-600 dark:text-primary-400 mt-0.5" />
              <div class="flex-1">
                <h4 class="text-sm font-medium text-info-900 dark:text-info-300">Configuration: {{ getRoleModeLabel }}</h4>
                <p class="text-sm text-info-700 dark:text-info-400 mt-1">{{ getRoleModeDescription }}</p>
              </div>
            </div>
          </div>

          <!-- Overlay Provider Configuration (shown when overlay_clients role is selected) -->
          <div v-if="formData.interface_role === 'overlay_clients'" class="space-y-4 p-4 rounded-lg border border-primary-200 dark:border-primary-700 bg-primary-50 dark:bg-primary-900/20">
            <h4 class="text-sm font-semibold text-text flex items-center gap-2">
              <AdjustmentsHorizontalIcon class="h-4 w-4 text-primary-600 dark:text-primary-400" />
              Overlay Provider Configuration
            </h4>

            <!-- Provider Interface Selection -->
            <div>
              <label for="overlay-provider-interface" class="block text-sm font-medium text-text">
                Provider Interface
              </label>
              <div class="mt-1">
                <ThemedSelect
                  v-model="formData.overlay_provider_interface_id"
                  :options="overlayProviderInterfaceOptions"
                  placeholder="Select provider interface..."
                />
              </div>
              <p class="mt-1 text-xs text-text-secondary">
                Link to any overlay_providers interface (WireGuard or OpenVPN)
              </p>
            </div>

            <!-- Routing Policy Selection -->
            <div>
              <label for="overlay-routing-policy" class="block text-sm font-medium text-text">
                Routing Policy
              </label>
              <div class="mt-1">
                <ThemedSelect
                  v-model="formData.overlay_routing_policy"
                  :options="overlayRoutingPolicyOptions"
                  placeholder="Select routing policy..."
                />
              </div>
              <p class="mt-1 text-xs text-text-secondary">
                {{ overlayRoutingPolicies.find(p => p.id === formData.overlay_routing_policy)?.description }}
              </p>
            </div>

            <div v-if="overlayProviderInterfaces.length === 0" class="text-sm text-primary-600 dark:text-primary-400 flex items-center gap-2">
              <XCircleIcon class="h-4 w-4" />
              No overlay provider interfaces found. Create a WireGuard or OpenVPN interface with overlay_providers role first.
            </div>
          </div>
        </div>

        <!-- Step 2: Basic Configuration -->
        <div v-if="currentStep === 2" class="space-y-6">
          <div>
            <h2 class="text-lg font-semibold text-text mb-2">Basic Configuration</h2>
            <p class="text-sm text-text-secondary">Configure the fundamental interface settings</p>
          </div>

          <form @submit.prevent class="space-y-6">
            <!-- Agent Selection -->
            <div>
              <label class="block text-sm font-medium text-text mb-2">
                Target Agent <span class="text-error-500">*</span>
              </label>
              <Menu as="div" class="relative">
                <MenuButton class="inline-flex w-full justify-between gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                  {{ selectedAgent?.name || 'Select Agent' }}
                  <ChevronDownIcon class="-mr-1 h-5 w-5 text-text-tertiary" />
                </MenuButton>
                <transition
                  enter-active-class="transition ease-out duration-100"
                  enter-from-class="transform opacity-0 scale-95"
                  enter-to-class="transform opacity-100 scale-100"
                  leave-active-class="transition ease-in duration-75"
                  leave-from-class="transform opacity-100 scale-100"
                  leave-to-class="transform opacity-0 scale-95"
                >
                  <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left rounded-md bg-surface shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none max-h-60 overflow-auto">
                    <div class="py-1">
                      <MenuItem v-for="agent in sortedAgents" :key="agent.id" v-slot="{ active }">
                        <button
                          type="button"
                          @click="selectAgent(agent)"
                          :class="[
                            active ? 'bg-surface-tertiary text-text' : 'text-text',
                            'flex items-center px-4 py-2 text-sm w-full text-left'
                          ]"
                        >
                          <span :class="[agent.status === 'connected' ? 'bg-success-500' : 'bg-text-tertiary', 'inline-block w-2 h-2 rounded-full mr-2']"></span>
                          {{ agent.name }}
                        </button>
                      </MenuItem>
                    </div>
                  </MenuItems>
                </transition>
              </Menu>
              <p v-if="!formData.agent_id" class="mt-1 text-xs text-primary-600 dark:text-primary-400">Agent selection required</p>
            </div>

            <!-- Interface Name -->
            <div>
              <label class="block text-sm font-medium text-text mb-2">
                Interface Name <span class="text-error-500">*</span>
              </label>
              <input
                v-model="formData.interface_name"
                @input="checkNameConflict"
                type="text"
                required
                placeholder="ovpn0"
                :class="[
                  'w-full rounded-md bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500',
                  nameConflictWarning ? 'border-warning-500' : 'border-border'
                ]"
              />
              <p v-if="nameConflictWarning" class="mt-1 text-xs text-warning-600 dark:text-warning-400">
                {{ nameConflictWarning }}
              </p>
              <p v-else class="mt-1 text-xs text-text-secondary">
                Suggested next available name. Format: ovpn0, ovpn1, etc.
              </p>
            </div>

            <!-- Listen Port (hidden for client mode) -->
            <div v-if="!isClientMode">
              <label class="block text-sm font-medium text-text mb-2">
                Listen Port <span class="text-error-500">*</span>
              </label>
              <NumberInput
                v-model="formData.port"
                :min="1"
                :max="65535"
                placeholder="1194"
                @update:modelValue="checkPortConflict"
              />
              <p v-if="portConflictWarning" class="mt-1 text-xs text-warning-600 dark:text-warning-400">
                {{ portConflictWarning }}
              </p>
              <p v-else class="mt-1 text-xs text-text-secondary">
                Suggested next available port. Default: 1194 (UDP) or 443 (TCP)
              </p>
            </div>

            <!-- Protocol (hidden for client mode) -->
            <div v-if="!isClientMode">
              <label class="block text-sm font-medium text-text mb-2">Protocol</label>
              <ThemedSelect
                v-model="formData.protocol"
                :options="protocolOptions"
                placeholder="Select protocol"
              />
            </div>

            <!-- Server Network with Interface IP -->
            <div>
              <label class="block text-sm font-medium text-text mb-2">
                {{ isClientMode ? 'Internal Network (veth)' : 'Interface IP / Server Network' }}
                <span v-if="!isClientMode" class="text-error-500">*</span>
              </label>
              <input
                v-model="formData.server_network"
                @input="parseServerNetwork"
                type="text"
                required
                placeholder="10.8.0.254/24"
                :class="[
                  'w-full rounded-md bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 font-mono',
                  serverNetworkError ? 'border-error-500 focus:border-error-500 focus:ring-error-500' : 'border-border'
                ]"
              />
              <p v-if="serverNetworkError" class="mt-1 text-xs text-error-500">{{ serverNetworkError }}</p>
              <div v-else-if="networkInfo" class="mt-2 p-3 bg-primary-50 dark:bg-primary-900/20 rounded-lg border border-primary-200 dark:border-primary-800">
                <div class="flex items-start space-x-2">
                  <InformationCircleIcon class="h-4 w-4 text-primary-600 dark:text-primary-400 mt-0.5 flex-shrink-0" />
                  <div class="text-xs text-primary-700 dark:text-primary-300 space-y-1">
                    <p><span class="font-medium">Interface IP:</span> <code class="bg-info-100 dark:bg-info-800 px-1 rounded">{{ networkInfo.interfaceIP }}</code></p>
                    <p><span class="font-medium">Network:</span> <code class="bg-info-100 dark:bg-info-800 px-1 rounded">{{ networkInfo.network }}</code></p>
                    <p><span class="font-medium">Client IP Range:</span> <code class="bg-info-100 dark:bg-info-800 px-1 rounded">{{ networkInfo.clientRange }}</code></p>
                    <p><span class="font-medium">Available IPs:</span> {{ networkInfo.availableCount }}</p>
                  </div>
                </div>
              </div>
              <p v-else class="mt-1 text-xs text-text-secondary">
                Enter the interface IP with CIDR notation (e.g., <code class="bg-surface-tertiary px-1 rounded">10.8.0.254/24</code>).
                The interface will use this IP, clients get IPs from the remaining pool.
              </p>
              <SubnetWarning :cidr="formData.server_network" />
            </div>

            <!-- IPv6 Server Network -->
            <div>
              <label class="block text-sm font-medium text-text mb-2">
                IPv6 Interface IP / Server Network
              </label>
              <input
                v-model="formData.server_network_ipv6"
                @input="parseServerNetworkIPv6"
                type="text"
                placeholder="fd00:vpn::1/64"
                :class="[
                  'w-full rounded-md bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 font-mono',
                  serverNetworkIPv6Error ? 'border-error-500 focus:border-error-500 focus:ring-error-500' : 'border-border'
                ]"
              />
              <p v-if="serverNetworkIPv6Error" class="mt-1 text-xs text-error-500">{{ serverNetworkIPv6Error }}</p>
              <div v-else-if="networkInfoIPv6" class="mt-2 p-3 bg-primary-50 dark:bg-primary-900/20 rounded-lg border border-primary-200 dark:border-primary-800">
                <div class="flex items-start space-x-2">
                  <InformationCircleIcon class="h-4 w-4 text-primary-600 dark:text-primary-400 mt-0.5 flex-shrink-0" />
                  <div class="text-xs text-secondary-700 dark:text-secondary-300 space-y-1">
                    <p><span class="font-medium">Interface IPv6:</span> <code class="bg-secondary-100 dark:bg-secondary-800 px-1 rounded">{{ networkInfoIPv6.interfaceIP }}</code></p>
                    <p><span class="font-medium">Network:</span> <code class="bg-secondary-100 dark:bg-secondary-800 px-1 rounded">{{ networkInfoIPv6.network }}</code></p>
                  </div>
                </div>
              </div>
              <p v-else class="mt-1 text-xs text-text-secondary">
                Optional: IPv6 interface address with prefix (e.g., <code class="bg-surface-tertiary px-1 rounded">fd00:vpn::1/64</code>)
              </p>
            </div>

            <!-- DNS Servers -->
            <div>
              <label class="block text-sm font-medium text-text mb-2">DNS Servers</label>
              <input
                v-model="formData.dns_servers"
                type="text"
                placeholder="1.1.1.1, 8.8.8.8"
                class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
              <p class="mt-1 text-xs text-text-secondary">Comma-separated DNS server IPs to push to clients</p>
            </div>

            <!-- Push Routes -->
            <div>
              <label class="block text-sm font-medium text-text mb-2">Push Routes</label>
              <input
                v-model="formData.push_routes"
                type="text"
                placeholder="192.168.1.0/24, 10.0.0.0/8"
                class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
              />
              <p class="mt-1 text-xs text-text-secondary">Comma-separated routes to push to clients</p>
            </div>

            <!-- TLS Protection -->
            <div v-if="!isClientMode">
              <label class="block text-sm font-medium text-text mb-2">TLS Protection</label>
              <ThemedSelect
                v-model="formData.tls_mode"
                :options="tlsModeOptions"
                placeholder="Select TLS protection"
              />
              <p v-if="!agentSupportsV2" class="mt-1 text-xs text-text-secondary">tls-crypt-v2 hidden: this agent's OpenVPN is below 2.5.</p>
              <p v-else class="mt-1 text-xs text-text-secondary">TLS-Crypt-v2: per-client keys, best obfuscation; needs OpenVPN &ge; 2.5 clients.</p>
            </div>

            <!-- Certificate authority: a new one, or one of this site -->
            <div v-if="!isClientMode">
              <label class="block text-sm font-medium text-text mb-2">Certificate Authority</label>
              <AppListbox v-model="formData.ca_id" :options="caOptions" />
              <p class="mt-1 text-xs text-text-secondary">Existing CAs of this site can be shared between its servers</p>
            </div>
          </form>
        </div>

        <!-- Step 3: Review -->
        <div v-if="currentStep === 3" class="space-y-6">
          <div>
            <h2 class="text-lg font-semibold text-text mb-2">Review Configuration</h2>
            <p class="text-sm text-text-secondary">Verify your settings before creating the interface</p>
          </div>

          <dl class="divide-y divide-border">
            <div class="py-4">
              <dt class="text-sm font-medium text-text-secondary">Role & Mode</dt>
              <dd class="mt-1 text-sm text-text">{{ getRoleModeLabel }}</dd>
            </div>
            <div class="py-4">
              <dt class="text-sm font-medium text-text-secondary">Agent</dt>
              <dd class="mt-1 text-sm text-text">{{ selectedAgent?.name || '-' }}</dd>
            </div>
            <div class="py-4">
              <dt class="text-sm font-medium text-text-secondary">Interface Name</dt>
              <dd class="mt-1 text-sm font-mono text-text">{{ formData.interface_name || '-' }}</dd>
            </div>
            <div class="py-4">
              <dt class="text-sm font-medium text-text-secondary">Listen Port</dt>
              <dd class="mt-1 text-sm text-text">{{ formData.protocol.toUpperCase() }}:{{ formData.port }}</dd>
            </div>
            <div class="py-4">
              <dt class="text-sm font-medium text-text-secondary">Server Network (IPv4)</dt>
              <dd class="mt-1 text-sm font-mono text-text">
                {{ formData.server_network || '-' }}
                <span v-if="networkInfo" class="text-text-secondary ml-2">(Interface: {{ networkInfo.interfaceIP }})</span>
              </dd>
            </div>
            <div v-if="formData.server_network_ipv6" class="py-4">
              <dt class="text-sm font-medium text-text-secondary">Server Network (IPv6)</dt>
              <dd class="mt-1 text-sm font-mono text-text">
                {{ formData.server_network_ipv6 }}
                <span v-if="networkInfoIPv6" class="text-text-secondary ml-2">(Interface: {{ networkInfoIPv6.interfaceIP }})</span>
              </dd>
            </div>
            <div v-if="formData.dns_servers" class="py-4">
              <dt class="text-sm font-medium text-text-secondary">DNS Servers</dt>
              <dd class="mt-1 text-sm text-text">{{ formData.dns_servers }}</dd>
            </div>
            <div v-if="formData.push_routes" class="py-4">
              <dt class="text-sm font-medium text-text-secondary">Push Routes</dt>
              <dd class="mt-1 text-sm text-text">{{ formData.push_routes }}</dd>
            </div>
            <div v-if="!isClientMode" class="py-4">
              <dt class="text-sm font-medium text-text-secondary">Certificate Authority</dt>
              <dd class="mt-1 text-sm text-text">{{ caOptions.find(o => o.value === formData.ca_id)?.label }}</dd>
            </div>
            <!-- Overlay Configuration (only shown for overlay_clients role) -->
            <template v-if="formData.interface_role === 'overlay_clients'">
              <div class="py-4">
                <dt class="text-sm font-medium text-text-secondary">Provider Interface</dt>
                <dd class="mt-1 text-sm text-text">
                  {{ overlayProviderInterfaces.find(i => i.id === formData.overlay_provider_interface_id)?.display_name || 'Not selected' }}
                </dd>
              </div>
              <div class="py-4">
                <dt class="text-sm font-medium text-text-secondary">Routing Policy</dt>
                <dd class="mt-1 text-sm text-text">
                  {{ overlayRoutingPolicies.find(p => p.id === formData.overlay_routing_policy)?.name || formData.overlay_routing_policy }}
                </dd>
              </div>
            </template>
          </dl>
        </div>

        <!-- Navigation Buttons -->
        <div class="mt-8 flex justify-between pt-6 border-t border-border">
          <button
            v-if="currentStep > 1"
            type="button"
            @click="previousStep"
            class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-md hover:bg-surface-tertiary"
          >
            Previous
          </button>
          <div v-else></div>

          <div class="flex items-center space-x-3">
            <router-link
              to="/vpn/openvpn/interfaces"
              class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-md hover:bg-surface-tertiary"
            >
              Cancel
            </router-link>
            <button
              v-if="currentStep < 3"
              type="button"
              @click="nextStep"
              :disabled="!canProceed"
              class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              Next
            </button>
            <button
              v-else
              type="button"
              @click="createInterface"
              :disabled="creating"
              class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-500 disabled:opacity-50"
            >
              {{ creating ? 'Creating...' : 'Create Interface' }}
            </button>
          </div>
        </div>
      </div>
    </div>

  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  GlobeAltIcon,
  CheckIcon,
  InformationCircleIcon,
  ChevronDownIcon,
  ServerIcon,
  ShareIcon,
  CloudIcon,
  AdjustmentsHorizontalIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'
import { createOpenVPNInterface } from '@/services/openvpnApi'
import { apiRequest } from '@/config/api'
import { supportsTLSCryptV2 } from '@/utils/openvpnVersion'
import ThemedSelect from '@/components/ui/ThemedSelect.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import SubnetWarning from '@/components/ui/SubnetWarning.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import { useToast } from '@/composables/useToast'
import { useSiteCAs } from '@/composables/useSiteCAs'

const { showToast } = useToast()

// Select options
const protocolOptions = [
  { value: 'udp', label: tr('UDP (Recommended)') },
  { value: 'tcp', label: tr('TCP') }
]

const router = useRouter()

// Steps
const steps = [
  { name: tr('Role & Mode'), number: 1 },
  { name: tr('Configuration'), number: 2 },
  { name: tr('Review'), number: 3 }
]

const currentStep = ref(1)
const creating = ref(false)
const agents = ref([])
const selectedAgent = ref(null)

// Alphabetically sorted agents for the selection dropdown
const sortedAgents = computed(() =>
  [...(agents.value ?? [])].sort((a, b) =>
    String(a.name).localeCompare(String(b.name), undefined, { sensitivity: 'base', numeric: true })
  )
)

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
  ca_id: 0, // 0 = the site makes a new CA
  // Overlay client settings (when role is overlay_clients)
  overlay_provider_interface_id: null,
  overlay_routing_policy: 'lowest_latency'
})

// Certificate authorities of the selected site
const { caOptions } = useSiteCAs(formData)

// Whether the selected agent's OpenVPN supports tls-crypt-v2 (>= 2.5).
// Defaults to true so we never false-block; only positively-detected old
// agents have the option hidden. Complements the agent-side backstop.
const agentSupportsV2 = ref(true)

// TLS protection mode options. tls-crypt-v2 is excluded when the selected
// agent's OpenVPN is below 2.5.
const tlsModeOptions = computed(() => {
  const opts = [
    { value: 'none', label: tr('None') },
    { value: 'tls-auth', label: tr('TLS-Auth') },
    { value: 'tls-crypt', label: tr('TLS-Crypt') },
    { value: 'tls-crypt-v2', label: tr('TLS-Crypt-v2') }
  ]
  return agentSupportsV2.value ? opts : opts.filter(o => o.value !== 'tls-crypt-v2')
})

// Overlay provider interfaces (OpenVPN type)
const overlayProviderInterfaces = ref([])

// Existing OpenVPN interfaces (for port/name conflict detection)
const existingInterfaces = ref([])

// Port conflict warning
const portConflictWarning = ref('')

// Name conflict warning
const nameConflictWarning = ref('')

/**
 * Get list of already used ports from existing OpenVPN interfaces
 */
const usedPorts = computed(() => {
  return existingInterfaces.value
    .map(iface => iface.listen_port)
    .filter(port => port && port > 0)
})

/**
 * Get list of already used interface names
 */
const usedNames = computed(() => {
  return existingInterfaces.value.map(iface => iface.interface_name)
})

/**
 * Suggest next available port starting from 1194
 */
const suggestAvailablePort = () => {
  let port = 1194
  while (usedPorts.value.includes(port) && port < 65535) {
    port++
  }
  return port <= 65535 ? port : 1194
}

/**
 * Suggest next available interface name (ovpn0, ovpn1, ovpn2, ...)
 */
const suggestAvailableInterfaceName = () => {
  let index = 0
  let name = `ovpn${index}`
  while (usedNames.value.includes(name) && index < 100) {
    index++
    name = `ovpn${index}`
  }
  return index < 100 ? name : 'ovpn0'
}

/**
 * Check for port conflicts and set warning message
 */
const checkPortConflict = () => {
  const port = formData.value.port
  if (!port || port < 1) {
    portConflictWarning.value = ''
    return
  }

  // Scope by selected agent — ports on different agents do not
  // conflict (separate network namespaces).
  const agentId = formData.value.agent_id
  const conflictingInterface = existingInterfaces.value
    .filter(iface => !agentId || iface.agent_id === agentId)
    .find(iface => iface.listen_port === port)
  if (conflictingInterface) {
    const suggestedPort = suggestAvailablePort()
    portConflictWarning.value = tr('Port {0} is already in use by "{1}". Suggested: {2}', [port, conflictingInterface.interface_name, suggestedPort])
  } else {
    portConflictWarning.value = ''
  }
}

/**
 * Check for name conflicts and set warning message
 */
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

/**
 * Fetch existing OpenVPN interfaces for conflict detection
 */
const fetchExistingInterfaces = async () => {
  try {
    const response = await apiRequest('/api/v1/openvpn/interfaces')
    const interfacesList = response?.interfaces || []
    if (Array.isArray(interfacesList)) {
      existingInterfaces.value = interfacesList
      // Update default values to next available
      formData.value.port = suggestAvailablePort()
      formData.value.interface_name = suggestAvailableInterfaceName()
    }
  } catch (err) {
    console.warn('Failed to fetch existing OpenVPN interfaces:', err)
    // Keep defaults if fetch fails
  }
}

// Overlay routing policies (same as WireGuard for consistency)
const overlayRoutingPolicies = [
  { id: 'lowest_latency', name: tr('Lowest Latency'), description: tr('Route through provider with lowest latency') },
  { id: 'round_robin', name: tr('Round Robin'), description: tr('Rotate between healthy providers') },
  { id: 'geo_nearest', name: tr('Geo Nearest'), description: tr('Route based on client country') },
  { id: 'manual', name: tr('Manual'), description: tr('Use specific provider peer') }
]

// Computed options for ThemedSelect
const overlayProviderInterfaceOptions = computed(() => {
  return overlayProviderInterfaces.value
    .map(iface => ({
      value: iface.id,
      label: iface.display_name
    }))
    .sort((a, b) =>
      String(a.label).localeCompare(String(b.label), undefined, { sensitivity: 'base', numeric: true })
    )
})

const overlayRoutingPolicyOptions = overlayRoutingPolicies.map(policy => ({
  value: policy.id,
  label: policy.name
}))

// Fetch ALL overlay provider interfaces (both WireGuard and OpenVPN)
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
      // API returns { interfaces: [...], total, limit, offset }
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

// Network validation state
const serverNetworkError = ref('')
const serverNetworkIPv6Error = ref('')
const networkInfo = ref(null)
const networkInfoIPv6 = ref(null)

// Parse IPv4 CIDR and calculate network info
const parseServerNetwork = () => {
  const input = formData.value.server_network
  serverNetworkError.value = ''
  networkInfo.value = null

  if (!input) return

  // Parse IP/CIDR format
  const match = input.match(/^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})\/(\d{1,2})$/)
  if (!match) {
    serverNetworkError.value = tr('Invalid format. Use IP/CIDR notation (e.g., 10.8.0.254/24)')
    return
  }

  const octets = [parseInt(match[1]), parseInt(match[2]), parseInt(match[3]), parseInt(match[4])]
  const prefix = parseInt(match[5])

  // Validate octets
  if (octets.some(o => o < 0 || o > 255)) {
    serverNetworkError.value = tr('Invalid IP address. Each octet must be 0-255')
    return
  }

  // Validate prefix
  if (prefix < 8 || prefix > 30) {
    serverNetworkError.value = tr('Prefix must be between /8 and /30')
    return
  }

  // Calculate network details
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

  // Calculate client range (excluding interface IP, network, and broadcast)
  let rangeStart = firstHost
  let rangeEnd = lastHost

  // Format range IPs
  const formatIP = (int) => [
    (int >>> 24) & 255,
    (int >>> 16) & 255,
    (int >>> 8) & 255,
    int & 255
  ].join('.')

  // Adjust range description based on interface IP position
  let clientRange = ''
  const totalHosts = lastHost - firstHost + 1
  let availableCount = totalHosts - 1 // Minus interface IP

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

  // Basic IPv6/prefix validation
  const match = input.match(/^([a-fA-F0-9:]+)\/(\d{1,3})$/)
  if (!match) {
    serverNetworkIPv6Error.value = tr('Invalid format. Use IPv6/prefix notation (e.g., fd00:vpn::1/64)')
    return
  }

  const ipv6 = match[1]
  const prefix = parseInt(match[2])

  // Validate prefix
  if (prefix < 48 || prefix > 126) {
    serverNetworkIPv6Error.value = tr('Prefix must be between /48 and /126 for VPN use')
    return
  }

  // Basic IPv6 format check (simplified)
  if (!ipv6.includes(':')) {
    serverNetworkIPv6Error.value = tr('Invalid IPv6 address format')
    return
  }

  // Calculate network (simplified - just show the prefix)
  const parts = ipv6.split('::')
  let networkPrefix = ipv6
  if (parts.length === 2) {
    // Has :: compression
    networkPrefix = parts[0] || '0'
  }

  networkInfoIPv6.value = {
    interfaceIP: ipv6,
    network: `${networkPrefix}::/${prefix}`,
    prefix
  }
}

// Initialize network info on mount
const initNetworkInfo = () => {
  if (formData.value.server_network) {
    parseServerNetwork()
  }
}

// Roles - matching WireGuard UX exactly
const roles = [
  {
    id: 'server',
    name: tr('VPN Server'),
    description: tr('Standard OpenVPN server for remote client access'),
    icon: ServerIcon,
    iconBg: 'bg-primary-100 dark:bg-primary-900/30',
    iconColor: 'text-primary-600 dark:text-primary-400'
  },
  {
    id: 'routing',
    name: tr('Site-to-Site'),
    description: tr('Connect remote networks and offices with transparent routing'),
    icon: ShareIcon,
    iconBg: 'bg-primary-100 dark:bg-primary-900/30',
    iconColor: 'text-primary-600 dark:text-primary-400'
  },
  {
    id: 'overlay_providers',
    name: tr('VPN Provider'),
    description: tr('Interface for external VPN provider connections. Configure port and network for exit routing.'),
    icon: GlobeAltIcon,
    iconBg: 'bg-warning-100 dark:bg-warning-900/30',
    iconColor: 'text-warning-600 dark:text-warning-400'
  },
  {
    id: 'overlay_clients',
    name: tr('Overlay Clients'),
    description: tr('Server for clients that route through external VPN providers. Link to provider interface.'),
    icon: CloudIcon,
    iconBg: 'bg-primary-100 dark:bg-primary-900/30',
    iconColor: 'text-primary-600 dark:text-primary-400'
  }
]

// Modes - matching WireGuard UX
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

// Computed
// Check if interface mode is client (no port/network needed)
const isClientMode = computed(() => {
  return formData.value.interface_mode === 'client'
})

const canProceed = computed(() => {
  if (currentStep.value === 1) {
    return formData.value.interface_role && formData.value.interface_mode
  }
  if (currentStep.value === 2) {
    // Client mode only requires agent and name (no port/network)
    if (isClientMode.value) {
      return formData.value.agent_id && formData.value.interface_name
    }
    // Server and hybrid modes require agent, name, port, and server_network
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
    'overlay_providers-server': tr('VPN Provider server listening for connections from external VPN services. Routes traffic through configured exit points.'),
    'overlay_providers-client': tr('VPN Provider client connecting to external VPN services. Establishes outbound tunnels to provider endpoints.'),
    'overlay_providers-hybrid': tr('VPN Provider with bidirectional connectivity. Both accepts and initiates connections to external providers.'),
    'overlay_clients-server': tr('Server for end-users whose traffic routes through overlay providers.'),
    'overlay_clients-client': tr('Client connecting to overlay routing infrastructure.'),
    'overlay_clients-hybrid': tr('Overlay client with hybrid connectivity to provider interfaces.')
  }

  return descriptions[`${interface_role}-${interface_mode}`] || tr('Select a role and mode to see configuration details.')
})

// Helper function to map interface_role to valid interface_type
// Valid interface_type values are: 'server', 'client', 'p2p'
const getInterfaceTypeFromRole = (role, mode) => {
  const typeMapping = {
    'server': 'server',
    'client': 'client',
    'routing': 'p2p',
    'overlay': mode === 'client' ? 'client' : 'server',
    'overlay_providers': 'server', // Virtual container - no real network config
    'overlay_clients': 'server'    // VPN server for end-users
  }
  return typeMapping[role] || 'server'
}

// Check if role is virtual (no port/network needed)
// Note: overlay_providers still requires port and network configuration for API compliance
const isVirtualRole = computed(() => {
  // All roles now require port and network configuration
  return false
})

// Methods
const nextStep = () => {
  if (canProceed.value && currentStep.value < 3) {
    currentStep.value++
  }
}

const previousStep = () => {
  if (currentStep.value > 1) {
    currentStep.value--
  }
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

// React to agent changes: re-probe the version and, if the agent positively
// does not support tls-crypt-v2 while it is selected, fall back to tls-crypt.
watch(() => formData.value.agent_id, (agentId) => {
  checkAgentOpenVPNVersion(agentId)
})

watch(agentSupportsV2, (supported) => {
  if (!supported && formData.value.tls_mode === 'tls-crypt-v2') {
    formData.value.tls_mode = 'tls-crypt'
  }
})

const createInterface = async () => {
  // Validate network config for non-client modes only
  if (!isClientMode.value && serverNetworkError.value) {
    showToast(tr('Please fix the server network configuration'), 'error')
    return
  }

  try {
    creating.value = true

    // Parse DNS servers and push routes (only for non-client modes)
    const push_dns = (!isClientMode.value && formData.value.dns_servers)
      ? formData.value.dns_servers.split(',').map(s => s.trim()).filter(s => s)
      : []

    const push_routes = (!isClientMode.value && formData.value.push_routes)
      ? formData.value.push_routes.split(',').map(s => s.trim()).filter(s => s)
      : []

    // Build base payload
    let payload = {
      agent_id: formData.value.agent_id,
      interface_name: formData.value.interface_name,
      interface_type: getInterfaceTypeFromRole(formData.value.interface_role, formData.value.interface_mode),
      interface_role: formData.value.interface_role,
      interface_mode: formData.value.interface_mode,
      device_type: 'tun',
      topology: 'subnet'
    }

    // Add server-specific fields for non-client modes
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
      if (formData.value.ca_id) {
        payload.ca_id = formData.value.ca_id
      }
    } else {
      // Client mode: include internal network for veth pairs if provided
      if (formData.value.server_network) {
        payload.server_network = formData.value.server_network
      }
      if (formData.value.server_network_ipv6) {
        payload.server_network_ipv6 = formData.value.server_network_ipv6
      }
    }

    // Add overlay provider configuration if overlay_clients role
    if (formData.value.interface_role === 'overlay_clients') {
      const selectedProvider = overlayProviderInterfaces.value.find(
        i => i.id === formData.value.overlay_provider_interface_id
      )
      payload.overlay_provider_interface_id = formData.value.overlay_provider_interface_id
      payload.overlay_provider_vpn_type = selectedProvider?.vpn_type || null
      payload.overlay_routing_policy = formData.value.overlay_routing_policy
    }

    const response = await createOpenVPNInterface(payload)

    // Redirect to interface list
    router.push('/vpn/openvpn/interfaces')
  } catch (error) {
    console.error('Failed to create OpenVPN interface:', error)
    showToast(tr('Failed to create interface: {0}', [(error.message || tr('Unknown error'))]), 'error')
  } finally {
    creating.value = false
  }
}

// Lifecycle
onMounted(async () => {
  // Fetch existing interfaces FIRST to get correct port/name suggestions
  await fetchExistingInterfaces()

  // Initialize network info for default value
  initNetworkInfo()

  // Fetch overlay provider interfaces for linking
  fetchOverlayProviderInterfaces()

  try {
    const response = await apiRequest('/api/v1/agents')
    if (response && Array.isArray(response)) {
      // Exclude the gateway-host pseudo-agent (privycs-system) by id only: the
      // backend already drops it, and is_system_agent is also true for a REAL
      // agent on the gateway host, which must stay selectable.
      agents.value = response
        .filter(agent => agent.id !== 'privycs-system' && agent.id !== 'system-agent')
        .map(agent => ({
          id: agent.id,
          name: agent.id,
          status: agent.status || 'disconnected'
        }))
    }
  } catch (error) {
    console.error('Failed to load agents:', error)
    // Fallback agent
    agents.value = [{ id: 'unknown', name: 'Loading...', status: 'unknown' }]
  }
})
</script>
