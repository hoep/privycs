<template>
  <div class="bg-white/80 dark:bg-slate-800/90 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-slate-600/30 overflow-hidden">
    <!-- Connection Status Header -->
    <div class="flex items-center justify-between p-6 border-b border-gray-100 dark:border-slate-700/50 bg-gradient-to-r from-info-50 to-secondary-50 dark:from-slate-800 dark:to-slate-900">
      <div class="flex items-center space-x-3">
        <div class="flex items-center space-x-2">
          <div class="p-2 bg-gradient-to-br from-info-500 to-info-600 rounded-lg">
            <svg class="w-5 h-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z"></path>
            </svg>
          </div>
          <h3 class="text-xl font-semibold text-gray-900 dark:text-slate-100">Real-time System Metrics</h3>
        </div>
        <div :class="connectionStatusClass" class="flex items-center space-x-2 px-3 py-1 rounded-full">
          <div :class="statusIndicatorClass" class="w-2 h-2 rounded-full"></div>
          <span class="text-xs font-medium">{{ connectionStatusText }}</span>
        </div>
      </div>
      <div class="flex items-center space-x-3">
        <button
          v-if="!isConnected"
          @click="connect"
          class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-lg text-white bg-gradient-to-r from-info-600 to-info-700 hover:from-info-700 hover:to-info-800 transition-all duration-200"
        >
          Connect
        </button>
        <button
          v-else
          @click="disconnect"
          class="inline-flex items-center px-4 py-2 border border-gray-300 dark:border-slate-600 text-sm font-medium rounded-lg text-gray-700 dark:text-slate-300 bg-white dark:bg-slate-800 hover:bg-gray-50 dark:hover:bg-slate-700 transition-all duration-200"
        >
          Disconnect
        </button>
        <div v-if="lastUpdate" class="text-xs text-gray-500 dark:text-gray-400 bg-gray-100 dark:bg-gray-700 px-2 py-1 rounded min-w-[65px] text-center">
          {{ timeAgo(lastUpdate) }}
        </div>
      </div>
    </div>

    <!-- Metrics Content -->
    <div v-if="hasMetrics" class="p-6 space-y-8">

      <!-- Enhanced Key Metrics Grid -->
      <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-6">
        <!-- CPU & Memory Usage Combined -->
        <div class="group bg-gradient-to-br from-info-50 to-info-100 dark:from-slate-800/70 dark:to-slate-700/70 rounded-2xl shadow-lg border border-info-200/50 dark:border-slate-600/50 p-6 hover:shadow-xl hover:scale-105 transition-all duration-300">
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 bg-gradient-to-br from-info-500 to-info-600 rounded-xl shadow-lg">
                <CpuChipIcon class="w-6 h-6 text-white" />
              </div>
              <span class="text-lg font-semibold text-gray-900 dark:text-slate-100">CPU & Memory</span>
            </div>
          </div>
          <div>
            <!-- CPU & Memory Values Row -->
            <div class="grid grid-cols-2 gap-3 mb-3">
              <!-- CPU Value -->
              <div class="bg-white/60 dark:bg-slate-700/80 rounded-lg px-3 py-2">
                <div class="text-xs text-gray-600 dark:text-slate-400 font-medium mb-1">CPU</div>
                <div v-if="currentCpuValue > 0" class="flex items-end space-x-1">
                  <span :class="['text-2xl font-bold', getMetricColorClass('cpu', currentCpuValue) || 'text-gray-900 dark:text-slate-100']">
                    {{ currentCpuValue.toFixed(1) }}
                  </span>
                  <span class="text-sm text-gray-500 dark:text-slate-400 mb-0.5">%</span>
                </div>
                <div v-else class="flex items-center justify-center h-8">
                  <div class="w-4 h-4 border-2 border-info-500 border-t-transparent rounded-full animate-spin"></div>
                </div>
              </div>
              <!-- Memory Value -->
              <div class="bg-white/60 dark:bg-slate-700/80 rounded-lg px-3 py-2">
                <div class="text-xs text-gray-600 dark:text-slate-400 font-medium mb-1">Memory</div>
                <div v-if="currentMemoryValue > 0" class="flex items-end space-x-1">
                  <span :class="['text-2xl font-bold', getMetricColorClass('memory', currentMemoryValue) || 'text-gray-900 dark:text-slate-100']">
                    {{ currentMemoryValue.toFixed(1) }}
                  </span>
                  <span class="text-sm text-gray-500 dark:text-slate-400 mb-0.5">%</span>
                </div>
                <div v-else class="flex items-center justify-center h-8">
                  <div class="w-4 h-4 border-2 border-success-500 border-t-transparent rounded-full animate-spin"></div>
                </div>
              </div>
            </div>
            <!-- Combined CPU & Memory Chart -->
            <div class="mt-2">
              <DualMetricChart
                v-if="cpuHistory.length > 0 && memoryHistory.length > 0"
                :throughput-data="cpuHistory"
                :latency-data="memoryHistory"
                :throughput-original="cpuHistory.map(v => v.toFixed(1) + '%')"
                height="100px"
                background-color="rgba(255, 255, 255, 0.6)"
                background-color-dark="rgba(51, 65, 85, 0.8)"
                throughput-unit="%"
                latency-unit="%"
                throughput-label="CPU"
                latency-label="Memory"
              />
              <div v-else class="flex items-center justify-center h-[100px] bg-white/60 dark:bg-slate-700/80 rounded-lg">
                <span class="text-sm text-gray-500 dark:text-slate-400">Waiting for data...</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Harddisk Usage -->
        <div class="group bg-gradient-to-br from-success-50 to-success-100 dark:from-slate-800/70 dark:to-slate-700/70 rounded-2xl shadow-lg border border-success-200/50 dark:border-slate-600/50 p-6 hover:shadow-xl hover:scale-105 transition-all duration-300">
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 bg-gradient-to-br from-success-500 to-success-600 rounded-xl shadow-lg">
                <ServerIcon class="w-6 h-6 text-white" />
              </div>
              <span class="text-lg font-semibold text-gray-900 dark:text-slate-100">Harddisk Usage</span>
            </div>
          </div>
          <div>
            <div class="mt-2">
              <v-chart
                v-if="currentDiskValue > 0"
                :option="diskGaugeOption"
                :theme="currentTheme"
                :autoresize="true"
                style="height: 150px;"
                class="bg-white/60 dark:bg-slate-700/80 rounded-t-lg"
              />
              <div v-else class="flex items-center justify-center h-[150px] bg-white/60 dark:bg-slate-700/80 rounded-t-lg">
                <div class="w-8 h-8 border-2 border-success-500 border-t-transparent rounded-full animate-spin"></div>
              </div>
              <!-- Used/Total Display -->
              <div class="bg-white/60 dark:bg-slate-700/80 rounded-b-lg px-3 py-2 text-center border-t border-gray-200/50 dark:border-slate-600/50">
                <div class="flex items-center justify-center space-x-2">
                  <ServerIcon class="w-4 h-4 text-success-500" />
                  <span class="text-sm font-semibold text-gray-700 dark:text-slate-200">{{ diskUsedFormatted }} / {{ diskTotalFormatted }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Network Activity -->
        <div class="group bg-gradient-to-br from-secondary-50 to-secondary-100 dark:from-slate-800/70 dark:to-slate-700/70 rounded-2xl shadow-lg border border-secondary-200/50 dark:border-slate-600/50 p-6 hover:shadow-xl hover:scale-105 transition-all duration-300">
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 bg-gradient-to-br from-secondary-500 to-secondary-600 rounded-xl shadow-lg">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <span class="text-lg font-semibold text-gray-900 dark:text-slate-100">Network</span>
            </div>
            <!-- Network Trend Badge -->
            <div v-if="networkTrendBadge"
              :class="[
                'flex items-center space-x-1 px-2 py-1 rounded-full text-xs font-medium',
                networkTrendBadge.type === 'increase' ? 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200' : 'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200'
              ]"
            >
              <ArrowUpIcon v-if="networkTrendBadge.type === 'increase'" class="h-3 w-3" />
              <ArrowDownIcon v-else class="h-3 w-3" />
              <span>{{ networkTrendBadge.text }}</span>
            </div>
          </div>
          <div>
            <div class="mb-3">
              <div class="text-sm text-gray-600 dark:text-gray-400 font-medium mb-1">Total Traffic</div>
              <div class="text-2xl font-bold text-gray-900 dark:text-white">{{ performanceMetrics?.network?.totalTraffic || '0 B' }}</div>
            </div>
            <div class="grid grid-cols-2 gap-2">
              <div class="bg-white/60 dark:bg-slate-700/80 rounded-lg px-3 py-3">
                <div class="flex items-center justify-center space-x-1 mb-1">
                  <ArrowDownIcon class="w-3 h-3 text-info-500" />
                  <span class="text-xs text-gray-600 dark:text-slate-400 font-medium">RX</span>
                </div>
                <div class="text-center text-sm font-bold text-gray-900 dark:text-slate-100">{{ networkRxValue }}</div>
              </div>
              <div class="bg-white/60 dark:bg-slate-700/80 rounded-lg px-3 py-3">
                <div class="flex items-center justify-center space-x-1 mb-1">
                  <ArrowUpIcon class="w-3 h-3 text-success-500" />
                  <span class="text-xs text-gray-600 dark:text-slate-400 font-medium">TX</span>
                </div>
                <div class="text-center text-sm font-bold text-gray-900 dark:text-slate-100">{{ networkTxValue }}</div>
              </div>
            </div>
            <div class="mt-2">
              <div class="flex justify-between items-center bg-white/60 dark:bg-slate-700/80 rounded-lg px-3 py-2">
                <span class="text-xs text-gray-600 dark:text-slate-400 font-medium">Connections</span>
                <span class="text-sm font-bold text-gray-900 dark:text-slate-100">{{ performanceMetrics?.network?.connections || 0 }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- VPN Status -->
        <div class="group bg-gradient-to-br from-secondary-50 to-secondary-100 dark:from-slate-800/70 dark:to-slate-700/70 rounded-2xl shadow-lg border border-secondary-200/50 dark:border-slate-600/50 p-6 hover:shadow-xl hover:scale-105 transition-all duration-300">
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 bg-gradient-to-br from-secondary-500 to-secondary-600 rounded-xl shadow-lg">
                <ShieldCheckIcon class="w-6 h-6 text-white" />
              </div>
              <span class="text-lg font-semibold text-gray-900 dark:text-slate-100">VPN Status</span>
            </div>
            <div v-if="agentSummary?.connected_peers > 0" class="text-xs px-3 py-1 rounded-full font-semibold bg-success-100 text-success-800 dark:bg-success-800/80 dark:text-success-200">
              ACTIVE
            </div>
            <div v-else class="text-xs px-3 py-1 rounded-full font-semibold bg-warning-100 text-warning-800 dark:bg-warning-800/80 dark:text-warning-200">
              READY
            </div>
          </div>
          <div>
            <div class="grid grid-cols-2 gap-3">
              <div class="bg-white/60 dark:bg-slate-700/80 rounded-lg px-3 py-2">
                <div class="text-xs text-gray-600 dark:text-slate-400 font-medium">Connections</div>
                <div :class="['text-lg font-bold', getMetricColorClass('vpn_connections', agentSummary?.connected_peers || 0) || 'text-gray-900 dark:text-slate-100']">{{ agentSummary?.connected_peers || 0 }}/{{ agentSummary?.total_peers || 0 }}</div>
              </div>
              <div class="bg-white/60 dark:bg-slate-700/80 rounded-lg px-3 py-2">
                <div class="text-xs text-gray-600 dark:text-slate-400 font-medium">Packet Loss</div>
                <div :class="['text-lg font-bold', getMetricColorClass('packet_loss', vpnAggregated?.avg_packet_loss || 0) || 'text-gray-900 dark:text-slate-100']">{{ vpnAggregated?.formatted?.packet_loss || '0.0%' }}</div>
              </div>
              <div class="bg-white/60 dark:bg-slate-700/80 rounded-lg px-3 py-2 relative">
                <div class="text-xs text-gray-600 dark:text-slate-400 font-medium">Throughput</div>
                <div class="text-sm font-bold text-gray-900 dark:text-slate-100">{{ vpnAggregated?.formatted?.total_throughput || '0 B/s' }}</div>
                <div v-if="vpnThroughputTrend"
                  :class="[
                    'absolute top-1 right-1',
                    vpnThroughputTrend.direction === 'up' ? 'text-success-600 dark:text-success-400' : 'text-error-600 dark:text-error-400'
                  ]">
                  <ArrowUpIcon v-if="vpnThroughputTrend.direction === 'up'" class="h-4 w-4" />
                  <ArrowDownIcon v-else class="h-4 w-4" />
                </div>
              </div>
              <div class="bg-white/60 dark:bg-slate-700/80 rounded-lg px-3 py-2 relative">
                <div class="text-xs text-gray-600 dark:text-slate-400 font-medium">Latency</div>
                <div :class="['text-sm font-bold', getMetricColorClass('latency', vpnAggregated?.average_latency || 0) || 'text-gray-900 dark:text-slate-100']">{{ vpnAggregated?.formatted?.average_latency || '0.0ms' }}</div>
                <div v-if="vpnLatencyTrend"
                  :class="[
                    'absolute top-1 right-1',
                    vpnLatencyTrend.direction === 'down' ? 'text-success-600 dark:text-success-400' : 'text-error-600 dark:text-error-400'
                  ]">
                  <ArrowDownIcon v-if="vpnLatencyTrend.direction === 'down'" class="h-4 w-4" />
                  <ArrowUpIcon v-else class="h-4 w-4" />
                </div>
              </div>
            </div>
            <div class="mt-3 bg-white/60 dark:bg-slate-700/80 rounded-lg p-2">
              <DualMetricChart
                :throughput-data="vpnThroughputHistory"
                :latency-data="vpnLatencyHistory"
                :throughput-original="vpnThroughputOriginalValues"
                height="60px"
                background-color="transparent"
                background-color-dark="transparent"
                :throughput-unit="vpnThroughputUnit"
                :latency-unit="vpnLatencyUnit"
              />
            </div>
          </div>
        </div>

      </div>

      <!-- Network Interfaces - Only show if available -->
      <div v-if="metrics?.system?.network?.interfaces?.length > 0" class="bg-white/50 dark:bg-gray-800/50 rounded-2xl p-6 border border-gray-200/50 dark:border-gray-700/30">
        <h4 class="text-lg font-semibold text-gray-900 dark:text-white mb-4 flex items-center space-x-2">
          <GlobeAltIcon class="w-5 h-5 text-info-600" />
          <span>Network Interfaces</span>
        </h4>
        <div class="space-y-3">
          <div
            v-for="networkInterface in metrics.system.network.interfaces"
            :key="networkInterface.name"
            class="flex items-center justify-between p-4 bg-white/80 dark:bg-gray-800/80 rounded-xl border border-gray-200/50 dark:border-gray-700/30 hover:shadow-md transition-all duration-200"
          >
            <div class="flex items-center space-x-3">
              <div
                :class="[
                  'w-3 h-3 rounded-full shadow-md',
                  networkInterface.status === 'up'
                    ? 'bg-success-500 animate-pulse shadow-success-500/50'
                    : 'bg-error-500 shadow-error-500/50'
                ]"
              ></div>
              <div>
                <div class="text-sm font-semibold text-gray-900 dark:text-white">{{ networkInterface.name }}</div>
                <div class="text-xs text-gray-500 dark:text-gray-400">
                  {{ formatBytes(networkInterface.speed_mbps * 1024 * 1024) }}/s capacity
                </div>
              </div>
            </div>
            <div class="text-right">
              <div class="text-xs text-gray-500 dark:text-gray-400 font-medium">RX / TX</div>
              <div class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ formatBytes(networkInterface.rx_bytes) }} / {{ formatBytes(networkInterface.tx_bytes) }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- VPN Interfaces - Only show if available -->
      <div v-if="metrics?.system?.vpn?.interfaces?.length > 0" class="bg-gradient-to-br from-secondary-50 to-secondary-50 dark:from-secondary-900/30 dark:to-secondary-900/30 rounded-2xl p-6 border border-secondary-200/50 dark:border-secondary-700/30">
        <h4 class="text-lg font-semibold text-gray-900 dark:text-white mb-4 flex items-center space-x-2">
          <ShieldCheckIcon class="w-5 h-5 text-secondary-600" />
          <span>VPN Interfaces</span>
        </h4>
        <div class="space-y-3">
          <div
            v-for="vpnInterface in metrics.system.vpn.interfaces"
            :key="vpnInterface.name"
            class="flex items-center justify-between p-4 bg-white/80 dark:bg-gray-800/80 rounded-xl border border-secondary-200/50 dark:border-secondary-700/30 hover:shadow-md transition-all duration-200"
          >
            <div class="flex items-center space-x-3">
              <ShieldCheckIcon class="w-5 h-5 text-secondary-500" />
              <div>
                <div class="text-sm font-semibold text-gray-900 dark:text-white">{{ vpnInterface.name }}</div>
                <div class="text-xs text-gray-500 dark:text-gray-400">
                  {{ vpnInterface.peers_count }} peers connected
                </div>
              </div>
            </div>
            <div class="text-right">
              <div class="text-xs text-gray-500 dark:text-gray-400 font-medium">Traffic</div>
              <div class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ formatBytes(vpnInterface.total_rx) }} / {{ formatBytes(vpnInterface.total_tx) }}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-else class="p-12 text-center">
      <div class="animate-spin rounded-full h-12 w-12 border-4 border-info-500 border-t-transparent mx-auto mb-4"></div>
      <p class="text-gray-500 dark:text-gray-400 font-medium">
        {{ isConnecting ? 'Connecting to metrics stream...' : 'No metrics data available' }}
      </p>
      <p class="text-sm text-gray-400 dark:text-gray-500 mt-2">
        Ensure the agent is running and WebSocket connection is active
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch, onMounted, onUnmounted } from 'vue'
import {
  CpuChipIcon,
  ServerIcon,
  GlobeAltIcon,
  ShieldCheckIcon,
  ExclamationTriangleIcon,
  CheckCircleIcon,
  XCircleIcon,
  ClockIcon,
  ArrowUpIcon,
  ArrowDownIcon
} from '@heroicons/vue/24/outline'
import VChart from 'vue-echarts'
import { use } from 'echarts/core'
import { GaugeChart } from 'echarts/charts'
import { CanvasRenderer } from 'echarts/renderers'

