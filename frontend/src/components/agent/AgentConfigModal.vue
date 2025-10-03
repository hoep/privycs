<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog class="relative z-50" @close="closeModal">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-surface-secondary/75 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-6xl sm:p-6 border border-border">
              <div>
                <div class="flex items-center justify-between mb-6">
                  <div class="flex items-center space-x-4">
                    <div class="flex h-12 w-12 items-center justify-center rounded-full bg-blue-100 dark:bg-blue-900/20">
                      <Cog6ToothIcon class="h-6 w-6 text-blue-600 dark:text-blue-400" aria-hidden="true" />
                    </div>
                    <div>
                      <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                        Agent Configuration
                      </DialogTitle>
                      <p class="text-sm text-text-secondary">
                        {{ agentId }} - Manage agent modules and configuration
                      </p>
                    </div>
                  </div>
                  <button
                    @click="closeModal"
                    class="rounded-md text-gray-400 hover:text-gray-500 focus:outline-none"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>

                <!-- Drift Detection Alert -->
                <div
                  v-if="driftItems.length > 0"
                  class="mb-4 p-4 bg-amber-50 dark:bg-amber-900/20 rounded-lg border border-amber-200 dark:border-amber-800"
                >
                  <div class="flex items-center space-x-2">
                    <ExclamationTriangleIcon class="h-5 w-5 text-amber-600 dark:text-amber-400" />
                    <span class="text-sm font-medium text-amber-800 dark:text-amber-200">
                      {{ driftItems.length }} configuration drift(s) detected
                    </span>
                    <button
                      @click="activeTab = 'drift'"
                      class="ml-auto text-sm text-amber-600 dark:text-amber-400 hover:text-amber-700 dark:hover:text-amber-300 font-medium"
                    >
                      View Details
                    </button>
                  </div>
                </div>

                <!-- Tab Navigation -->
                <div class="border-b border-border">
                  <nav class="-mb-px flex space-x-8">
                    <button
                      v-for="tab in tabs"
                      :key="tab.id"
                      @click="activeTab = tab.id"
                      :class="[
                        activeTab === tab.id
                          ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                          : 'border-transparent text-text-secondary hover:border-gray-300 hover:text-text',
                        'flex items-center space-x-2 border-b-2 py-4 px-1 text-sm font-medium transition-colors'
                      ]"
                    >
                      <component :is="tab.icon" class="h-5 w-5" />
                      <span>{{ tab.name }}</span>
                      <span
                        v-if="tab.id === 'drift' && driftItems.length > 0"
                        class="ml-2 rounded-full bg-amber-100 dark:bg-amber-900/40 px-2 py-0.5 text-xs font-medium text-amber-600 dark:text-amber-400"
                      >
                        {{ driftItems.length }}
                      </span>
                    </button>
                  </nav>
                </div>

                <!-- Tab Content -->
                <div class="mt-6 min-h-[400px]">
                  <!-- System Configuration Tab -->
                  <div v-show="activeTab === 'system'" class="space-y-4">
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">
                        System Configuration (JSON)
                      </label>
                      <textarea
                        v-model="systemConfig"
                        rows="12"
                        class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text font-mono focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                        placeholder='{"sysctl": {}, "packages": {}, "kernel_modules": []}'
                      ></textarea>
                      <p class="mt-1 text-xs text-text-secondary">
                        Configure system-level settings (sysctl, packages, kernel modules)
                      </p>
                    </div>
                  </div>

                  <!-- VPN Interfaces Tab -->
                  <div v-show="activeTab === 'vpn'" class="space-y-4">
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">
                        VPN Interfaces Configuration (JSON)
                      </label>
                      <textarea
                        v-model="vpnConfig"
                        rows="12"
                        class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text font-mono focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                        placeholder='{"wireguard": {"interfaces": []}, "openvpn": {"instances": []}}'
                      ></textarea>
                      <p class="mt-1 text-xs text-text-secondary">
                        Configure WireGuard and OpenVPN interfaces
                      </p>
                    </div>
                  </div>

                  <!-- Firewall Configuration Tab -->
                  <div v-show="activeTab === 'firewall'" class="space-y-4">
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">
                        Firewall Configuration (JSON)
                      </label>
                      <textarea
                        v-model="firewallConfig"
                        rows="12"
                        class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text font-mono focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                        placeholder='{"iptables": {"ipv4_rules": [], "ipv6_rules": []}, "ufw": {}, "nftables": {}}'
                      ></textarea>
                      <p class="mt-1 text-xs text-text-secondary">
                        Configure iptables, UFW, and nftables rules
                      </p>
                    </div>
                  </div>

                  <!-- Routing Configuration Tab -->
                  <div v-show="activeTab === 'routing'" class="space-y-4">
                    <div>
                      <label class="block text-sm font-medium text-text mb-2">
                        Routing Configuration (JSON)
                      </label>
                      <textarea
                        v-model="routingConfig"
                        rows="12"
                        class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text font-mono focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                        placeholder='{"static_routes": [], "policy_routing": {}, "dns": {}}'
                      ></textarea>
                      <p class="mt-1 text-xs text-text-secondary">
                        Configure static routes, policy routing, and DNS
                      </p>
                    </div>
                  </div>

                  <!-- Drift Detection Tab -->
                  <div v-show="activeTab === 'drift'" class="space-y-4">
                    <div v-if="driftItems.length === 0" class="text-center py-12">
                      <CheckCircleIcon class="mx-auto h-12 w-12 text-green-500" />
                      <h3 class="mt-4 text-lg font-medium text-text">No Configuration Drift</h3>
                      <p class="mt-2 text-text-secondary">
                        Agent configuration is in sync with desired state
                      </p>
                    </div>

                    <div v-else class="space-y-3">
                      <div
                        v-for="drift in driftItems"
                        :key="drift.id"
                        class="p-4 bg-background rounded-lg border border-border"
                      >
                        <div class="flex items-start justify-between">
                          <div class="flex-1">
                            <div class="flex items-center space-x-2 mb-2">
                              <span
                                :class="[
                                  'inline-flex items-center px-2 py-0.5 rounded text-xs font-medium',
                                  drift.drift_type === 'modified' ? 'bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-200' :
                                  drift.drift_type === 'added' ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200' :
                                  'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200'
                                ]"
                              >
                                {{ drift.drift_type }}
                              </span>
                              <span class="text-sm font-medium text-text">{{ drift.resource_type }}</span>
                            </div>
                            <p class="text-sm text-text-secondary mb-2">{{ drift.resource_path }}</p>
                            <div class="grid grid-cols-2 gap-4 text-xs">
                              <div>
                                <span class="font-medium text-text">Expected:</span>
                                <pre class="mt-1 p-2 bg-gray-50 dark:bg-gray-900 rounded border border-border overflow-x-auto">{{ JSON.stringify(drift.expected_value, null, 2) }}</pre>
                              </div>
                              <div>
                                <span class="font-medium text-text">Actual:</span>
                                <pre class="mt-1 p-2 bg-gray-50 dark:bg-gray-900 rounded border border-border overflow-x-auto">{{ JSON.stringify(drift.actual_value, null, 2) }}</pre>
                              </div>
                            </div>
                          </div>
                          <div class="ml-4 flex flex-col space-y-2">
                            <button
                              @click="resolveDrift(drift.id, 'reverted')"
                              class="px-3 py-1 text-xs font-medium text-blue-600 dark:text-blue-400 hover:bg-blue-50 dark:hover:bg-blue-900/20 rounded-md transition-colors"
                            >
                              Revert
                            </button>
                            <button
                              @click="resolveDrift(drift.id, 'accepted_update_desired')"
                              class="px-3 py-1 text-xs font-medium text-green-600 dark:text-green-400 hover:bg-green-50 dark:hover:bg-green-900/20 rounded-md transition-colors"
                            >
                              Accept
                            </button>
                            <button
                              @click="resolveDrift(drift.id, 'ignored')"
                              class="px-3 py-1 text-xs font-medium text-gray-600 dark:text-gray-400 hover:bg-gray-50 dark:hover:bg-gray-900/20 rounded-md transition-colors"
                            >
                              Ignore
                            </button>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- History Tab -->
                  <div v-show="activeTab === 'history'" class="space-y-3">
                    <div v-if="configHistory.length === 0" class="text-center py-12">
                      <DocumentTextIcon class="mx-auto h-12 w-12 text-gray-400" />
                      <h3 class="mt-4 text-lg font-medium text-text">No Configuration History</h3>
                      <p class="mt-2 text-text-secondary">
                        Configuration changes will appear here
                      </p>
                    </div>

                    <div v-else class="space-y-3">
                      <div
                        v-for="entry in configHistory"
                        :key="entry.id"
                        class="p-4 bg-background rounded-lg border border-border"
                      >
                        <div class="flex items-center justify-between mb-2">
                          <div class="flex items-center space-x-2">
                            <span class="text-sm font-medium text-text">{{ entry.module_name }}</span>
                            <span class="text-xs text-text-secondary">v{{ entry.module_version }}</span>
                            <span
                              :class="[
                                'inline-flex items-center px-2 py-0.5 rounded text-xs font-medium',
                                entry.change_type === 'create' ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200' :
                                entry.change_type === 'update' ? 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200' :
                                entry.change_type === 'delete' ? 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200' :
                                'bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-200'
                              ]"
                            >
                              {{ entry.change_type }}
                            </span>
                          </div>
                          <span class="text-xs text-text-secondary">{{ formatDate(entry.created_at) }}</span>
                        </div>
                        <p class="text-sm text-text-secondary mb-2">
                          Changed by: <span class="font-medium">{{ entry.changed_by }}</span>
                        </p>
                        <p v-if="entry.change_reason" class="text-sm text-text-secondary">
                          Reason: {{ entry.change_reason }}
                        </p>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Action Buttons -->
              <div class="mt-6 flex justify-between">
                <button
                  v-if="activeTab !== 'drift' && activeTab !== 'history'"
                  @click="validateConfig"
                  class="inline-flex items-center px-4 py-2 border border-border rounded-md shadow-sm text-sm font-medium text-text bg-background hover:bg-gray-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors"
                >
                  <CheckCircleIcon class="h-5 w-5 mr-2" />
                  Validate
                </button>
                <div v-else></div>
                <div class="flex space-x-3">
                  <button
                    type="button"
                    @click="closeModal"
                    class="inline-flex items-center px-4 py-2 border border-border rounded-md shadow-sm text-sm font-medium text-text bg-background hover:bg-gray-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-gray-500 transition-colors"
                  >
                    Cancel
                  </button>
                  <button
                    v-if="activeTab !== 'drift' && activeTab !== 'history'"
                    type="button"
                    @click="saveConfiguration"
                    :disabled="isSaving"
                    class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                  >
                    <ArrowUpTrayIcon class="h-5 w-5 mr-2" />
                    {{ isSaving ? 'Saving...' : 'Save Configuration' }}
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
import { ref, onMounted, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  Cog6ToothIcon,
  XMarkIcon,
  ServerIcon,
  GlobeAltIcon,
  ShieldCheckIcon,
  ArrowPathIcon,
  ExclamationTriangleIcon,
  CheckCircleIcon,
  DocumentTextIcon,
  ArrowUpTrayIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'

const props = defineProps({
  isOpen: {
    type: Boolean,
    required: true
  },
  agentId: {
    type: String,
    required: true
  }
})

const emit = defineEmits(['close', 'configUpdated'])

const activeTab = ref('system')
const isSaving = ref(false)

// Configuration states
const systemConfig = ref('')
const vpnConfig = ref('')
const firewallConfig = ref('')
const routingConfig = ref('')

// Drift detection
const driftItems = ref([])

// Configuration history
const configHistory = ref([])

const tabs = [
  { id: 'system', name: 'System', icon: ServerIcon },
  { id: 'vpn', name: 'VPN Interfaces', icon: GlobeAltIcon },
  { id: 'firewall', name: 'Firewall', icon: ShieldCheckIcon },
  { id: 'routing', name: 'Routing', icon: ArrowPathIcon },
  { id: 'drift', name: 'Drift Detection', icon: ExclamationTriangleIcon },
  { id: 'history', name: 'History', icon: ClockIcon }
]

// Load agent configuration
const loadConfiguration = async () => {
  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.agentId}/config`)
    const modules = response.modules || []

    modules.forEach(module => {
      const desiredState = module.desired_state ? JSON.stringify(module.desired_state, null, 2) : ''

      switch (module.module_name) {
        case 'system_config':
          systemConfig.value = desiredState
          break
        case 'vpn_interfaces':
          vpnConfig.value = desiredState
          break
        case 'firewall_config':
          firewallConfig.value = desiredState
          break
        case 'routing_config':
          routingConfig.value = desiredState
          break
      }
    })

    // Load drift items
    const driftResponse = await apiRequest(`/api/v1/admin/agent/${props.agentId}/drift`)
    driftItems.value = driftResponse.drift_items || []

    // Load configuration history (mock for now)
    configHistory.value = []
  } catch (error) {
    console.error('Failed to load agent configuration:', error)
  }
}

// Save configuration
const saveConfiguration = async () => {
  isSaving.value = true
  try {
    const moduleMap = {
      system: { name: 'system_config', config: systemConfig.value },
      vpn: { name: 'vpn_interfaces', config: vpnConfig.value },
      firewall: { name: 'firewall_config', config: firewallConfig.value },
      routing: { name: 'routing_config', config: routingConfig.value }
    }

    const module = moduleMap[activeTab.value]
    if (!module) return

    const desiredState = module.config ? JSON.parse(module.config) : {}

    await apiRequest(`/api/v1/admin/agent/${props.agentId}/config/${module.name}`, {
      method: 'POST',
      data: {
        desired_state: desiredState,
        change_reason: 'Manual update via UI',
        notify_agent: true
      }
    })

    emit('configUpdated')
    closeModal()
  } catch (error) {
    console.error('Failed to save configuration:', error)
    alert('Failed to save configuration: ' + (error.message || 'Unknown error'))
  } finally {
    isSaving.value = false
  }
}

// Validate configuration JSON
const validateConfig = () => {
  const moduleMap = {
    system: systemConfig.value,
    vpn: vpnConfig.value,
    firewall: firewallConfig.value,
    routing: routingConfig.value
  }

  const config = moduleMap[activeTab.value]
  if (!config) return

  try {
    JSON.parse(config)
    alert('Configuration is valid JSON')
  } catch (error) {
    alert('Invalid JSON: ' + error.message)
  }
}

// Resolve drift item
const resolveDrift = async (driftId, resolution) => {
  try {
    await apiRequest(`/api/v1/admin/agent/${props.agentId}/drift/${driftId}/resolve`, {
      method: 'POST',
      data: {
        resolution,
        notes: `Resolved via UI: ${resolution}`
      }
    })

    // Reload drift items
    await loadConfiguration()
  } catch (error) {
    console.error('Failed to resolve drift:', error)
    alert('Failed to resolve drift: ' + (error.message || 'Unknown error'))
  }
}

// Format date for display
const formatDate = (dateString) => {
  const date = new Date(dateString)
  return date.toLocaleString()
}

const closeModal = () => {
  emit('close')
}

// Watch for modal open/close
watch(() => props.isOpen, (newValue) => {
  if (newValue) {
    loadConfiguration()
  }
})

// Load configuration on mount if modal is already open
onMounted(() => {
  if (props.isOpen) {
    loadConfiguration()
  }
})
</script>
