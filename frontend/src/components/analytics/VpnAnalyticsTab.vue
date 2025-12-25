<template>
  <div class="space-y-8">
    <!-- Agent Selector & Time Range -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <!-- Agent Selector (LEFT) -->
      <div class="flex items-center gap-3">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300 whitespace-nowrap">
          Agent:
        </label>
        <Listbox v-model="localSelectedAgent" @update:modelValue="handleAgentChange">
          <div class="relative min-w-[200px]">
            <ListboxButton class="relative w-full cursor-pointer rounded-lg bg-white dark:bg-gray-800 py-2 pl-3 pr-10 text-left border border-gray-300 dark:border-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-500">
              <span class="block truncate text-sm text-gray-900 dark:text-gray-100">
                {{ localSelectedAgent === 'all' ? 'All Agents' : (agents.find(a => a.id === localSelectedAgent)?.hostname || localSelectedAgent) }}
              </span>
              <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                <ChevronUpDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
              </span>
            </ListboxButton>
            <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
              <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-800 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                <!-- All Agents Option -->
                <ListboxOption v-slot="{ active, selected }" :value="'all'" as="template">
                  <li :class="[active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-gray-100', 'relative cursor-pointer select-none py-2 pl-10 pr-4']">
                    <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">All Agents</span>
                    <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600">
                      <CheckIcon class="h-5 w-5" aria-hidden="true" />
                    </span>
                  </li>
                </ListboxOption>
                <!-- Individual Agents -->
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

      <!-- Time Range Selector & Controls (RIGHT) -->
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
      <!-- Total VPN Traffic -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total VPN Traffic</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ formatBytes(aggregatedMetrics.total_vpn_traffic_bytes) }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                <LockClosedIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">VPN data transfer</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
      </div>

      <!-- AVG Bandwidth -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">AVG Bandwidth</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ formatBandwidth(aggregatedMetrics.avg_bandwidth_bytes_per_sec) }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                <UsersIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Average throughput</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
      </div>

      <!-- Avg Latency -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Avg Latency</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ aggregatedMetrics.avg_latency_ms.toFixed(1) }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                <ClockIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Response time (ms)</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-warning-500 to-warning-600"></div>
      </div>

      <!-- Connection Stability -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Connection Stability</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ aggregatedMetrics.connection_stability.toFixed(1) }}%</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Uptime reliability</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-success-500 to-success-600"></div>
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

      <div v-if="!isLoading && sortedPeers && sortedPeers.length > 0" class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
          <thead class="bg-gray-50 dark:bg-gray-900/50">
            <tr>
              <th @click="toggleSort('name')" class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors">
                <div class="flex items-center space-x-1">
                  <span class="text-xs">Peer Name</span>
                  <ChevronUpIcon v-if="sortColumn === 'name' && sortDirection === 'asc'" class="h-3 w-3" />
                  <ChevronDownIcon v-else-if="sortColumn === 'name' && sortDirection === 'desc'" class="h-3 w-3" />
                  <ChevronUpDownIcon v-else class="h-3 w-3 opacity-30" />
                </div>
              </th>
              <th @click="toggleSort('endpoint')" class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors">
                <div class="flex items-center space-x-1">
                  <span class="text-xs">Endpoint</span>
                  <ChevronUpIcon v-if="sortColumn === 'endpoint' && sortDirection === 'asc'" class="h-3 w-3" />
                  <ChevronDownIcon v-else-if="sortColumn === 'endpoint' && sortDirection === 'desc'" class="h-3 w-3" />
                  <ChevronUpDownIcon v-else class="h-3 w-3 opacity-30" />
                </div>
              </th>
              <th @click="toggleSort('traffic')" class="px-4 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors">
                <div class="flex items-center justify-end space-x-1">
                  <span class="text-xs">Total Traffic</span>
                  <ChevronUpIcon v-if="sortColumn === 'traffic' && sortDirection === 'asc'" class="h-3 w-3" />
                  <ChevronDownIcon v-else-if="sortColumn === 'traffic' && sortDirection === 'desc'" class="h-3 w-3" />
                  <ChevronUpDownIcon v-else class="h-3 w-3 opacity-30" />
                </div>
              </th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                <span class="text-xs">RX / TX</span>
              </th>
              <th @click="toggleSort('latency')" class="px-4 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors">
                <div class="flex items-center justify-end space-x-1">
                  <span class="text-xs">Avg Latency</span>
                  <ChevronUpIcon v-if="sortColumn === 'latency' && sortDirection === 'asc'" class="h-3 w-3" />
                  <ChevronDownIcon v-else-if="sortColumn === 'latency' && sortDirection === 'desc'" class="h-3 w-3" />
                  <ChevronUpDownIcon v-else class="h-3 w-3 opacity-30" />
                </div>
              </th>
              <th @click="toggleSort('status')" class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors">
                <div class="flex items-center space-x-1">
                  <span class="text-xs">Status</span>
                  <ChevronUpIcon v-if="sortColumn === 'status' && sortDirection === 'asc'" class="h-3 w-3" />
                  <ChevronDownIcon v-else-if="sortColumn === 'status' && sortDirection === 'desc'" class="h-3 w-3" />
                  <ChevronUpDownIcon v-else class="h-3 w-3 opacity-30" />
                </div>
              </th>
            </tr>
          </thead>
          <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
            <tr v-for="peer in sortedPeers" :key="peer.peer_public_key" class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors">
              <!-- Peer Name with Avatar -->
              <td class="px-4 py-3 whitespace-nowrap">
                <div class="flex items-center space-x-3">
                  <PeerAvatar :peer-type="peer.peer_type || 'other'" size="sm" />
                  <div>
                    <div class="text-sm font-medium text-gray-900 dark:text-white">{{ peer.peer_name || 'Unnamed Peer' }}</div>
                    <div class="text-xs text-gray-500 dark:text-gray-400 font-mono">{{ peer.peer_public_key.substring(0, 16) }}...</div>
                  </div>
                </div>
              </td>
              <!-- Endpoint with Flag -->
              <td class="px-4 py-3 whitespace-nowrap">
                <div
                  v-if="peer.endpoint"
                  class="flex items-center space-x-2 cursor-pointer rounded-md px-2 py-1 -mx-2 transition-colors hover:bg-gray-100 dark:hover:bg-gray-700"
                  @mouseenter="showTooltip($event, peer.endpoint)"
                  @mouseleave="hideTooltip"
                >
                  <FlagIcon
                    v-if="geolocationAvailable && getGeoData(peer.endpoint)"
                    :country-code="getGeoData(peer.endpoint)?.country_code"
                    :show-tooltip="false"
                    size="sm"
                  />
                  <code class="text-xs font-mono text-gray-900 dark:text-white">{{ peer.endpoint }}</code>
                </div>
                <div v-else class="text-xs text-gray-500 dark:text-gray-400">N/A</div>
              </td>
              <!-- Total Traffic -->
              <td class="px-4 py-3 whitespace-nowrap text-right">
                <span class="text-sm font-semibold text-gray-900 dark:text-white tabular-nums">
                  {{ formatBytes(peer.total_traffic_bytes) }}
                </span>
              </td>
              <!-- RX / TX -->
              <td class="px-4 py-3 whitespace-nowrap text-right">
                <div class="text-sm text-gray-900 dark:text-white tabular-nums">
                  <div class="text-success-600 dark:text-success-400 text-xs">↓ {{ formatBytes(peer.total_rx_bytes) }}</div>
                  <div class="text-info-600 dark:text-info-400 text-xs">↑ {{ formatBytes(peer.total_tx_bytes) }}</div>
                </div>
              </td>
              <!-- Avg Latency -->
              <td class="px-4 py-3 whitespace-nowrap text-right">
                <span class="text-sm text-gray-900 dark:text-white tabular-nums">
                  {{ peer.avg_latency_ms?.toFixed(1) || '0.0' }} ms
                </span>
              </td>
              <!-- Status -->
              <td class="px-4 py-3 whitespace-nowrap">
                <span :class="[
                  'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset',
                  peer.is_connected
                    ? 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/30'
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
        <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
        <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading peer statistics...</p>
      </div>
      <div v-else class="px-4 py-12 text-center">
        <p class="text-sm text-gray-500 dark:text-gray-400">No VPN peer data available</p>
      </div>

      <!-- Bottom Info -->
      <div v-if="sortedPeers && sortedPeers.length > 0" class="px-6 py-4 border-t border-gray-200 dark:border-gray-700">
        <div class="text-sm text-gray-500 dark:text-gray-400">
          Showing {{ sortedPeers.length }} peer(s) for selected time range
        </div>
      </div>
    </div>

    <!-- Geolocation Tooltip -->
    <GeolocationTooltip
      :geo-data="tooltipGeoData"
      :target-element="tooltipTargetElement"
      :is-visible="tooltipVisible"
    />
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import {
  LockClosedIcon,
  UsersIcon,
  ClockIcon,
  CheckCircleIcon,
  ArrowPathIcon,
  ChevronUpDownIcon,
  CheckIcon,
  ChevronUpIcon,
  ChevronDownIcon
} from '@heroicons/vue/24/outline'
import { Listbox, ListboxButton, ListboxOptions, ListboxOption } from '@headlessui/vue'
import AdaptiveTableBadge from '@/components/ui/AdaptiveTableBadge.vue'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import { getVpnMetrics, getVpnTraffic, getVpnPeers } from '@/services/analyticsApi'
import { apiRequest } from '@/config/api'