import { useRealtimeMetrics } from '@/composables/useRealtimeMetrics'
import { useAgentMetrics } from '@/composables/useAgentMetrics'
import { useToast } from '@/composables/useToast'
import MetricTrendChart from '@/components/charts/MetricTrendChart.vue'
import DualMetricChart from '@/components/charts/DualMetricChart.vue'
import {
  fetchServerMetricsHistory,
  fetchVPNMetricsHistory
} from '@/services/metricsHistoryApi'
import { useChartTheme } from '@/composables/useChartTheme'

// Register ECharts components
use([GaugeChart, CanvasRenderer])

// Use chart theme for consistent theming
const { currentTheme, themeColors } = useChartTheme()

// Composables
const { showToast } = useToast()
const {
  metrics,
  currentMetrics,
  performanceMetrics,
  systemHealth,
  isConnected,
  isConnecting,
  connectionError,
  lastUpdate,
  connect,
  disconnect,
  getMetricColorClass
} = useRealtimeMetrics()

// Database-based agent metrics (for VPN Status card)
const {
  summary: agentSummary,
  aggregatedVpn: vpnAggregated,
  status: agentStatus,
  isLoading: agentLoading,
  hasData: hasAgentData
} = useAgentMetrics({
  refreshInterval: 5000, // 5 seconds
  autoRefresh: true
})

