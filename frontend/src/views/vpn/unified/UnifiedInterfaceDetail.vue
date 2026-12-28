<script setup>
/**
 * Unified VPN Interface Detail View
 * Protocol-agnostic interface detail that dispatches to protocol-specific logic
 */
import { tr } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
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
  ArrowUpTrayIcon,
  EllipsisVerticalIcon,
  EyeIcon,
  ChevronDownIcon
} from '@heroicons/vue/24/outline'

import AppTooltip from '@/components/ui/AppTooltip.vue'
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
const statusBadgeClass = computed(() => {
  if (!interfaceData.value) return 'bg-surface-tertiary text-text-secondary'
  return interfaceData.value.status === 'active'
    ? 'bg-success-100 dark:bg-success-900/30 text-success-700 dark:text-success-400'
    : 'bg-surface-tertiary text-text-secondary'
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
    error.value = err.response?.data?.error || tr('Failed to load interface details')
  } finally {
    loading.value = false
  }
}

const fetchConnections = async () => {
  connectionsLoading.value = true
  try {
    const response = await getInterfaceConnections(protocol.value, interfaceId.value)
    connections.value = response.connections || []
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
    error.value = err.response?.data?.error || tr('Failed to start interface')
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
    error.value = err.response?.data?.error || tr('Failed to stop interface')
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
    error.value = err.response?.data?.error || tr('Failed to restart interface')
  } finally {
    actionLoading.value = false
  }
}

const goBack = () => {
  router.push('/vpn/unified/interfaces')
}

const viewConnection = (conn) => {
  // OpenVPN exits have their own ids and page, the connection page knows only clients
  if (conn.protocol === 'openvpn' && conn.interface_role === 'overlay_providers') {
    router.push('/vpn/openvpn/clients/exit-points')
    return
  }
  router.push(`/vpn/unified/connections/${conn.protocol}/${conn.id}`)
}

const formatDate = (dateStr) => {
  if (!dateStr) return tr('Never')
  return showDateTime(dateStr)
}

// Lifecycle
// Auto-refresh so peer connect/disconnect state on this interface stays live.
const INTERFACE_REFRESH_INTERVAL = 30000
let interfaceRefreshId = null

onMounted(() => {
  fetchInterface()
  fetchConnections()

  interfaceRefreshId = setInterval(() => {
    fetchConnections()
  }, INTERFACE_REFRESH_INTERVAL)
})

onUnmounted(() => {
  if (interfaceRefreshId) {
    clearInterval(interfaceRefreshId)
    interfaceRefreshId = null
  }
})

watch([protocol, interfaceId], () => {
  fetchInterface()
  fetchConnections()
})
</script>