const props = defineProps({
  agentId: {
    type: String,
    required: true
  }
})

// Agent state
const agents = ref([])
const localSelectedAgent = ref(props.agentId || null)

// State
const timeRange = ref('1h')
const isLoading = ref(false)
const metricsData = ref(null)
const trafficData = ref(null)
const peersData = ref(null)
const adaptiveMetadata = ref(null)

// Sorting state
const sortColumn = ref('traffic') // Default sort by traffic
const sortDirection = ref('desc') // desc = highest first

// Auto-refresh state
const autoRefreshEnabled = ref(false)
const autoRefreshInterval = ref(30)
const autoRefreshTimer = ref(null)

// Time range options (matching Security Analytics)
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
      total_vpn_traffic_bytes: 0,
      avg_bandwidth_bytes_per_sec: 0,
      avg_latency_ms: 0,
      connection_stability: 0
    }
  }

  // Calculate average bandwidth from total traffic and time range
  const totalBytes = (metricsData.value.total_rx_bytes || 0) + (metricsData.value.total_tx_bytes || 0)
  const timeRangeSeconds = getTimeRangeSeconds(timeRange.value)
  const avgBandwidth = timeRangeSeconds > 0 ? totalBytes / timeRangeSeconds : 0

  return {
    total_vpn_traffic_bytes: metricsData.value.total_vpn_traffic_bytes || 0,
    avg_bandwidth_bytes_per_sec: avgBandwidth,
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

// Format bandwidth (bytes per second)
function formatBandwidth(bytesPerSec) {
  if (bytesPerSec === 0) return '0 B/s'
  const k = 1024
  const sizes = ['B/s', 'KB/s', 'MB/s', 'GB/s']
  const i = Math.floor(Math.log(bytesPerSec) / Math.log(k))
  return (bytesPerSec / Math.pow(k, i)).toFixed(1) + ' ' + sizes[i]
}

// Get time range in seconds
function getTimeRangeSeconds(range) {
  const ranges = {
    '1h': 3600,
    '6h': 6 * 3600,
    '24h': 24 * 3600,
    '7d': 7 * 24 * 3600,
    '30d': 30 * 24 * 3600,
    '1m': 30 * 24 * 3600,
    '1y': 365 * 24 * 3600
  }
  return ranges[range] || 3600
}

// Geolocation state
const geolocationData = ref(new Map())
const geolocationAvailable = ref(false)

// Tooltip state
const tooltipVisible = ref(false)
const tooltipGeoData = ref(null)
const tooltipTargetElement = ref(null)

// Computed sorted peers
const sortedPeers = computed(() => {
  if (!peersData.value || peersData.value.length === 0) {
    return []
  }

  const sorted = [...peersData.value].sort((a, b) => {
    let aVal, bVal

    switch (sortColumn.value) {
      case 'name':
        aVal = a.peer_name || 'Unnamed Peer'
        bVal = b.peer_name || 'Unnamed Peer'
        break
      case 'endpoint':
        aVal = a.endpoint || ''
        bVal = b.endpoint || ''
        break
      case 'traffic':
        aVal = a.total_traffic_bytes || 0
        bVal = b.total_traffic_bytes || 0
        break
      case 'rx':
        aVal = a.total_rx_bytes || 0
        bVal = b.total_rx_bytes || 0
        break
      case 'tx':
        aVal = a.total_tx_bytes || 0
        bVal = b.total_tx_bytes || 0
        break
      case 'latency':
        aVal = a.avg_latency_ms || 0
        bVal = b.avg_latency_ms || 0
        break
      case 'status':
        aVal = a.is_connected ? 1 : 0
        bVal = b.is_connected ? 1 : 0
        break
      default:
        aVal = a.total_traffic_bytes || 0
        bVal = b.total_traffic_bytes || 0
    }

    // String comparison
    if (typeof aVal === 'string') {
      return sortDirection.value === 'asc'
        ? aVal.localeCompare(bVal)
        : bVal.localeCompare(aVal)
    }

    // Numeric comparison
    return sortDirection.value === 'asc' ? aVal - bVal : bVal - aVal
  })

  return sorted
})

// Toggle sort column
function toggleSort(column) {
  if (sortColumn.value === column) {
    // Toggle direction
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    // New column, default to descending
    sortColumn.value = column
    sortDirection.value = 'desc'
  }
}

// Load metrics data
async function loadMetrics() {
  const agentId = localSelectedAgent.value || props.agentId
  if (!agentId || agentId === 'all') {
    // TODO: Handle "All Agents" aggregation
    console.log('All Agents view not yet implemented')
    return
  }

  isLoading.value = true
  try {
    const [metrics, traffic, peers] = await Promise.all([
      getVpnMetrics(agentId, timeRange.value, false),
      getVpnTraffic(agentId, timeRange.value, false),
      getVpnPeers(agentId, timeRange.value, false)
    ])

    metricsData.value = metrics
    trafficData.value = traffic
    peersData.value = peers

    // Extract adaptive metadata from metrics response
    adaptiveMetadata.value = {
      table_used: metrics?.table_used,
      query_time_ms: metrics?.query_time_ms,
      rows_returned: metrics?.rows_returned || 0
    }

    console.log('[VPN Analytics] Adaptive metadata:', adaptiveMetadata.value)
    console.log('[VPN Analytics] Loaded peers:', peers?.length, 'peers')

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
    // Extract IPs from endpoints (remove ports)
    const ips = peers
      .map(peer => {
        if (!peer.endpoint) return null

        let endpoint = peer.endpoint
        // Check if it's IPv6 with brackets [IPv6]:port
        if (endpoint.startsWith('[')) {
          const match = endpoint.match(/^\[([^\]]+)\]/)
          return match ? match[1] : null
        }
        // IPv4: split at last colon to remove port
        const lastColon = endpoint.lastIndexOf(':')
        return lastColon !== -1 ? endpoint.substring(0, lastColon) : endpoint
      })
      .filter(ip => ip && ip.length > 0)

    console.log('[VPN Analytics] IPs to geolocate:', ips)

    if (ips.length === 0) {
      console.log('[VPN Analytics] No IPs to geolocate')
      return
    }

    const response = await apiRequest('/api/v1/geolocation/batch-lookup', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ips })
    })

    console.log('[VPN Analytics] Geolocation API response:', response)

    if (!response.success || !response.results) {
      console.error('[VPN Analytics] Invalid geolocation response:', response)
      geolocationAvailable.value = false
      return
    }

    const results = new Map()
    Object.entries(response.results).forEach(([ip, data]) => {
      console.log('[VPN Analytics] Geolocation data for', ip, ':', data)
      results.set(ip, data)
    })

    geolocationData.value = results
    geolocationAvailable.value = true
    console.log('[VPN Analytics] Geolocation data loaded:', results.size, 'entries')
  } catch (error) {
    console.error('[VPN Analytics] Failed to load geolocation data:', error)
    geolocationAvailable.value = false
  }
}

// Get geolocation data for an endpoint
const getGeoData = (endpoint) => {
  if (!endpoint || !geolocationAvailable.value) {
    console.log('[VPN Analytics] getGeoData called with:', endpoint, 'available:', geolocationAvailable.value)
    return null
  }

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

  const geoData = geolocationData.value.get(ip)
  console.log('[VPN Analytics] getGeoData for endpoint:', endpoint, '→ IP:', ip, '→ data:', geoData)
  return geoData || null
}

// Tooltip functions
const showTooltip = (event, endpoint) => {
  const geoData = getGeoData(endpoint)
  if (!geoData) return

  tooltipGeoData.value = geoData
  tooltipTargetElement.value = event.currentTarget
  tooltipVisible.value = true
}

const hideTooltip = () => {
  tooltipVisible.value = false
  tooltipGeoData.value = null
  tooltipTargetElement.value = null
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

// Handle agent selection change
function handleAgentChange(newAgentId) {
  localSelectedAgent.value = newAgentId
  loadMetrics()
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
  // Load agents first
  await loadAgents()

  // Then load metrics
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