// History data for trend charts
const cpuHistory = ref<number[]>([])
const memoryHistory = ref<number[]>([])
const diskHistory = ref<number[]>([])
const throughputHistory = ref<number[]>([])
const latencyHistory = ref<number[]>([])
const throughputOriginalValues = ref<string[]>([]) // Store original strings for display
const currentThroughputUnit = ref('B/s')
const currentLatencyUnit = ref('ms')

// VPN-specific history data for database-based metrics
const vpnThroughputHistory = ref<number[]>([])
const vpnLatencyHistory = ref<number[]>([])
const vpnThroughputOriginalValues = ref<string[]>([])
const vpnThroughputUnit = ref('B/s')
const vpnLatencyUnit = ref('ms')

// Previous values for trend calculation (before update)
const previousVpnThroughput = ref<number | null>(null)
const previousVpnLatency = ref<number | null>(null)

const maxHistoryPoints = 60 // 60 data points (5 minutes at 5-second intervals)

// Update history arrays when new metrics arrive
watch(performanceMetrics, (newMetrics) => {
  if (newMetrics?.cpu?.current !== undefined) {
    addToHistory(cpuHistory, newMetrics.cpu.current)
  }
  if (newMetrics?.memory?.current !== undefined) {
    addToHistory(memoryHistory, newMetrics.memory.current)
  }
  if (newMetrics?.disk?.current !== undefined) {
    addToHistory(diskHistory, newMetrics.disk.current)
  }
  if (newMetrics?.vpn?.throughput !== undefined) {
    // Parse throughput with unit and convert to bytes/second for consistent charting
    const throughputStr = newMetrics.vpn.throughput.toString()

    // Store original string for display
    throughputOriginalValues.value.push(throughputStr)

    // Ensure we never exceed maxHistoryPoints
    while (throughputOriginalValues.value.length > maxHistoryPoints) {
      throughputOriginalValues.value.shift() // Remove first (oldest) element
    }

    // More flexible regex to handle various formats: "7 MB/s", "400KB/s", "321 B/s"
    const throughputMatch = throughputStr.match(/([\d.]+)\s*([KMGT]?B)(\/s)?/i)
    if (throughputMatch) {
      const value = parseFloat(throughputMatch[1]) || 0
      const unit = throughputMatch[2] // e.g., "B", "KB", "MB", "GB"

      // Convert all values to bytes/second for consistent chart scaling
      let bytesPerSecond = value

      // Check unit (case insensitive) and convert to bytes
      const unitUpper = unit.toUpperCase()
      if (unitUpper === 'KB') {
        bytesPerSecond = value * 1024
      } else if (unitUpper === 'MB') {
        bytesPerSecond = value * 1024 * 1024
      } else if (unitUpper === 'GB') {
        bytesPerSecond = value * 1024 * 1024 * 1024
      } else if (unitUpper === 'TB') {
        bytesPerSecond = value * 1024 * 1024 * 1024 * 1024
      }
      // If unit is just 'B', value is already in bytes

      // Store in bytes/second for chart
      addToHistory(throughputHistory, bytesPerSecond)
      currentThroughputUnit.value = 'B/s' // Chart always uses bytes/second internally
    }
  }
  if (newMetrics?.vpn?.latency !== undefined) {
    // Parse latency with unit (e.g., "45.2 ms" -> {value: 45.2, unit: "ms"})
    const latencyStr = newMetrics.vpn.latency.toString()
    const latencyMatch = latencyStr.match(/([\d.]+)\s*([A-Za-z]+)/)
    if (latencyMatch) {
      const latencyValue = parseFloat(latencyMatch[1]) || 0
      currentLatencyUnit.value = latencyMatch[2]
      addToHistory(latencyHistory, latencyValue)
    } else {
      // FALLBACK: If no regex match, try to parse directly
      const directValue = parseFloat(latencyStr.replace(/[^\d.]/g, '')) || 0
      if (directValue > 0) {
        currentLatencyUnit.value = 'ms'
        addToHistory(latencyHistory, directValue)
      }
    }
  }
}, { deep: true })

