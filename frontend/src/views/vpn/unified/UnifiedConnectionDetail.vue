<script setup>
/**
 * Unified VPN Connection Detail View
 * Protocol-agnostic connection detail that shows WireGuard peer or OpenVPN client details
 */
import { tr } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getConnection, disconnectConnection, downloadConnectionConfig, getProtocolDisplayName, formatTransferBytes } from '@/services/unifiedVpnApi'
import { listPeerExcludedNetworks } from '@/services/overlayClientRoutingApi'
import { getIPSecConnection, listIPSecBypassNetworks } from '@/services/ipsecApi'
import IPSecProfileDownloadModal from '@/components/ipsec/IPSecProfileDownloadModal.vue'
import { useToast } from '@/composables/useToast'
import {
  ArrowLeftIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon,
  ArrowUturnLeftIcon,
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

import AppTooltip from '@/components/ui/AppTooltip.vue'
const route = useRoute()
const router = useRouter()
const { showToast } = useToast()

// State
const loading = ref(true)
const error = ref(null)
const connection = ref(null)
const actionLoading = ref(false)
const excludedNetworks = ref([])
// IPSec only: the client's own record (certificate, expiry, networks).
const ipsecClient = ref(null)
const showProfileModal = ref(false)

// Route params
// /vpn/ipsec/clients/:id carries no protocol
const protocol = computed(() => route.params.protocol || 'ipsec')
const connectionId = computed(() => route.params.id)

// Computed
const statusBadgeClass = computed(() => {
  if (!connection.value) return 'bg-surface-tertiary text-text-secondary'
  return connection.value.is_connected
    ? 'bg-success-100 dark:bg-success-900/30 text-success-700 dark:text-success-400'
    : 'bg-surface-tertiary text-text-secondary'
})

const protocolIcon = computed(() => {
  if (!connection.value) return ShieldCheckIcon
  switch (connection.value.protocol) {
    case 'wireguard': return ShieldCheckIcon
    case 'openvpn': return LockClosedIcon
    default: return GlobeAltIcon
  }
})

// OpenVPN and IPSec store the start of the session; WireGuard has no sessions,
// its value is the last handshake.
const sessionStart = computed(() => {
  const conn = connection.value
  return conn?.is_connected && conn.protocol !== 'wireguard' ? conn.last_handshake : null
})

const splitNetworks = (v) => (Array.isArray(v) ? v : String(v || '').split(',')).map(n => n.trim()).filter(Boolean)
const serverNetworks = computed(() => splitNetworks(ipsecClient.value?.server_networks ?? connection.value?.server_networks))
const peerNetworks = computed(() => splitNetworks(ipsecClient.value?.peer_networks ?? connection.value?.peer_networks))

const canDisconnect = computed(() => {
  return connection.value?.protocol === 'openvpn' && connection.value?.is_connected
})

// Methods
const reasonOf = (err, fallback) => (err?.message || fallback).replace(/^HTTP \d+: /, '')

// What the unified record does not carry: excluded networks (kept per
// protocol) and, for IPSec, the certificate and the end of the access.
const loadDetails = async (conn) => {
  excludedNetworks.value = []
  ipsecClient.value = null
  if (!conn?.id) return
  try {
    if (conn.protocol === 'ipsec') {
      const [client, excluded] = await Promise.all([
        getIPSecConnection(conn.id),
        listIPSecBypassNetworks(conn.id, 'excluded'),
      ])
      ipsecClient.value = client
      excludedNetworks.value = excluded?.networks || []
    } else {
      const excluded = await listPeerExcludedNetworks(conn.id, conn.protocol)
      excludedNetworks.value = excluded?.networks || []
    }
  } catch (err) {
    console.error('Failed to load connection details:', err)
    showToast(tr('Not all details could be loaded: {0}', [reasonOf(err, 'unknown reason')]), 'warning')
  }
}

const fetchConnection = async () => {
  loading.value = true
  error.value = null
  try {
    const response = await getConnection(protocol.value, connectionId.value)
    connection.value = response.data || response
    await loadDetails(connection.value)
  } catch (err) {
    console.error('Failed to fetch connection:', err)
    error.value = reasonOf(err, tr('Failed to load connection details'))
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
    showToast(reasonOf(err, tr('Failed to disconnect client')), 'error')
  } finally {
    actionLoading.value = false
  }
}

const handleDownloadConfig = async () => {
  // An IPSec client gets a profile per platform instead of one file.
  if (connection.value.protocol === 'ipsec') {
    showProfileModal.value = true
    return
  }
  actionLoading.value = true
  try {
    const blob = await downloadConnectionConfig(protocol.value, connectionId.value)
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${connection.value.connection_name}.${connection.value.protocol === 'openvpn' ? 'ovpn' : 'conf'}`
    document.body.appendChild(a)
    a.click()
    window.URL.revokeObjectURL(url)
    document.body.removeChild(a)
  } catch (err) {
    console.error('Failed to download config:', err)
    showToast(reasonOf(err, tr('Failed to download configuration')), 'error')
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
  if (!dateStr) return tr('Never')
  return showDateTime(dateStr)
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
          Back to Connections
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

        <!-- Connection Header -->
        <div v-else-if="connection" class="flex flex-wrap items-center justify-between gap-4">
          <div class="flex items-center space-x-4">
            <div class="w-12 h-12 bg-primary-600 rounded-lg flex items-center justify-center">
              <component :is="protocolIcon" class="h-7 w-7 text-white" />
            </div>
            <div>
              <span class="ekg">// CONNECTION</span>
              <h1 class="text-2xl font-semibold text-text">
                {{ connection.connection_name }}
              </h1>
              <div class="flex items-center space-x-3 mt-1">
                <span :class="[statusBadgeClass, 'px-2.5 py-0.5 rounded-full text-xs font-medium']">
                  {{ connection.is_connected ? 'Connected' : 'Disconnected' }}
                </span>
                <span class="text-sm text-text-secondary">
                  {{ getProtocolDisplayName(connection.protocol) }}
                </span>
                <button
                  @click="viewInterface"
                  class="text-sm text-primary-600 dark:text-primary-400 hover:text-[var(--teal)] hover:text-[var(--teal)]"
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
              class="inline-flex items-center px-4 py-2 rounded-md text-sm font-medium text-white bg-error-600 hover:bg-error-700 disabled:opacity-50"
            >
              <NoSymbolIcon class="h-4 w-4 mr-2" />
              Disconnect
            </button>
            <button
              @click="handleDownloadConfig"
              :disabled="actionLoading"
              class="inline-flex items-center px-4 py-2 rounded-md border border-border text-sm font-medium text-text bg-surface hover:bg-surface-tertiary disabled:opacity-50"
            >
              <DocumentArrowDownIcon class="h-4 w-4 mr-2" />
              {{ connection.protocol === 'ipsec' ? 'Download Profile' : 'Download Config' }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Content -->
    <div v-if="connection && !loading" class="py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <!-- Downloaded -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Downloaded</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">
                  {{ formatTransferBytes(connection.transfer_rx || 0) }}
                </p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <ArrowDownTrayIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Total received</p>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>

        <!-- Uploaded -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Uploaded</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">
                  {{ formatTransferBytes(connection.transfer_tx || 0) }}
                </p>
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

        <!-- Status -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Status</p>
                <p class="mt-3 text-4xl font-bold tabular-nums leading-tight" :class="connection.is_connected ? 'text-success-600 dark:text-success-400' : 'text-text-secondary'">
                  {{ connection.is_connected ? 'Online' : 'Offline' }}
                </p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 rounded-lg" :class="connection.is_connected ? 'bg-success-100 dark:bg-success-900/30' : 'bg-surface-tertiary'">
                  <SignalIcon class="h-7 w-7" :class="connection.is_connected ? 'text-success-600 dark:text-success-400' : 'text-text-secondary'" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Connection state</p>
          </div>
          <div class="h-1" :class="connection.is_connected ? 'bg-success-500' : 'bg-border-secondary dark:bg-border'"></div>
        </div>

        <!-- Session Duration -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Session</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">
                  {{ sessionStart ? formatDuration(sessionStart) : 'N/A' }}
                </p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <ClockIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">{{ connection.protocol === 'wireguard' ? 'WireGuard has no sessions' : 'Active duration' }}</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>
      </div>

      <!-- Details Grid -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
        <!-- Connection Details -->
        <div class="bg-surface rounded-xl shadow-sm border border-border">
          <div class="px-6 py-4 border-b border-border">
            <h2 class="text-lg font-semibold text-text">Connection Details</h2>
          </div>
          <div class="px-6 py-4">
            <dl class="space-y-4">
              <div class="flex justify-between">
                <dt class="text-sm font-medium text-text-secondary">Protocol</dt>
                <dd class="text-sm text-text">{{ getProtocolDisplayName(connection.protocol) }}</dd>
              </div>
              <div class="flex justify-between">
                <dt class="text-sm font-medium text-text-secondary">Interface</dt>
                <dd class="text-sm text-text">{{ connection.interface_name }}</dd>
              </div>
              <div class="flex justify-between">
                <dt class="text-sm font-medium text-text-secondary">Agent</dt>
                <dd class="text-sm text-text">{{ connection.agent_name || connection.agent_id }}</dd>
              </div>
              <div class="flex justify-between">
                <dt class="text-sm font-medium text-text-secondary">Created</dt>
                <dd class="text-sm text-text">{{ formatDate(connection.created_at) }}</dd>
              </div>
            </dl>
          </div>
        </div>

        <!-- Network Configuration -->
        <div class="bg-surface rounded-xl shadow-sm border border-border">
          <div class="px-6 py-4 border-b border-border">
            <h2 class="text-lg font-semibold text-text">Network Configuration</h2>
          </div>
          <div class="px-6 py-4">
            <dl class="space-y-4">
              <!-- WireGuard-specific fields -->
              <template v-if="connection.protocol === 'wireguard'">
                <div>
                  <dt class="text-sm font-medium text-text-secondary">Public Key</dt>
                  <dd class="text-sm text-text font-mono break-all">{{ connection.identifier || 'N/A' }}</dd>
                </div>
                <div>
                  <AppTooltip text="The [Peer] AllowedIPs string the client's downloaded .conf file actually contains. Defines which traffic the client routes through the tunnel. Excluded networks are not subtracted here — download the .conf for the precise final value.">
                  <dt
                    class="text-sm font-medium text-text-secondary"
                   
                  >Allowed IPs (.conf)</dt>
                  </AppTooltip>
                  <dd class="text-sm text-text font-mono">{{ connection.client_allowed_ips || connection.assigned_networks || 'N/A' }}</dd>
                </div>
                <div v-if="connection.endpoint">
                  <dt class="text-sm font-medium text-text-secondary">Endpoint</dt>
                  <dd class="text-sm text-text font-mono">{{ connection.endpoint }}</dd>
                </div>
                <div v-if="connection.persistent_keepalive">
                  <dt class="text-sm font-medium text-text-secondary">Keepalive</dt>
                  <dd class="text-sm text-text">{{ connection.persistent_keepalive }}s</dd>
                </div>
                <div v-if="connection.last_handshake">
                  <dt class="text-sm font-medium text-text-secondary">Last Handshake</dt>
                  <dd class="text-sm text-text">{{ formatDate(connection.last_handshake) }}</dd>
                </div>
              </template>

              <!-- OpenVPN-specific fields -->
              <template v-if="connection.protocol === 'openvpn'">
                <div v-if="connection.assigned_networks">
                  <dt class="text-sm font-medium text-text-secondary">Virtual Address</dt>
                  <dd class="text-sm text-text font-mono break-all">{{ connection.assigned_networks }}</dd>
                </div>
                <div v-if="connection.endpoint">
                  <dt class="text-sm font-medium text-text-secondary">Real Address</dt>
                  <dd class="text-sm text-text font-mono break-all">{{ connection.endpoint }}</dd>
                </div>
                <div v-if="sessionStart">
                  <dt class="text-sm font-medium text-text-secondary">Connected Since</dt>
                  <dd class="text-sm text-text">{{ formatDate(sessionStart) }}</dd>
                </div>
                <div v-if="connection.certificate_cn">
                  <dt class="text-sm font-medium text-text-secondary">Certificate CN</dt>
                  <dd class="text-sm text-text">{{ connection.certificate_cn }}</dd>
                </div>
              </template>

              <!-- IPSec-specific fields -->
              <template v-if="connection.protocol === 'ipsec'">
                <div v-if="connection.identifier">
                  <dt class="text-sm font-medium text-text-secondary">Client Identity</dt>
                  <dd class="text-sm text-text font-mono break-all">{{ connection.identifier }}</dd>
                </div>
                <div v-if="connection.tunnel_address">
                  <dt class="text-sm font-medium text-text-secondary">Virtual Address</dt>
                  <dd class="text-sm text-text font-mono break-all">{{ connection.tunnel_address.split(',').join(', ') }}</dd>
                </div>
                <div v-if="connection.endpoint">
                  <dt class="text-sm font-medium text-text-secondary">Remote Address</dt>
                  <dd class="text-sm text-text font-mono break-all">{{ connection.endpoint }}</dd>
                </div>
                <div v-if="sessionStart">
                  <dt class="text-sm font-medium text-text-secondary">Connected Since</dt>
                  <dd class="text-sm text-text">{{ formatDate(sessionStart) }}</dd>
                </div>
                <div v-if="ipsecClient">
                  <dt class="text-sm font-medium text-text-secondary">Access Until</dt>
                  <dd class="text-sm text-text">{{ ipsecClient.expires_at ? formatDate(ipsecClient.expires_at) : 'No expiry' }}</dd>
                </div>
              </template>
            </dl>
          </div>
        </div>

        <!-- Routing (if applicable) -->
        <div v-if="serverNetworks.length || peerNetworks.length || excludedNetworks.length" class="bg-surface rounded-xl shadow-sm border border-border lg:col-span-2">
          <div class="px-6 py-4 border-b border-border">
            <h2 class="text-lg font-semibold text-text">Routing</h2>
          </div>
          <div class="px-6 py-4">
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div v-if="serverNetworks.length">
                <AppTooltip text="Networks this client reaches through the VPN tunnel."><h3 class="text-sm font-medium text-text-secondary mb-2">Networks Behind Server</h3></AppTooltip>
                <ul class="space-y-1">
                  <li v-for="net in serverNetworks" :key="net" class="text-sm text-text font-mono">{{ net }}</li>
                </ul>
              </div>
              <div v-if="peerNetworks.length">
                <AppTooltip text="Networks that are reachable through this client."><h3 class="text-sm font-medium text-text-secondary mb-2">Networks Behind Client</h3></AppTooltip>
                <ul class="space-y-1">
                  <li v-for="net in peerNetworks" :key="net" class="text-sm text-text font-mono">{{ net }}</li>
                </ul>
              </div>
              <div v-if="excludedNetworks.length">
                <AppTooltip text="Networks routed via the client's local gateway, bypassing the VPN. Required for split-tunnel setups to keep local traffic local."><h3 class="text-sm font-medium text-text-secondary mb-2">Excluded Networks</h3></AppTooltip>
                <ul class="space-y-1">
                  <li v-for="net in excludedNetworks" :key="net.network" class="text-sm text-warning-700 dark:text-warning-300 font-mono flex items-center gap-2">
                    <ArrowUturnLeftIcon class="h-3.5 w-3.5 text-warning-500" />
                    {{ net.network }}
                  </li>
                </ul>
                <p class="mt-2 text-xs text-text-tertiary">Networks routed via the client's local gateway, bypassing the VPN. Required for split-tunnel setups to keep local traffic local.</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <IPSecProfileDownloadModal
      :open="showProfileModal"
      :connection="connection"
      @close="showProfileModal = false"
    />
  </div>
</template>
