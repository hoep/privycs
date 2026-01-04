<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <button
              @click="goBack"
              class="p-2 rounded-lg hover:bg-surface-tertiary transition-colors"
            >
              <ArrowLeftIcon class="h-5 w-5 text-text-secondary" />
            </button>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <component :is="getRoleIcon()" class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  {{ interfaceData?.interface_name || 'Loading...' }}
                </h1>
                <p class="text-sm text-text-secondary">
                  WireGuard Interface on {{ interfaceData?.agent_id }}
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <span
              :class="[
                'inline-flex items-center gap-x-1.5 rounded-md px-2.5 py-1.5 text-sm font-medium',
                interfaceData?.status === 'active'
                  ? 'bg-success-50 text-success-700 dark:bg-success-900/20 dark:text-success-400'
                  : 'bg-surface-secondary text-text-secondary'
              ]"
            >
              <span
                :class="[
                  'h-2 w-2 rounded-full',
                  interfaceData?.status === 'active' ? 'bg-success-500 animate-pulse' : 'bg-text-secondary'
                ]"
              ></span>
              {{ interfaceData?.status || 'unknown' }}
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Loading State -->
      <div v-if="loading" class="flex justify-center py-12">
        <div class="animate-spin h-8 w-8 border-4 border-primary-500 border-t-transparent rounded-full"></div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="bg-error-50 dark:bg-error-900/20 rounded-lg p-6 text-center">
        <ExclamationTriangleIcon class="h-12 w-12 text-error-500 mx-auto mb-4" />
        <h3 class="text-lg font-medium text-error-700 dark:text-error-400">{{ error }}</h3>
        <button @click="loadInterface" class="mt-4 text-primary-600 hover:underline">
          Try Again
        </button>
      </div>

      <!-- Interface Details -->
      <div v-else-if="interfaceData" class="space-y-8">
        <!-- Tabs -->
        <div class="border-b border-border">
          <nav class="-mb-px flex space-x-8">
            <button
              v-for="tab in availableTabs"
              :key="tab.id"
              @click="activeTab = tab.id"
              :class="[
                activeTab === tab.id
                  ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                  : 'border-transparent text-text-secondary hover:text-text hover:border-border',
                'flex items-center gap-2 whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium transition-colors'
              ]"
            >
              <component :is="tab.icon" class="h-5 w-5" />
              {{ tab.name }}
            </button>
          </nav>
        </div>

        <!-- Tab Content -->
        <div class="mt-6">
          <!-- Overview Tab -->
          <div v-if="activeTab === 'overview'" class="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <!-- Interface Info Card -->
            <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
              <h3 class="text-lg font-semibold text-text mb-4">Interface Configuration</h3>
              <dl class="space-y-4">
                <div class="flex justify-between">
                  <dt class="text-sm text-text-secondary">Interface Name</dt>
                  <dd class="text-sm font-medium text-text">{{ interfaceData.interface_name }}</dd>
                </div>
                <div class="flex justify-between">
                  <dt class="text-sm text-text-secondary">Role</dt>
                  <dd class="text-sm font-medium text-text">{{ interfaceData.interface_role }}</dd>
                </div>
                <div class="flex justify-between">
                  <dt class="text-sm text-text-secondary">Mode</dt>
                  <dd class="text-sm font-medium text-text">{{ interfaceData.interface_mode || 'default' }}</dd>
                </div>
                <div class="flex justify-between">
                  <dt class="text-sm text-text-secondary">Listen Port</dt>
                  <dd class="text-sm font-medium text-text">{{ interfaceData.listen_port || 'N/A' }}</dd>
                </div>
                <div class="flex justify-between">
                  <dt class="text-sm text-text-secondary">Address</dt>
                  <dd class="text-sm font-medium text-text">{{ interfaceData.address?.join(', ') || 'N/A' }}</dd>
                </div>
                <div class="flex justify-between">
                  <dt class="text-sm text-text-secondary">Public Key</dt>
                  <dd class="text-sm font-mono text-text truncate max-w-[200px]" :title="interfaceData.public_key">
                    {{ interfaceData.public_key?.substring(0, 20) }}...
                  </dd>
                </div>
              </dl>
            </div>

            <!-- Stats Card -->
            <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
              <h3 class="text-lg font-semibold text-text mb-4">Statistics</h3>
              <dl class="space-y-4">
                <div class="flex justify-between">
                  <dt class="text-sm text-text-secondary">Total Peers</dt>
                  <dd class="text-sm font-medium text-text">{{ interfaceData.peer_count || 0 }}</dd>
                </div>
                <div class="flex justify-between">
                  <dt class="text-sm text-text-secondary">Connected Peers</dt>
                  <dd class="text-sm font-medium text-success-600">{{ interfaceData.connected_peers || 0 }}</dd>
                </div>
                <div class="flex justify-between">
                  <dt class="text-sm text-text-secondary">Autostart</dt>
                  <dd class="text-sm font-medium text-text">{{ interfaceData.autostart ? 'Enabled' : 'Disabled' }}</dd>
                </div>
                <div class="flex justify-between">
                  <dt class="text-sm text-text-secondary">Agent</dt>
                  <dd class="text-sm font-medium text-text">{{ interfaceData.agent_id }}</dd>
                </div>
              </dl>
            </div>
          </div>

          <!-- Exits Tab (overlay_providers only) - Shows the peers as exit points -->
          <div v-if="activeTab === 'exits' && isOverlayProviderInterface" class="space-y-4">
            <!-- Header with stats -->
            <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-3">
                  <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <GlobeAltIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div>
                    <h3 class="text-lg font-semibold text-text">VPN Exit Points</h3>
                    <p class="text-sm text-text-secondary">
                      {{ interfaceData.peer_count || 0 }} exit points configured on this provider interface
                    </p>
                  </div>
                </div>
                <div class="flex items-center space-x-4">
                  <div class="text-center">
                    <div class="text-2xl font-bold text-success-600">{{ interfaceData.connected_peers || 0 }}</div>
                    <div class="text-xs text-text-secondary">Connected</div>
                  </div>
                  <div class="text-center">
                    <div class="text-2xl font-bold text-text-secondary">{{ (interfaceData.peer_count || 0) - (interfaceData.connected_peers || 0) }}</div>
                    <div class="text-xs text-text-secondary">Offline</div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Exits List -->
            <div class="bg-surface rounded-xl shadow-sm border border-border">
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-center justify-between">
                  <input
                    v-model="exitSearch"
                    type="text"
                    placeholder="Search exits by name, country, or endpoint..."
                    class="w-full max-w-md rounded-md border-border bg-background text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                  />
                  <div class="flex items-center space-x-2">
                    <select
                      v-model="exitHealthFilter"
                      class="rounded-md border-border bg-background text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                    >
                      <option value="all">All Status</option>
                      <option value="healthy">Healthy</option>
                      <option value="unhealthy">Unhealthy</option>
                      <option value="offline">Offline</option>
                    </select>
                  </div>
                </div>
              </div>

              <div class="divide-y divide-border max-h-[600px] overflow-y-auto">
                <div
                  v-for="peer in filteredExitPeers"
                  :key="peer.id"
                  class="px-6 py-3 hover:bg-surface-secondary transition-colors"
                >
                  <div class="flex items-center justify-between">
                    <div class="flex items-center space-x-4">
                      <!-- Connection status indicator -->
                      <div
                        :class="[
                          'w-2.5 h-2.5 rounded-full',
                          peer.is_connected ? 'bg-success-500 animate-pulse' : 'bg-text-tertiary'
                        ]"
                      ></div>

                      <!-- Exit info -->
                      <div>
                        <div class="font-medium text-text">{{ peer.peer_name }}</div>
                        <div class="flex items-center space-x-3 text-xs text-text-secondary mt-0.5">
                          <span v-if="peer.endpoint" :title="peer.endpoint">{{ truncateEndpoint(peer.endpoint) }}</span>
                          <span v-if="peer.latency_ms" class="flex items-center">
                            <ClockIcon class="h-3 w-3 mr-1" />
                            {{ peer.latency_ms }}ms
                          </span>
                        </div>
                      </div>
                    </div>

                    <div class="flex items-center space-x-4">
                      <!-- Traffic stats -->
                      <div class="text-right text-xs">
                        <div class="text-text-secondary">
                          <span class="text-success-600">↓</span> {{ formatBytes(peer.rx_bytes) }}
                        </div>
                        <div class="text-text-secondary">
                          <span class="text-primary-600">↑</span> {{ formatBytes(peer.tx_bytes) }}
                        </div>
                      </div>

                      <!-- Health status badge -->
                      <span
                        :class="[
                          'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium',
                          getHealthClass(peer.health_status || (peer.is_connected ? 'healthy' : 'offline'))
                        ]"
                      >
                        {{ peer.health_status || (peer.is_connected ? 'connected' : 'offline') }}
                      </span>
                    </div>
                  </div>
                </div>

                <div v-if="filteredExitPeers.length === 0" class="p-8 text-center">
                  <p class="text-text-secondary">No exit points match your filter</p>
                </div>
              </div>
            </div>
          </div>

          <!-- Exit Pool Tab (overlay_clients only) -->
          <div v-if="activeTab === 'exitpool' && isOverlayClientInterface" class="space-y-6">
            <!-- Primary Provider Section -->
            <div class="bg-surface rounded-xl shadow-sm border border-border">
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-center space-x-3">
                  <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <LinkIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div>
                    <h3 class="text-lg font-semibold text-text">Primary Provider</h3>
                    <p class="text-sm text-text-secondary">
                      All exits from this provider are automatically available
                    </p>
                  </div>
                </div>
              </div>

              <div class="p-6">
                <!-- Loading state -->
                <div v-if="primaryProviderLoading" class="flex items-center justify-center py-4">
                  <div class="animate-spin h-6 w-6 border-2 border-primary-500 border-t-transparent rounded-full"></div>
                </div>

                <!-- No provider linked -->
                <div v-else-if="!interfaceData.overlay_provider_interface_id" class="text-center py-4">
                  <GlobeAltIcon class="h-10 w-10 text-text-tertiary mx-auto mb-2" />
                  <p class="text-sm text-text-secondary">No primary provider configured</p>
                  <p class="text-xs text-text-tertiary mt-1">
                    Link this client interface to a provider interface to access exits
                  </p>
                </div>

                <!-- Provider info -->
                <div v-else-if="primaryProvider" class="space-y-4">
                  <div class="flex items-center justify-between">
                    <div class="flex items-center space-x-4">
                      <div class="w-12 h-12 bg-primary-600 rounded-lg flex items-center justify-center">
                        <GlobeAltIcon class="w-7 h-7 text-white" />
                      </div>
                      <div>
                        <div class="font-medium text-text text-lg">{{ primaryProvider.interface_name }}</div>
                        <div class="flex items-center space-x-3 text-sm text-text-secondary">
                          <span>{{ primaryProvider.agent_id }}</span>
                          <span class="text-text-tertiary">|</span>
                          <span>WireGuard</span>
                        </div>
                      </div>
                    </div>
                    <button
                      @click="navigateToProvider"
                      class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-50 dark:bg-primary-900/20 px-3 py-2 text-sm font-medium text-primary-600 dark:text-primary-400 hover:bg-primary-100 dark:hover:bg-primary-900/30 transition-colors"
                    >
                      <ArrowTopRightOnSquareIcon class="h-4 w-4" />
                      View Provider
                    </button>
                  </div>

                  <!-- Provider stats -->
                  <div class="grid grid-cols-3 gap-4 pt-4 border-t border-border">
                    <div class="text-center">
                      <div class="text-2xl font-bold text-text">{{ primaryProvider.peer_count || 0 }}</div>
                      <div class="text-xs text-text-secondary">Total Exits</div>
                    </div>
                    <div class="text-center">
                      <div class="text-2xl font-bold text-success-600">{{ primaryProvider.connected_peers || 0 }}</div>
                      <div class="text-xs text-text-secondary">Connected</div>
                    </div>
                    <div class="text-center">
                      <div class="text-2xl font-bold text-text-tertiary">
                        {{ (primaryProvider.peer_count || 0) - (primaryProvider.connected_peers || 0) }}
                      </div>
                      <div class="text-xs text-text-secondary">Offline</div>
                    </div>
                  </div>

                  <!-- Routing policy -->
                  <div v-if="interfaceData.overlay_routing_policy" class="pt-4 border-t border-border">
                    <div class="flex items-center justify-between">
                      <span class="text-sm text-text-secondary">Routing Policy</span>
                      <span class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium bg-info-50 text-info-700 dark:bg-info-900/20 dark:text-info-400">
                        {{ interfaceData.overlay_routing_policy }}
                      </span>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Cross-Protocol Additional Exits Section -->
            <div class="space-y-2">
              <div class="flex items-center space-x-2 px-1">
                <h3 class="text-sm font-medium text-text-secondary">Additional Cross-Protocol Exits</h3>
                <div class="flex-1 h-px bg-border"></div>
              </div>
              <p class="text-xs text-text-tertiary px-1 mb-4">
                Assign exits from other providers or protocols to extend your exit pool beyond the primary provider.
              </p>

              <!-- ExitAssignmentPanel for cross-protocol assignments -->
              <ExitAssignmentPanel
                :interface-id="interfaceData.id"
                vpn-type="wireguard"
                @updated="loadInterface"
              />
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeftIcon,
  GlobeAltIcon,
  ShieldCheckIcon,
  ServerIcon,
  Cog6ToothIcon,
  ExclamationTriangleIcon,
  ClockIcon,
  LinkIcon,
  ArrowTopRightOnSquareIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import ExitAssignmentPanel from '@/components/overlay/ExitAssignmentPanel.vue'