// Watch for VPN metrics updates from database-based API
watch(vpnAggregated, (newVpnData) => {
  if (newVpnData?.total_bandwidth_mbps !== undefined) {
    // Store previous value BEFORE updating
    if (vpnThroughputHistory.value.length > 0) {
      previousVpnThroughput.value = vpnThroughputHistory.value[vpnThroughputHistory.value.length - 1]
    }

    // Convert Mbps (Megabits per second) to bytes/second for consistent charting
    // Mbps * 1,000,000 = bits/second, then / 8 = bytes/second
    const bytesPerSecond = newVpnData.total_bandwidth_mbps * 1000000 / 8

    // Store original throughput string for display
    const throughputStr = newVpnData.formatted?.total_throughput || `${(bytesPerSecond / 1024).toFixed(1)} KB/s`
    vpnThroughputOriginalValues.value.push(throughputStr)

    // Ensure we never exceed maxHistoryPoints
    while (vpnThroughputOriginalValues.value.length > maxHistoryPoints) {
      vpnThroughputOriginalValues.value.shift()
    }

    // Update unit for display
    if (bytesPerSecond >= 1024 * 1024) {
      vpnThroughputUnit.value = 'MB/s'
    } else if (bytesPerSecond >= 1024) {
      vpnThroughputUnit.value = 'KB/s'
    } else {
      vpnThroughputUnit.value = 'B/s'
    }

    addToHistory(vpnThroughputHistory, bytesPerSecond)
  }

  if (newVpnData?.average_latency !== undefined) {
    // Store previous value BEFORE updating
    if (vpnLatencyHistory.value.length > 0) {
      previousVpnLatency.value = vpnLatencyHistory.value[vpnLatencyHistory.value.length - 1]
    }

    vpnLatencyUnit.value = 'ms'
    addToHistory(vpnLatencyHistory, newVpnData.average_latency)
  }
}, { deep: true })

