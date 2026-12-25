<template>
  <div>
    <!-- Toolbar -->
    <div class="an-tools">
      <!-- Agent selector -->
      <Menu as="div" class="relative">
        <MenuButton class="an-sel">
          {{ filterAgentId || 'Select Agent' }}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M6 9l6 6 6-6"/></svg>
        </MenuButton>
        <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
          <MenuItems class="absolute z-10 mt-1 max-h-60 w-56 overflow-auto rounded-xl bg-[var(--card)] border border-[var(--line)] py-1 text-sm shadow-lg focus:outline-none">
            <MenuItem v-for="agent in sortedAgentList" :key="agent.id" v-slot="{ active }">
              <button
                @click="setFilterAgent(agent.id); $emit('agent-changed', agent.id)"
                :class="[active ? 'bg-[var(--surface-2)]' : '', filterAgentId === agent.id ? 'text-[var(--teal)] font-medium' : 'text-[var(--fg-2)]', 'px-3 py-2 w-full text-left text-xs font-mono']"
              >{{ agent.id }}</button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <!-- Interface selector -->
      <Menu v-if="interfaceList.length > 0" as="div" class="relative">
        <MenuButton class="an-sel">
          {{ filterInterfaceName || 'All Interfaces' }}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M6 9l6 6 6-6"/></svg>
        </MenuButton>
        <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
          <MenuItems class="absolute z-10 mt-1 max-h-60 w-48 overflow-auto rounded-xl bg-[var(--card)] border border-[var(--line)] py-1 text-sm shadow-lg focus:outline-none">
            <MenuItem v-slot="{ active }">
              <button
                @click="setFilterInterface(null)"
                :class="[active ? 'bg-[var(--surface-2)]' : '', !filterInterfaceName ? 'text-[var(--teal)] font-medium' : 'text-[var(--fg-2)]', 'px-3 py-2 w-full text-left text-xs font-mono']"
              >All Interfaces</button>
            </MenuItem>
            <MenuItem v-for="iface in interfaceList" :key="iface" v-slot="{ active }">
              <button
                @click="setFilterInterface(iface)"
                :class="[active ? 'bg-[var(--surface-2)]' : '', filterInterfaceName === iface ? 'text-[var(--teal)] font-medium' : 'text-[var(--fg-2)]', 'px-3 py-2 w-full text-left text-xs font-mono']"
              >{{ iface }}</button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <!-- Peer selector -->
      <Menu as="div" class="relative">
        <MenuButton class="an-sel">
          {{ selectedPeerId === 'all' ? 'All Peers' : (peers.find(p => p.id === selectedPeerId)?.peer_name || 'Peer') }}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M6 9l6 6 6-6"/></svg>
        </MenuButton>
        <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
          <MenuItems class="absolute z-10 mt-1 max-h-60 w-64 overflow-auto rounded-xl bg-[var(--card)] border border-[var(--line)] py-1 text-sm shadow-lg focus:outline-none">
            <MenuItem v-slot="{ active }">
              <button
                @click="handlePeerChange('all')"
                :class="[active ? 'bg-[var(--surface-2)]' : '', selectedPeerId === 'all' ? 'text-[var(--teal)] font-medium' : 'text-[var(--fg-2)]', 'px-3 py-2 w-full text-left text-xs font-mono']"
              >All Peers</button>
            </MenuItem>
            <MenuItem v-for="peer in filteredPeerOptions" :key="peer.id" v-slot="{ active }">
              <button
                @click="handlePeerChange(peer.id)"
                :class="[active ? 'bg-[var(--surface-2)]' : '', selectedPeerId === peer.id ? 'text-[var(--teal)] font-medium' : 'text-[var(--fg-2)]', 'px-3 py-2 w-full text-left text-xs font-mono']"
              >
                <div class="flex items-center justify-between">
                  <span class="truncate">{{ peer.peer_name || 'Unnamed' }}</span>
                  <span :class="[peer.is_connected ? 'text-[var(--teal)]' : 'text-[var(--fg-4)]', 'ml-1 text-[10px] font-mono']">{{ peer.is_connected ? 'ON' : 'OFF' }}</span>
                </div>
              </button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <!-- Peer search -->
      <span class="an-search">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7"/><path d="M21 21l-4-4"/></svg>
        <input v-model="peerSearchQuery" placeholder="Search peers...">
      </span>

      <div class="an-spacer"></div>

      <!-- Time segment -->
      <div class="timeseg">
        <button
          v-for="option in timeRangeOptions"
          :key="option.value"
          @click="timeRange = option.value"
          :class="timeRange === option.value ? 'on' : ''"
        >{{ option.label }}</button>
      </div>

      <!-- Refresh -->
      <button class="iconbtn" @click="loadMetrics()" :disabled="isLoading" :style="isLoading ? 'opacity:.5;cursor:not-allowed' : ''">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"
          :style="isLoading ? 'animation:spin 1s linear infinite' : ''">
          <path d="M3 12a9 9 0 0 1 15-6.7L21 8M21 3v5h-5"/>
        </svg>
      </button>

      <!-- Data source badge: reflects adaptive table selection (raw vs aggregated) -->
      <span class="an-agg" :class="{ raw: isRawData }">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M4 19V5M4 19h16M8 15v-4M12 15V8M16 15v-2"/></svg>
        {{ isRawData ? 'Raw Data' : 'Aggregated Data' }}
      </span>
    </div>

    <p v-if="loadError" class="mb-3 text-sm" style="color:var(--danger-fg)">The data could not be loaded: {{ loadError }}</p>

    <!-- KPI row 1: 4 cards -->
    <div class="dx-kpis">
      <!-- Total Peer Traffic -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Total Peer Traffic</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M7 7h11l-3-3M17 17H6l3 3"/></svg>
          </span>
        </div>
        <div class="v">{{ formatBytes(aggregatedMetrics.total_traffic_bytes) }}</div>
        <div class="d">Data transfer</div>
      </div>

      <!-- Active Connections -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Active Connections</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M5 12.5a10 10 0 0 1 14 0M8 15.5a6 6 0 0 1 8 0"/></svg>
          </span>
        </div>
        <div class="v">{{ aggregatedMetrics.active_connections }}</div>
        <div class="d">Connected peers</div>
      </div>

      <!-- Avg Handshake -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Avg Handshake</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg>
          </span>
        </div>
        <div class="v">{{ formatDuration(aggregatedMetrics.avg_handshake_age_seconds) }}</div>
        <div class="d">Last handshake age</div>
      </div>

      <!-- Connection Stability -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Connection Stability</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M13 2L4 14h7l-1 8 9-12h-7z"/></svg>
          </span>
        </div>
        <div class="v" style="color:var(--teal)">{{ aggregatedMetrics.connection_stability.toFixed(1) }}%</div>
        <div class="d">Share of time connected</div>
      </div>
    </div>

    <!-- KPI row 2: RX / TX -->
    <div class="dx-kpis kpi2">
      <!-- Total RX -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Total RX</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 4v12M7 11l5 5 5-5"/></svg>
          </span>
        </div>
        <div class="v">{{ formatBytes(aggregatedMetrics.total_rx_bytes) }}</div>
        <div class="d">Received data</div>
      </div>

      <!-- Total TX -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Total TX</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 20V8M7 13l5-5 5 5"/></svg>
          </span>
        </div>
        <div class="v">{{ formatBytes(aggregatedMetrics.total_tx_bytes) }}</div>
        <div class="d">Transmitted data</div>
      </div>
    </div>

    <!-- Chart grid: 4 cards -->
    <div class="ch-grid">
      <!-- Peer traffic over time -->
      <div class="ch-card">
        <div class="chh"><h3>Peer traffic over time</h3></div>
        <div v-if="isLoading" class="echart flex items-center justify-center">
          <div class="animate-spin rounded-full h-10 w-10 border-b-2" style="border-color:var(--teal)"></div>
        </div>
        <div v-else-if="trafficData && trafficData.length > 0" class="echart">
          <PeerTrafficChart :data="trafficData" :time-range="timeRange" style="width:100%;height:100%" />
        </div>
        <div v-else class="echart flex items-center justify-center" style="font-size:13px;color:var(--fg-4)">
          No traffic data available
        </div>
      </div>

      <!-- Peer bandwidth over time -->
      <div class="ch-card">
        <div class="chh"><h3>Peer bandwidth over time</h3></div>
        <div v-if="isLoading" class="echart flex items-center justify-center">
          <div class="animate-spin rounded-full h-10 w-10 border-b-2" style="border-color:var(--teal)"></div>
        </div>
        <div v-else-if="trafficData && trafficData.length > 0" class="echart">
          <PeerBandwidthChart :data="trafficData" :time-range="timeRange" :bucket-seconds="bucketSeconds(dataSource?.type)" style="width:100%;height:100%" />
        </div>
        <div v-else class="echart flex items-center justify-center" style="font-size:13px;color:var(--fg-4)">
          No bandwidth data available
        </div>
      </div>

      <!-- Last handshake distribution -->
      <div class="ch-card">
        <div class="chh"><h3>Last handshake distribution</h3></div>
        <div v-if="isLoading" class="echart flex items-center justify-center">
          <div class="animate-spin rounded-full h-10 w-10 border-b-2" style="border-color:var(--teal)"></div>
        </div>
        <div v-else-if="displayPeers && displayPeers.length > 0" class="echart">
          <PeerHandshakeDistribution :data="displayPeers" style="width:100%;height:100%" />
        </div>
        <div v-else class="echart flex items-center justify-center" style="font-size:13px;color:var(--fg-4)">
          No handshake data available
        </div>
      </div>

      <!-- Connection stability -->
      <div class="ch-card">
        <div class="chh"><h3>Connection stability</h3></div>
        <div v-if="isLoading" class="echart flex items-center justify-center">
          <div class="animate-spin rounded-full h-10 w-10 border-b-2" style="border-color:var(--teal)"></div>
        </div>
        <div v-else-if="connectionHistory && connectionHistory.length > 0" class="echart">
          <PeerUptimeHeatmap :data="connectionHistory" :time-range="timeRange" style="width:100%;height:100%" />
        </div>
        <div v-else class="echart flex items-center justify-center" style="font-size:13px;color:var(--fg-4)">
          No uptime data available
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, watch, onMounted } from 'vue'
import { usePersistedRef } from '@/composables/usePersistedRef'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  ChevronUpDownIcon,
  ChevronDownIcon,
  ChevronUpIcon,
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'
import { bucketSeconds } from '@/utils/trafficRate'
import PeerTrafficChart from './PeerTrafficChart.vue'
import PeerBandwidthChart from './PeerBandwidthChart.vue'
import PeerUptimeHeatmap from './PeerUptimeHeatmap.vue'
import PeerHandshakeDistribution from './PeerHandshakeDistribution.vue'

