<template>
  <div>
    <!-- Toolbar -->
    <div class="an-tools">
      <!-- Agent selector -->
      <Menu as="div" class="relative">
        <MenuButton class="an-sel">
          {{ localSelectedAgent || 'Select Agent' }}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4">
            <path d="M6 9l6 6 6-6"/>
          </svg>
        </MenuButton>
        <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
          <MenuItems class="absolute z-10 mt-1 max-h-60 w-56 overflow-auto rounded-md bg-surface py-1 text-sm shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
            <MenuItem v-for="agent in sortedAgents" :key="agent.id" v-slot="{ active }">
              <button
                @click="$emit('agent-changed', agent.id); handleAgentChange(agent.id)"
                :class="[active ? 'bg-surface-hover' : '', localSelectedAgent === agent.id ? 'text-primary-600 font-medium' : 'text-text', 'px-3 py-2 w-full text-left text-xs']"
              >{{ agent.id }}</button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <div class="an-spacer"></div>

      <!-- Time range segments -->
      <div class="timeseg">
        <button
          v-for="option in timeRangeOptions"
          :key="option.value"
          :class="{ on: timeRange === option.value }"
          @click="timeRange = option.value"
        >{{ option.label }}</button>
      </div>

      <!-- Refresh icon button -->
      <button class="iconbtn" @click="loadMetrics()" :disabled="isLoading">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" :class="{ 'animate-spin': isLoading }">
          <path d="M3 12a9 9 0 0 1 15-6.7L21 8M21 3v5h-5"/>
        </svg>
      </button>

      <!-- Data source badge: reflects adaptive table selection (raw vs aggregated) -->
      <span class="an-agg" :class="{ raw: isRawData }">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <path d="M4 19V5M4 19h16M8 15v-4M12 15V8M16 15v-2"/>
        </svg>
        {{ isRawData ? 'Raw Data' : 'Aggregated Data' }}
      </span>
    </div>

    <p v-if="loadError" class="mb-3 text-sm" style="color:var(--danger-fg)">The data could not be loaded: {{ loadError }}</p>

    <!-- KPI cards -->
    <div class="dx-kpis">
      <!-- Total VPN Traffic -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Total VPN Traffic</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <rect x="5" y="11" width="14" height="10" rx="2"/><path d="M8 11V7a4 4 0 1 1 8 0v4"/>
            </svg>
          </span>
        </div>
        <div class="v">{{ formatBytes(aggregatedMetrics.total_vpn_traffic_bytes) }}</div>
        <div class="d">VPN data transfer</div>
      </div>

      <!-- Avg Bandwidth -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Avg Bandwidth</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <circle cx="9" cy="8" r="3"/><path d="M3 19c0-3 2.5-5 6-5"/>
            </svg>
          </span>
        </div>
        <div class="v">{{ formatBandwidth(aggregatedMetrics.avg_bandwidth_bytes_per_sec) }}</div>
        <div class="d">Average throughput</div>
      </div>

      <!-- Avg Latency -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Avg Latency</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>
            </svg>
          </span>
        </div>
        <div class="v">{{ aggregatedMetrics.latency_measured ? aggregatedMetrics.avg_latency_ms.toFixed(1) : '–' }}</div>
        <div class="d">Response time (ms)</div>
      </div>

      <!-- Connection Stability -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Connection Stability</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <circle cx="12" cy="12" r="9"/><path d="M8 12l3 3 5-6"/>
            </svg>
          </span>
        </div>
        <div class="v" style="color:var(--teal)">{{ aggregatedMetrics.latency_measured ? aggregatedMetrics.connection_stability.toFixed(1) + '%' : '–' }}</div>
        <div class="d">{{ aggregatedMetrics.latency_measured ? 'Test packets that arrived' : 'Not measured' }}</div>
      </div>
    </div>

    <!-- VPN Peer Statistics panel -->
    <div class="panel" style="margin:0">
      <div class="ph">
        <div>
          <h3>VPN Peer Statistics</h3>
          <div style="font-size:12px;color:var(--fg-3);margin-top:3px">{{ peersData?.length || 0 }} peer(s) sorted by traffic</div>
        </div>
      </div>

      <!-- Loading state -->
      <div v-if="isLoading" style="padding:48px;text-align:center">
        <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
        <p style="margin-top:8px;font-size:13px;color:var(--fg-3)">Loading peer statistics...</p>
      </div>

      <!-- Empty state -->
      <div v-else-if="!sortedPeers || sortedPeers.length === 0" style="padding:48px;text-align:center">
        <p style="font-size:13px;color:var(--fg-3)">No VPN peer data available</p>
      </div>

      <!-- Table -->
      <div v-else class="overflow-x-auto"><table class="tbl">
        <thead>
          <tr>
            <th @click="toggleSort('name')" style="cursor:pointer">
              Peer Name
              <ChevronUpIcon v-if="sortColumn === 'name' && sortDirection === 'asc'" class="h-3 w-3 inline" />
              <ChevronDownIcon v-else-if="sortColumn === 'name' && sortDirection === 'desc'" class="h-3 w-3 inline" />
              <ChevronUpDownIcon v-else class="h-3 w-3 inline opacity-30" />
            </th>
            <th @click="toggleSort('endpoint')" style="cursor:pointer">
              Endpoint
              <ChevronUpIcon v-if="sortColumn === 'endpoint' && sortDirection === 'asc'" class="h-3 w-3 inline" />
              <ChevronDownIcon v-else-if="sortColumn === 'endpoint' && sortDirection === 'desc'" class="h-3 w-3 inline" />
              <ChevronUpDownIcon v-else class="h-3 w-3 inline opacity-30" />
            </th>
            <th @click="toggleSort('traffic')" style="cursor:pointer">
              Total Traffic
              <ChevronUpIcon v-if="sortColumn === 'traffic' && sortDirection === 'asc'" class="h-3 w-3 inline" />
              <ChevronDownIcon v-else-if="sortColumn === 'traffic' && sortDirection === 'desc'" class="h-3 w-3 inline" />
              <ChevronUpDownIcon v-else class="h-3 w-3 inline opacity-30" />
            </th>
            <th>RX / TX</th>
            <th @click="toggleSort('latency')" style="cursor:pointer">
              Avg Latency
              <ChevronUpIcon v-if="sortColumn === 'latency' && sortDirection === 'asc'" class="h-3 w-3 inline" />
              <ChevronDownIcon v-else-if="sortColumn === 'latency' && sortDirection === 'desc'" class="h-3 w-3 inline" />
              <ChevronUpDownIcon v-else class="h-3 w-3 inline opacity-30" />
            </th>
            <th @click="toggleSort('status')" style="cursor:pointer">
              Status
              <ChevronUpIcon v-if="sortColumn === 'status' && sortDirection === 'asc'" class="h-3 w-3 inline" />
              <ChevronDownIcon v-else-if="sortColumn === 'status' && sortDirection === 'desc'" class="h-3 w-3 inline" />
              <ChevronUpDownIcon v-else class="h-3 w-3 inline opacity-30" />
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="peer in sortedPeers" :key="`${peer.protocol}/${peer.interface_name}/${peer.peer_public_key}`">
            <!-- Peer Name -->
            <td>
              <div class="peer-cell">
                <span class="pi">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
                    <circle cx="8" cy="14" r="4"/><path d="M11 11l8-8 2 2"/>
                  </svg>
                </span>
                <div>
                  <b>{{ peer.peer_name || 'Unnamed Peer' }}</b>
                  <small>{{ peer.protocol === 'wireguard' || !peer.protocol ? peer.peer_public_key.substring(0, 16) + '...' : peer.peer_public_key }} · {{ peer.interface_name }}</small>
                </div>
              </div>
            </td>

            <!-- Endpoint -->
            <td>
              <span
                v-if="peer.endpoint"
                class="ep-cell"
                @mouseenter="showTooltip($event, peer.endpoint)"
                @mouseleave="hideTooltip"
                style="cursor:pointer"
              >
                <span v-if="geolocationAvailable && getGeoData(peer.endpoint)" class="flag">
                  <FlagIcon
                    :country-code="getGeoData(peer.endpoint)?.country_code"
                    :show-tooltip="false"
                    size="sm"
                  />
                </span>
                {{ peer.endpoint }}
              </span>
              <span v-else style="font-size:12px;color:var(--fg-4)">N/A</span>
            </td>

            <!-- Total Traffic -->
            <td class="mono-cell fg">{{ formatBytes(peer.total_traffic_bytes) }}</td>

            <!-- RX / TX -->
            <td class="rxtx">
              <span class="rx">↓ {{ formatBytes(peer.total_rx_bytes) }}</span><br>
              <span class="tx">↑ {{ formatBytes(peer.total_tx_bytes) }}</span>
            </td>

            <!-- Avg Latency -->
            <td class="mono-cell">{{ peer.avg_latency_ms?.toFixed(1) || '0.0' }} ms</td>

            <!-- Status -->
            <td>
              <span class="conn-badge" :class="{ off: !peer.is_connected }">
                {{ peer.is_connected ? 'Connected' : 'Offline' }}
              </span>
            </td>
          </tr>
        </tbody>
      </table></div>

      <!-- Table footer -->
      <div class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
        <span class="mono" style="font-size:11px;color:var(--fg-4)">Showing {{ sortedPeers?.length || 0 }} peer(s) for selected time range</span>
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
import { tr } from '@/i18n'
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { usePersistedRef } from '@/composables/usePersistedRef'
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
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import { getVpnMetrics, getVpnTraffic, getVpnPeers } from '@/services/analyticsApi'
import { apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const props = defineProps({
  // Changes when the page is refreshed.
  refreshToken: {
    type: Number,
    default: 0
  },
  agentId: {
    type: String,
    required: true
  },
  agents: {
    type: Array,
    default: () => []
  },
  selectedAgent: {
    type: String,
    default: null
  }
})

const emit = defineEmits(['agent-changed'])

// Agent state
const agents = ref([])
const localSelectedAgent = ref(props.agentId || null)

const sortedAgents = computed(() =>
  [...agents.value].sort((a, b) =>
    String(a.id).localeCompare(String(b.id), undefined, { sensitivity: 'base', numeric: true })
  )
)

// State
const timeRange = usePersistedRef('privycs:analytics-vpn-range', '1h')
const isLoading = ref(false)
const metricsData = ref(null)
const trafficData = ref(null)
const peersData = ref(null)
const adaptiveMetadata = ref(null)
const isRawData = computed(() => {
  const t = adaptiveMetadata.value?.table_type
  return t === 'raw' || t === '1min'
})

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
      latency_measured: false,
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
    latency_measured: metricsData.value.latency_measured === true,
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
    '1d': 24 * 3600,
    '1w': 7 * 24 * 3600,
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
        aVal = a.peer_name || tr('Unnamed Peer')
        bVal = b.peer_name || tr('Unnamed Peer')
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

// Load metrics data. A late answer to an older selection is dropped.
let latestRequest = 0
const loadError = ref('')
async function loadMetrics() {
  const agentId = localSelectedAgent.value || props.agentId
  if (!agentId) {
    return
  }

  const request = ++latestRequest
  isLoading.value = true
  try {
    const [metrics, traffic, peers] = await Promise.all([
      getVpnMetrics(agentId, timeRange.value, false),
      getVpnTraffic(agentId, timeRange.value, false),
      getVpnPeers(agentId, timeRange.value, false)
    ])

    if (request !== latestRequest) return
    loadError.value = ''
    metricsData.value = metrics
    trafficData.value = traffic
    peersData.value = peers

    // Extract adaptive metadata from metrics response
    adaptiveMetadata.value = {
      table_used: metrics?.table_used,
      table_type: metrics?.table_used?.split('_').pop(),
      query_time_ms: metrics?.query_time_ms,
      rows_returned: metrics?.rows_returned || 0
    }


    // Load geolocation data for peers
    if (peers && peers.length > 0) {
      await loadGeolocationData(peers)
    }
  } catch (error) {
    if (request !== latestRequest) return
    loadError.value = apiErrorText(error)
    metricsData.value = null
    trafficData.value = null
    peersData.value = []
  } finally {
    if (request === latestRequest) isLoading.value = false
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


    if (ips.length === 0) {
      return
    }

    const response = await apiRequest('/api/v1/geolocation/batch-lookup', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ips })
    })


    if (!response.success || !response.results) {
      console.error('[VPN Analytics] Invalid geolocation response:', response)
      geolocationAvailable.value = false
      return
    }

    const results = new Map()
    Object.entries(response.results).forEach(([ip, data]) => {
      results.set(ip, data)
    })

    geolocationData.value = results
    geolocationAvailable.value = true
  } catch (error) {
    console.error('[VPN Analytics] Failed to load geolocation data:', error)
    geolocationAvailable.value = false
  }
}

