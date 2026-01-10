<script setup>
/**
 * Unified VPN Interface Detail View
 * Protocol-agnostic interface detail that dispatches to protocol-specific logic
 */
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getInterface, startInterface, stopInterface, restartInterface, getInterfaceConnections, getProtocolDisplayName, formatTransferBytes } from '@/services/unifiedVpnApi'
import {
  ArrowLeftIcon,
  PlayIcon,
  StopIcon,
  ArrowPathIcon,
  Cog6ToothIcon,
  TrashIcon,
  UserGroupIcon,
  SignalIcon,
  ClockIcon,
  ServerIcon,
  ShieldCheckIcon,
  LockClosedIcon,
  GlobeAltIcon,
  ExclamationTriangleIcon,
  CheckCircleIcon,
  XCircleIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon
} from '@heroicons/vue/24/outline'

const route = useRoute()
const router = useRouter()

// State
const loading = ref(true)
const error = ref(null)
const interfaceData = ref(null)
const connections = ref([])
const connectionsLoading = ref(false)
const actionLoading = ref(false)

// Route params
const protocol = computed(() => route.params.protocol)
const interfaceId = computed(() => route.params.id)

// Computed
const statusClass = computed(() => {
  if (!interfaceData.value) return 'bg-gray-100 text-gray-800'
  return interfaceData.value.status === 'active'
    ? 'bg-green-100 text-green-800'
    : 'bg-red-100 text-red-800'
})

const protocolIcon = computed(() => {
  if (!interfaceData.value) return ShieldCheckIcon
  switch (interfaceData.value.protocol) {
    case 'wireguard': return ShieldCheckIcon
    case 'openvpn': return LockClosedIcon
    default: return GlobeAltIcon
  }
})

const roleIcon = computed(() => {
  if (!interfaceData.value) return ServerIcon
  switch (interfaceData.value.interface_role) {
    case 'server': return ServerIcon
    case 'client': return UserGroupIcon
    case 'routing': return GlobeAltIcon
    case 'overlay': return GlobeAltIcon
    default: return ServerIcon
  }
})

const activeConnections = computed(() => {
  return connections.value.filter(c => c.is_connected).length
})

const totalTransferRx = computed(() => {
  const total = connections.value.reduce((sum, c) => sum + (c.transfer_rx || 0), 0)
  return formatTransferBytes(total)
})

const totalTransferTx = computed(() => {
  const total = connections.value.reduce((sum, c) => sum + (c.transfer_tx || 0), 0)
  return formatTransferBytes(total)
})

// Methods
const fetchInterface = async () => {
  loading.value = true
  error.value = null
  try {
    const response = await getInterface(protocol.value, interfaceId.value)
    interfaceData.value = response.data || response
  } catch (err) {
    console.error('Failed to fetch interface:', err)
    error.value = err.response?.data?.error || 'Failed to load interface details'
  } finally {
    loading.value = false
  }
}

const fetchConnections = async () => {
  connectionsLoading.value = true
  try {
    const response = await getInterfaceConnections(protocol.value, interfaceId.value)
    connections.value = response.data?.items || response.items || []
  } catch (err) {
    console.error('Failed to fetch connections:', err)
  } finally {
    connectionsLoading.value = false
  }
}

const handleStart = async () => {
  actionLoading.value = true
  try {
    await startInterface(protocol.value, interfaceId.value)
    await fetchInterface()
  } catch (err) {
    console.error('Failed to start interface:', err)
    error.value = err.response?.data?.error || 'Failed to start interface'
  } finally {
    actionLoading.value = false
  }
}

const handleStop = async () => {
  actionLoading.value = true
  try {
    await stopInterface(protocol.value, interfaceId.value)
    await fetchInterface()
  } catch (err) {
    console.error('Failed to stop interface:', err)
    error.value = err.response?.data?.error || 'Failed to stop interface'
  } finally {
    actionLoading.value = false
  }
}

const handleRestart = async () => {
  actionLoading.value = true
  try {
    await restartInterface(protocol.value, interfaceId.value)
    await fetchInterface()
  } catch (err) {
    console.error('Failed to restart interface:', err)
    error.value = err.response?.data?.error || 'Failed to restart interface'
  } finally {
    actionLoading.value = false
  }
}

const goBack = () => {
  router.push('/vpn/unified/interfaces')
}

const viewConnection = (conn) => {
  router.push(`/vpn/unified/connections/${conn.protocol}/${conn.id}`)
}