// Helper function to add data points to history
function addToHistory(historyRef: any, value: number) {
  // Skip 0 values to avoid showing empty/loading states in charts
  if (value === 0 || value === null || value === undefined) {
    return
  }

  const history = historyRef.value

  // Add new point
  history.push(value)

  // Ensure we never exceed maxHistoryPoints by removing from the beginning
  while (history.length > maxHistoryPoints) {
    history.shift() // Remove first (oldest) element
  }
}

// Format latency with one decimal place and ms suffix
const formatLatency = (latency) => {
  if (latency === null || latency === undefined) return '0.0 ms'
  const num = parseFloat(latency)
  if (isNaN(num)) return '0.0 ms'
  return `${num.toFixed(1)} ms`
}


// Load historical metrics data for seamless chart initialization
const isHistoricalDataLoaded = ref(false)

async function loadHistoricalData() {
  try {
    // Fetch historical server metrics (CPU, Memory, Disk)
    const serverHistory = await fetchServerMetricsHistory(30)
    if (serverHistory.data && serverHistory.data.length > 0) {
      // Initialize CPU, Memory, and Disk history arrays (filter out 0 values)
      serverHistory.data.forEach(point => {
        if (point.cpu_usage_percent !== undefined && point.cpu_usage_percent > 0) {
          cpuHistory.value.push(point.cpu_usage_percent)
        }
        if (point.memory_usage_percent !== undefined && point.memory_usage_percent > 0) {
          memoryHistory.value.push(point.memory_usage_percent)
        }
        if (point.disk_usage_percent !== undefined && point.disk_usage_percent > 0) {
          diskHistory.value.push(point.disk_usage_percent)
        }
      })
    }

    // Fetch historical VPN metrics (Latency, Bandwidth)
    const vpnHistory = await fetchVPNMetricsHistory(30)
    if (vpnHistory.data && vpnHistory.data.length > 0) {
      // Initialize VPN Latency and Throughput history arrays
      vpnHistory.data.forEach(point => {
        if (point.vpn_latency_ms !== undefined) {
          vpnLatencyHistory.value.push(point.vpn_latency_ms)
        }
        if (point.vpn_throughput_mb_per_sec !== undefined) {
          // Convert Mbps to bytes/second for consistency
          const bytesPerSecond = point.vpn_throughput_mb_per_sec * 1024 * 1024
          vpnThroughputHistory.value.push(bytesPerSecond)

          // Also add to throughputHistory for backward compatibility
          throughputHistory.value.push(bytesPerSecond)
        }
      })

      // Initialize previous values for trend calculation from historical data
      if (vpnLatencyHistory.value.length > 0) {
        previousVpnLatency.value = vpnLatencyHistory.value[vpnLatencyHistory.value.length - 1]
      }
      if (vpnThroughputHistory.value.length > 0) {
        previousVpnThroughput.value = vpnThroughputHistory.value[vpnThroughputHistory.value.length - 1]
      }
    }

    isHistoricalDataLoaded.value = true
  } catch (error) {
    console.error('[MetricsPanel] Failed to load historical data:', error)
    // Continue without historical data - live updates will still work
    isHistoricalDataLoaded.value = true
  }
}

