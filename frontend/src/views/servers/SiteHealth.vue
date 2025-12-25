<template>
  <div class="space-y-8">
    <!-- Agent Selector & Controls -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <!-- Agent Selector -->
      <div class="flex items-center gap-3">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300 whitespace-nowrap">
          VPN Agent:
        </label>
        <Menu as="div" class="relative min-w-[300px]">
          <MenuButton class="relative w-full cursor-pointer rounded-lg bg-white dark:bg-gray-800 py-2 pl-3 pr-10 text-left border border-gray-300 dark:border-gray-600 focus:outline-none focus:ring-2 focus:ring-indigo-500">
            <span class="block truncate text-sm text-gray-900 dark:text-gray-100">
              {{ selectedAgent === 'all' ? 'All Agents (Consolidated)' : (selectedAgent ? agents.find(a => a.agent_id === selectedAgent)?.hostname || selectedAgent : 'Select Agent...') }}
            </span>
            <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
              <ChevronUpDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
            </span>
          </MenuButton>
          <transition
            leave-active-class="transition duration-100 ease-in"
            leave-from-class="opacity-100"
            leave-to-class="opacity-0"
          >
            <MenuItems class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-800 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
              <!-- All Agents Option -->
              <MenuItem v-slot="{ active }">
                <button
                  @click="selectAgent('all')"
                  :class="[
                    active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-gray-100',
                    selectedAgent === 'all' ? 'font-bold' : 'font-normal',
                    'relative cursor-pointer select-none py-2 pl-10 pr-4 w-full text-left'
                  ]"
                >
                  <div class="flex items-center justify-between">
                    <div class="flex-1 min-w-0">
                      <span class="block truncate font-semibold">All Agents (Consolidated)</span>
                      <span class="block text-xs truncate opacity-70">View all agents health ranking</span>
                    </div>
                    <span class="ml-2 inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium bg-primary-100 text-primary-800 dark:bg-primary-900/30 dark:text-primary-400">
                      {{ allAgentsRanking.length }}
                    </span>
                  </div>
                  <span v-if="selectedAgent === 'all'" class="absolute inset-y-0 left-0 flex items-center pl-3">
                    <CheckIcon class="h-5 w-5 text-primary-600" aria-hidden="true" />
                  </span>
                </button>
              </MenuItem>

              <!-- Divider -->
              <div class="border-t border-gray-200 dark:border-gray-700 my-1"></div>

              <!-- Individual Agents -->
              <MenuItem v-for="agent in agents" :key="agent.agent_id" v-slot="{ active }">
                <button
                  @click="selectAgent(agent.agent_id)"
                  :class="[
                    active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-gray-100',
                    selectedAgent === agent.agent_id ? 'font-bold' : 'font-normal',
                    'relative cursor-pointer select-none py-2 pl-10 pr-4 w-full text-left'
                  ]"
                >
                  <div class="flex items-center justify-between">
                    <div class="flex-1 min-w-0">
                      <span class="block truncate">{{ agent.hostname }}</span>
                      <span class="block text-xs truncate opacity-70">{{ agent.agent_id }}</span>
                    </div>
                    <span
                      :class="[
                        getStatusBadgeColor(agent.status),
                        'ml-2 inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium capitalize'
                      ]"
                    >
                      {{ agent.status }}
                    </span>
                  </div>
                  <span v-if="selectedAgent === agent.agent_id" class="absolute inset-y-0 left-0 flex items-center pl-3">
                    <CheckIcon class="h-5 w-5 text-primary-600" aria-hidden="true" />
                  </span>
                </button>
              </MenuItem>
            </MenuItems>
          </transition>
        </Menu>
      </div>

      <!-- Time Range & Controls (exact match with Analytics) -->
      <div class="flex items-center gap-4">
        <!-- Time Range Buttons -->
        <div class="flex items-center space-x-1 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg p-0.5">
          <button
            v-for="option in timeRangeOptions"
            :key="option.value"
            @click="timeRange = option.value; loadAgentDetails()"
            :class="[
              timeRange === option.value
                ? 'bg-secondary-600 text-white font-semibold'
                : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
              'px-2.5 py-1.5 text-xs rounded-md transition-all'
            ]"
          >
            {{ option.label }}
          </button>
        </div>

        <!-- Refresh Button -->
        <button
          @click="loadAllData()"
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

        <!-- Adaptive Table Badge (exact match with Analytics) -->
        <AdaptiveTableBadge :metadata="adaptiveMetadata" />
      </div>
    </div>

    <!-- Key Metrics Cards for Selected Agent (only show for individual agent, not for "all") -->
    <div v-if="selectedAgent && selectedAgent !== 'all' && agentStats" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
      <!-- Agent Latency to Gateway -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Gateway Latency</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                {{ formatLatency(agentStats.latency_ms) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                <BoltIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">To gateway server</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-success-500 to-success-600"></div>
      </div>

      <!-- CPU Usage -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">CPU Usage</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                {{ formatPercent(agentStats.cpu_usage_percent) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                <ServerIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">System load</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
      </div>

      <!-- Memory Usage -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Memory Usage</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                {{ formatPercent(agentStats.memory_usage_percent) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                <ServerIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">RAM usage</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
      </div>

      <!-- VPN Connections -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">VPN Connections</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                {{ agentStats.vpn_active_connections || 0 }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                <StarIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Active / {{ agentStats.vpn_total_peers || 0 }} peers</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-warning-500 to-warning-600"></div>
      </div>
    </div>

    <!-- Charts Section -->
    <div class="grid grid-cols-1 gap-6">
      <!-- All Agents Health Ranking Table -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">All Agents Health Ranking</h3>
        <SiteHealthRanking :rankings="allAgentsRanking" :is-loading="isLoading" />
      </div>

      <!-- Latency Over Time Chart for Selected Agent (only show for individual agent, not for "all") -->
      <div v-if="selectedAgent && selectedAgent !== 'all'" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">
          {{ agents.find(a => a.agent_id === selectedAgent)?.hostname || 'Agent' }} → Gateway Latency Over Time
        </h3>
        <SiteLatencyChart
          v-if="latencyHistory.length > 0"
          :history="latencyHistory"
          :time-range="timeRange"
        />
        <div v-else class="flex items-center justify-center h-64 text-gray-500 dark:text-gray-400">
          <div class="text-center">
            <ChartBarIcon class="mx-auto h-12 w-12 text-gray-400" />
            <p class="mt-2 text-sm">No latency data available for this agent</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="fixed inset-0 bg-black bg-opacity-30 flex items-center justify-center z-50">
      <div class="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-xl">
        <div class="flex items-center space-x-3">
          <svg class="animate-spin h-6 w-6 text-primary-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          <span class="text-gray-700 dark:text-gray-300">Loading site health data...</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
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

// State
const isLoading = ref(false)
const selectedAgent = ref(null) // Selected agent ID for detail view
const timeRange = ref('1h')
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
    'site_gateway_latency': { type: 'raw', granularity: 'Real-time data' },
    'site_gateway_latency_1min': { type: '1min', granularity: '1-minute intervals' },
    'site_gateway_latency_5min': { type: '5min', granularity: '5-minute intervals' },
    'site_gateway_latency_hourly': { type: 'hourly', granularity: 'Hourly intervals' },
    'site_gateway_latency_daily': { type: 'daily', granularity: 'Daily intervals' }
  }

  const config = tableTypeMap[latencyTableUsed.value]
  if (!config) return null

  return {
    table_type: config.type,
    table_name: latencyTableUsed.value,
    granularity: config.granularity,
    reason: `Optimized for ${timeRange.value} time range`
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
  return colors[status] || 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-400'
}

// Load health ranking for ALL agents - this also populates the agents dropdown
async function loadAllAgentsRanking() {
  try {
    console.log('SiteHealth - Fetching /api/v1/sites/health/ranking/all')
    const response = await apiRequest('/api/v1/sites/health/ranking/all')
    console.log('SiteHealth - API response:', response)
    allAgentsRanking.value = response?.agents || []
    console.log('SiteHealth - all agents ranking:', allAgentsRanking.value)

    // FIX: Use agents from health ranking for dropdown (agent_id matches)
    // Keep original status (optimal, good, degraded, unavailable) for correct badge colors
    agents.value = allAgentsRanking.value.map(agent => ({
      agent_id: agent.agent_id,
      hostname: agent.hostname,
      status: agent.status || 'unknown'
    }))
    console.log('SiteHealth - mapped agents for dropdown:', agents.value)

    // Auto-select "All Agents" by default
    if (!selectedAgent.value) {
      selectedAgent.value = 'all'
      console.log('SiteHealth - auto-selected "all" agents view')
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
  console.log('SiteHealth - loadAgentDetails() called')
  console.log('SiteHealth - selectedAgent.value:', selectedAgent.value)
  console.log('SiteHealth - allAgentsRanking.value:', allAgentsRanking.value)

  if (!selectedAgent.value || selectedAgent.value === 'all') {
    console.log('SiteHealth - No agent selected or "all" selected, skipping detail load')
    return
  }

  try {
    // Find agent stats from all agents ranking
    agentStats.value = allAgentsRanking.value.find(a => {
      console.log('SiteHealth - Comparing:', a.agent_id, '===', selectedAgent.value)
      return a.agent_id === selectedAgent.value
    })

    console.log('SiteHealth - Found agentStats:', agentStats.value)

    // Load latency history
    const now = new Date()
    const from = new Date(now - getTimeRangeMs(timeRange.value))

    // Get gateway_id from agent stats
    if (agentStats.value && agentStats.value.gateway_id) {
      console.log('SiteHealth - Loading latency history for agent:', selectedAgent.value, 'gateway:', agentStats.value.gateway_id)
      const historyResponse = await apiRequest(
        `/api/v1/sites/latency/history?agent_id=${selectedAgent.value}&gateway_id=${agentStats.value.gateway_id}&time_range=${timeRange.value}`
      )
      latencyHistory.value = historyResponse?.data_points || []
      latencyTableUsed.value = historyResponse?.table_used || null
      console.log('SiteHealth - latency history:', latencyHistory.value)
      console.log('SiteHealth - table used:', latencyTableUsed.value)
    } else {
      console.log('SiteHealth - No agentStats or gateway_id found')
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
  console.log('SiteHealth - selectAgent called with:', agentId)
  selectedAgent.value = agentId
  console.log('SiteHealth - selectedAgent set to:', selectedAgent.value)
  loadAgentDetails()
}

// Load all data (agents list + all agents ranking + selected agent details)
async function loadAllData() {
  isLoading.value = true

  // Set timeout to prevent infinite loading
  const timeout = setTimeout(() => {
    console.error('SiteHealth - Loading timeout after 10 seconds')
    isLoading.value = false
  }, 10000)

  try {
    console.log('SiteHealth - loadAllData() started')
    // Load all agents ranking (this also populates the agents dropdown)
    await loadAllAgentsRanking()
    console.log('SiteHealth - loadAllAgentsRanking() completed')
    if (selectedAgent.value) {
      await loadAgentDetails()
      console.log('SiteHealth - loadAgentDetails() completed')
    }
    console.log('SiteHealth - loadAllData() finished successfully')
  } catch (error) {
    console.error('SiteHealth - Failed to load site health data:', error)
  } finally {
    clearTimeout(timeout)
    isLoading.value = false
    console.log('SiteHealth - Loading state set to false')
  }
}

// Auto-refresh every 30 seconds
let refreshInterval = null

onMounted(async () => {
  await loadAllData()
  refreshInterval = setInterval(loadAllData, 30000)
})

onUnmounted(() => {
  if (refreshInterval) {
    clearInterval(refreshInterval)
  }
})
</script>