const formatDate = (dateStr) => {
  if (!dateStr) return 'Never'
  return new Date(dateStr).toLocaleString()
}

// Lifecycle
onMounted(() => {
  fetchInterface()
  fetchConnections()
})

watch([protocol, interfaceId], () => {
  fetchInterface()
  fetchConnections()
})
</script>

<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="py-6">
          <!-- Back Button -->
          <button
            @click="goBack"
            class="inline-flex items-center text-sm text-gray-500 hover:text-gray-700 mb-4"
          >
            <ArrowLeftIcon class="h-4 w-4 mr-1" />
            Back to Interfaces
          </button>

          <!-- Loading State -->
          <div v-if="loading" class="animate-pulse">
            <div class="h-8 w-64 bg-gray-200 rounded mb-2"></div>
            <div class="h-4 w-48 bg-gray-200 rounded"></div>
          </div>

          <!-- Error State -->
          <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-lg p-4">
            <div class="flex items-center">
              <ExclamationTriangleIcon class="h-5 w-5 text-red-500 mr-2" />
              <span class="text-red-700">{{ error }}</span>
            </div>
          </div>

          <!-- Interface Header -->
          <div v-else-if="interfaceData" class="flex items-center justify-between">
            <div class="flex items-center space-x-4">
              <div class="p-3 rounded-lg bg-indigo-100">
                <component :is="protocolIcon" class="h-8 w-8 text-indigo-600" />
              </div>
              <div>
                <h1 class="text-2xl font-bold text-gray-900">
                  {{ interfaceData.interface_name }}
                </h1>
                <div class="flex items-center space-x-3 mt-1">
                  <span :class="[statusClass, 'px-2.5 py-0.5 rounded-full text-xs font-medium capitalize']">
                    {{ interfaceData.status }}
                  </span>
                  <span class="text-sm text-gray-500">
                    {{ getProtocolDisplayName(interfaceData.protocol) }}
                  </span>
                  <span class="text-sm text-gray-500">
                    {{ interfaceData.interface_role }}
                  </span>
                  <span class="text-sm text-gray-500">
                    {{ interfaceData.agent_name || interfaceData.agent_id }}
                  </span>
                </div>
              </div>
            </div>

            <!-- Action Buttons -->
            <div class="flex items-center space-x-3">
              <button
                v-if="interfaceData.status !== 'active'"
                @click="handleStart"
                :disabled="actionLoading"
                class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-green-600 hover:bg-green-700 disabled:opacity-50"
              >
                <PlayIcon class="h-4 w-4 mr-2" />
                Start
              </button>
              <button
                v-if="interfaceData.status === 'active'"
                @click="handleStop"
                :disabled="actionLoading"
                class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-red-600 hover:bg-red-700 disabled:opacity-50"
              >
                <StopIcon class="h-4 w-4 mr-2" />
                Stop
              </button>
              <button
                @click="handleRestart"
                :disabled="actionLoading"
                class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50"
              >
                <ArrowPathIcon class="h-4 w-4 mr-2" />
                Restart
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Content -->
    <div v-if="interfaceData && !loading" class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center">
            <div class="p-3 rounded-lg bg-blue-100">
              <UserGroupIcon class="h-6 w-6 text-blue-600" />
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500">Connections</p>
              <p class="text-2xl font-semibold text-gray-900">{{ connections.length }}</p>
            </div>
          </div>
        </div>

        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center">
            <div class="p-3 rounded-lg bg-green-100">
              <SignalIcon class="h-6 w-6 text-green-600" />
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500">Active</p>
              <p class="text-2xl font-semibold text-gray-900">{{ activeConnections }}</p>
            </div>
          </div>
        </div>

        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center">
            <div class="p-3 rounded-lg bg-indigo-100">
              <ArrowDownTrayIcon class="h-6 w-6 text-indigo-600" />
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500">Download</p>
              <p class="text-2xl font-semibold text-gray-900">{{ totalTransferRx }}</p>
            </div>
          </div>
        </div>

        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center">
            <div class="p-3 rounded-lg bg-purple-100">
              <ArrowUpTrayIcon class="h-6 w-6 text-purple-600" />
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500">Upload</p>
              <p class="text-2xl font-semibold text-gray-900">{{ totalTransferTx }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Interface Details -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-8 mb-8">
        <!-- Configuration -->
        <div class="bg-white rounded-lg shadow">
          <div class="px-6 py-4 border-b border-gray-200">
            <h2 class="text-lg font-medium text-gray-900">Configuration</h2>
          </div>
          <div class="px-6 py-4">
            <dl class="grid grid-cols-2 gap-4">
              <div>
                <dt class="text-sm font-medium text-gray-500">Listen Port</dt>
                <dd class="text-sm text-gray-900">{{ interfaceData.listen_port }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500">Mode</dt>
                <dd class="text-sm text-gray-900 capitalize">{{ interfaceData.interface_mode }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500">Autostart</dt>
                <dd class="text-sm text-gray-900">
                  <span v-if="interfaceData.autostart" class="text-green-600">Enabled</span>
                  <span v-else class="text-gray-500">Disabled</span>
                </dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-gray-500">Created</dt>
                <dd class="text-sm text-gray-900">{{ formatDate(interfaceData.created_at) }}</dd>
              </div>

              <!-- Protocol-specific fields -->
              <template v-if="interfaceData.protocol === 'wireguard'">
                <div class="col-span-2">
                  <dt class="text-sm font-medium text-gray-500">Public Key</dt>
                  <dd class="text-sm text-gray-900 font-mono break-all">{{ interfaceData.public_key || 'N/A' }}</dd>
                </div>
              </template>

              <template v-if="interfaceData.protocol === 'openvpn'">
                <div>
                  <dt class="text-sm font-medium text-gray-500">Protocol</dt>
                  <dd class="text-sm text-gray-900 uppercase">{{ interfaceData.protocol_config?.protocol || 'UDP' }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500">Cipher</dt>
                  <dd class="text-sm text-gray-900">{{ interfaceData.protocol_config?.cipher || 'AES-256-GCM' }}</dd>
                </div>
              </template>
            </dl>
          </div>
        </div>

        <!-- Network -->
        <div class="bg-white rounded-lg shadow">
          <div class="px-6 py-4 border-b border-gray-200">
            <h2 class="text-lg font-medium text-gray-900">Network</h2>
          </div>
          <div class="px-6 py-4">
            <dl class="grid grid-cols-2 gap-4">
              <div class="col-span-2">
                <dt class="text-sm font-medium text-gray-500">Address</dt>
                <dd class="text-sm text-gray-900 font-mono">{{ interfaceData.address || 'N/A' }}</dd>
              </div>
              <div v-if="interfaceData.dns" class="col-span-2">
                <dt class="text-sm font-medium text-gray-500">DNS</dt>
                <dd class="text-sm text-gray-900 font-mono">{{ interfaceData.dns }}</dd>
              </div>
              <div v-if="interfaceData.endpoint" class="col-span-2">
                <dt class="text-sm font-medium text-gray-500">Endpoint</dt>
                <dd class="text-sm text-gray-900 font-mono">{{ interfaceData.endpoint }}</dd>
              </div>
            </dl>
          </div>
        </div>
      </div>

      <!-- Connections Table -->
      <div class="bg-white rounded-lg shadow">
        <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
          <h2 class="text-lg font-medium text-gray-900">Connections</h2>
          <span class="text-sm text-gray-500">{{ connections.length }} total</span>
        </div>

        <div v-if="connectionsLoading" class="p-8 text-center">
          <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600 mx-auto"></div>
        </div>

        <div v-else-if="connections.length === 0" class="p-8 text-center text-gray-500">
          No connections found for this interface.
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Name</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Status</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Address</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Transfer</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase">Last Active</th>
                <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-gray-200">
              <tr v-for="conn in connections" :key="conn.id" class="hover:bg-gray-50">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="font-medium text-gray-900">{{ conn.connection_name }}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span
                    :class="[
                      conn.is_connected ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800',
                      'px-2 py-1 rounded-full text-xs font-medium'
                    ]"
                  >
                    {{ conn.is_connected ? 'Connected' : 'Disconnected' }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 font-mono">
                  {{ conn.allowed_ips || conn.virtual_address || 'N/A' }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                  <span class="text-green-600">{{ formatTransferBytes(conn.transfer_rx || 0) }}</span>
                  /
                  <span class="text-blue-600">{{ formatTransferBytes(conn.transfer_tx || 0) }}</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                  {{ formatDate(conn.last_handshake || conn.connected_since) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right">
                  <button
                    @click="viewConnection(conn)"
                    class="text-indigo-600 hover:text-indigo-900 text-sm font-medium"
                  >
                    View
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>