// Auto-connect on mount with historical data loading
onMounted(async () => {
  // Load historical data (WebSocket managed globally by App.vue)
  await loadHistoricalData()
})

// Connection status styling
const connectionStatusClass = computed(() => {
  if (isConnected.value) return 'bg-success-100 text-success-800 dark:bg-success-800/80 dark:text-success-200'
  if (isConnecting.value) return 'bg-warning-100 text-warning-800 dark:bg-warning-800/80 dark:text-warning-200'
  if (connectionError.value) return 'bg-error-100 text-error-800 dark:bg-error-800/80 dark:text-error-200'
  return 'bg-gray-100 text-gray-800 dark:bg-slate-700 dark:text-slate-300'
})

const statusIndicatorClass = computed(() => {
  if (isConnected.value) return 'bg-success-500 animate-pulse'
  if (isConnecting.value) return 'bg-warning-500 animate-spin'
  if (connectionError.value) return 'bg-error-500'
  return 'bg-gray-400'
})

const connectionStatusText = computed(() => {
  if (isConnected.value) return 'Connected'
  if (isConnecting.value) return 'Connecting...'
  if (connectionError.value) return 'Connection Error'
  return 'Disconnected'
})

// Health score styling
const healthScoreColor = computed(() => {
  const score = systemHealth.value?.score || 0
  if (score >= 80) return 'text-success-600 dark:text-success-400'
  if (score >= 60) return 'text-warning-600 dark:text-warning-400'
  return 'text-error-600 dark:text-error-400'
})

const healthStatusBadgeClass = computed(() => {
  const status = systemHealth.value?.status || 'unknown'
  if (status === 'excellent') return 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200'
  if (status === 'good') return 'bg-info-100 text-info-800 dark:bg-info-900 dark:text-info-200'
  if (status === 'warning') return 'bg-warning-100 text-warning-800 dark:bg-warning-900 dark:text-warning-200'
  return 'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200'
})

const healthIcon = computed(() => {
  const status = systemHealth.value?.status || 'unknown'
  if (status === 'excellent' || status === 'good') return CheckCircleIcon
  if (status === 'warning') return ExclamationTriangleIcon
  return XCircleIcon
})

// Helper function to calculate separate RX/TX rates
function calculateRxTxRates(network) {
  if (!network) {
    return { rxRate: '0 B/s', txRate: '0 B/s' }
  }

  const currentTime = Date.now()
  const currentRxBytes = network.total_rx_bytes || 0
  const currentTxBytes = network.total_tx_bytes || 0

  // Initialize or get previous measurement for RX/TX
  if (!window.rxTxPrevMeasurement) {
    window.rxTxPrevMeasurement = {
      rxBytes: currentRxBytes,
      txBytes: currentTxBytes,
      timestamp: currentTime
    }
    return { rxRate: '0 B/s', txRate: '0 B/s' }
  }

  // Calculate deltas
  const rxDelta = currentRxBytes - window.rxTxPrevMeasurement.rxBytes
  const txDelta = currentTxBytes - window.rxTxPrevMeasurement.txBytes
  const timeDelta = (currentTime - window.rxTxPrevMeasurement.timestamp) / 1000 // seconds

  // Update previous measurement
  window.rxTxPrevMeasurement = {
    rxBytes: currentRxBytes,
    txBytes: currentTxBytes,
    timestamp: currentTime
  }

  // Calculate rates (avoid division by zero)
  if (timeDelta <= 0.1) { // Require at least 100ms
    return { rxRate: '0 B/s', txRate: '0 B/s' }
  }

  const rxBytesPerSecond = Math.max(0, rxDelta / timeDelta)
  const txBytesPerSecond = Math.max(0, txDelta / timeDelta)

  // Format as readable rates
  const rxRate = formatBytes(rxBytesPerSecond) + '/s'
  const txRate = formatBytes(txBytesPerSecond) + '/s'

  return { rxRate, txRate }
}

