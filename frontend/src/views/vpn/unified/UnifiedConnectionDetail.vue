<script setup>
/**
 * Unified VPN Connection Detail View
 * Protocol-agnostic connection detail that shows WireGuard peer or OpenVPN client details
 */
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getConnection, disconnectConnection, downloadConnectionConfig, getProtocolDisplayName, formatTransferBytes } from '@/services/unifiedVpnApi'
import {
  ArrowLeftIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon,
  NoSymbolIcon,
  DocumentArrowDownIcon,
  ClockIcon,
  GlobeAltIcon,
  ShieldCheckIcon,
  LockClosedIcon,
  ExclamationTriangleIcon,
  SignalIcon,
  ServerIcon,
  KeyIcon
} from '@heroicons/vue/24/outline'

const route = useRoute()
const router = useRouter()

// State
const loading = ref(true)
const error = ref(null)
const connection = ref(null)
const actionLoading = ref(false)

// Route params
const protocol = computed(() => route.params.protocol)
const connectionId = computed(() => route.params.id)

// Computed
const statusClass = computed(() => {
  if (!connection.value) return 'bg-gray-100 text-gray-800'
  return connection.value.is_connected
    ? 'bg-green-100 text-green-800'
    : 'bg-gray-100 text-gray-800'
})

const protocolIcon = computed(() => {
  if (!connection.value) return ShieldCheckIcon
  switch (connection.value.protocol) {
    case 'wireguard': return ShieldCheckIcon
    case 'openvpn': return LockClosedIcon
    default: return GlobeAltIcon
  }
})

const canDisconnect = computed(() => {
  return connection.value?.protocol === 'openvpn' && connection.value?.is_connected
})

// Methods
const fetchConnection = async () => {
  loading.value = true
  error.value = null
  try {
    const response = await getConnection(protocol.value, connectionId.value)
    connection.value = response.data || response
  } catch (err) {
    console.error('Failed to fetch connection:', err)
    error.value = err.response?.data?.error || 'Failed to load connection details'
  } finally {
    loading.value = false
  }
}

const handleDisconnect = async () => {
  if (!canDisconnect.value) return
  actionLoading.value = true
  try {
    await disconnectConnection(protocol.value, connectionId.value)
    await fetchConnection()
  } catch (err) {
    console.error('Failed to disconnect:', err)
    error.value = err.response?.data?.error || 'Failed to disconnect client'
  } finally {
    actionLoading.value = false
  }
}

