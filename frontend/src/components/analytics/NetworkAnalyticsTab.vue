<template>
  <div class="space-y-8">
    <!-- Time Range Selector with Auto-Refresh (keeping this feature) -->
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
      <!-- Total Traffic -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Traffic</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">
                {{ formatBytes(aggregatedMetrics.total_traffic_bytes) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-blue-100 dark:bg-blue-900/30 rounded-lg">
                <ArrowsRightLeftIcon class="h-7 w-7 text-blue-600 dark:text-blue-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Network data transfer</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-blue-500 to-blue-600"></div>
      </div>

      <!-- Avg Bandwidth -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Avg Bandwidth</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">
                {{ formatBandwidth(aggregatedMetrics.avg_bandwidth_mbps) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-green-100 dark:bg-green-900/30 rounded-lg">
                <SignalIcon class="h-7 w-7 text-green-600 dark:text-green-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Network throughput</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-green-500 to-green-600"></div>
      </div>

      <!-- Active Interfaces -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Active Interfaces</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">
                {{ formatNumber(aggregatedMetrics.active_interfaces) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-cyan-100 dark:bg-cyan-900/30 rounded-lg">
                <ServerIcon class="h-7 w-7 text-cyan-600 dark:text-cyan-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Network interfaces</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-cyan-500 to-cyan-600"></div>
      </div>

      <!-- Network Efficiency -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Network Efficiency</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">
                {{ aggregatedMetrics.network_efficiency.toFixed(1) }}%
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-purple-100 dark:bg-purple-900/30 rounded-lg">
                <BoltIcon class="h-7 w-7 text-purple-600 dark:text-purple-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Optimal performance</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-purple-500 to-purple-600"></div>
      </div>
    </div>

    <!-- Traffic Details Row -->
    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <!-- Total RX -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total RX</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">
                {{ formatBytes(aggregatedMetrics.total_rx_bytes) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-amber-100 dark:bg-amber-900/30 rounded-lg">
                <ArrowDownTrayIcon class="h-7 w-7 text-amber-600 dark:text-amber-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Received data</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-amber-500 to-amber-600"></div>
      </div>

      <!-- Total TX -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total TX</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">
                {{ formatBytes(aggregatedMetrics.total_tx_bytes) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-orange-100 dark:bg-orange-900/30 rounded-lg">
                <ArrowUpTrayIcon class="h-7 w-7 text-orange-600 dark:text-orange-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Transmitted data</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-orange-500 to-orange-600"></div>
      </div>
    </div>

    <!-- Charts Section -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Traffic Over Time -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">
          Network traffic over time
        </h3>
        <NetworkTrafficChart
          v-if="!isLoading && trafficData && trafficData.length > 0"
          :data="trafficData"
          :time-range="timeRange"
        />
        <div v-else-if="isLoading" class="h-80 flex items-center justify-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
        </div>
        <div v-else class="h-80 flex items-center justify-center text-gray-500 dark:text-gray-400 text-sm">
          No traffic data available
        </div>
      </div>

      <!-- Bandwidth by Interface -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">
          Bandwidth by interface
        </h3>
        <BandwidthByInterfaceChart
          v-if="!isLoading && interfacesData && interfacesData.length > 0"
          :data="interfacesData"
        />
        <div v-else-if="isLoading" class="h-80 flex items-center justify-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
        </div>
        <div v-else class="h-80 flex items-center justify-center text-gray-500 dark:text-gray-400 text-sm">
          No interface data available
        </div>
      </div>

      <!-- Interface Status -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">
          Interface availability
        </h3>
        <InterfaceStatusHeatmap
          v-if="!isLoading && interfacesData && interfacesData.length > 0"
          :data="interfacesData"
        />
        <div v-else-if="isLoading" class="h-80 flex items-center justify-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
        </div>
        <div v-else class="h-80 flex items-center justify-center text-gray-500 dark:text-gray-400 text-sm">
          No interface data available
        </div>
      </div>

      <!-- Interface Comparison -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">
          Interface statistics
        </h3>
        <InterfaceComparisonTable
          v-if="!isLoading && interfacesData && interfacesData.length > 0"
          :data="interfacesData"
        />
        <div v-else-if="isLoading" class="h-80 flex items-center justify-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
        </div>
        <div v-else class="h-80 flex items-center justify-center text-gray-500 dark:text-gray-400 text-sm">
          No interface data available
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import {
  ArrowsRightLeftIcon,
  SignalIcon,
  ServerIcon,
  BoltIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'
import NetworkTrafficChart from './NetworkTrafficChart.vue'
import BandwidthByInterfaceChart from './BandwidthByInterfaceChart.vue'
import InterfaceStatusHeatmap from './InterfaceStatusHeatmap.vue'
import InterfaceComparisonTable from './InterfaceComparisonTable.vue'
import AdaptiveTableBadge from '@/components/ui/AdaptiveTableBadge.vue'
import { getNetworkMetrics, getNetworkTraffic, getNetworkInterfaces } from '@/services/analyticsApi'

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
const interfacesData = ref(null)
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
      total_traffic_bytes: 0,
      avg_bandwidth_mbps: 0,
      active_interfaces: 0,
      network_efficiency: 0,
      total_rx_bytes: 0,
      total_tx_bytes: 0
    }
  }

  return {
    total_traffic_bytes: metricsData.value.total_traffic_bytes || 0,
    avg_bandwidth_mbps: metricsData.value.avg_bandwidth_mbps || 0,
    active_interfaces: metricsData.value.active_interfaces || 0,
    network_efficiency: metricsData.value.network_efficiency || 0,
    total_rx_bytes: metricsData.value.total_rx_bytes || 0,
    total_tx_bytes: metricsData.value.total_tx_bytes || 0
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

// Format bandwidth (Mbps or Gbps with 1 decimal)
function formatBandwidth(mbps) {
  if (mbps >= 1000) {
    return (mbps / 1000).toFixed(1) + ' Gbps'
  }
  return mbps.toFixed(1) + ' Mbps'
}

// Format large numbers (matching Security Analytics pattern)
function formatNumber(num) {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M'
  }
  if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K'
  }
  return num.toString()
}

// Load metrics data
async function loadMetrics() {
  if (!props.agentId) return

  isLoading.value = true
  try {
    const [metrics, traffic, interfaces] = await Promise.all([
      getNetworkMetrics(props.agentId, timeRange.value, false),
      getNetworkTraffic(props.agentId, timeRange.value, false),
      getNetworkInterfaces(props.agentId, timeRange.value, false)
    ])

    metricsData.value = metrics
    trafficData.value = traffic
    interfacesData.value = interfaces

    // Extract adaptive metadata from metrics response
    adaptiveMetadata.value = {
      table_used: metrics?.table_used,
      query_time_ms: metrics?.query_time_ms,
      rows_returned: traffic?.length || 0
    }
  } catch (error) {
    console.error('Failed to load network analytics:', error)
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
  const savedAutoRefresh = localStorage.getItem('network-analytics-auto-refresh')
  if (savedAutoRefresh === 'true') {
    autoRefreshEnabled.value = true
    const savedInterval = localStorage.getItem('network-analytics-auto-refresh-interval')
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
  localStorage.setItem('network-analytics-auto-refresh', autoRefreshEnabled.value)
  localStorage.setItem('network-analytics-auto-refresh-interval', autoRefreshInterval.value)
})
</script>