// Network trend badge - trend of RX+TX rates (speeds)
const networkTrendBadge = computed(() => {
  if (!networkRates.value) return null

  // Get current combined rate from the already calculated RX+TX rates
  const rxRateText = networkRates.value.rxRate || '0 B/s'
  const txRateText = networkRates.value.txRate || '0 B/s'

  // Convert rate text back to bytes per second for calculation
  const rxBytesPerSecond = parseRateToBytes(rxRateText)
  const txBytesPerSecond = parseRateToBytes(txRateText)
  const currentCombinedRate = rxBytesPerSecond + txBytesPerSecond

  // Initialize rate tracking
  if (!window.networkRateComparison) {
    window.networkRateComparison = {
      previousRate: currentCombinedRate
    }
    return {
      type: 'increase',
      text: '+0.0%'
    }
  }

  const tracker = window.networkRateComparison

  // Calculate rate change percentage
  let percentChange = 0
  if (tracker.previousRate > 0) {
    percentChange = ((currentCombinedRate - tracker.previousRate) / tracker.previousRate) * 100
  }

  // Always show badge with current rate change
  const badge = {
    type: currentCombinedRate >= tracker.previousRate ? 'increase' : 'decrease',
    text: `${currentCombinedRate >= tracker.previousRate ? '+' : ''}${percentChange.toFixed(1)}%`
  }

  // Update previous rate for next comparison
  tracker.previousRate = currentCombinedRate

  return badge
})

// Helper function to convert rate string back to bytes per second
function parseRateToBytes(rateText) {
  if (!rateText || rateText === '0 B/s') return 0

  const match = rateText.match(/([0-9.]+)\s*([KMGT]?B)\/s/)
  if (!match) return 0

  const value = parseFloat(match[1])
  const unit = match[2]

  switch (unit) {
    case 'TB': return value * 1024 * 1024 * 1024 * 1024
    case 'GB': return value * 1024 * 1024 * 1024
    case 'MB': return value * 1024 * 1024
    case 'KB': return value * 1024
    case 'B':
    default: return value
  }
}

// Network RX/TX rates - computed once and shared to avoid double calculation
const networkRates = computed(() => {
  if (!currentMetrics.value?.network) {
    return { rxRate: '0 B/s', txRate: '0 B/s' }
  }

  return calculateRxTxRates(currentMetrics.value.network)
})

// Network RX value - computed with real RX rate calculation
const networkRxValue = computed(() => {
  return networkRates.value.rxRate
})

// Network TX value - computed with real TX rate calculation
const networkTxValue = computed(() => {
  return networkRates.value.txRate
})

// Current metric values - use live data if available, otherwise use last historical value
const currentCpuValue = computed(() => {
  return performanceMetrics.value?.cpu?.current ??
    (cpuHistory.value.length > 0 ? cpuHistory.value[cpuHistory.value.length - 1] : 0)
})

const currentMemoryValue = computed(() => {
  const val = performanceMetrics.value?.memory?.current ??
    (memoryHistory.value.length > 0 ? memoryHistory.value[memoryHistory.value.length - 1] : 0)

  // DEBUG: Log memory value in RealtimeMetricsPanel
  if (val > 1000) {
    console.error('[BUG] RealtimeMetricsPanel - currentMemoryValue overflow:', {
      memory_value: val,
      performanceMetrics: performanceMetrics.value,
      memory_current: performanceMetrics.value?.memory?.current,
      memoryHistory_last: memoryHistory.value.length > 0 ? memoryHistory.value[memoryHistory.value.length - 1] : null,
      memoryHistory_length: memoryHistory.value.length
    })
  }

  return val
})

const currentDiskValue = computed(() => {
  return performanceMetrics.value?.disk?.current ??
    (diskHistory.value.length > 0 ? diskHistory.value[diskHistory.value.length - 1] : 0)
})

// Disk used/total formatted values - calculate used from total * percentage
const diskUsedFormatted = computed(() => {
  const totalBytes = currentMetrics.value?.disk?.total_bytes || 0
  const usagePercent = currentDiskValue.value || 0
  const usedBytes = Math.round(totalBytes * usagePercent / 100)
  return formatBytes(usedBytes)
})

const diskTotalFormatted = computed(() => {
  const totalBytes = currentMetrics.value?.disk?.total_bytes || 0
  return formatBytes(totalBytes)
})

