<template>
  <div class="space-y-8">
    <!-- Time Range Selector with Auto-Refresh -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <!-- Time Range Buttons -->
      <div class="flex items-center space-x-1 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg p-0.5">
        <button
          v-for="option in timeRangeOptions"
          :key="option.value"
          @click="timeRange = option.value; loadMetrics()"
          :class="[
            timeRange === option.value
              ? 'bg-red-600 text-white font-semibold'
              : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
            'px-2.5 py-1.5 text-xs rounded-md transition-all'
          ]"
        >
          {{ option.label }}
        </button>
      </div>

      <!-- Auto-Refresh Controls & Adaptive Badge -->
      <div class="flex items-center gap-4">
        <button
          @click="loadMetrics()"
          :disabled="isLoading"
          :class="[
            'p-2 rounded-lg transition-all duration-200',
            'bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600',
            'hover:bg-gray-50 dark:hover:bg-gray-700',
            'disabled:opacity-50 disabled:cursor-not-allowed'
          ]"
          title="Refresh data"
        >
          <ArrowPathIcon
            :class="[
              'h-4 w-4 text-gray-600 dark:text-gray-400',
              { 'animate-spin': isLoading }
            ]"
          />
        </button>

        <div class="flex items-center gap-2 text-sm">
          <label class="flex items-center gap-2 cursor-pointer">
            <input
              type="checkbox"
              v-model="autoRefreshEnabled"
              @change="toggleAutoRefresh"
              class="rounded border-gray-300 dark:border-gray-600 text-red-600 focus:ring-red-500"
            />
            <span class="text-gray-600 dark:text-gray-400 text-xs">Auto-refresh</span>
          </label>
          <select
            v-if="autoRefreshEnabled"
            v-model="autoRefreshInterval"
            @change="updateAutoRefresh"
            class="text-xs rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 text-gray-900 dark:text-white"
          >
            <option :value="10">10s</option>
            <option :value="30">30s</option>
            <option :value="60">1m</option>
            <option :value="300">5m</option>
          </select>
        </div>

        <!-- Adaptive Table Badge -->
        <AdaptiveTableBadge :metadata="adaptiveMetadata" />
      </div>
    </div>

    <!-- Key Metrics Cards (exact Security Analytics pattern) -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
      <!-- Total VPN Traffic -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total VPN Traffic</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">
                {{ formatBytes(aggregatedMetrics.total_vpn_traffic_bytes) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-cyan-100 dark:bg-cyan-900/30 rounded-lg">
                <LockClosedIcon class="h-7 w-7 text-cyan-600 dark:text-cyan-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">VPN data transfer</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-cyan-500 to-cyan-600"></div>
      </div>

      <!-- Avg Connected Peers -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Avg Connected Peers</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">
                {{ aggregatedMetrics.avg_connected_peers.toFixed(1) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-purple-100 dark:bg-purple-900/30 rounded-lg">
                <UsersIcon class="h-7 w-7 text-purple-600 dark:text-purple-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Active connections</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-purple-500 to-purple-600"></div>
      </div>

      <!-- Avg Latency -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Avg Latency</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">
                {{ aggregatedMetrics.avg_latency_ms.toFixed(1) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-amber-100 dark:bg-amber-900/30 rounded-lg">
                <ClockIcon class="h-7 w-7 text-amber-600 dark:text-amber-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Response time (ms)</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-amber-500 to-amber-600"></div>
      </div>

      <!-- Connection Stability -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Connection Stability</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">
                {{ aggregatedMetrics.connection_stability.toFixed(1) }}%
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-green-100 dark:bg-green-900/30 rounded-lg">
                <CheckCircleIcon class="h-7 w-7 text-green-600 dark:text-green-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Uptime reliability</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-green-500 to-green-600"></div>
      </div>
    </div>

    <!-- VPN Peers Table (styled like /peers table view) -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
      <div class="p-6 border-b border-gray-200 dark:border-gray-700">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">VPN Peer Statistics</h3>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ peersData?.length || 0 }} peer(s) sorted by traffic</p>
          </div>
        </div>
      </div>

      <div v-if="!isLoading && peersData && peersData.length > 0" class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
          <thead class="bg-gray-50 dark:bg-gray-900/50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Peer Name
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Endpoint
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Total Traffic
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                RX / TX
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Avg Latency
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Status
              </th>
            </tr>
          </thead>
          <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
            <tr v-for="peer in peersData" :key="peer.peer_public_key" class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors">
              <!-- Peer Name with Avatar -->
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center space-x-3">
                  <PeerAvatar :peer-type="peer.peer_type || 'other'" size="md" />
                  <div>
                    <div class="text-sm font-medium text-gray-900 dark:text-white">{{ peer.peer_name || 'Unnamed Peer' }}</div>
                    <div class="text-xs text-gray-500 dark:text-gray-400 font-mono">{{ peer.peer_public_key.substring(0, 16) }}...</div>
                  </div>
                </div>
              </td>
              <!-- Endpoint with Flag -->
              <td class="px-6 py-4 whitespace-nowrap">
                <div v-if="peer.endpoint" class="flex items-center space-x-2">
                  <FlagIcon
                    v-if="geolocationAvailable && getGeoData(peer.endpoint)"
                    :country-code="getGeoData(peer.endpoint)?.country_code"
                    :show-tooltip="false"
                    size="lg"
                  />
                  <code class="text-sm font-mono text-gray-900 dark:text-white">{{ peer.endpoint }}</code>
                </div>
                <div v-else class="text-sm text-gray-500 dark:text-gray-400">N/A</div>
              </td>
              <!-- Total Traffic -->
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <span class="text-sm font-semibold text-gray-900 dark:text-white tabular-nums">
                  {{ formatBytes(peer.total_traffic_bytes) }}
                </span>
              </td>
              <!-- RX / TX -->
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <div class="text-sm text-gray-900 dark:text-white tabular-nums">
                  <div class="text-green-600 dark:text-green-400">↓ {{ formatBytes(peer.total_rx_bytes) }}</div>
                  <div class="text-blue-600 dark:text-blue-400">↑ {{ formatBytes(peer.total_tx_bytes) }}</div>
                </div>
              </td>
              <!-- Avg Latency -->
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <span class="text-sm text-gray-900 dark:text-white tabular-nums">
                  {{ peer.avg_latency_ms?.toFixed(1) || '0.0' }} ms
                </span>
              </td>
              <!-- Status -->
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="[
                  'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset',
                  peer.is_connected
                    ? 'bg-green-50 text-green-700 ring-green-600/20 dark:bg-green-400/10 dark:text-green-400 dark:ring-green-400/30'
                    : 'bg-gray-50 text-gray-700 ring-gray-600/20 dark:bg-gray-400/10 dark:text-gray-400 dark:ring-gray-400/30'
                ]">
                  {{ peer.is_connected ? 'Connected' : 'Disconnected' }}
                </span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else-if="isLoading" class="px-4 py-12 text-center">
        <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-cyan-600 border-r-transparent"></div>
        <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading peer statistics...</p>
      </div>
      <div v-else class="px-4 py-12 text-center">
        <p class="text-sm text-gray-500 dark:text-gray-400">No VPN peer data available</p>
      </div>

      <!-- Bottom Info -->
      <div v-if="peersData && peersData.length > 0" class="px-6 py-4 border-t border-gray-200 dark:border-gray-700">
        <div class="text-sm text-gray-500 dark:text-gray-400">
          Showing {{ peersData.length }} peer(s) for selected time range
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import {
  LockClosedIcon,
  UsersIcon,
  ClockIcon,
  CheckCircleIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'
import AdaptiveTableBadge from '@/components/ui/AdaptiveTableBadge.vue'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import { getVpnMetrics, getVpnTraffic, getVpnPeers } from '@/services/analyticsApi'
import { apiRequest } from '@/config/api'

const props = defineProps({
  agentId: {
    type: String,
    required: true
  }
})

// State
const timeRange = ref('1h')
const isLoading = ref(false)
const metricsData = ref(null)
const trafficData = ref(null)
const peersData = ref(null)
const adaptiveMetadata = ref(null)

// Auto-refresh state
const autoRefreshEnabled = ref(false)
const autoRefreshInterval = ref(30)
const autoRefreshTimer = ref(null)

// Time range options (matching Security Analytics)
const timeRangeOptions = [
  { value: '1h', label: '1H' },
  { value: '6h', label: '6H' },
  { value: '1d', label: '1D' },
  { value: '1w', label: '1W' },
  { value: '1m', label: '1M' },
  { value: '1y', label: '1Y' }
]

// Computed aggregated metrics from API response
const aggregatedMetrics = computed(() => {
  if (!metricsData.value) {
    return {
      total_vpn_traffic_bytes: 0,
      avg_connected_peers: 0,
      avg_latency_ms: 0,
      connection_stability: 0
    }
  }

  return {
    total_vpn_traffic_bytes: metricsData.value.total_vpn_traffic_bytes || 0,
    avg_connected_peers: metricsData.value.avg_connected_peers || 0,
    avg_latency_ms: metricsData.value.avg_latency_ms || 0,
    connection_stability: metricsData.value.connection_stability || 0
  }
})

// Format bytes (matching Security Analytics pattern)
function formatBytes(bytes) {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return (bytes / Math.pow(k, i)).toFixed(1) + ' ' + sizes[i]
}

// Geolocation state
const geolocationData = ref(new Map())
const geolocationAvailable = ref(false)

// Load metrics data
async function loadMetrics() {
  if (!props.agentId) return

  isLoading.value = true
  try {
    const [metrics, traffic, peers] = await Promise.all([
      getVpnMetrics(props.agentId, timeRange.value, false),
      getVpnTraffic(props.agentId, timeRange.value, false),
      getVpnPeers(props.agentId, timeRange.value, false)
    ])

    metricsData.value = metrics
    trafficData.value = traffic
    peersData.value = peers

    // Extract adaptive metadata from metrics response
    adaptiveMetadata.value = {
      table_used: metrics?.table_used,
      query_time_ms: metrics?.query_time_ms,
      rows_returned: peers?.length || 0
    }

    // Load geolocation data for peers
    if (peers && peers.length > 0) {
      await loadGeolocationData(peers)
    }
  } catch (error) {
    console.error('Failed to load VPN analytics:', error)
  } finally {
    isLoading.value = false
  }
}

// Load geolocation data for peer endpoints
async function loadGeolocationData(peers) {
  try {
    const endpoints = peers
      .map(peer => peer.endpoint)
      .filter(ep => ep && ep.length > 0)

    if (endpoints.length === 0) return

    const response = await apiRequest('/api/v1/peers/geo', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ endpoints })
    })

    const results = new Map()
    Object.entries(response).forEach(([ip, data]) => {
      results.set(ip, data)
    })

    geolocationData.value = results
    geolocationAvailable.value = true
  } catch (error) {
    console.error('Failed to load geolocation data:', error)
    geolocationAvailable.value = false
  }
}

// Get geolocation data for an endpoint
const getGeoData = (endpoint) => {
  if (!endpoint || !geolocationAvailable.value) return null

  // Extract IP from endpoint
  // Format: "IP:port" for IPv4 or "[IPv6]:port" for IPv6
  let ip = endpoint

  // Check if it's IPv6 with brackets
  if (ip.startsWith('[')) {
    // Extract IPv6 from [IPv6]:port format
    const match = ip.match(/^\[([^\]]+)\]/)
    if (match) {
      ip = match[1]
    }
  } else {
    // IPv4: split at last colon to remove port
    const lastColon = ip.lastIndexOf(':')
    if (lastColon !== -1) {
      ip = ip.substring(0, lastColon)
    }
  }

  return geolocationData.value.get(ip) || null
}

// Auto-refresh functions
function toggleAutoRefresh() {
  if (autoRefreshEnabled.value) {
    startAutoRefresh()
  } else {
    stopAutoRefresh()
  }
}

function updateAutoRefresh() {
  if (autoRefreshEnabled.value) {
    stopAutoRefresh()
    startAutoRefresh()
  }
}

function startAutoRefresh() {
  stopAutoRefresh()
  autoRefreshTimer.value = setInterval(() => {
    loadMetrics()
  }, autoRefreshInterval.value * 1000)
}

function stopAutoRefresh() {
  if (autoRefreshTimer.value) {
    clearInterval(autoRefreshTimer.value)
    autoRefreshTimer.value = null
  }
}

// Watch time range changes
watch(timeRange, () => {
  loadMetrics()
})

// Initialize on mount
onMounted(() => {
  loadMetrics()

  // Restore auto-refresh settings from localStorage
  const savedAutoRefresh = localStorage.getItem('vpn-analytics-auto-refresh')
  if (savedAutoRefresh === 'true') {
    autoRefreshEnabled.value = true
    const savedInterval = localStorage.getItem('vpn-analytics-auto-refresh-interval')
    if (savedInterval) {
      autoRefreshInterval.value = parseInt(savedInterval)
    }
    startAutoRefresh()
  }
})

// Cleanup on unmount
onUnmounted(() => {
  stopAutoRefresh()
  // Save auto-refresh state
  localStorage.setItem('vpn-analytics-auto-refresh', autoRefreshEnabled.value)
  localStorage.setItem('vpn-analytics-auto-refresh-interval', autoRefreshInterval.value)
})
</script>
