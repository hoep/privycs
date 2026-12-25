<template>
  <div>
    <!-- Toolbar -->
    <div class="dx-tb">
      <div class="agsel">
        <label>VPN Agent:</label>
        <div style="min-width:250px">
          <AppListbox
            v-model="selectedAgent"
            @update:model-value="selectAgent"
            :options="[{ value: 'all', label: 'All Agents (Consolidated)' }].concat(agents.map(a => ({ value: a.agent_id, label: a.agent_id })))"
          />
        </div>
      </div>
      <div class="tbr">
        <div class="seg">
          <button
            v-for="option in timeRangeOptions"
            :key="option.value"
            :class="timeRange === option.value ? 'on' : ''"
            @click="changeTimeRange(option.value)"
          >{{ option.label }}</button>
        </div>
        <AppTooltip text="Refresh data">
          <button
            class="dx-site-act cfg"
            @click="loadAllData()"
            :disabled="isLoading"
            aria-label="Refresh data"
          >
            <ArrowPathIcon :class="['h-4 w-4', { 'animate-spin': isLoading }]" />
          </button>
        </AppTooltip>
        <AdaptiveTableBadge :metadata="adaptiveMetadata" />
      </div>
    </div>

    <!-- KPI tiles — single agent only -->
    <div v-if="selectedAgent && selectedAgent !== 'all' && agentStats" class="stats">
      <!-- Gateway Latency -->
      <div class="stat">
        <div class="lab">
          <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="m3.75 13.5 10.5-11.25L12 10.5h8.25L9.75 21.75 12 13.5H3.75Z" /></svg>
          Gateway Latency
        </div>
        <div class="v">{{ formatLatency(agentStats.latency_ms) }}</div>
        <div class="d">To gateway server</div>
      </div>
      <!-- CPU Usage -->
      <div class="stat">
        <div class="lab">
          <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M21.75 17.25v-.228a4.5 4.5 0 0 0-.12-1.03l-2.268-9.64a3.375 3.375 0 0 0-3.285-2.602H7.923a3.375 3.375 0 0 0-3.285 2.602l-2.268 9.64a4.5 4.5 0 0 0-.12 1.03v.228m19.5 0a3 3 0 0 1-3 3H5.25a3 3 0 0 1-3-3m19.5 0a3 3 0 0 0-3-3H5.25a3 3 0 0 0-3 3m16.5 0h.008v.008h-.008v-.008Zm-3 0h.008v.008h-.008v-.008Z" /></svg>
          CPU Usage
        </div>
        <div class="v">{{ formatPercent(agentStats.cpu_usage_percent) }}</div>
        <div class="d">System load</div>
      </div>
      <!-- Memory Usage -->
      <div class="stat">
        <div class="lab">
          <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M6.429 9.75 2.25 12l4.179 2.25m0-4.5 5.571 3 5.571-3m-11.142 0L2.25 7.5 12 2.25l9.75 5.25-4.179 2.25m0 0L21.75 12l-4.179 2.25m0 0 4.179 2.25L12 21.75 2.25 16.5l4.179-2.25m11.142 0-5.571 3-5.571-3" /></svg>
          Memory Usage
        </div>
        <div class="v">{{ formatPercent(agentStats.memory_usage_percent) }}</div>
        <div class="d">RAM usage</div>
      </div>
      <!-- VPN Connections -->
      <div class="stat">
        <div class="lab">
          <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M7.5 21 3 16.5m0 0L7.5 12M3 16.5h13.5m0-13.5L21 7.5m0 0L16.5 12M21 7.5H7.5" /></svg>
          VPN Connections
        </div>
        <div class="v">{{ agentStats.vpn_active_connections || 0 }}</div>
        <div class="d">Active / {{ agentStats.vpn_total_peers || 0 }} peers</div>
      </div>
    </div>

    <!-- Health Ranking panel -->
    <div class="panel">
      <div class="ph">
        <div>
          <span class="hl"><span class="gi"><ChartBarIcon /></span> All Agents Health Ranking</span>
          <div style="font-size:12px;color:var(--fg-3);margin-top:3px">VPN agents ranked by weighted health score (lower is better)</div>
        </div>
      </div>
      <SiteHealthRanking :rankings="allAgentsRanking" :is-loading="isLoading" />
      <div class="dx-hscore">
        <span class="lab">Health Score:</span>
        <div class="lg">
          <i style="color:var(--teal)">0–20 Optimal</i>
          <i style="color:#7fd0ff">20–40 Good</i>
          <i style="color:var(--warn-fg)">40–70 Degraded</i>
          <i style="color:var(--danger-fg)">70+ Critical</i>
        </div>
      </div>
    </div>

    <!-- Latency chart panel — single agent only -->
    <div v-if="selectedAgent && selectedAgent !== 'all'" class="panel">
      <div class="ph">
        <span class="hl"><span class="gi"><BoltIcon /></span> {{ selectedAgent || 'Agent' }} &rarr; Gateway Latency Over Time</span>
        <span class="more mono" style="cursor:default">{{ timeRange }}</span>
      </div>
      <div class="pb">
        <SiteLatencyChart
          v-if="latencyHistory.length > 0"
          :history="latencyHistory"
          :time-range="timeRange"
        />
        <div v-else class="empty">
          <div class="ic">
            <ChartBarIcon />
          </div>
          <p>No latency data available for this agent</p>
        </div>
      </div>
    </div>

    <!-- Loading overlay -->
    <div v-if="isLoading" class="fixed inset-0 bg-overlay flex items-center justify-center z-50">
      <div class="bg-surface rounded-lg p-6 shadow-xl">
        <div class="flex items-center space-x-3">
          <svg class="animate-spin h-6 w-6 text-primary-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          <span class="text-text-secondary">Loading site health data...</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  ChevronUpDownIcon,
  CheckIcon,
  ArrowPathIcon,
  BoltIcon,
  ExclamationTriangleIcon,
  ServerIcon,
  StarIcon,
  ChartBarIcon
} from '@heroicons/vue/24/outline'
import SiteHealthRanking from '@/components/servers/SiteHealthRanking.vue'
import SiteLatencyChart from '@/components/servers/SiteLatencyChart.vue'
import AdaptiveTableBadge from '@/components/ui/AdaptiveTableBadge.vue'
import { apiRequest } from '@/config/api'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import { usePersistedRef } from '@/composables/usePersistedRef'