const props = defineProps({
  // Changes when the page is refreshed.
  refreshToken: {
    type: Number,
    default: 0
  },
  agentId: {
    type: String,
    required: false,
    default: null
  },
  agents: {
    type: Array,
    required: false,
    default: () => []
  },
  selectedAgent: {
    type: String,
    required: false,
    default: null
  }
})

const emit = defineEmits(['agent-changed'])

// State
const timeRange = usePersistedRef('privycs:analytics-peer-range', '1h')
const isLoading = ref(false)
const metricsData = ref(null)
const trafficData = ref(null)
const peersData = ref([])
const connectionHistory = ref([])
const dataSource = ref(null)
const adaptiveMetadata = ref(null)
const isRawData = computed(() => {
  const t = adaptiveMetadata.value?.table_type
  return t === 'raw' || t === '1min'
})

// Peer selection
const peers = ref([])
const selectedPeerId = ref('all')

// Cascading filter state
const agentList = ref([])
const filterAgentId = ref(null)
const filterInterfaceName = ref(null)
const peerSearchQuery = ref('')

// Sorting state
const sortColumn = ref(null)
const sortOrder = ref(null)

// Time range options
const timeRangeOptions = [
  { value: '1h', label: '1H' },
  { value: '1d', label: '1D' },
  { value: '1w', label: '1W' },
  { value: '1m', label: '1M' },
  { value: '1y', label: '1Y' }
]

