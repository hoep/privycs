<template>
  <div class="space-y-6">
    <!-- Live Metrics Section -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">Live Metrics</h3>

      <div v-if="loading" class="text-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto"></div>
        <p class="mt-4 text-gray-500 dark:text-gray-400">Loading metrics...</p>
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <!-- CPU/Memory Chart Card -->
        <div class="bg-white dark:bg-gray-800 rounded-lg p-4 border border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between mb-2">
            <div class="flex items-center space-x-2">
              <CpuChipIcon class="h-5 w-5 text-blue-600 dark:text-blue-400" />
              <span class="text-sm font-medium text-gray-700 dark:text-gray-300">System Performance</span>
            </div>
          </div>
          <div class="flex items-center justify-between mb-2">
            <div class="flex items-center space-x-4">
              <div>
                <span class="text-2xl font-bold text-blue-600 dark:text-blue-400">{{ formatNumber(cpuHistory[cpuHistory.length - 1] || 0) }}%</span>
                <p class="text-xs text-gray-500 dark:text-gray-400">CPU</p>
              </div>
              <div>
                <span class="text-2xl font-bold text-purple-600 dark:text-purple-400">{{ formatNumber(memoryHistory[memoryHistory.length - 1] || 0) }}%</span>
                <p class="text-xs text-gray-500 dark:text-gray-400">Memory</p>
              </div>
            </div>
          </div>
          <DualMetricChart
            :throughput-data="cpuHistory"
            :latency-data="memoryHistory"
            height="120px"
            throughput-color="#3B82F6"
            latency-color="#A855F7"
            throughput-unit="%"
            latency-unit="%"
            throughput-label="CPU"
            latency-label="Memory"
            :max-points="150"
          />
        </div>

        <!-- Network RX/TX Chart Card -->
        <div class="bg-white dark:bg-gray-800 rounded-lg p-4 border border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between mb-2">
            <div class="flex items-center space-x-2">
              <ArrowDownTrayIcon class="h-5 w-5 text-emerald-600 dark:text-emerald-400" />
              <span class="text-sm font-medium text-gray-700 dark:text-gray-300">Network Traffic</span>
            </div>
          </div>
          <div class="flex items-center justify-between mb-2">
            <div class="flex items-center space-x-4">
              <div>
                <span class="text-2xl font-bold text-blue-600 dark:text-blue-400">{{ formatBytesPerSec(rxHistory[rxHistory.length - 1] || 0) }}</span>
                <p class="text-xs text-gray-500 dark:text-gray-400">RX</p>
              </div>
              <div>
                <span class="text-2xl font-bold text-amber-600 dark:text-amber-400">{{ formatBytesPerSec(txHistory[txHistory.length - 1] || 0) }}</span>
                <p class="text-xs text-gray-500 dark:text-gray-400">TX</p>
              </div>
            </div>
          </div>
          <BandwidthEChart
            :upload-bytes="txHistory[txHistory.length - 1] || 0"
            :download-bytes="rxHistory[rxHistory.length - 1] || 0"
            :upload-history="txHistory"
            :download-history="rxHistory"
            :agent-id="serverId"
            :is-dark="isDark"
            :auto-refresh="false"
            :refresh-interval="5000"
            :data-limit="150"
          />
        </div>
      </div>
    </div>

    <!-- Active Interfaces Section -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <div class="flex items-center justify-between mb-4">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Active Interfaces</h3>
        <router-link
          :to="`/servers/${serverId}/config/vpn`"
          class="text-sm text-blue-600 dark:text-blue-400 hover:text-blue-700 dark:hover:text-blue-300 font-medium"
        >
          Manage Interfaces →
        </router-link>
      </div>

      <div v-if="interfaces.length === 0" class="text-center py-12">
        <GlobeAltIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h4 class="mt-4 text-sm font-medium text-gray-900 dark:text-white">No active interfaces</h4>
        <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
          Configure VPN interfaces in the Configuration tab
        </p>
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div
          v-for="iface in interfaces"
          :key="iface.name"
          class="bg-gray-50 dark:bg-gray-700/50 rounded-lg p-4 border border-gray-200 dark:border-gray-600"
        >
          <div class="flex items-center justify-between mb-3">
            <div class="flex items-center space-x-2">
              <div class="w-2 h-2 bg-green-500 rounded-full animate-pulse"></div>
              <h4 class="font-semibold text-gray-900 dark:text-white">{{ iface.name }}</h4>
            </div>
            <span class="text-xs px-2 py-1 rounded-full bg-blue-100 dark:bg-blue-900/30 text-blue-700 dark:text-blue-300">
              {{ iface.type || 'WireGuard' }}
            </span>
          </div>
          <div class="space-y-2 text-sm">
            <div class="flex justify-between">
              <span class="text-gray-500 dark:text-gray-400">Address:</span>
              <span class="text-gray-900 dark:text-white font-mono">{{ iface.address }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-gray-500 dark:text-gray-400">Listen Port:</span>
              <span class="text-gray-900 dark:text-white">{{ iface.listen_port }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- System Information -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">System Information</h3>
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div class="space-y-3">
          <div>
            <span class="text-sm text-gray-500 dark:text-gray-400">Agent ID</span>
            <p class="text-sm font-mono text-gray-900 dark:text-white">{{ serverId }}</p>
          </div>
          <div>
            <span class="text-sm text-gray-500 dark:text-gray-400">Hostname</span>
            <p class="text-sm font-medium text-gray-900 dark:text-white">
              {{ serverData.agent_hostname || 'N/A' }}
            </p>
          </div>
          <div>
            <span class="text-sm text-gray-500 dark:text-gray-400">Status</span>
            <p class="text-sm font-medium text-gray-900 dark:text-white capitalize">
              {{ serverData.status || 'Unknown' }}
            </p>
          </div>
        </div>
        <div class="space-y-3">
          <div>
            <span class="text-sm text-gray-500 dark:text-gray-400">Public IPv4</span>
            <p class="text-sm font-mono text-gray-900 dark:text-white">
              {{ serverData.public_ipv4 || 'N/A' }}
            </p>
          </div>
          <div>
            <span class="text-sm text-gray-500 dark:text-gray-400">Public IPv6</span>
            <p class="text-sm font-mono text-gray-900 dark:text-white">
              {{ serverData.public_ipv6 || 'N/A' }}
            </p>
          </div>
          <div>
            <span class="text-sm text-gray-500 dark:text-gray-400">FQDN</span>
            <p class="text-sm font-mono text-gray-900 dark:text-white">
              {{ serverData.public_fqdn || 'N/A' }}
            </p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from 'vue'
import {
  CpuChipIcon,
  ArrowDownTrayIcon,
  GlobeAltIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { useTheme } from '@/composables/useTheme'
import DualMetricChart from '@/components/charts/DualMetricChart.vue'
import BandwidthEChart from '@/components/charts/BandwidthEChart.vue'

const props = defineProps<{
  serverId: string
  serverData: any
}>()

const { isDark } = useTheme()
const loading = ref(true)
const interfaces = ref([])

// History arrays for charts (last 150 values for 5min window at 2s interval)
const cpuHistory = ref<number[]>([])
const memoryHistory = ref<number[]>([])
const rxHistory = ref<number[]>([])
const txHistory = ref<number[]>([])

// RX history as negative values for chart display (below zero line)
const rxHistoryNegative = computed(() => rxHistory.value.map(v => -v))

const locale = 'en-US'
const MAX_HISTORY = 150 // 5min window at 2s interval (agent metrics_collection_interval: "2s")

const formatNumber = (num: number): string => {
  return num.toLocaleString(locale, {
    minimumFractionDigits: 1,
    maximumFractionDigits: 1
  })
}

const formatBytes = (bytes: number): string => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  const value = bytes / Math.pow(k, i)
  return value.toLocaleString(locale, {
    minimumFractionDigits: 1,
    maximumFractionDigits: 1
  }) + ' ' + sizes[i]
}

const formatBytesPerSec = (bytes: number): string => {
  if (bytes === 0) return '0 B/s'
  const k = 1024
  const sizes = ['B/s', 'KB/s', 'MB/s', 'GB/s']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  const value = bytes / Math.pow(k, i)
  return value.toLocaleString(locale, {
    minimumFractionDigits: 1,
    maximumFractionDigits: 1
  }) + ' ' + sizes[i]
}

// Load system metrics history from database (CPU, Memory - last 150 values for 5min window)
const loadSystemMetrics = async () => {
  try {
    // Use agent-specific system metrics endpoint (data comes from system_metrics_timeseries)
    // Agent collects every 2s, so 150 datapoints = 300s = 5min window
    const result = await apiRequest(`/api/v1/agents/${props.serverId}/system/history?limit=150`)
    if (result && result.success && result.data && result.data.length > 0) {
      // Data is already in chronological order from API
      cpuHistory.value = result.data.map(d => d.cpu_usage_percent || 0)
      memoryHistory.value = result.data.map(d => d.memory_used_percent || 0)
    }
  } catch (error) {
    console.error('Failed to load system metrics:', error)
  }
}

// Load network bandwidth history from database (last 150 values for 5min window)
const loadBandwidth = async () => {
  try {
    // Use agent-specific network metrics endpoint (data comes from network_metrics_timeseries)
    const result = await apiRequest(`/api/v1/agents/${props.serverId}/network/history?limit=150`)
    if (result.success && result.data && result.data.length > 0) {
      // Data is already in chronological order (oldest first) from API
      rxHistory.value = result.data.map(d => d.rx_bytes_per_sec || 0)
      txHistory.value = result.data.map(d => d.tx_bytes_per_sec || 0)
    }
  } catch (error) {
    console.error('Failed to load bandwidth:', error)
  }
}

// Load interfaces from database
const loadInterfaces = async () => {
  try {
    const data = await apiRequest('/api/v1/interfaces')
    interfaces.value = data || []
  } catch (error) {
    console.error('Failed to load interfaces:', error)
  }
}

// Unified metrics loading function
const loadAllMetrics = async (showLoading = false) => {
  if (showLoading) {
    loading.value = true
  }
  await Promise.all([
    loadSystemMetrics(),
    loadBandwidth(),
    loadInterfaces()
  ])
  loading.value = false
}

let metricsInterval: number | null = null

onMounted(() => {
  // Initial load with loading spinner
  loadAllMetrics(true)
  // Refresh all metrics every 5 seconds without spinner
  metricsInterval = window.setInterval(() => loadAllMetrics(false), 5000)
})

onUnmounted(() => {
  if (metricsInterval) {
    clearInterval(metricsInterval)
  }
})
</script>