const route = useRoute()
const router = useRouter()

// State
const loading = ref(true)
const error = ref(null)
const interfaceData = ref(null)
const activeTab = ref('overview')
const exitSearch = ref('')
const exitHealthFilter = ref('all')

// Primary provider state (for overlay_clients)
const primaryProvider = ref(null)
const primaryProviderLoading = ref(false)

// Computed
const isOverlayProviderInterface = computed(() => {
  return interfaceData.value?.interface_role === 'overlay_providers'
})

const isOverlayClientInterface = computed(() => {
  return interfaceData.value?.interface_role === 'overlay_clients'
})

const availableTabs = computed(() => {
  const tabs = [
    { id: 'overview', name: 'Overview', icon: Cog6ToothIcon }
  ]

  // Show Exit Points tab for overlay_providers interfaces
  if (isOverlayProviderInterface.value) {
    tabs.push({ id: 'exits', name: 'Exit Points', icon: GlobeAltIcon })
  }

  // Show Exit Pool tab for overlay_clients interfaces
  if (isOverlayClientInterface.value) {
    tabs.push({ id: 'exitpool', name: 'Exit Pool', icon: LinkIcon })
  }

  return tabs
})

// Filter exit peers based on search and health filter
const filteredExitPeers = computed(() => {
  if (!interfaceData.value?.peers) return []

  let peers = [...interfaceData.value.peers]

  // Apply search filter
  if (exitSearch.value) {
    const search = exitSearch.value.toLowerCase()
    peers = peers.filter(peer =>
      peer.peer_name?.toLowerCase().includes(search) ||
      peer.endpoint?.toLowerCase().includes(search) ||
      peer.allowed_ips?.some(ip => ip.toLowerCase().includes(search))
    )
  }

  // Apply health filter
  if (exitHealthFilter.value !== 'all') {
    peers = peers.filter(peer => {
      const health = peer.health_status || (peer.is_connected ? 'healthy' : 'offline')
      return health === exitHealthFilter.value
    })
  }

  return peers
})