const handleDownloadConfig = async () => {
  actionLoading.value = true
  try {
    const blob = await downloadConnectionConfig(protocol.value, connectionId.value)
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${connection.value.connection_name}.conf`
    document.body.appendChild(a)
    a.click()
    window.URL.revokeObjectURL(url)
    document.body.removeChild(a)
  } catch (err) {
    console.error('Failed to download config:', err)
    error.value = err.response?.data?.error || 'Failed to download configuration'
  } finally {
    actionLoading.value = false
  }
}

const goBack = () => {
  router.push('/vpn/unified/connections')
}

const viewInterface = () => {
  if (connection.value) {
    router.push(`/vpn/unified/interfaces/${connection.value.protocol}/${connection.value.interface_id}`)
  }
}

const formatDate = (dateStr) => {
  if (!dateStr) return 'Never'
  return new Date(dateStr).toLocaleString()
}

const formatDuration = (startDate) => {
  if (!startDate) return 'N/A'
  const start = new Date(startDate)
  const now = new Date()
  const diff = now - start
  const hours = Math.floor(diff / 3600000)
  const minutes = Math.floor((diff % 3600000) / 60000)
  if (hours > 24) {
    const days = Math.floor(hours / 24)
    return `${days}d ${hours % 24}h`
  }
  return `${hours}h ${minutes}m`
}

// Lifecycle
onMounted(() => {
  fetchConnection()
})

watch([protocol, connectionId], () => {
  fetchConnection()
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
            Back to Connections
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

          <!-- Connection Header -->
          <div v-else-if="connection" class="flex items-center justify-between">
            <div class="flex items-center space-x-4">
              <div class="p-3 rounded-lg bg-indigo-100">
                <component :is="protocolIcon" class="h-8 w-8 text-indigo-600" />
              </div>
              <div>
                <h1 class="text-2xl font-bold text-gray-900">
                  {{ connection.connection_name }}
                </h1>
                <div class="flex items-center space-x-3 mt-1">
                  <span :class="[statusClass, 'px-2.5 py-0.5 rounded-full text-xs font-medium']">
                    {{ connection.is_connected ? 'Connected' : 'Disconnected' }}
                  </span>
                  <span class="text-sm text-gray-500">
                    {{ getProtocolDisplayName(connection.protocol) }}
                  </span>
                  <button
                    @click="viewInterface"
                    class="text-sm text-indigo-600 hover:text-indigo-800"
                  >
                    {{ connection.interface_name }}
                  </button>
                </div>
              </div>
            </div>

            <!-- Action Buttons -->
            <div class="flex items-center space-x-3">
              <button
                v-if="canDisconnect"
                @click="handleDisconnect"
                :disabled="actionLoading"
                class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-red-600 hover:bg-red-700 disabled:opacity-50"
              >
                <NoSymbolIcon class="h-4 w-4 mr-2" />
                Disconnect
              </button>
              <button
                @click="handleDownloadConfig"
                :disabled="actionLoading"
                class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50"
              >
                <DocumentArrowDownIcon class="h-4 w-4 mr-2" />
                Download Config
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Content -->
    <div v-if="connection && !loading" class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center">
            <div class="p-3 rounded-lg bg-green-100">
              <ArrowDownTrayIcon class="h-6 w-6 text-green-600" />
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500">Downloaded</p>
              <p class="text-2xl font-semibold text-gray-900">
                {{ formatTransferBytes(connection.transfer_rx || 0) }}
              </p>
            </div>
          </div>
        </div>

        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center">
            <div class="p-3 rounded-lg bg-blue-100">
              <ArrowUpTrayIcon class="h-6 w-6 text-blue-600" />
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500">Uploaded</p>
              <p class="text-2xl font-semibold text-gray-900">
                {{ formatTransferBytes(connection.transfer_tx || 0) }}
              </p>
            </div>
          </div>
        </div>

        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center">
            <div class="p-3 rounded-lg" :class="connection.is_connected ? 'bg-green-100' : 'bg-gray-100'">
              <SignalIcon class="h-6 w-6" :class="connection.is_connected ? 'text-green-600' : 'text-gray-600'" />
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500">Status</p>
              <p class="text-2xl font-semibold" :class="connection.is_connected ? 'text-green-600' : 'text-gray-900'">
                {{ connection.is_connected ? 'Online' : 'Offline' }}
              </p>
            </div>
          </div>
        </div>

        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex items-center">
            <div class="p-3 rounded-lg bg-purple-100">
              <ClockIcon class="h-6 w-6 text-purple-600" />
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500">Session</p>
              <p class="text-2xl font-semibold text-gray-900">
                {{ connection.is_connected ? formatDuration(connection.connected_since) : 'N/A' }}
              </p>
            </div>
          </div>
        </div>
      </div>

      <!-- Details Grid -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
        <!-- Connection Details -->
        <div class="bg-white rounded-lg shadow">
          <div class="px-6 py-4 border-b border-gray-200">
            <h2 class="text-lg font-medium text-gray-900">Connection Details</h2>
          </div>
          <div class="px-6 py-4">
            <dl class="space-y-4">
              <div class="flex justify-between">
                <dt class="text-sm font-medium text-gray-500">Protocol</dt>
                <dd class="text-sm text-gray-900">{{ getProtocolDisplayName(connection.protocol) }}</dd>
              </div>
              <div class="flex justify-between">
                <dt class="text-sm font-medium text-gray-500">Interface</dt>
                <dd class="text-sm text-gray-900">{{ connection.interface_name }}</dd>
              </div>
              <div class="flex justify-between">
                <dt class="text-sm font-medium text-gray-500">Agent</dt>
                <dd class="text-sm text-gray-900">{{ connection.agent_name || connection.agent_id }}</dd>
              </div>
              <div class="flex justify-between">
                <dt class="text-sm font-medium text-gray-500">Created</dt>
                <dd class="text-sm text-gray-900">{{ formatDate(connection.created_at) }}</dd>
              </div>
            </dl>
          </div>
        </div>

        <!-- Network Configuration -->
        <div class="bg-white rounded-lg shadow">
          <div class="px-6 py-4 border-b border-gray-200">
            <h2 class="text-lg font-medium text-gray-900">Network Configuration</h2>
          </div>
          <div class="px-6 py-4">
            <dl class="space-y-4">
              <!-- WireGuard-specific fields -->
              <template v-if="connection.protocol === 'wireguard'">
                <div>
                  <dt class="text-sm font-medium text-gray-500">Public Key</dt>
                  <dd class="text-sm text-gray-900 font-mono break-all">{{ connection.public_key || 'N/A' }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500">Allowed IPs</dt>
                  <dd class="text-sm text-gray-900 font-mono">{{ connection.allowed_ips || 'N/A' }}</dd>
                </div>
                <div v-if="connection.endpoint">
                  <dt class="text-sm font-medium text-gray-500">Endpoint</dt>
                  <dd class="text-sm text-gray-900 font-mono">{{ connection.endpoint }}</dd>
                </div>
                <div v-if="connection.persistent_keepalive">
                  <dt class="text-sm font-medium text-gray-500">Keepalive</dt>
                  <dd class="text-sm text-gray-900">{{ connection.persistent_keepalive }}s</dd>
                </div>
                <div v-if="connection.last_handshake">
                  <dt class="text-sm font-medium text-gray-500">Last Handshake</dt>
                  <dd class="text-sm text-gray-900">{{ formatDate(connection.last_handshake) }}</dd>
                </div>
              </template>

              <!-- OpenVPN-specific fields -->
              <template v-if="connection.protocol === 'openvpn'">
                <div v-if="connection.virtual_address">
                  <dt class="text-sm font-medium text-gray-500">Virtual Address</dt>
                  <dd class="text-sm text-gray-900 font-mono">{{ connection.virtual_address }}</dd>
                </div>
                <div v-if="connection.real_address">
                  <dt class="text-sm font-medium text-gray-500">Real Address</dt>
                  <dd class="text-sm text-gray-900 font-mono">{{ connection.real_address }}</dd>
                </div>
                <div v-if="connection.connected_since">
                  <dt class="text-sm font-medium text-gray-500">Connected Since</dt>
                  <dd class="text-sm text-gray-900">{{ formatDate(connection.connected_since) }}</dd>
                </div>
                <div v-if="connection.certificate_cn">
                  <dt class="text-sm font-medium text-gray-500">Certificate CN</dt>
                  <dd class="text-sm text-gray-900">{{ connection.certificate_cn }}</dd>
                </div>
              </template>
            </dl>
          </div>
        </div>

        <!-- Routing (if applicable) -->
        <div v-if="connection.push_routes || connection.iroutes" class="bg-white rounded-lg shadow lg:col-span-2">
          <div class="px-6 py-4 border-b border-gray-200">
            <h2 class="text-lg font-medium text-gray-900">Routing</h2>
          </div>
          <div class="px-6 py-4">
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div v-if="connection.push_routes">
                <h3 class="text-sm font-medium text-gray-500 mb-2">Push Routes</h3>
                <ul class="space-y-1">
                  <li v-for="route in connection.push_routes.split(',')" :key="route" class="text-sm text-gray-900 font-mono">
                    {{ route.trim() }}
                  </li>
                </ul>
              </div>
              <div v-if="connection.iroutes">
                <h3 class="text-sm font-medium text-gray-500 mb-2">Internal Routes</h3>
                <ul class="space-y-1">
                  <li v-for="route in connection.iroutes.split(',')" :key="route" class="text-sm text-gray-900 font-mono">
                    {{ route.trim() }}
                  </li>
                </ul>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