// State
const isLoading = ref(false)
const selectedAgent = ref(null) // Selected agent ID for detail view
const timeRange = usePersistedRef('privycs:sites-health-range', '1h')
const agents = ref([]) // List of all available agents
const allAgentsRanking = ref([]) // Health ranking for ALL agents
const agentStats = ref(null) // Stats for selected agent
const latencyHistory = ref([]) // Latency history for selected agent
const latencyTableUsed = ref(null) // Which table was used for latency data

// Time range options (exact match with Analytics)
const timeRangeOptions = [
  { label: '1H', value: '1h' },
  { label: '6H', value: '6h' },
  { label: '1D', value: '1d' },
  { label: '1W', value: '1w' },
  { label: '1M', value: '1m' },
  { label: '1Y', value: '1y' }
]

// Helper to determine aggregation tier from time range
function getTimeRangeMs(range) {
  const ranges = {
    '1h': 1 * 60 * 60 * 1000,
    '6h': 6 * 60 * 60 * 1000,
    '1d': 24 * 60 * 60 * 1000,
    '1w': 7 * 24 * 60 * 60 * 1000,
    '1m': 30 * 24 * 60 * 60 * 1000,
    '1y': 365 * 24 * 60 * 60 * 1000
  }
  return ranges[range] || ranges['1h']
}

// Adaptive metadata for table badge
const adaptiveMetadata = computed(() => {
  if (!latencyTableUsed.value) return null

  const tableTypeMap = {
    'site_gateway_latency': { type: 'raw', granularity: tr('Real-time data') },
    'site_gateway_latency_1min': { type: '1min', granularity: tr('1-minute intervals') },
    'site_gateway_latency_5min': { type: '5min', granularity: tr('5-minute intervals') },
    'site_gateway_latency_hourly': { type: 'hourly', granularity: tr('Hourly intervals') },
    'site_gateway_latency_daily': { type: 'daily', granularity: tr('Daily intervals') }
  }

  const config = tableTypeMap[latencyTableUsed.value]
  if (!config) return null

  return {
    table_type: config.type,
    table_name: latencyTableUsed.value,
    granularity: config.granularity,
    reason: tr('Optimized for {0} time range', [timeRange.value])
  }
})