// Get geolocation data for an endpoint
const getGeoData = (endpoint) => {
  if (!endpoint || !geolocationAvailable.value) {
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
  // Use the parent's already-filtered agents prop (single source of truth) instead of
  // re-fetching /api/v1/agents in every tab. The parent excludes the system pseudo-agent.
  agents.value = props.agents || []

  // Auto-select first agent if none selected
  if (!localSelectedAgent.value && agents.value.length > 0) {
    localSelectedAgent.value = agents.value[0].id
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
// Re-sync the dropdown whenever the parent's filtered agents prop changes/populates.
watch(() => props.agents, loadAgents)

watch(() => props.refreshToken, loadMetrics)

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

<style scoped>
/* ===== CANONICAL ANALYTICS TAB CSS (scoped) — paste verbatim into each tab's <style scoped> =====
   Design tokens (--card, --surface-2, --line, --line-2, --line-teal, --fg*, --teal, --mono)
   auto-flip for light mode at :root level, so NO `body.light{...}` overrides are needed. */

/* --- toolbar (.an-tools) --- */
.an-tools{display:flex;align-items:center;gap:12px;margin-bottom:22px;flex-wrap:wrap}
.an-sel{display:inline-flex;align-items:center;gap:9px;font-family:var(--mono);font-size:13px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:10px 15px;cursor:pointer}
.an-sel:hover{border-color:var(--line-teal)}
.an-sel svg{width:13px;height:13px;color:var(--fg-4)}
.an-search{position:relative;min-width:180px}
.an-search svg{position:absolute;left:12px;top:50%;transform:translateY(-50%);width:14px;height:14px;color:var(--fg-4)}
.an-search input{width:100%;font-size:13px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:10px 12px 10px 34px;outline:none}
.an-spacer{flex:1}
.timeseg{display:flex;border:1px solid var(--line-2);border-radius:11px;overflow:hidden}
.timeseg button{font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--fg-3);background:transparent;border:0;padding:9px 14px;cursor:pointer;transition:.18s}
.timeseg button.on{background:var(--teal);color:#04231d}
.an-agg{display:inline-flex;align-items:center;gap:8px;font-size:12.5px;font-weight:600;color:var(--teal);background:rgba(0,205,171,.1);border:1px solid var(--line-teal);border-radius:11px;padding:9px 14px}
.an-agg svg{width:14px;height:14px}
.an-agg.raw{color:#3B82F6;background:rgba(59,130,246,.1);border-color:rgba(59,130,246,.34)}
.iconbtn{width:38px;height:38px;border-radius:10px;border:1px solid var(--line-2);background:transparent;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center}
.iconbtn:hover{border-color:var(--line-teal);color:var(--teal)}
.iconbtn svg{width:16px;height:16px}

/* --- KPI cards (.dx-kpis / .dx-kpi) --- */
.dx-kpis{display:grid;grid-template-columns:repeat(4,1fr);gap:16px;margin-bottom:18px}
.dx-kpi{position:relative;border:1px solid var(--line);border-radius:18px;background:var(--card);padding:20px 20px 22px;overflow:hidden;transition:.3s}
.dx-kpi:hover{border-color:var(--line-teal);transform:translateY(-2px);box-shadow:0 18px 40px -22px rgba(0,205,171,.4)}
.dx-kpi::after{content:"";position:absolute;left:0;right:0;bottom:0;height:3px;background:var(--acc,linear-gradient(90deg,var(--teal),transparent))}
.dx-kpi .top{display:flex;align-items:flex-start;justify-content:space-between}
.dx-kpi .l{font-family:var(--mono);font-size:11px;letter-spacing:.07em;text-transform:uppercase;color:var(--fg-3)}
.dx-kpi .mk{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.dx-kpi .mk svg{width:18px;height:18px}
.dx-kpi .v{font-size:34px;font-weight:700;letter-spacing:-.03em;line-height:1;margin:16px 0 6px}
.dx-kpi .d{font-size:11.5px;color:var(--fg-4)}
.kpi2{grid-template-columns:1fr 1fr}
.kpi2 .v{font-size:40px}

/* --- chart cards (.ch-grid / .ch-card / .echart) --- */
.ch-grid{display:grid;grid-template-columns:1fr 1fr;gap:18px;margin-bottom:18px}
.ch-card{border:1px solid var(--line);border-radius:18px;background:var(--card);overflow:hidden}
.ch-card.full{grid-column:1 / -1}
.ch-card .chh{padding:18px 22px 0}
.ch-card .chh h3{font-size:16px;font-weight:700;margin:0}
.ch-card .chh p{font-size:12px;color:var(--fg-3);margin:5px 0 0}
.echart{width:100%;height:280px;padding:8px 10px 14px}
.echart.tall{height:340px}

@media(max-width:1100px){.dx-kpis{grid-template-columns:1fr 1fr}.ch-grid{grid-template-columns:1fr}}
@media(max-width:680px){.dx-kpis{grid-template-columns:1fr}}

/* ===== VPN-TAB EXTRA CSS (scoped) — append AFTER the canonical analytics_tab.css block =====
   Cells for the "VPN Peer Statistics" table (table.tbl is already global). */

.peer-cell{display:flex;align-items:center;gap:11px}
.peer-cell .pi{width:28px;height:28px;border-radius:8px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.peer-cell .pi svg{width:15px;height:15px}
.peer-cell b{font-size:13px;font-weight:600;color:var(--fg);display:block}
.peer-cell small{font-family:var(--mono);font-size:10.5px;color:var(--fg-4)}
.ep-cell{display:inline-flex;align-items:center;gap:8px;font-family:var(--mono);font-size:12px;color:var(--fg-2)}
.ep-cell .flag{display:inline-flex}
.rxtx{font-family:var(--mono);font-size:11.5px;line-height:1.5}
.rxtx .rx{color:var(--teal)}
.rxtx .tx{color:#f5b942}
.conn-badge{font-family:var(--mono);font-size:11px;font-weight:600;color:var(--ok-fg);background:rgba(34,197,94,.12);border:1px solid rgba(34,197,94,.3);border-radius:9999px;padding:4px 12px}
.conn-badge.off{color:var(--fg-3);background:rgba(120,130,140,.12);border-color:var(--line)}
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.mono-cell.fg{color:var(--fg)}
</style>