// Peers filtered by agent/interface selection (used for stat cards and table)
const displayPeers = computed(() => {
  let filtered = peersData.value || []
  if (filterAgentId.value) {
    filtered = filtered.filter(p => p.agent_id === filterAgentId.value)
  }
  if (filterInterfaceName.value) {
    filtered = filtered.filter(p => p.interface_name === filterInterfaceName.value)
  }
  return filtered
})

// Computed aggregated metrics — always from API (API now handles agent/interface filtering)
const aggregatedMetrics = computed(() => {
  if (!metricsData.value) {
    return { total_traffic_bytes: 0, active_connections: 0, avg_handshake_age_seconds: 0, connection_stability: 0, total_rx_bytes: 0, total_tx_bytes: 0 }
  }
  return {
    total_traffic_bytes: metricsData.value.total_traffic_bytes || 0,
    active_connections: metricsData.value.active_connections || 0,
    avg_handshake_age_seconds: metricsData.value.avg_handshake_age_seconds || 0,
    connection_stability: metricsData.value.connection_stability || 0,
    total_rx_bytes: metricsData.value.total_rx_bytes || 0,
    total_tx_bytes: metricsData.value.total_tx_bytes || 0
  }
})

// Sorted peers for table (uses displayPeers which respects agent/interface filters)
const sortedPeers = computed(() => {
  if (!displayPeers.value || displayPeers.value.length === 0) {
    return []
  }

  let sorted = [...displayPeers.value]

  if (sortColumn.value && sortOrder.value) {
    sorted.sort((a, b) => {
      let aVal = a[sortColumn.value]
      let bVal = b[sortColumn.value]

      // Handle null/undefined values
      if (aVal === null || aVal === undefined) return 1
      if (bVal === null || bVal === undefined) return -1

      // For string comparison (peer_name, interface_name)
      if (typeof aVal === 'string') {
        aVal = aVal.toLowerCase()
        bVal = bVal.toLowerCase()
      }

      // For boolean comparison (is_connected)
      if (typeof aVal === 'boolean') {
        aVal = aVal ? 1 : 0
        bVal = bVal ? 1 : 0
      }

      // For date comparison (last_handshake)
      if (sortColumn.value === 'last_handshake') {
        aVal = aVal ? new Date(aVal).getTime() : 0
        bVal = bVal ? new Date(bVal).getTime() : 0
      }

      if (sortOrder.value === 'asc') {
        return aVal > bVal ? 1 : aVal < bVal ? -1 : 0
      } else {
        return aVal < bVal ? 1 : aVal > bVal ? -1 : 0
      }
    })
  }

  return sorted
})