// Methods
const loadInterface = async () => {
  loading.value = true
  error.value = null

  try {
    const id = route.params.id
    const response = await apiRequest(`/api/v1/interfaces/${id}`)

    // Only allow overlay_clients interfaces - redirect others
    if (response.interface_role !== 'overlay_clients') {
      console.warn('Interface detail view only available for overlay_clients interfaces')
      router.push('/interfaces')
      return
    }

    interfaceData.value = response

    // Load primary provider for overlay_clients
    if (response.overlay_provider_interface_id) {
      loadPrimaryProvider()
    }
  } catch (err) {
    console.error('Failed to load interface:', err)
    error.value = err.message || 'Failed to load interface'
  } finally {
    loading.value = false
  }
}

const goBack = () => {
  router.push('/interfaces')
}

const getRoleIcon = () => {
  const role = interfaceData.value?.interface_role
  switch (role) {
    case 'overlay_providers':
      return GlobeAltIcon
    case 'overlay_clients':
      return ShieldCheckIcon
    default:
      return ServerIcon
  }
}

// Format bytes to human readable format
const formatBytes = (bytes) => {
  if (!bytes || bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

// Truncate long IPv6 endpoints for display, preserving full address in tooltip
const truncateEndpoint = (endpoint, maxLength = 24) => {
  if (!endpoint) return '-'
  if (endpoint.length <= maxLength) return endpoint
  return endpoint.substring(0, 12) + '...' + endpoint.substring(endpoint.length - 8)
}

// Get CSS class for health status badge
const getHealthClass = (status) => {
  switch (status) {
    case 'healthy':
    case 'connected':
      return 'bg-success-50 text-success-700 dark:bg-success-900/20 dark:text-success-400'
    case 'unhealthy':
    case 'degraded':
      return 'bg-warning-50 text-warning-700 dark:bg-warning-900/20 dark:text-warning-400'
    case 'offline':
    case 'disconnected':
      return 'bg-surface-secondary text-text-secondary'
    default:
      return 'bg-surface-secondary text-text-secondary'
  }
}

// Load primary provider details for overlay_clients
const loadPrimaryProvider = async () => {
  if (!interfaceData.value?.overlay_provider_interface_id) {
    primaryProvider.value = null
    return
  }

  primaryProviderLoading.value = true
  try {
    const response = await apiRequest(`/api/v1/interfaces/${interfaceData.value.overlay_provider_interface_id}`)
    primaryProvider.value = response
  } catch (err) {
    console.error('Failed to load primary provider:', err)
    primaryProvider.value = null
  } finally {
    primaryProviderLoading.value = false
  }
}

// Navigate to provider interface
const navigateToProvider = () => {
  if (primaryProvider.value?.id) {
    router.push(`/interfaces/wireguard/${primaryProvider.value.id}`)
  }
}

// Lifecycle
onMounted(() => {
  loadInterface()
})

// Watch for interface data to load primary provider
watch(() => interfaceData.value?.overlay_provider_interface_id, (newId) => {
  if (newId) {
    loadPrimaryProvider()
  }
}, { immediate: false })
</script>
