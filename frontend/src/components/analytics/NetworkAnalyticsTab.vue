<template>
  <div>
    <!-- Toolbar -->
    <div class="an-tools">
      <!-- Agent selector (Headless UI Menu) -->
      <Menu as="div" class="relative">
        <MenuButton class="an-sel">
          {{ localSelectedAgent || 'Select Agent' }}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M6 9l6 6 6-6"/></svg>
        </MenuButton>
        <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
          <MenuItems class="absolute z-10 mt-1 max-h-60 w-56 overflow-auto rounded-xl bg-[var(--card)] py-1 text-sm shadow-lg ring-1 ring-black/5 focus:outline-none border border-[var(--line-2)]">
            <MenuItem v-for="agent in sortedAgents" :key="agent.id" v-slot="{ active }">
              <button
                @click="$emit('agent-changed', agent.id); handleAgentChange(agent.id)"
                :class="[
                  active ? 'bg-[var(--surface-2)]' : '',
                  localSelectedAgent === agent.id ? 'text-[var(--teal)] font-semibold' : 'text-[var(--fg-2)]',
                  'px-3 py-2 w-full text-left font-mono text-xs'
                ]"
              >{{ agent.id }}</button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <div class="an-spacer"></div>

      <!-- Time-range segmented control -->
      <div class="timeseg">
        <button
          v-for="option in timeRangeOptions"
          :key="option.value"
          :class="timeRange === option.value ? 'on' : ''"
          @click="timeRange = option.value"
        >{{ option.label }}</button>
      </div>

      <!-- Refresh icon button -->
      <button class="iconbtn" @click="loadMetrics()" :disabled="isLoading" aria-label="Refresh">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"
             :class="{ 'animate-spin': isLoading }">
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

    <!-- KPI row 1: 4 cards -->
    <div class="dx-kpis">
      <!-- Total Traffic -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Total Traffic</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M7 7h11l-3-3M17 17H6l3 3"/>
            </svg>
          </span>
        </div>
        <div class="v">{{ formatBytes(aggregatedMetrics.total_traffic_bytes) }}</div>
        <div class="d">Physical interfaces, VPN not counted twice</div>
      </div>

      <!-- Avg Bandwidth -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Avg Bandwidth</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M5 12.5a10 10 0 0 1 14 0M8 15.5a6 6 0 0 1 8 0M2 9.5a14 14 0 0 1 20 0"/>
            </svg>
          </span>
        </div>
        <div class="v">{{ formatBandwidth(aggregatedMetrics.avg_bandwidth_mbps) }}</div>
        <div class="d">Network throughput</div>
      </div>

      <!-- Active Interfaces -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Active Interfaces</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <rect x="4" y="4" width="16" height="7" rx="1.5"/>
              <rect x="4" y="14" width="16" height="6" rx="1.5"/>
            </svg>
          </span>
        </div>
        <div class="v">{{ formatNumber(aggregatedMetrics.active_interfaces) }}</div>
        <div class="d">Network interfaces</div>
      </div>

      <!-- Network Efficiency -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Network Efficiency</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M13 2L4 14h7l-1 8 9-12h-7z"/>
            </svg>
          </span>
        </div>
        <div class="v">{{ aggregatedMetrics.network_efficiency.toFixed(0) }}</div>
        <div class="d">Packets per megabyte</div>
      </div>
    </div>

    <!-- KPI row 2: RX / TX -->
    <div class="dx-kpis kpi2">
      <!-- Total RX -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Total RX</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M12 4v12M7 11l5 5 5-5M5 20h14"/>
            </svg>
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
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M12 20V8M7 13l5-5 5 5M5 4h14"/>
            </svg>
          </span>
        </div>
        <div class="v">{{ formatBytes(aggregatedMetrics.total_tx_bytes) }}</div>
        <div class="d">Transmitted data</div>
      </div>
    </div>

    <!-- Chart grid: traffic + bandwidth -->
    <div class="ch-grid">
      <!-- Network traffic over time -->
      <div class="ch-card">
        <div class="chh"><h3>Network traffic over time</h3></div>
        <div class="echart">
          <NetworkTrafficChart
            v-if="!isLoading && trafficData && trafficData.length > 0"
            :data="trafficData"
            :time-range="timeRange"
            :bucket-seconds="bucketSeconds(metricsData?.table_used)"
          />
          <div v-else-if="isLoading" class="h-full flex items-center justify-center" style="min-height:200px">
            <div class="animate-spin rounded-full h-10 w-10 border-b-2 border-[var(--teal)]"></div>
          </div>
          <div v-else class="h-full flex items-center justify-center text-[var(--fg-4)] text-xs" style="min-height:200px">
            No traffic data available
          </div>
        </div>
      </div>

      <!-- Network bandwidth over time -->
      <div class="ch-card">
        <div class="chh"><h3>Network bandwidth over time</h3></div>
        <div class="echart">
          <NetworkBandwidthChart
            v-if="!isLoading && trafficData && trafficData.length > 0"
            :data="trafficData"
            :time-range="timeRange"
          />
          <div v-else-if="isLoading" class="h-full flex items-center justify-center" style="min-height:200px">
            <div class="animate-spin rounded-full h-10 w-10 border-b-2 border-[var(--teal)]"></div>
          </div>
          <div v-else class="h-full flex items-center justify-center text-[var(--fg-4)] text-xs" style="min-height:200px">
            No bandwidth data available
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { usePersistedRef } from '@/composables/usePersistedRef'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  ArrowsRightLeftIcon,
  SignalIcon,
  ServerIcon,
  BoltIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon,
  ArrowPathIcon,
  ChevronDownIcon
} from '@heroicons/vue/24/outline'
import NetworkTrafficChart from './NetworkTrafficChart.vue'
import NetworkBandwidthChart from './NetworkBandwidthChart.vue'
import { getNetworkMetrics, getNetworkTraffic, getNetworkInterfaces } from '@/services/analyticsApi'
import { apiErrorText } from '@/utils/apiErrorText'
import { bucketSeconds } from '@/utils/trafficRate'
import AppTooltip from '@/components/ui/AppTooltip.vue'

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
    default: () => []
  },
  selectedAgent: {
    type: String,
    default: null
  }
})