<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div class="pt-2">
      <div class="py-6">
        <!-- Back Button -->
        <button
          @click="goBack"
          class="inline-flex items-center text-sm text-text-secondary hover:text-text mb-4"
        >
          <ArrowLeftIcon class="h-4 w-4 mr-1" />
          Back to Interfaces
        </button>

        <!-- Loading State -->
        <div v-if="loading" class="animate-pulse">
          <div class="h-8 w-64 bg-surface-tertiary rounded mb-2"></div>
          <div class="h-4 w-48 bg-surface-tertiary rounded"></div>
        </div>

        <!-- Error State -->
        <div v-else-if="error" class="bg-error-100 dark:bg-error-900/30 border border-error-200 dark:border-error-800 rounded-lg p-4">
          <div class="flex items-center">
            <ExclamationTriangleIcon class="h-5 w-5 text-error-500 mr-2" />
            <span class="text-error-700 dark:text-error-400">{{ error }}</span>
          </div>
        </div>

        <!-- Interface Header -->
        <div v-else-if="interfaceData" class="flex flex-wrap items-center justify-between gap-4">
          <div class="flex min-w-0 items-center space-x-4">
            <div class="w-12 h-12 flex-shrink-0 bg-primary-600 rounded-lg flex items-center justify-center">
              <component :is="protocolIcon" class="h-7 w-7 text-white" />
            </div>
            <div>
              <span class="ekg">// INTERFACE</span>
              <h1 class="text-2xl font-semibold text-text">
                {{ interfaceData.interface_name }}
              </h1>
              <div class="flex flex-wrap items-center gap-x-3 gap-y-1 mt-1">
                <span :class="[statusBadgeClass, 'px-2.5 py-0.5 rounded-full text-xs font-medium capitalize']">
                  {{ interfaceData.status }}
                </span>
                <span class="text-sm text-text-secondary">
                  {{ getProtocolDisplayName(interfaceData.protocol) }}
                </span>
                <span class="text-sm text-text-secondary">
                  {{ interfaceData.interface_role }}
                </span>
                <span class="text-sm text-text-secondary">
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
              class="inline-flex items-center px-4 py-2 rounded-md text-sm font-medium text-white bg-success-600 hover:bg-success-700 disabled:opacity-50"
            >
              <PlayIcon class="h-4 w-4 mr-2" />
              Start
            </button>
            <button
              v-if="interfaceData.status === 'active'"
              @click="handleStop"
              :disabled="actionLoading"
              class="inline-flex items-center px-4 py-2 rounded-md text-sm font-medium text-white bg-error-600 hover:bg-error-700 disabled:opacity-50"
            >
              <StopIcon class="h-4 w-4 mr-2" />
              Stop
            </button>
            <button
              @click="handleRestart"
              :disabled="actionLoading"
              class="inline-flex items-center px-4 py-2 rounded-md border border-border text-sm font-medium text-text bg-surface hover:bg-surface-tertiary disabled:opacity-50"
            >
              <ArrowPathIcon class="h-4 w-4 mr-2" />
              Restart
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Content -->
    <div v-if="interfaceData && !loading" class="py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <!-- Connections -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connections</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ connections.length }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <UserGroupIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Total connections</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Active -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active</p>
                <p class="mt-3 text-4xl font-bold text-success-600 dark:text-success-400 tabular-nums leading-tight">{{ activeConnections }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <SignalIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Currently connected</p>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>

        <!-- Download -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Download</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalTransferRx }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <ArrowDownTrayIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Total received</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Upload -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Upload</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalTransferTx }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <ArrowUpTrayIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Total sent</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>
      </div>

      <!-- Interface Details -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-8 mb-8">
        <!-- Configuration -->
        <div class="bg-surface rounded-xl shadow-sm border border-border">
          <div class="px-6 py-4 border-b border-border">
            <h2 class="text-lg font-semibold text-text">Configuration</h2>
          </div>
          <div class="px-6 py-4">
            <dl class="grid grid-cols-2 gap-4">
              <div>
                <dt class="text-sm font-medium text-text-secondary">Listen Port</dt>
                <dd class="text-sm text-text font-mono">{{ interfaceData.listen_port }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-text-secondary">Mode</dt>
                <dd class="text-sm text-text capitalize">{{ interfaceData.interface_mode }}</dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-text-secondary">Autostart</dt>
                <dd class="text-sm">
                  <span v-if="interfaceData.autostart" class="text-success-600 dark:text-success-400">Enabled</span>
                  <span v-else class="text-text-secondary">Disabled</span>
                </dd>
              </div>
              <div>
                <dt class="text-sm font-medium text-text-secondary">Created</dt>
                <dd class="text-sm text-text">{{ formatDate(interfaceData.created_at) }}</dd>
              </div>

              <!-- Protocol-specific fields -->
              <template v-if="interfaceData.protocol === 'wireguard'">
                <div class="col-span-2">
                  <dt class="text-sm font-medium text-text-secondary">Public Key</dt>
                  <dd class="text-sm text-text font-mono break-all">{{ interfaceData.public_key || 'N/A' }}</dd>
                </div>
              </template>

              <template v-if="interfaceData.protocol === 'openvpn'">
                <div v-if="interfaceData.protocol_config?.protocol">
                  <dt class="text-sm font-medium text-text-secondary">Protocol</dt>
                  <dd class="text-sm text-text uppercase">{{ interfaceData.protocol_config.protocol }}</dd>
                </div>
                <div v-if="interfaceData.protocol_config?.cipher">
                  <dt class="text-sm font-medium text-text-secondary">Cipher</dt>
                  <dd class="text-sm text-text">{{ interfaceData.protocol_config.cipher }}</dd>
                </div>
              </template>
            </dl>
          </div>
        </div>

        <!-- Network -->
        <div class="bg-surface rounded-xl shadow-sm border border-border">
          <div class="px-6 py-4 border-b border-border">
            <h2 class="text-lg font-semibold text-text">Network</h2>
          </div>
          <div class="px-6 py-4">
            <dl class="grid grid-cols-2 gap-4">
              <div class="col-span-2">
                <dt class="text-sm font-medium text-text-secondary">Address</dt>
                <dd class="text-sm text-text font-mono">{{ interfaceData.network_address || interfaceData.server_network || 'N/A' }}</dd>
              </div>
              <div v-if="interfaceData.dns_servers" class="col-span-2">
                <dt class="text-sm font-medium text-text-secondary">DNS</dt>
                <dd class="text-sm text-text font-mono">{{ interfaceData.dns_servers }}</dd>
              </div>
              <div v-if="interfaceData.endpoint" class="col-span-2">
                <dt class="text-sm font-medium text-text-secondary">Endpoint</dt>
                <dd class="text-sm text-text font-mono">{{ interfaceData.endpoint }}</dd>
              </div>
            </dl>
          </div>
        </div>
      </div>

      <!-- Connections Table -->
      <div class="bg-surface rounded-xl shadow-sm border border-border">
        <div class="px-6 py-4 border-b border-border flex items-center justify-between">
          <div>
            <h3 class="text-lg font-semibold text-text">Connections</h3>
            <p class="mt-1 text-sm text-text-secondary">{{ connections.length }} total</p>
          </div>
        </div>

        <div v-if="connectionsLoading" class="p-8 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
          <p class="mt-2 text-sm text-text-secondary">Loading connections...</p>
        </div>

        <div v-else-if="connections.length === 0" class="p-8 text-center">
          <UserGroupIcon class="mx-auto h-12 w-12 text-text-tertiary" />
          <h3 class="mt-2 text-sm font-semibold text-text">No connections</h3>
          <p class="mt-1 text-sm text-text-secondary">No connections found for this interface.</p>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Name</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Status</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Address</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Transfer</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Last Active</th>
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <tr v-for="conn in connections" :key="conn.id" class="hover:bg-surface-secondary transition-colors">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="font-medium text-text">{{ conn.connection_name }}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span
                    :class="[
                      conn.is_connected ? 'bg-success-100 dark:bg-success-900/30 text-success-700 dark:text-success-400' : 'bg-surface-tertiary text-text-secondary',
                      'px-2 py-1 rounded-full text-xs font-medium'
                    ]"
                  >
                    {{ conn.is_connected ? 'Connected' : 'Disconnected' }}
                  </span>
                </td>
                <AppTooltip text="The [Peer] AllowedIPs string the client's downloaded .conf actually contains.">
                <td
                  class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary font-mono"
                 
                >
                  {{ conn.client_allowed_ips || conn.tunnel_address || conn.assigned_networks || 'N/A' }}
                </td>
                </AppTooltip>
                <td class="px-6 py-4 whitespace-nowrap text-sm">
                  <span class="text-success-600 dark:text-success-400">{{ formatTransferBytes(conn.transfer_rx || 0) }}</span>
                  <span class="text-text-secondary"> / </span>
                  <span class="text-primary-600 dark:text-primary-400">{{ formatTransferBytes(conn.transfer_tx || 0) }}</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                  {{ formatDate(conn.last_handshake || conn.connected_since) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right">
                  <button
                    @click="viewConnection(conn)"
                    class="text-primary-600 dark:text-primary-400 hover:text-[var(--teal)] hover:text-[var(--teal)] text-sm font-medium"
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
