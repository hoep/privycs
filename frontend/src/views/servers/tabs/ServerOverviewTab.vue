<template>
  <div class="space-y-6">
    <!-- Live Metrics Section -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">Live Metrics</h3>

      <div v-if="loading" class="text-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-info-600 mx-auto"></div>
        <p class="mt-4 text-gray-500 dark:text-gray-400">Loading metrics...</p>
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <!-- CPU/Memory Chart Card -->
        <div class="bg-white dark:bg-gray-800 rounded-lg p-4 border border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between mb-2">
            <div class="flex items-center space-x-2">
              <CpuChipIcon class="h-5 w-5 text-info-600 dark:text-info-400" />
              <span class="text-sm font-medium text-gray-700 dark:text-gray-300">System Performance</span>
            </div>
          </div>
          <div class="flex items-center justify-between mb-2">
            <div class="flex items-center space-x-4">
              <div>
                <span class="text-2xl font-bold text-primary-600 dark:text-primary-400">{{ formatNumber(cpuHistory[cpuHistory.length - 1] || 0) }}%</span>
                <p class="text-xs text-gray-500 dark:text-gray-400">CPU</p>
              </div>
              <div>
                <span class="text-2xl font-bold text-secondary-600 dark:text-secondary-400">{{ formatNumber(memoryHistory[memoryHistory.length - 1] || 0) }}%</span>
                <p class="text-xs text-gray-500 dark:text-gray-400">Memory</p>
              </div>
            </div>
          </div>
          <DualMetricChart
            :throughput-data="cpuHistory"
            :latency-data="memoryHistory"
            height="120px"
            throughput-color="var(--color-primary-500)"
            latency-color="var(--color-secondary-500)"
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
              <ArrowDownTrayIcon class="h-5 w-5 text-success-600 dark:text-success-400" />
              <span class="text-sm font-medium text-gray-700 dark:text-gray-300">Network Traffic</span>
            </div>
          </div>
          <div class="flex items-center justify-between mb-2">
            <div class="flex items-center space-x-4">
              <div>
                <span class="text-2xl font-bold text-primary-600 dark:text-primary-400">{{ formatBytesPerSec(rxHistory[rxHistory.length - 1] || 0) }}</span>
                <p class="text-xs text-gray-500 dark:text-gray-400">RX</p>
              </div>
              <div>
                <span class="text-2xl font-bold text-warning-600 dark:text-warning-400">{{ formatBytesPerSec(txHistory[txHistory.length - 1] || 0) }}</span>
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

    <!-- System Information -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <div class="flex items-center space-x-3 mb-6">
        <div class="p-2 bg-info-100 dark:bg-info-900/30 rounded-lg">
          <svg class="h-5 w-5 text-info-600 dark:text-info-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 3v2m6-2v2M9 19v2m6-2v2M5 9H3m2 6H3m18-6h-2m2 6h-2M7 19h10a2 2 0 002-2V7a2 2 0 00-2-2H7a2 2 0 00-2 2v10a2 2 0 002 2zM9 9h6v6H9V9z" />
          </svg>
        </div>
        <div>
          <h3 class="text-lg font-semibold text-gray-900 dark:text-white">System Information</h3>
          <p class="text-sm text-gray-500 dark:text-gray-400">Server configuration and status</p>
        </div>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-6">
        <!-- Agent Details -->
        <div class="space-y-4">
          <h4 class="text-sm font-semibold text-gray-700 dark:text-gray-300 uppercase tracking-wider">Agent Details</h4>
          <div class="space-y-3">
            <div>
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Agent ID</span>
              <p class="text-sm font-mono text-gray-900 dark:text-white mt-1 bg-gray-100 dark:bg-gray-700 px-2 py-1 rounded">{{ serverId }}</p>
            </div>
            <div>
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Hostname</span>
              <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">
                {{ serverData.agent_hostname || 'N/A' }}
              </p>
            </div>
            <div>
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Status</span>
              <div class="mt-1">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300">
                  <div class="w-1.5 h-1.5 bg-success-500 rounded-full mr-1.5"></div>
                  {{ serverData.status || 'Unknown' }}
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- Hardware & Software -->
        <div class="space-y-4">
          <h4 class="text-sm font-semibold text-gray-700 dark:text-gray-300 uppercase tracking-wider">Hardware & Software</h4>
          <div class="space-y-3">
            <div>
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Operating System</span>
              <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">
                {{ systemMetrics.os_name || 'N/A' }}
              </p>
              <p v-if="systemMetrics.os_version" class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">
                {{ systemMetrics.os_version }}
              </p>
            </div>
            <div>
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Kernel</span>
              <p class="text-sm font-mono text-gray-900 dark:text-white mt-1">
                {{ systemMetrics.kernel_version || 'N/A' }}
              </p>
            </div>
            <div>
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Architecture</span>
              <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">
                {{ systemMetrics.architecture || 'N/A' }}
              </p>
            </div>
            <div>
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">CPU</span>
              <p class="text-sm font-medium text-gray-900 dark:text-white mt-1 truncate" :title="systemMetrics.cpu_model">
                {{ systemMetrics.cpu_model || 'N/A' }}
              </p>
              <p v-if="systemMetrics.cpu_cores || systemMetrics.cpu_threads" class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">
                {{ systemMetrics.cpu_cores || 0 }} cores / {{ systemMetrics.cpu_threads || 0 }} threads
              </p>
            </div>
          </div>
        </div>

        <!-- Network Configuration -->
        <div class="space-y-4">
          <h4 class="text-sm font-semibold text-gray-700 dark:text-gray-300 uppercase tracking-wider">Network</h4>
          <div class="space-y-3">
            <div>
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Public IPv4</span>
              <p class="text-sm font-mono text-gray-900 dark:text-white mt-1">
                {{ serverData.public_ipv4 || 'N/A' }}
              </p>
            </div>
            <div>
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Public IPv6</span>
              <p class="text-sm font-mono text-gray-900 dark:text-white mt-1 truncate" :title="serverData.public_ipv6">
                {{ serverData.public_ipv6 || 'N/A' }}
              </p>
            </div>
            <div>
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">FQDN</span>
              <p class="text-sm font-mono text-gray-900 dark:text-white mt-1 truncate" :title="serverData.public_fqdn">
                {{ serverData.public_fqdn || 'N/A' }}
              </p>
            </div>
            <div>
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Primary Interface</span>
              <p class="text-sm font-mono text-gray-900 dark:text-white mt-1">
                {{ systemMetrics.primary_interface || 'N/A' }}
              </p>
            </div>
          </div>
        </div>

        <!-- System Resources -->
        <div class="space-y-4">
          <h4 class="text-sm font-semibold text-gray-700 dark:text-gray-300 uppercase tracking-wider">System Resources</h4>
          <div class="space-y-3">
            <div>
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Uptime</span>
              <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">
                {{ formatUptime(systemMetrics.uptime_seconds) }}
              </p>
            </div>
            <div>
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Load Average</span>
              <p class="text-sm font-mono text-gray-900 dark:text-white mt-1">
                {{ formatNumber(systemMetrics.load_avg_1m) }} / {{ formatNumber(systemMetrics.load_avg_5m) }} / {{ formatNumber(systemMetrics.load_avg_15m) }}
              </p>
            </div>
            <div>
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Processes</span>
              <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">
                {{ systemMetrics.processes || '0' }} running
              </p>
            </div>
            <div v-if="systemMetrics.root_disk_total_gb">
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Root Disk</span>
              <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">
                {{ formatNumber(systemMetrics.root_disk_usage_gb) }} GB / {{ formatNumber(systemMetrics.root_disk_total_gb) }} GB
              </p>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">
                {{ formatNumber((systemMetrics.root_disk_usage_gb / systemMetrics.root_disk_total_gb) * 100) }}% used
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Active Interfaces Section -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <div class="flex items-center justify-between mb-6">
        <div class="flex items-center space-x-3">
          <div class="p-2 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
            <GlobeAltIcon class="h-5 w-5 text-secondary-600 dark:text-secondary-400" />
          </div>
          <div>
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">VPN Interfaces</h3>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ interfaces.length }} interface(s) total</p>
          </div>
        </div>
        <router-link
          to="/interfaces"
          class="text-sm text-info-600 dark:text-info-400 hover:text-info-700 dark:hover:text-info-300 font-medium flex items-center space-x-1"
        >
          <span>Manage</span>
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
          </svg>
        </router-link>
      </div>

      <div v-if="interfaces.length === 0" class="text-center py-12">
        <div class="inline-flex items-center justify-center w-16 h-16 rounded-full bg-gray-100 dark:bg-gray-700 mb-4">
          <GlobeAltIcon class="h-8 w-8 text-gray-400" />
        </div>
        <h4 class="text-sm font-medium text-gray-900 dark:text-white">No active interfaces</h4>
        <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
          Configure VPN interfaces in the Configuration tab
        </p>
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        <div
          v-for="iface in interfaces"
          :key="iface.name"
          class="group relative bg-gradient-to-br from-gray-50 to-gray-100 dark:from-gray-700/50 dark:to-gray-800/50 rounded-lg p-4 border border-gray-200 dark:border-gray-600 hover:border-secondary-300 dark:hover:border-secondary-600 transition-all duration-200"
        >
          <div class="flex items-start justify-between mb-3">
            <div class="flex items-center space-x-3">
              <div class="relative">
                <div class="w-10 h-10 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg flex items-center justify-center">
                  <GlobeAltIcon class="h-5 w-5 text-secondary-600 dark:text-secondary-400" />
                </div>
                <div class="absolute -top-1 -right-1 w-3 h-3 bg-success-500 rounded-full animate-pulse border-2 border-white dark:border-gray-800"></div>
              </div>
              <div>
                <h4 class="font-semibold text-gray-900 dark:text-white">{{ iface.name }}</h4>
                <span class="text-xs px-2 py-0.5 rounded-full bg-info-100 dark:bg-info-900/30 text-info-700 dark:text-info-300">
                  {{ iface.type || 'WireGuard' }}
                </span>
              </div>
            </div>
          </div>
          <div class="space-y-3">
            <div>
              <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Addresses</span>
              <div class="mt-1.5 space-y-1">
                <template v-if="Array.isArray(iface.address)">
                  <div v-for="(addr, idx) in iface.address" :key="idx"
                    class="text-xs font-mono text-gray-900 dark:text-white bg-gray-200 dark:bg-gray-700 px-2 py-1 rounded inline-block mr-1 mb-1">
                    {{ addr }}
                  </div>
                </template>
                <div v-else class="text-xs font-mono text-gray-900 dark:text-white bg-gray-200 dark:bg-gray-700 px-2 py-1 rounded inline-block">
                  {{ iface.address }}
                </div>
              </div>
            </div>
            <div class="grid grid-cols-2 gap-3 pt-2 border-t border-gray-200 dark:border-gray-600">
              <div>
                <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Port</span>
                <p class="text-sm font-semibold text-gray-900 dark:text-white mt-1">{{ iface.listen_port }}</p>
              </div>
              <div>
                <span class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">Peers</span>
                <p class="text-sm font-semibold text-gray-900 dark:text-white mt-1">{{ iface.peer_count || 0 }}</p>
              </div>
            </div>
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