const emit = defineEmits(['agent-changed'])

const sortedAgents = computed(() =>
  [...(props.agents ?? [])].sort((a, b) =>
    String(a.id).localeCompare(String(b.id), undefined, { sensitivity: 'base', numeric: true })
  )
)

// State
const timeRange = usePersistedRef('privycs:analytics-network-range', '1h')
const isLoading = ref(false)
const metricsData = ref(null)
const trafficData = ref(null)
const interfacesData = ref(null)
const adaptiveMetadata = ref(null)
const isRawData = computed(() => {
  const t = adaptiveMetadata.value?.table_type
  return t === 'raw' || t === '1min'
})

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
  // Use the parent's already-filtered agents prop (single source of truth) instead of
  // re-fetching /api/v1/agents in every tab. The parent excludes the system pseudo-agent.
  agents.value = props.agents || []

  // Auto-select first agent if none selected
  if (!localSelectedAgent.value && agents.value.length > 0) {
    localSelectedAgent.value = agents.value[0].id
  }
}

// Handle agent change
function handleAgentChange(newAgentId) {
  localSelectedAgent.value = newAgentId
  loadMetrics()
}

// Load metrics data. A late answer to an older selection is dropped.
let latestRequest = 0
const loadError = ref('')
async function loadMetrics() {
  if (!localSelectedAgent.value) return

  const request = ++latestRequest
  isLoading.value = true
  try {
    const [metrics, traffic, interfaces] = await Promise.all([
      getNetworkMetrics(localSelectedAgent.value, timeRange.value, false),
      getNetworkTraffic(localSelectedAgent.value, timeRange.value, false),
      getNetworkInterfaces(localSelectedAgent.value, timeRange.value, false)
    ])

    if (request !== latestRequest) return
    loadError.value = ''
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
      reason: tr('Query took {0}ms', [metrics?.query_time_ms || 0])
    }
  } catch (error) {
    if (request !== latestRequest) return
    loadError.value = apiErrorText(error)
    metricsData.value = null
    trafficData.value = null
    interfacesData.value = null
  } finally {
    if (request === latestRequest) isLoading.value = false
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
// Re-sync the dropdown whenever the parent's filtered agents prop changes/populates.
watch(() => props.agents, loadAgents)

watch(() => props.refreshToken, loadMetrics)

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
</style>