// Methods
function formatLatency(ms) {
  if (ms === null || ms === undefined) return 'N/A'
  if (ms < 1) return `${(ms * 1000).toFixed(0)}μs`
  if (ms < 1000) return `${ms.toFixed(1)}ms`
  return `${(ms / 1000).toFixed(2)}s`
}

function formatPercent(value) {
  if (value === null || value === undefined) return 'N/A'
  return `${value.toFixed(1)}%`
}

// Status badge colors matching SiteHealthRanking.vue footer legend
function getStatusBadgeColor(status) {
  const colors = {
    optimal: 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400',
    good: 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400',
    degraded: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400',
    unavailable: 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400'
  }
  return colors[status] || 'bg-surface-tertiary text-text-tertiary'
}

// Load health ranking for ALL agents - this also populates the agents dropdown
async function loadAllAgentsRanking() {
  try {
    const response = await apiRequest(`/api/v1/sites/health/ranking/all?time_range=${timeRange.value}`)
    allAgentsRanking.value = response?.agents || []

    // FIX: Use agents from health ranking for dropdown (agent_id matches)
    // Keep original status (optimal, good, degraded, unavailable) for correct badge colors
    agents.value = allAgentsRanking.value.map(agent => ({
      agent_id: agent.agent_id,
      hostname: agent.id,
      status: agent.status || 'unknown'
    }))

    // Auto-select "All Agents" by default
    if (!selectedAgent.value) {
      selectedAgent.value = 'all'
    }
  } catch (error) {
    console.error('SiteHealth - Failed to load all agents ranking:', error)
    console.error('SiteHealth - Error details:', error.message, error.stack)
    allAgentsRanking.value = []
    agents.value = []
    // Don't throw - allow component to continue loading
  }
}

// Removed loadAgents() - now using agents from health ranking directly

// Load details for specific agent (stats + latency history)
async function loadAgentDetails() {

  if (!selectedAgent.value || selectedAgent.value === 'all') {
    return
  }

  try {
    // Find agent stats from all agents ranking
    agentStats.value = allAgentsRanking.value.find(a => {
      return a.agent_id === selectedAgent.value
    })


    // Load latency history
    const now = new Date()
    const from = new Date(now - getTimeRangeMs(timeRange.value))

    // Get gateway_id from agent stats
    if (agentStats.value && agentStats.value.gateway_id) {
      const historyResponse = await apiRequest(
        `/api/v1/sites/latency/history?agent_id=${selectedAgent.value}&gateway_id=${agentStats.value.gateway_id}&time_range=${timeRange.value}`
      )
      latencyHistory.value = historyResponse?.data_points || []
      latencyTableUsed.value = historyResponse?.table_used || null
    } else {
      latencyHistory.value = []
      latencyTableUsed.value = null
    }
  } catch (error) {
    console.error('Failed to load agent details:', error)
    latencyHistory.value = []
  }
}

// Select an agent
function selectAgent(agentId) {
  selectedAgent.value = agentId
  loadAgentDetails()
}

// Change the time-range filter: reloads the consolidated ranking (now
// time-range aware) AND the single-agent latency chart, SILENTLY (no loading
// overlay) so the page only updates the data without a full-screen flicker.
async function changeTimeRange(value) {
  timeRange.value = value
  await loadAllAgentsRanking()
  if (selectedAgent.value && selectedAgent.value !== 'all') {
    await loadAgentDetails()
  }
}

// Load all data (agents list + all agents ranking + selected agent details).
// `silent` skips the full-screen loading overlay so periodic/background refreshes
// update the data in place without flicker -- only the first load shows it.
async function loadAllData(silent = false) {
  if (!silent) isLoading.value = true

  // Set timeout to prevent infinite loading
  const timeout = setTimeout(() => {
    console.error('SiteHealth - Loading timeout after 10 seconds')
    isLoading.value = false
  }, 10000)

  try {
    // Load all agents ranking (this also populates the agents dropdown)
    await loadAllAgentsRanking()
    if (selectedAgent.value) {
      await loadAgentDetails()
    }
  } catch (error) {
    console.error('SiteHealth - Failed to load site health data:', error)
  } finally {
    clearTimeout(timeout)
    if (!silent) isLoading.value = false
  }
}

// Auto-refresh every 30 seconds
let refreshInterval = null

onMounted(async () => {
  await loadAllData()
  refreshInterval = setInterval(() => loadAllData(true), 30000)
})

onUnmounted(() => {
  if (refreshInterval) {
    clearInterval(refreshInterval)
  }
})
</script>
