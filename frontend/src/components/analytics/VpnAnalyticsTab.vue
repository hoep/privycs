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

    <!-- VPN Peers Table -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">
        VPN peer statistics
      </h3>
      <div v-if="!isLoading && peersData && peersData.length > 0" class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
          <thead class="bg-gray-50 dark:bg-gray-700">
            <tr>
              <th class="px-3 py-3 text-left text-xs font-semibold text-gray-500 dark:text-gray-300 uppercase tracking-wider">Peer Public Key</th>
              <th class="px-3 py-3 text-right text-xs font-semibold text-gray-500 dark:text-gray-300 uppercase tracking-wider">Total Traffic</th>
              <th class="px-3 py-3 text-right text-xs font-semibold text-gray-500 dark:text-gray-300 uppercase tracking-wider">Avg Latency</th>
              <th class="px-3 py-3 text-center text-xs font-semibold text-gray-500 dark:text-gray-300 uppercase tracking-wider">Status</th>
            </tr>
          </thead>
          <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
            <tr v-for="peer in peersData" :key="peer.peer_public_key" class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors">
              <td class="px-3 py-3 text-sm font-mono text-gray-900 dark:text-white">
                {{ peer.peer_public_key.substring(0, 12) }}...
              </td>
              <td class="px-3 py-3 text-sm text-right text-gray-900 dark:text-white tabular-nums">
                {{ formatBytes(peer.total_traffic_bytes) }}
              </td>
              <td class="px-3 py-3 text-sm text-right text-gray-900 dark:text-white tabular-nums">
                {{ peer.avg_latency_ms?.toFixed(1) || '0.0' }} ms
              </td>
              <td class="px-3 py-3 text-center">
                <span :class="[
                  'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                  peer.is_connected
                    ? 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400'
                    : 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-400'
                ]">
                  {{ peer.connection_status }}
                </span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else-if="isLoading" class="h-64 flex items-center justify-center">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-cyan-600"></div>
      </div>
      <div v-else class="h-64 flex items-center justify-center text-gray-500 dark:text-gray-400 text-sm">
        No VPN peer data available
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
import { getVpnMetrics, getVpnTraffic, getVpnPeers } from '@/services/analyticsApi'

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
  } catch (error) {
    console.error('Failed to load VPN analytics:', error)
  } finally {
    isLoading.value = false
  }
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