// Disk Gauge Chart Option with full theme color palette
const diskGaugeOption = computed(() => {
  const value = currentDiskValue.value / 100 // Convert to 0-1 range
  const colors = themeColors.value

  return {
    series: [
      {
        type: 'gauge',
        startAngle: 180,
        endAngle: 0,
        center: ['50%', '75%'],
        radius: '100%',
        min: 0,
        max: 1,
        splitNumber: 4,
        axisLine: {
          lineStyle: {
            width: 14,
            color: [
              [0.60, colors[0]], // Theme color 1 (0-60% - good)
              [0.80, colors[2]], // Theme color 3 (60-80% - moderate)
              [0.90, colors[3]], // Theme color 4 (80-90% - high)
              [1, colors[4] || colors[5] || colors[3]] // Theme color 5/6 (90-100% - critical)
            ]
          }
        },
        pointer: {
          icon: 'path://M12.8,0.7l12,40.1H0.7L12.8,0.7z',
          length: '12%',
          width: 18,
          offsetCenter: [0, '-60%'],
          itemStyle: {
            color: 'auto'
          }
        },
        axisTick: {
          show: false
        },
        splitLine: {
          show: false
        },
        axisLabel: {
          show: false
        },
        title: {
          show: false
        },
        detail: {
          fontSize: 32,
          offsetCenter: [0, '-15%'],
          valueAnimation: true,
          formatter: function (value) {
            return Math.round(value * 100) + '%'
          },
          color: 'inherit',
          fontWeight: 700
        },
        data: [
          {
            value: value,
            name: ''
          }
        ]
      }
    ]
  }
})

const currentVpnLatency = computed(() => {
  return vpnLatencyHistory.value.length > 0 ?
    vpnLatencyHistory.value[vpnLatencyHistory.value.length - 1] : 0
})

const currentVpnThroughput = computed(() => {
  return vpnThroughputHistory.value.length > 0 ?
    vpnThroughputHistory.value[vpnThroughputHistory.value.length - 1] : 0
})

// VPN Throughput Trend - compare current with stored previous value
const vpnThroughputTrend = computed(() => {
  if (previousVpnThroughput.value === null || vpnThroughputHistory.value.length === 0) return null

  const current = vpnThroughputHistory.value[vpnThroughputHistory.value.length - 1]
  const previous = previousVpnThroughput.value

  // Avoid division by zero
  if (previous === 0) return null

  return {
    direction: current > previous ? 'up' : 'down'
  }
})

// VPN Latency Trend - compare current with stored previous value (lower is better)
const vpnLatencyTrend = computed(() => {
  if (previousVpnLatency.value === null || vpnLatencyHistory.value.length === 0) return null

  const current = vpnLatencyHistory.value[vpnLatencyHistory.value.length - 1]
  const previous = previousVpnLatency.value

  // Avoid division by zero
  if (previous === 0) return null

  return {
    direction: current < previous ? 'down' : 'up' // down is good for latency
  }
})

// Metrics availability - show metrics if we have historical data OR live data
const hasMetrics = computed(() => {
  // If historical data is loaded and we have any data points, show metrics
  if (isHistoricalDataLoaded.value && (
    cpuHistory.value.length > 0 ||
    memoryHistory.value.length > 0 ||
    diskHistory.value.length > 0 ||
    vpnLatencyHistory.value.length > 0
  )) {
    return true
  }

  // Otherwise, require live metrics from WebSocket
  return metrics.value && performanceMetrics.value && systemHealth.value
})

// Status badge helper
const getStatusBadge = (status: string) => {
  switch (status.toLowerCase()) {
    case 'excellent':
    case 'good':
      return 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200'
    case 'warning':
      return 'bg-warning-100 text-warning-800 dark:bg-warning-900 dark:text-warning-200'
    case 'critical':
      return 'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200'
    default:
      return 'bg-gray-100 text-gray-800 dark:bg-gray-800 dark:text-gray-200'
  }
}

// Time ago helper with reactive updates
const currentTime = ref(new Date())

// Update current time every second for live updates
onMounted(() => {
  const timer = setInterval(() => {
    currentTime.value = new Date()
  }, 1000)

  onUnmounted(() => {
    clearInterval(timer)
  })
})

const timeAgo = (date: Date) => {
  if (!date) return 'never'

  const now = currentTime.value
  const diffMs = now.getTime() - date.getTime()
  const diffSecs = Math.floor(diffMs / 1000)

  if (diffSecs < 0) return 'now'
  if (diffSecs < 60) return `${diffSecs}s ago`
  if (diffSecs < 3600) return `${Math.floor(diffSecs / 60)}m ago`
  return `${Math.floor(diffSecs / 3600)}h ago`
}

// Byte formatter
const formatBytes = (bytes: number) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

// Error monitoring
watch(connectionError, (error) => {
  if (error) {
    showToast(`WebSocket connection error: ${error}`, 'error')
  }
})

// Success notification on first connect
watch(isConnected, (connected) => {
  if (connected) {
    showToast('Real-time metrics connected', 'success')
  }
})
</script>

<style scoped>
/* Custom animations */
@keyframes shimmer {
  0% { background-position: -200px 0; }
  100% { background-position: calc(200px + 100%) 0; }
}

.shimmer {
  background: linear-gradient(90deg, transparent, rgba(255,255,255,0.4), transparent);
  background-size: 200px 100%;
  animation: shimmer 2s infinite;
}

/* Glassmorphism enhancements */
.backdrop-blur-sm {
  backdrop-filter: blur(12px);
}

/* Progress bar glow effects */
.progress-glow {
  box-shadow: 0 0 20px rgba(59, 130, 246, 0.3);
}
</style>
