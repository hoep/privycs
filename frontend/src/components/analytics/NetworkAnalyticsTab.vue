<template>
  <div class="space-y-8">
    <!-- Agent Selector & Time Range -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <!-- Agent Selector -->
      <div class="flex items-center gap-3">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300 whitespace-nowrap">
          Agent:
        </label>
        <Listbox v-model="localSelectedAgent" @update:modelValue="handleAgentChange">
          <div class="relative min-w-[200px]">
            <ListboxButton class="relative w-full cursor-pointer rounded-lg bg-white dark:bg-gray-800 py-2 pl-3 pr-10 text-left border border-gray-300 dark:border-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-500">
              <span class="block truncate text-sm text-gray-900 dark:text-gray-100">
                {{ agents.find(a => a.id === localSelectedAgent)?.hostname || localSelectedAgent }}
              </span>
              <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                <ChevronUpDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
              </span>
            </ListboxButton>
            <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
              <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-800 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                <ListboxOption v-slot="{ active, selected }" v-for="agent in agents" :key="agent.id" :value="agent.id" as="template">
                  <li :class="[active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-gray-100', 'relative cursor-pointer select-none py-2 pl-10 pr-4']">
                    <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ agent.hostname || agent.id }}</span>
                    <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600">
                      <CheckIcon class="h-5 w-5" aria-hidden="true" />
                    </span>
                  </li>
                </ListboxOption>
              </ListboxOptions>
            </transition>
          </div>
        </Listbox>
      </div>

      <!-- Time Range Selector & Controls -->
      <div class="flex items-center gap-4">
        <!-- Time Range Buttons -->
        <div class="flex items-center space-x-1 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg p-0.5">
          <button
            v-for="option in timeRangeOptions"
            :key="option.value"
            @click="timeRange = option.value; loadMetrics()"
            :class="[
              timeRange === option.value
                ? 'bg-primary-600 text-white font-semibold'
                : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
              'px-2.5 py-1.5 text-xs rounded-md transition-all'
            ]"
          >
            {{ option.label }}
          </button>
        </div>

        <!-- Refresh Button -->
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
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ formatBytes(aggregatedMetrics.total_traffic_bytes) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                <ArrowsRightLeftIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Network data transfer</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
      </div>

      <!-- Avg Bandwidth -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Avg Bandwidth</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ formatBandwidth(aggregatedMetrics.avg_bandwidth_mbps) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                <SignalIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Network throughput</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-success-500 to-success-600"></div>
      </div>

      <!-- Active Interfaces -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Active Interfaces</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ formatNumber(aggregatedMetrics.active_interfaces) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                <ServerIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Network interfaces</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
      </div>

      <!-- Network Efficiency -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Network Efficiency</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ aggregatedMetrics.network_efficiency.toFixed(0) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                <BoltIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Packets per megabyte</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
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
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ formatBytes(aggregatedMetrics.total_rx_bytes) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                <ArrowDownTrayIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Received data</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-warning-500 to-warning-600"></div>
      </div>

      <!-- Total TX -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total TX</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ formatBytes(aggregatedMetrics.total_tx_bytes) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                <ArrowUpTrayIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Transmitted data</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-warning-500 to-warning-600"></div>
      </div>
    </div>

    <!-- Traffic & Bandwidth Charts -->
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
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
        </div>
        <div v-else class="h-80 flex items-center justify-center text-gray-500 dark:text-gray-400 text-sm">
          No traffic data available
        </div>
      </div>

      <!-- Bandwidth Over Time -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">
          Network bandwidth over time
        </h3>
        <NetworkBandwidthChart
          v-if="!isLoading && trafficData && trafficData.length > 0"
          :data="trafficData"
          :time-range="timeRange"
        />
        <div v-else-if="isLoading" class="h-80 flex items-center justify-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
        </div>
        <div v-else class="h-80 flex items-center justify-center text-gray-500 dark:text-gray-400 text-sm">
          No bandwidth data available
        </div>
      </div>
    </div>

    <!-- Additional Charts Section -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">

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
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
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
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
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
import { Listbox, ListboxButton, ListboxOptions, ListboxOption } from '@headlessui/vue'
import {
  ArrowsRightLeftIcon,
  SignalIcon,
  ServerIcon,
  BoltIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon,
  ArrowPathIcon,
  ChevronUpDownIcon,
  CheckIcon
} from '@heroicons/vue/24/outline'
import NetworkTrafficChart from './NetworkTrafficChart.vue'
import NetworkBandwidthChart from './NetworkBandwidthChart.vue'
import InterfaceStatusHeatmap from './InterfaceStatusHeatmap.vue'
import InterfaceComparisonTable from './InterfaceComparisonTable.vue'
import AdaptiveTableBadge from '@/components/ui/AdaptiveTableBadge.vue'
import { getNetworkMetrics, getNetworkTraffic, getNetworkInterfaces } from '@/services/analyticsApi'
import { apiRequest } from '@/config/api'

const props = defineProps({
  agentId: {
    type: String,
    required: false,
    default: null
  }
})

// State
const timeRange = ref('1h')
const isLoading = ref(false)
const metricsData = ref(null)
const trafficData = ref(null)
const interfacesData = ref(null)
const adaptiveMetadata = ref(null)

// Agent selection
const agents = ref([])
const localSelectedAgent = ref(props.agentId || null)

// Auto-refresh state
const autoRefreshEnabled = ref(false)
const autoRefreshInterval = ref(30)
const autoRefreshTimer = ref(null)

// Time range options (aligned with data retention policy)
const timeRangeOptions = [
  { value: '1h', label: '1H' },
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

// Load agents list
async function loadAgents() {
  try {
    const data = await apiRequest('/api/v1/agents')
    agents.value = data || []

    // Auto-select first agent if none selected
    if (!localSelectedAgent.value && agents.value.length > 0) {
      localSelectedAgent.value = agents.value[0].id
    }
  } catch (error) {
    console.error('Failed to load agents:', error)
    agents.value = []
  }
}

// Handle agent change
function handleAgentChange(newAgentId) {
  localSelectedAgent.value = newAgentId
  loadMetrics()
}

// Load metrics data
async function loadMetrics() {
  if (!localSelectedAgent.value) return

  isLoading.value = true
  try {
    const [metrics, traffic, interfaces] = await Promise.all([
      getNetworkMetrics(localSelectedAgent.value, timeRange.value, false),
      getNetworkTraffic(localSelectedAgent.value, timeRange.value, false),
      getNetworkInterfaces(localSelectedAgent.value, timeRange.value, false)
    ])

    metricsData.value = metrics
    trafficData.value = traffic
    interfacesData.value = interfaces

    // Extract adaptive metadata from metrics response
    adaptiveMetadata.value = {
      table_name: metrics?.table_name || metrics?.table_used,
      table_type: metrics?.table_type,
      granularity: metrics?.granularity,
      query_time_ms: metrics?.query_time_ms,
      rows_returned: metrics?.rows_returned || 0,
      reason: `Query took ${metrics?.query_time_ms || 0}ms`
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
onMounted(async () => {
  await loadAgents()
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
