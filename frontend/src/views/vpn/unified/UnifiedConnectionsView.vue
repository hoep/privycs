<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <UsersIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  VPN Connections
                </h1>
                <p class="text-sm text-text-secondary">
                  All peers and clients across WireGuard and OpenVPN
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <button
              @click="refreshData"
              class="btn-secondary flex items-center space-x-2"
              :disabled="loading"
            >
              <ArrowPathIcon class="w-4 h-4" :class="{ 'animate-spin': loading }" />
              <span>Refresh</span>
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Statistics Cards -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <!-- Total Connections -->
        <div class="card p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Connections</p>
              <p class="mt-2 text-3xl font-bold text-text">{{ totalItems }}</p>
            </div>
            <div class="p-3 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <UsersIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
            </div>
          </div>
        </div>

        <!-- Connected -->
        <div class="card p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connected</p>
              <p class="mt-2 text-3xl font-bold text-success-600">{{ connectedCount }}</p>
            </div>
            <div class="p-3 bg-success-100 dark:bg-success-900/30 rounded-lg">
              <SignalIcon class="h-6 w-6 text-success-600 dark:text-success-400" />
            </div>
          </div>
        </div>

        <!-- Disconnected -->
        <div class="card p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Disconnected</p>
              <p class="mt-2 text-3xl font-bold text-text-secondary">{{ totalItems - connectedCount }}</p>
            </div>
            <div class="p-3 bg-gray-100 dark:bg-gray-900/30 rounded-lg">
              <SignalSlashIcon class="h-6 w-6 text-gray-600 dark:text-gray-400" />
            </div>
          </div>
        </div>
      </div>

      <!-- Filters -->
      <div class="card p-4 mb-6">
        <div class="flex flex-wrap items-center gap-4">
          <!-- Protocol Filter -->
          <div class="flex items-center space-x-2">
            <span class="text-sm text-text-secondary">Protocol:</span>
            <div class="flex rounded-lg border border-border overflow-hidden">
              <button
                v-for="p in ['all', 'wireguard', 'openvpn']"
                :key="p"
                @click="filters.protocol = p === 'all' ? null : p"
                :class="[
                  'px-3 py-1.5 text-sm font-medium transition-colors',
                  (filters.protocol === null && p === 'all') || filters.protocol === p
                    ? 'bg-primary-600 text-white'
                    : 'bg-surface text-text-secondary hover:bg-surface-secondary'
                ]"
              >
                {{ p === 'all' ? 'All' : getProtocolDisplayName(p) }}
              </button>
            </div>
          </div>

          <!-- Connection Status Filter -->
          <div class="flex items-center space-x-2">
            <span class="text-sm text-text-secondary">Status:</span>
            <select
              v-model="filters.is_connected"
              class="form-select text-sm rounded-lg"
            >
              <option :value="null">All</option>
              <option :value="true">Connected</option>
              <option :value="false">Disconnected</option>
            </select>
          </div>

          <!-- Search -->
          <div class="flex-1 min-w-[200px]">
            <div class="relative">
              <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-text-secondary" />
              <input
                v-model="filters.search"
                type="text"
                placeholder="Search connections..."
                class="form-input pl-9 text-sm w-full rounded-lg"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Connections Table -->
      <div class="card overflow-hidden">
        <div v-if="loading" class="p-8 text-center">
          <ArrowPathIcon class="w-8 h-8 animate-spin mx-auto text-primary-500" />
          <p class="mt-2 text-text-secondary">Loading connections...</p>
        </div>

        <div v-else-if="connections.length === 0" class="p-8 text-center">
          <UsersIcon class="w-12 h-12 mx-auto text-text-secondary opacity-50" />
          <p class="mt-2 text-text-secondary">No connections found</p>
        </div>

        <table v-else class="min-w-full divide-y divide-border">
          <thead class="bg-surface-secondary">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Connection
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Protocol
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Interface
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Endpoint
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Traffic
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Status
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                Actions
              </th>
            </tr>
          </thead>
          <tbody class="bg-surface divide-y divide-border">
            <tr v-for="conn in connections" :key="`${conn.protocol}-${conn.id}`" class="hover:bg-surface-secondary transition-colors">
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <div
                    class="flex-shrink-0 h-8 w-8 rounded-full flex items-center justify-center"
                    :class="conn.is_connected ? 'bg-success-100 dark:bg-success-900/30' : 'bg-gray-100 dark:bg-gray-900/30'"
                  >
                    <UserIcon
                      class="h-4 w-4"
                      :class="conn.is_connected ? 'text-success-600' : 'text-gray-400'"
                    />
                  </div>
                  <div class="ml-3">
                    <div class="text-sm font-medium text-text">{{ conn.connection_name }}</div>
                    <div class="text-xs text-text-secondary font-mono">
                      {{ conn.identifier ? truncateKey(conn.identifier) : conn.certificate_cn || '-' }}
                    </div>
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  class="px-2 py-1 text-xs font-medium rounded-full"
                  :class="conn.protocol === 'wireguard' ? 'bg-blue-100 text-blue-800 dark:bg-blue-900/30 dark:text-blue-300' : 'bg-orange-100 text-orange-800 dark:bg-orange-900/30 dark:text-orange-300'"
                >
                  {{ getProtocolDisplayName(conn.protocol) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm text-text">{{ conn.interface_name }}</div>
                <div class="text-xs text-text-secondary">{{ conn.agent_id }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary font-mono">
                {{ conn.endpoint || '-' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-xs">
                  <div class="flex items-center text-success-600">
                    <ArrowDownIcon class="w-3 h-3 mr-1" />
                    {{ formatBytes(conn.transfer_rx) }}
                  </div>
                  <div class="flex items-center text-primary-600">
                    <ArrowUpIcon class="w-3 h-3 mr-1" />
                    {{ formatBytes(conn.transfer_tx) }}
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center space-x-2">
                  <span
                    class="w-2 h-2 rounded-full"
                    :class="conn.is_connected ? 'bg-success-500 animate-pulse' : 'bg-gray-400'"
                  ></span>
                  <span class="text-sm" :class="conn.is_connected ? 'text-success-600' : 'text-text-secondary'">
                    {{ conn.is_connected ? 'Connected' : 'Disconnected' }}
                  </span>
                </div>
                <div v-if="conn.last_handshake" class="text-xs text-text-secondary mt-1">
                  Last seen: {{ formatDate(conn.last_handshake) }}
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <div class="flex items-center justify-end space-x-2">
                  <button
                    v-if="conn.is_connected && conn.protocol === 'openvpn'"
                    @click="disconnectConnection(conn)"
                    class="p-1.5 text-warning-600 hover:bg-warning-100 rounded-lg transition-colors"
                    title="Disconnect"
                  >
                    <XMarkIcon class="w-4 h-4" />
                  </button>
                  <button
                    @click="downloadConfig(conn)"
                    class="p-1.5 text-primary-600 hover:bg-primary-100 rounded-lg transition-colors"
                    title="Download Config"
                  >
                    <ArrowDownTrayIcon class="w-4 h-4" />
                  </button>
                  <router-link
                    :to="`/vpn/unified/connections/${conn.protocol}/${conn.id}`"
                    class="p-1.5 text-text-secondary hover:bg-surface-secondary rounded-lg transition-colors"
                    title="View Details"
                  >
                    <EyeIcon class="w-4 h-4" />
                  </router-link>
                  <button
                    @click="confirmDelete(conn)"
                    class="p-1.5 text-error-600 hover:bg-error-100 rounded-lg transition-colors"
                    title="Delete"
                  >
                    <TrashIcon class="w-4 h-4" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>

        <!-- Pagination -->
        <div v-if="totalPages > 1" class="px-6 py-4 border-t border-border flex items-center justify-between">
          <div class="text-sm text-text-secondary">
            Showing {{ (currentPage - 1) * pageSize + 1 }} to {{ Math.min(currentPage * pageSize, totalItems) }} of {{ totalItems }} connections
          </div>
          <div class="flex items-center space-x-2">
            <button
              @click="currentPage--"
              :disabled="currentPage === 1"
              class="px-3 py-1 rounded-lg border border-border text-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-surface-secondary"
            >
              Previous
            </button>
            <span class="text-sm text-text-secondary">Page {{ currentPage }} of {{ totalPages }}</span>
            <button
              @click="currentPage++"
              :disabled="currentPage === totalPages"
              class="px-3 py-1 rounded-lg border border-border text-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-surface-secondary"
            >
              Next
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { useToast } from '@/composables/useToast'
import {
  UsersIcon,
  UserIcon,
  ArrowPathIcon,
  MagnifyingGlassIcon,
  SignalIcon,
  SignalSlashIcon,
  ArrowDownIcon,
  ArrowUpIcon,
  ArrowDownTrayIcon,
  EyeIcon,
  TrashIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import unifiedVpnApi from '@/services/unifiedVpnApi'

const { showToast } = useToast()

// State
const loading = ref(false)
const connections = ref([])
const currentPage = ref(1)
const pageSize = ref(20)
const totalItems = ref(0)

// Filters
const filters = reactive({
  protocol: null,
  is_connected: null,
  search: ''
})

// Computed
const totalPages = computed(() => Math.ceil(totalItems.value / pageSize.value))
const connectedCount = computed(() => connections.value.filter(c => c.is_connected).length)

// Methods
const getProtocolDisplayName = (protocol) => {
  return unifiedVpnApi.getProtocolDisplayName(protocol)
}

const formatBytes = (bytes) => {
  return unifiedVpnApi.formatTransferBytes(bytes || 0)
}

const truncateKey = (key) => {
  if (!key || key.length <= 16) return key
  return key.substring(0, 8) + '...' + key.substring(key.length - 8)
}

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  const now = new Date()
  const diffMs = now - date
  const diffMins = Math.floor(diffMs / 60000)

  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffMins < 1440) return `${Math.floor(diffMins / 60)}h ago`
  return date.toLocaleDateString()
}

const fetchConnections = async () => {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      page_size: pageSize.value
    }
    if (filters.protocol) params.protocol = filters.protocol
    if (filters.is_connected !== null) params.is_connected = filters.is_connected
    if (filters.search) params.search = filters.search

    const response = await unifiedVpnApi.listConnections(params)
    connections.value = response.connections || []
    totalItems.value = response.total || 0
  } catch (error) {
    console.error('Failed to fetch connections:', error)
    showToast('Failed to load connections', 'error')
  } finally {
    loading.value = false
  }
}

const refreshData = () => {
  fetchConnections()
}

const disconnectConnection = async (conn) => {
  try {
    await unifiedVpnApi.disconnectConnection(conn.protocol, conn.id)
    showToast(`Disconnecting ${conn.connection_name}...`, 'success')
    setTimeout(fetchConnections, 2000)
  } catch (error) {
    showToast(`Failed to disconnect ${conn.connection_name}`, 'error')
  }
}

const downloadConfig = async (conn) => {
  try {
    const blob = await unifiedVpnApi.downloadConnectionConfig(conn.protocol, conn.id)
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${conn.connection_name}.${conn.protocol === 'wireguard' ? 'conf' : 'ovpn'}`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    window.URL.revokeObjectURL(url)
    showToast('Config downloaded', 'success')
  } catch (error) {
    showToast('Failed to download config', 'error')
  }
}

const confirmDelete = async (conn) => {
  if (!confirm(`Are you sure you want to delete ${conn.connection_name}?`)) return
  try {
    await unifiedVpnApi.deleteConnection(conn.protocol, conn.id)
    showToast(`Deleting ${conn.connection_name}...`, 'success')
    setTimeout(fetchConnections, 2000)
  } catch (error) {
    showToast(`Failed to delete ${conn.connection_name}`, 'error')
  }
}

// Watchers
watch([() => filters.protocol, () => filters.is_connected], () => {
  currentPage.value = 1
  fetchConnections()
})

watch(() => filters.search, () => {
  const timeout = setTimeout(() => {
    currentPage.value = 1
    fetchConnections()
  }, 300)
  return () => clearTimeout(timeout)
})

watch(currentPage, fetchConnections)

// Lifecycle
onMounted(() => {
  refreshData()
})
</script>