// Format bytes
function formatBytes(bytes) {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return (bytes / Math.pow(k, i)).toFixed(1) + ' ' + sizes[i]
}

// Format duration (seconds to human-readable)
function formatDuration(seconds) {
  if (seconds === 0) return '0s'
  if (seconds < 60) return seconds.toFixed(0) + 's'
  if (seconds < 3600) return (seconds / 60).toFixed(0) + 'm'
  if (seconds < 86400) return (seconds / 3600).toFixed(1) + 'h'
  return (seconds / 86400).toFixed(1) + 'd'
}

// Format timestamp
function formatTimestamp(timestamp) {
  if (!timestamp) return tr('Never')
  const date = new Date(timestamp)
  const now = new Date()
  const diffSeconds = Math.floor((now - date) / 1000)
  return tr('{0} ago', [formatDuration(diffSeconds)])
}

// Sort function (3-state: asc -> desc -> null)
function sortBy(column) {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') {
      sortOrder.value = 'desc'
    } else if (sortOrder.value === 'desc') {
      sortColumn.value = null
      sortOrder.value = null
    }
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

// Derived interface list from loaded peers, filtered by selected agent
const interfaceList = computed(() => {
  let filtered = peers.value
  if (filterAgentId.value) {
    filtered = filtered.filter(p => p.agent_id === filterAgentId.value)
  }
  const names = new Set(filtered.map(p => p.interface_name).filter(Boolean))
  return [...names].sort()
})

// Filtered peer options for the peer dropdown (cascading: agent -> interface -> text search)
const filteredPeerOptions = computed(() => {
  let filtered = peers.value
  if (filterAgentId.value) {
    filtered = filtered.filter(p => p.agent_id === filterAgentId.value)
  }
  if (filterInterfaceName.value) {
    filtered = filtered.filter(p => p.interface_name === filterInterfaceName.value)
  }
  if (peerSearchQuery.value) {
    const q = peerSearchQuery.value.toLowerCase()
    filtered = filtered.filter(p => (p.peer_name || '').toLowerCase().includes(q) || String(p.id ?? '').includes(q))
  }
  return [...filtered].sort((a, b) =>
    String(a.peer_name || '').localeCompare(String(b.peer_name || ''), undefined, { sensitivity: 'base', numeric: true })
  )
})

const sortedAgentList = computed(() =>
  [...agentList.value].sort((a, b) =>
    String(a.id).localeCompare(String(b.id), undefined, { sensitivity: 'base', numeric: true })
  )
)

// Filter setters with cascade reset — reload data from API with new filter
function setFilterAgent(agentId) {
  filterAgentId.value = agentId
  filterInterfaceName.value = null
  if (selectedPeerId.value !== 'all') {
    const stillVisible = filteredPeerOptions.value.some(p => p.id === selectedPeerId.value)
    if (!stillVisible) selectedPeerId.value = 'all'
  }
  loadMetrics()
}

function setFilterInterface(ifaceName) {
  filterInterfaceName.value = ifaceName
  if (selectedPeerId.value !== 'all') {
    const stillVisible = filteredPeerOptions.value.some(p => p.id === selectedPeerId.value)
    if (!stillVisible) selectedPeerId.value = 'all'
  }
  loadMetrics()
}

