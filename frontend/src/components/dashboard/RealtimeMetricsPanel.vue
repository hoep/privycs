<template>
  <div>
    <!-- Metrics Content -->
    <div v-if="hasMetrics" class="space-y-8">

      <!-- Enhanced Key Metrics Grid - styled like dashboard stat cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-6">
        <!-- System (CPU, Memory, Disk) -->
        <div class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all duration-300">
          <div class="p-6">
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 bg-primary-600 rounded-xl">
                <CpuChipIcon class="w-6 h-6 text-white" />
              </div>
              <span class="text-lg font-semibold text-text">System</span>
            </div>
          </div>
          <div>
            <!-- CPU, Memory & Disk Values Row -->
            <div class="grid grid-cols-3 gap-3 mb-3">
              <!-- CPU Value -->
              <div class="subcard rounded-lg px-3 py-2">
                <div class="text-xs text-text-secondary font-medium mb-1">CPU</div>
                <div v-if="currentCpuValue > 0" class="flex items-end space-x-1">
                  <span :class="['text-2xl font-bold', getMetricColorClass('cpu', currentCpuValue) || 'text-text']">
                    {{ currentCpuValue.toFixed(0) }}
                  </span>
                  <span class="text-sm text-text-secondary mb-0.5">%</span>
                </div>
                <div v-else class="flex items-center justify-center h-8">
                  <div class="w-4 h-4 border-2 border-primary-500 border-t-transparent rounded-full animate-spin"></div>
                </div>
              </div>
              <!-- Memory Value -->
              <div class="subcard rounded-lg px-3 py-2">
                <div class="text-xs text-text-secondary font-medium mb-1">Memory</div>
                <div v-if="currentMemoryValue > 0" class="flex items-end space-x-1">
                  <span :class="['text-2xl font-bold', getMetricColorClass('memory', currentMemoryValue) || 'text-text']">
                    {{ currentMemoryValue.toFixed(0) }}
                  </span>
                  <span class="text-sm text-text-secondary mb-0.5">%</span>
                </div>
                <div v-else class="flex items-center justify-center h-8">
                  <div class="w-4 h-4 border-2 border-success-500 border-t-transparent rounded-full animate-spin"></div>
                </div>
              </div>
              <!-- Disk Value -->
              <div class="subcard rounded-lg px-3 py-2">
                <div class="text-xs text-text-secondary font-medium mb-1">Disk</div>
                <div v-if="currentDiskValue > 0" class="flex items-end space-x-1">
                  <span :class="['text-2xl font-bold', getMetricColorClass('disk', currentDiskValue) || 'text-text']">
                    {{ currentDiskValue.toFixed(0) }}
                  </span>
                  <span class="text-sm text-text-secondary mb-0.5">%</span>
                </div>
                <div v-else class="flex items-center justify-center h-8">
                  <div class="w-4 h-4 border-2 border-warning-500 border-t-transparent rounded-full animate-spin"></div>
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
                background-color="transparent"
                background-color-dark="transparent"
                throughput-unit="%"
                latency-unit="%"
                throughput-label="CPU"
                latency-label="Memory"
              />
              <div v-else class="flex items-center justify-center h-[100px] subcard rounded-lg">
                <span class="text-sm text-text-secondary">Waiting for data...</span>
              </div>
            </div>
          </div>
          </div>
        </div>

        <!-- Updates -->
        <div class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all duration-300">
          <div class="p-6">
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div :class="['p-3 rounded-xl', hasPendingUpdates ? 'bg-warning-600' : 'bg-primary-600']">
                <ArrowPathIcon class="w-6 h-6 text-white" />
              </div>
              <span class="text-lg font-semibold text-text">Updates</span>
            </div>
            <button
              v-if="!updatesLoading"
              @click="fetchUpdatesSummary(true)"
              class="p-1.5 rounded-lg hover:bg-surface-hover transition-colors"
              title="Refresh"
            >
              <ArrowPathIcon class="w-4 h-4 text-text-secondary" />
            </button>
            <div v-else class="w-4 h-4 border-2 border-warning-500 border-t-transparent rounded-full animate-spin"></div>
          </div>
          <div>
            <!-- Updates Summary -->
            <div class="space-y-2 max-h-[200px] overflow-y-auto">
              <template v-if="updatesSummary">
                <!-- Per-system clickable rows -->
                <router-link
                  v-for="sys in updatesSummary.systems"
                  :key="sys.agent_id"
                  :to="getUpdateRoute(sys.agent_id)"
                  class="subcard rounded-lg px-3 py-2.5 block hover:bg-surface-hover transition-colors cursor-pointer"
                  :title="getUpdateTooltip(sys)"
                >
                  <div class="flex items-center justify-between">
                    <div class="flex items-center space-x-2 min-w-0">
                      <div :class="['w-2 h-2 rounded-full flex-shrink-0', sys.online ? 'bg-success-500' : 'bg-text-tertiary']"></div>
                      <span class="text-xs font-medium text-text truncate">{{ formatAgentName(sys) }}</span>
                    </div>
                    <div class="flex items-center space-x-1.5 flex-shrink-0">
                      <!-- Package updates count -->
                      <span
                        :class="['text-xs font-bold px-2 py-0.5 rounded-full',
                          sys.system_updates > 0
                            ? 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-400'
                            : 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-400']"
                      >
                        {{ sys.system_updates }}
                      </span>
                      <!-- Agent binary update dot -->
                      <div
                        v-if="sys.agent_update_available"
                        class="w-2.5 h-2.5 rounded-full bg-warning-500 animate-pulse"
                        :title="`Agent update: ${sys.agent_version} → ${sys.latest_agent_version}`"
                      ></div>
                      <!-- Security issue dot -->
                      <div
                        v-if="hasSecurityUpdates(sys)"
                        class="w-2.5 h-2.5 rounded-full bg-error-500"
                        :title="getSecurityTooltip(sys)"
                      ></div>
                    </div>
                  </div>
                </router-link>
                <!-- Totals row -->
                <div class="flex items-center justify-between pt-1 px-1">
                  <span class="text-xs text-text-tertiary">{{ updatesSummary.total_systems }} systems</span>
                  <div class="flex items-center space-x-2">
                    <span :class="['text-xs font-semibold',
                      updatesSummary.total_system > 0 ? 'text-warning-500' : 'text-success-500']">
                      {{ updatesSummary.total_system }} pkg
                    </span>
                    <div v-if="updatesSummary.total_security > 0" class="flex items-center space-x-1">
                      <div class="w-2 h-2 rounded-full bg-error-500"></div>
                      <span class="text-xs font-semibold text-error-500">{{ updatesSummary.total_security }}</span>
                    </div>
                  </div>
                </div>
              </template>
              <div v-else class="flex flex-col items-center justify-center h-[120px] subcard rounded-lg">
                <ArrowPathIcon class="w-6 h-6 text-text-tertiary mb-2" />
                <span class="text-xs text-text-secondary">Loading updates...</span>
              </div>
            </div>
          </div>
          </div>
        </div>

        <!-- Network Activity -->
        <div class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all duration-300">
          <div class="p-6">
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 bg-primary-600 rounded-xl">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <span class="text-lg font-semibold text-text">Network</span>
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
              <div class="text-sm text-text-secondary font-medium mb-1">Total Traffic</div>
              <div class="text-2xl font-bold text-text">{{ performanceMetrics?.network?.totalTraffic || '0 B' }}</div>
            </div>
            <div class="grid grid-cols-2 gap-2">
              <div class="subcard rounded-lg px-3 py-3">
                <div class="flex items-center justify-center space-x-1 mb-1">
                  <ArrowDownIcon class="w-3 h-3 text-info-500" />
                  <span class="text-xs text-text-secondary font-medium">RX</span>
                </div>
                <div class="text-center text-sm font-bold text-text">{{ networkRxValue }}</div>
              </div>
              <div class="subcard rounded-lg px-3 py-3">
                <div class="flex items-center justify-center space-x-1 mb-1">
                  <ArrowUpIcon class="w-3 h-3 text-success-500" />
                  <span class="text-xs text-text-secondary font-medium">TX</span>
                </div>
                <div class="text-center text-sm font-bold text-text">{{ networkTxValue }}</div>
              </div>
            </div>
            <div class="mt-2">
              <div class="flex justify-between items-center subcard rounded-lg px-3 py-2">
                <span class="text-xs text-text-secondary font-medium">Connections</span>
                <span class="text-sm font-bold text-text">{{ performanceMetrics?.network?.connections || 0 }}</span>
              </div>
            </div>
          </div>
          </div>
        </div>

        <!-- VPN Status -->
        <div class="group card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-all duration-300">
          <div class="p-6">
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 bg-primary-600 rounded-xl">
                <ShieldCheckIcon class="w-6 h-6 text-white" />
              </div>
              <span class="text-lg font-semibold text-text">VPN Status</span>
            </div>
            <!-- CONSOLIDATED: WireGuard peers + OpenVPN clients + IPSec connections -->
            <div v-if="(agentSummary?.connected_peers || 0) + (agentSummary?.openvpn_clients_connected || 0) + (agentSummary?.ipsec_connections_connected || 0) > 0" class="text-xs px-3 py-1 rounded-full font-semibold bg-success-100 text-success-800 dark:bg-success-800/80 dark:text-success-200">
              ACTIVE
            </div>
            <div v-else class="text-xs px-3 py-1 rounded-full font-semibold bg-warning-100 text-warning-800 dark:bg-warning-800/80 dark:text-warning-200">
              READY
            </div>
          </div>
          <div>
            <div class="grid grid-cols-2 gap-3">
              <div class="subcard rounded-lg px-3 py-2">
                <div class="text-xs text-text-secondary font-medium">Connections</div>
                <!-- CONSOLIDATED: WireGuard clients + OpenVPN clients + WireGuard exits + OpenVPN exits -->
                <div :class="['text-lg font-bold', getMetricColorClass('vpn_connections', consolidatedConnections.connected) || 'text-text']">{{ consolidatedConnections.connected }}/{{ consolidatedConnections.total }}</div>
              </div>
              <div class="subcard rounded-lg px-3 py-2">
                <div class="text-xs text-text-secondary font-medium">Packet Loss</div>
                <div :class="['text-lg font-bold', getMetricColorClass('packet_loss', vpnAggregated?.avg_packet_loss || 0) || 'text-text']">{{ vpnAggregated?.formatted?.packet_loss || '0.0%' }}</div>
              </div>
              <div class="subcard rounded-lg px-3 py-2 relative">
                <div class="text-xs text-text-secondary font-medium">Throughput</div>
                <div class="text-sm font-bold text-text">{{ vpnAggregated?.formatted?.total_throughput || '0 B/s' }}</div>
                <div v-if="vpnThroughputTrend"
                  :class="[
                    'absolute top-1 right-1',
                    vpnThroughputTrend.direction === 'up' ? 'text-primary-600 dark:text-primary-400' : 'text-primary-600 dark:text-primary-400'
                  ]">
                  <ArrowUpIcon v-if="vpnThroughputTrend.direction === 'up'" class="h-4 w-4" />
                  <ArrowDownIcon v-else class="h-4 w-4" />
                </div>
              </div>
              <div class="subcard rounded-lg px-3 py-2 relative">
                <div class="text-xs text-text-secondary font-medium">Latency</div>
                <div :class="['text-sm font-bold', getMetricColorClass('latency', vpnAggregated?.average_latency || 0) || 'text-text']">{{ vpnAggregated?.formatted?.average_latency || '0.0ms' }}</div>
                <div v-if="vpnLatencyTrend"
                  :class="[
                    'absolute top-1 right-1',
                    vpnLatencyTrend.direction === 'down' ? 'text-primary-600 dark:text-primary-400' : 'text-primary-600 dark:text-primary-400'
                  ]">
                  <ArrowDownIcon v-if="vpnLatencyTrend.direction === 'down'" class="h-4 w-4" />
                  <ArrowUpIcon v-else class="h-4 w-4" />
                </div>
              </div>
            </div>
            <div class="mt-3">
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

      </div>

      <!-- Network Interfaces - Only show if available -->
      <div v-if="metrics?.system?.network?.interfaces?.length > 0" class="subcard rounded-2xl p-6 border border-border">
        <h4 class="text-lg font-semibold text-text mb-4 flex items-center space-x-2">
          <GlobeAltIcon class="w-5 h-5 text-primary-600" />
          <span>Network Interfaces</span>
        </h4>
        <div class="space-y-3">
          <div
            v-for="networkInterface in metrics.system.network.interfaces"
            :key="networkInterface.name"
            class="flex items-center justify-between p-4 card rounded-xl border border-border hover:shadow-md transition-all duration-200"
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
                <div class="text-sm font-semibold text-text">{{ networkInterface.name }}</div>
                <div class="text-xs text-text-secondary">
                  {{ formatBytes(networkInterface.speed_mbps * 1024 * 1024) }}/s capacity
                </div>
              </div>
            </div>
            <div class="text-right">
              <div class="text-xs text-text-secondary font-medium">RX / TX</div>
              <div class="text-sm font-semibold text-text">
                {{ formatBytes(networkInterface.rx_bytes) }} / {{ formatBytes(networkInterface.tx_bytes) }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- VPN Interfaces - Only show if available -->
      <div v-if="metrics?.system?.vpn?.interfaces?.length > 0" class="subcard rounded-2xl p-6 border border-border">
        <h4 class="text-lg font-semibold text-text mb-4 flex items-center space-x-2">
          <ShieldCheckIcon class="w-5 h-5 text-secondary-600" />
          <span>VPN Interfaces</span>
        </h4>
        <div class="space-y-3">
          <div
            v-for="vpnInterface in metrics.system.vpn.interfaces"
            :key="vpnInterface.name"
            class="flex items-center justify-between p-4 card rounded-xl border border-border hover:shadow-md transition-all duration-200"
          >
            <div class="flex items-center space-x-3">
              <ShieldCheckIcon class="w-5 h-5 text-secondary-500" />
              <div>
                <div class="text-sm font-semibold text-text">{{ vpnInterface.name }}</div>
                <div class="text-xs text-text-secondary">
                  {{ vpnInterface.peers_count }} peers connected
                </div>
              </div>
            </div>
            <div class="text-right">
              <div class="text-xs text-text-secondary font-medium">Traffic</div>
              <div class="text-sm font-semibold text-text">
                {{ formatBytes(vpnInterface.total_rx) }} / {{ formatBytes(vpnInterface.total_tx) }}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-else class="p-12 text-center">
      <div class="animate-spin rounded-full h-12 w-12 border-4 border-primary-500 border-t-transparent mx-auto mb-4"></div>
      <p class="text-text-secondary font-medium">
        {{ isConnecting ? 'Connecting to metrics stream...' : 'No metrics data available' }}
      </p>
      <p class="text-sm text-text-secondary mt-2">
        Ensure the agent is running and WebSocket connection is active
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch, onMounted, onUnmounted } from 'vue'
import {
  CpuChipIcon,
  GlobeAltIcon,
  ShieldCheckIcon,
  ExclamationTriangleIcon,
  CheckCircleIcon,
  XCircleIcon,
  ClockIcon,
  ArrowUpIcon,
  ArrowDownIcon,
  ArrowPathIcon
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
import { apiRequest } from '@/config/api'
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

// CONSOLIDATED connection counts: WireGuard clients + OpenVPN clients + WireGuard exits + OpenVPN exits + IPSec connections
const consolidatedConnections = computed(() => {
  const wgClients = agentSummary.value?.connected_users || 0
  const ovpnClients = agentSummary.value?.openvpn_clients_connected || 0
  const wgExits = agentSummary.value?.vpn_provider_peers_connected || 0
  const ovpnExits = agentSummary.value?.openvpn_exits_connected || 0
  const ipsecConns = agentSummary.value?.ipsec_connections_connected || 0
  const connected = wgClients + ovpnClients + wgExits + ovpnExits + ipsecConns

  const wgClientsTotal = agentSummary.value?.total_users || 0
  const ovpnClientsTotal = agentSummary.value?.openvpn_clients_total || 0
  const wgExitsTotal = agentSummary.value?.vpn_provider_peers_total || 0
  const ovpnExitsTotal = agentSummary.value?.openvpn_exits_total || 0
  const ipsecConnsTotal = agentSummary.value?.ipsec_connections_total || 0
  const total = wgClientsTotal + ovpnClientsTotal + wgExitsTotal + ovpnExitsTotal + ipsecConnsTotal

  return { connected, total }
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
  return 'bg-surface-secondary text-text-secondary'
})

const statusIndicatorClass = computed(() => {
  if (isConnected.value) return 'bg-success-500 animate-pulse'
  if (isConnecting.value) return 'bg-warning-500 animate-spin'
  if (connectionError.value) return 'bg-primary-500'
  return 'bg-text-tertiary'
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
  if (score >= 80) return 'text-primary-600 dark:text-primary-400'
  if (score >= 60) return 'text-primary-600 dark:text-primary-400'
  return 'text-primary-600 dark:text-primary-400'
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
      return 'bg-surface-secondary text-text'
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

// ============================================================================
// Updates Summary for Dashboard Card
// ============================================================================

const updatesSummary = ref<any>(null)
const updatesLoading = ref(false)

const hasPendingUpdates = computed(() => {
  const s = updatesSummary.value
  if (!s) return false
  if ((s.total_system ?? 0) > 0) return true
  if ((s.total_security ?? 0) > 0) return true
  return Array.isArray(s.systems)
    && s.systems.some((sys: any) => sys?.agent_update_available === true)
})

async function fetchUpdatesSummary(forceRefresh = false) {
  updatesLoading.value = true
  try {
    const url = forceRefresh ? '/api/v1/dashboard/updates?refresh=true' : '/api/v1/dashboard/updates'
    const response = await apiRequest(url)
    if (response && response.success) {
      updatesSummary.value = response
    }
    // On force refresh, agents check async - re-fetch after delay to get their results
    if (forceRefresh) {
      setTimeout(async () => {
        try {
          const updated = await apiRequest('/api/v1/dashboard/updates')
          if (updated && updated.success) {
            updatesSummary.value = updated
          }
        } catch (_) { /* ignore */ }
        updatesLoading.value = false
      }, 8000)
      return
    }
  } catch (err) {
    console.warn('[Updates] Failed to fetch updates summary:', err)
  } finally {
    updatesLoading.value = false
  }
}

function formatAgentName(sys: any): string {
  if (sys.agent_id === 'gateway') return 'Gateway'
  // Use display name from backend if available
  if (sys.agent_name && sys.agent_name !== sys.agent_id) return sys.agent_name
  return sys.agent_id.replace('agent-', '').replace('privycs-', '')
}

function getUpdateRoute(agentId: string): string {
  if (agentId === 'gateway') return '/settings/updates'
  return `/sites/${agentId}/updates`
}

function hasSecurityUpdates(sys: any): boolean {
  return sys.crowdsec_update || sys.suricata_update || sys.ruleset_stale
}

function getSecurityTooltip(sys: any): string {
  const parts: string[] = []
  if (sys.crowdsec_update) parts.push('CrowdSec update')
  if (sys.suricata_update) parts.push('Suricata update')
  if (sys.ruleset_stale) parts.push('Ruleset stale (>24h)')
  return parts.join(', ')
}

function getUpdateTooltip(sys: any): string {
  const parts: string[] = []
  if (sys.agent_update_available) parts.push(`Agent: ${sys.agent_version} → ${sys.latest_agent_version}`)
  if (sys.system_updates > 0) parts.push(`${sys.system_updates} package updates`)
  if (sys.crowdsec_update) parts.push('CrowdSec update')
  if (sys.suricata_update) parts.push('Suricata update')
  if (sys.ruleset_stale) parts.push('Ruleset stale')
  if (parts.length === 0) parts.push('Up to date')
  return parts.join(' | ')
}

// Fetch on mount and every hour
onMounted(() => {
  fetchUpdatesSummary()
  const updatesTimer = setInterval(fetchUpdatesSummary, 60 * 60 * 1000)
  onUnmounted(() => clearInterval(updatesTimer))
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