// System metrics for display
const systemMetrics = ref({
  uptime_seconds: 0,
  load_avg_1m: 0,
  load_avg_5m: 0,
  load_avg_15m: 0,
  processes: 0,
  os_name: '',
  os_version: '',
  kernel_version: '',
  architecture: '',
  cpu_model: '',
  cpu_cores: 0,
  cpu_threads: 0,
  primary_interface: '',
  root_disk_usage_gb: 0,
  root_disk_total_gb: 0
})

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

const formatUptime = (seconds: number): string => {
  if (!seconds) return 'N/A'
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)

  if (days > 0) {
    return `${days}d ${hours}h ${minutes}m`
  } else if (hours > 0) {
    return `${hours}h ${minutes}m`
  } else {
    return `${minutes}m`
  }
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

      // Get latest values for system info display
      const latest = result.data[result.data.length - 1]
      systemMetrics.value = {
        uptime_seconds: latest.system_uptime_seconds || 0,
        load_avg_1m: latest.system_load_avg_1m || 0,
        load_avg_5m: latest.system_load_avg_5m || 0,
        load_avg_15m: latest.system_load_avg_15m || 0,
        processes: latest.system_processes || 0,
        os_name: latest.os_name || '',
        os_version: latest.os_version || '',
        kernel_version: latest.kernel_version || '',
        architecture: latest.architecture || '',
        cpu_model: latest.cpu_model || '',
        cpu_cores: latest.cpu_cores || 0,
        cpu_threads: latest.cpu_threads || 0,
        primary_interface: latest.primary_interface || '',
        root_disk_usage_gb: latest.root_disk_usage_gb || 0,
        root_disk_total_gb: latest.root_disk_total_gb || 0
      }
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