// Load agent list for filter dropdown — auto-select first agent
async function loadAgents() {
  // Use the parent's already-filtered agents prop (single source of truth) instead of
  // re-fetching /api/v1/agents in every tab. The parent excludes the system pseudo-agent.
  agentList.value = props.agents || []
  if (!filterAgentId.value && agentList.value.length > 0) {
    filterAgentId.value = agentList.value[0].id
  }
}

// Load peers list from analytics API
async function loadPeers() {
  try {
    // Load initial peer list to populate dropdown
    const params = new URLSearchParams({ time_range: '1h' })
    const response = await apiRequest(`/api/v1/analytics/peer-metrics?${params}`)

    // Extract peers from analytics response
    if (response?.peers && Array.isArray(response.peers)) {
      peers.value = response.peers
    } else {
      peers.value = []
    }
  } catch (error) {
    console.error('Failed to load peers:', error)
    peers.value = []
  }
}

// Handle peer change
function handlePeerChange(peerId) {
  selectedPeerId.value = peerId
  loadMetrics()
}

// Load metrics data
let latestRequest = 0
const loadError = ref('')
async function loadMetrics() {
  const request = ++latestRequest
  isLoading.value = true
  try {
    // Build query params with filter support
    const params = new URLSearchParams({
      time_range: timeRange.value
    })
    if (selectedPeerId.value !== 'all') {
      params.append('peer_id', selectedPeerId.value)
    }
    if (filterAgentId.value) {
      params.append('agent_id', filterAgentId.value)
    }
    if (filterInterfaceName.value) {
      params.append('interface_name', filterInterfaceName.value)
    }

    // Fetch peer analytics data
    const response = await apiRequest(`/api/v1/analytics/peer-metrics?${params}`)

    if (request !== latestRequest) return
    loadError.value = ''
    metricsData.value = response?.metrics || null
    trafficData.value = response?.traffic || []
    peersData.value = response?.peers || []
    connectionHistory.value = response?.connection_history || []
    dataSource.value = response?.data_source || null

    // Build adaptive metadata for badge
    if (response?.data_source) {
      const ds = response.data_source
      const granularityMap = {
        'raw': tr('1 minute'),
        'hourly': tr('1 hour'),
        'daily': tr('1 day')
      }
      adaptiveMetadata.value = {
        table_name: ds.table_name,
        table_type: ds.type,
        granularity: granularityMap[ds.type] || ds.type,
        rows_returned: ds.data_points,
        reason: tr('{0} data points', [ds.data_points.toLocaleString()])
      }
    }
  } catch (error) {
    if (request !== latestRequest) return
    loadError.value = apiErrorText(error)
    connectionHistory.value = []
    metricsData.value = null
    trafficData.value = []
    peersData.value = []
  } finally {
    if (request === latestRequest) isLoading.value = false
  }
}

// Watch time range changes
// Re-sync the dropdown whenever the parent's filtered agents prop changes/populates.
watch(() => props.agents, loadAgents)

watch(() => props.refreshToken, () => {
  loadPeers()
  loadMetrics()
})

watch(timeRange, () => {
  loadMetrics()
})

// Initialize on mount
onMounted(async () => {
  await Promise.all([loadAgents(), loadPeers()])
  loadMetrics()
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

/* --- spin keyframe for refresh icon --- */
@keyframes spin { to { transform: rotate(360deg); } }

/* --- table helpers --- */
.tbl-th{padding:10px 16px;text-align:left;font-family:var(--mono);font-size:11px;letter-spacing:.06em;text-transform:uppercase;color:var(--fg-3);font-weight:500;white-space:nowrap}
.tbl-sort-btn{display:inline-flex;align-items:center;gap:4px;background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;letter-spacing:inherit;text-transform:inherit;padding:0}
.tbl-row{border-top:1px solid var(--line)}
.tbl-row:hover{background:var(--surface-2)}
.tbl-td{padding:12px 16px;white-space:nowrap}
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.mono-cell.fg{color:var(--fg);font-weight:600}
.mono-cell.teal{color:var(--teal)}
.mono-cell.amber{color:#f5b942}
.conn-badge{font-family:var(--mono);font-size:11px;font-weight:600;color:#22c55e;background:rgba(34,197,94,.12);border:1px solid rgba(34,197,94,.3);border-radius:9999px;padding:4px 12px;display:inline-flex;align-items:center}
.conn-badge.off{color:var(--fg-3);background:rgba(120,130,140,.12);border-color:var(--line)}
</style>
