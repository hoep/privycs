<template>
  <div class="space-y-6">
    <!-- Header with Agent Selector and Time Filter -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <div class="flex items-center justify-between mb-6">
        <div class="flex items-center space-x-4">
          <h2 class="text-2xl font-bold text-gray-900 dark:text-white">Agent Logs</h2>

          <!-- Agent Selector -->
          <div class="relative">
            <select
              v-model="selectedAgent"
              @change="loadLogs"
              class="appearance-none rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-4 py-2 pr-10 text-sm font-medium text-gray-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-blue-500 min-w-[200px]"
            >
              <option value="">All Agents</option>
              <option v-for="agent in agents" :key="agent.id" :value="agent.id">
                {{ agent.hostname || agent.id }}
              </option>
            </select>
            <ChevronUpDownIcon class="absolute right-3 top-1/2 -translate-y-1/2 h-5 w-5 text-gray-400 pointer-events-none" />
          </div>

          <!-- Level Filter -->
          <div class="relative">
            <select
              v-model="selectedLevel"
              @change="filterLogs"
              class="appearance-none rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-4 py-2 pr-10 text-sm font-medium text-gray-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              <option value="">All Levels</option>
              <option value="DEBUG">Debug</option>
              <option value="INFO">Info</option>
              <option value="WARN">Warning</option>
              <option value="ERROR">Error</option>
            </select>
            <ChevronUpDownIcon class="absolute right-3 top-1/2 -translate-y-1/2 h-5 w-5 text-gray-400 pointer-events-none" />
          </div>
        </div>

        <!-- Time Filter and Actions -->
        <div class="flex items-center space-x-3">
          <!-- Time Range Selector -->
          <div class="flex items-center space-x-2 bg-gray-100 dark:bg-gray-700 rounded-lg p-1">
            <button
              v-for="range in timeRanges"
              :key="range.value"
              @click="selectTimeRange(range.value)"
              :class="[
                'px-3 py-1.5 text-xs font-medium rounded-md transition-colors',
                selectedTimeRange === range.value
                  ? 'bg-white dark:bg-gray-800 text-blue-600 dark:text-blue-400 shadow-sm'
                  : 'text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-gray-200'
              ]"
            >
              {{ range.label }}
            </button>
          </div>

          <!-- Auto-refresh Toggle -->
          <button
            @click="toggleAutoRefresh"
            :class="[
              'p-2 rounded-lg transition-colors',
              autoRefresh
                ? 'bg-blue-100 dark:bg-blue-900/30 text-blue-600 dark:text-blue-400'
                : 'bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-400 hover:bg-gray-200 dark:hover:bg-gray-600'
            ]"
            :title="autoRefresh ? 'Disable auto-refresh' : 'Enable auto-refresh'"
          >
            <ArrowPathIcon :class="['w-5 h-5', autoRefresh && 'animate-spin']" />
          </button>

          <!-- Refresh Button -->
          <button
            @click="loadLogs"
            :disabled="loading"
            class="p-2 bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-400 rounded-lg hover:bg-gray-200 dark:hover:bg-gray-600 transition-colors disabled:opacity-50"
          >
            <ArrowPathIcon :class="['w-5 h-5', loading && 'animate-spin']" />
          </button>

          <!-- Export Button -->
          <button
            @click="exportLogs"
            class="px-4 py-2 bg-blue-600 text-white rounded-lg text-sm font-medium hover:bg-blue-700 transition-colors flex items-center space-x-2"
          >
            <ArrowDownTrayIcon class="w-4 h-4" />
            <span>Export</span>
          </button>
        </div>
      </div>

      <!-- Search Bar -->
      <div class="relative">
        <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-5 w-5 text-gray-400" />
        <input
          v-model="searchQuery"
          @input="filterLogs"
          type="text"
          placeholder="Search logs..."
          class="w-full pl-10 pr-4 py-2 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 text-gray-900 dark:text-white placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-blue-500"
        />
      </div>
    </div>

    <!-- Log Viewer -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 overflow-hidden">
      <!-- Loading State -->
      <div v-if="loading && logs.length === 0" class="flex items-center justify-center h-96">
        <div class="flex flex-col items-center space-y-3">
          <div class="w-12 h-12 border-4 border-blue-600 border-t-transparent rounded-full animate-spin"></div>
          <p class="text-sm text-gray-500 dark:text-gray-400">Loading logs...</p>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else-if="filteredLogs.length === 0" class="flex items-center justify-center h-96">
        <div class="text-center">
          <DocumentTextIcon class="w-16 h-16 text-gray-300 dark:text-gray-600 mx-auto mb-4" />
          <p class="text-lg font-medium text-gray-900 dark:text-white mb-2">No logs found</p>
          <p class="text-sm text-gray-500 dark:text-gray-400">
            {{ searchQuery || selectedLevel ? 'Try adjusting your filters' : 'No logs available for the selected time range' }}
          </p>
        </div>
      </div>

      <!-- Log Entries -->
      <div v-else class="bg-gray-900 p-4 h-[600px] overflow-y-auto font-mono text-sm">
        <div
          v-for="(log, index) in filteredLogs"
          :key="index"
          class="mb-2 hover:bg-gray-800 p-2 rounded transition-colors"
        >
          <div class="flex items-start space-x-3">
            <!-- Timestamp -->
            <span class="text-gray-500 flex-shrink-0 w-[180px]">
              {{ formatTimestamp(log.timestamp) }}
            </span>

            <!-- Level Badge -->
            <span
              :class="[
                'flex-shrink-0 px-2 py-0.5 rounded text-xs font-bold w-[60px] text-center',
                getLevelClass(log.level)
              ]"
            >
              {{ log.level }}
            </span>

            <!-- Component -->
            <span class="text-cyan-400 flex-shrink-0 w-[120px] truncate" :title="log.component">
              {{ log.component }}
            </span>

            <!-- Message -->
            <span class="text-gray-300 flex-1">
              {{ log.message }}
            </span>

            <!-- Source (if available) -->
            <span v-if="log.source" class="text-purple-400 flex-shrink-0 text-xs">
              {{ log.source }}
            </span>
          </div>

          <!-- Stack Trace (if available) -->
          <div v-if="log.stack_trace" class="mt-2 ml-[180px] text-red-400 text-xs whitespace-pre-wrap">
            {{ log.stack_trace }}
          </div>

          <!-- Context (if available) -->
          <div v-if="log.context && Object.keys(log.context).length > 0" class="mt-2 ml-[180px] text-yellow-400 text-xs">
            {{ JSON.stringify(log.context, null, 2) }}
          </div>
        </div>
      </div>

      <!-- Log Stats Footer -->
      <div class="bg-gray-50 dark:bg-gray-900 border-t border-gray-200 dark:border-gray-700 px-4 py-3 flex items-center justify-between text-sm">
        <div class="text-gray-600 dark:text-gray-400">
          Showing {{ filteredLogs.length }} of {{ logs.length }} logs
          <span v-if="selectedAgent"> from {{ getAgentName(selectedAgent) }}</span>
        </div>
        <div class="flex items-center space-x-4 text-gray-600 dark:text-gray-400">
          <div class="flex items-center space-x-2">
            <div class="w-2 h-2 bg-red-500 rounded-full"></div>
            <span>{{ getLogCountByLevel('ERROR') }} Errors</span>
          </div>
          <div class="flex items-center space-x-2">
            <div class="w-2 h-2 bg-yellow-500 rounded-full"></div>
            <span>{{ getLogCountByLevel('WARN') }} Warnings</span>
          </div>
          <div class="flex items-center space-x-2">
            <div class="w-2 h-2 bg-blue-500 rounded-full"></div>
            <span>{{ getLogCountByLevel('INFO') }} Info</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  DocumentTextIcon,
  ChevronUpDownIcon,
  MagnifyingGlassIcon,
  ArrowPathIcon,
  ArrowDownTrayIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'

const props = defineProps<{
  serverId: string
  serverData: any
}>()

// State
const agents = ref([])
const selectedAgent = ref(props.serverId || '')
const logs = ref([])
const filteredLogs = ref([])
const loading = ref(false)
const selectedLevel = ref('')
const searchQuery = ref('')
const selectedTimeRange = ref('1h')
const autoRefresh = ref(false)
const refreshInterval = ref(null)

// Time range options
const timeRanges = [
  { label: '1H', value: '1h' },
  { label: '24H', value: '24h' },
  { label: '7D', value: '7d' },
  { label: '30D', value: '30d' }
]

// Load agents list
const loadAgents = async () => {
  try {
    const data = await apiRequest('/api/servers')
    agents.value = data.map((server: any) => ({
      id: server.id,
      hostname: server.hostname || server.id
    }))
  } catch (error) {
    console.error('Failed to load agents:', error)
  }
}

// Load logs from API
const loadLogs = async () => {
  try {
    loading.value = true

    // Build query parameters
    const params = new URLSearchParams()
    if (selectedAgent.value) {
      params.append('agent_id', selectedAgent.value)
    }
    params.append('time_range', selectedTimeRange.value)
    if (selectedLevel.value) {
      params.append('level', selectedLevel.value)
    }

    // Fetch logs from API
    const response = await apiRequest(`/api/v1/agents/logs?${params.toString()}`)
    logs.value = response.logs || []

    // Apply filters
    filterLogs()
  } catch (error) {
    console.error('Failed to load logs:', error)
    logs.value = []
    filterLogs()
  } finally {
    loading.value = false
  }
}

// Filter logs based on level and search query
const filterLogs = () => {
  let filtered = [...logs.value]

  // Filter by level
  if (selectedLevel.value) {
    filtered = filtered.filter(log => log.level === selectedLevel.value)
  }

  // Filter by search query
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(log =>
      log.message.toLowerCase().includes(query) ||
      log.component.toLowerCase().includes(query) ||
      (log.source && log.source.toLowerCase().includes(query))
    )
  }

  filteredLogs.value = filtered
}

// Select time range
const selectTimeRange = (range: string) => {
  selectedTimeRange.value = range
  loadLogs()
}

// Toggle auto-refresh
const toggleAutoRefresh = () => {
  autoRefresh.value = !autoRefresh.value

  if (autoRefresh.value) {
    refreshInterval.value = setInterval(() => {
      loadLogs()
    }, 10000) // Refresh every 10 seconds
  } else {
    if (refreshInterval.value) {
      clearInterval(refreshInterval.value)
      refreshInterval.value = null
    }
  }
}

// Export logs
const exportLogs = () => {
  const dataStr = JSON.stringify(filteredLogs.value, null, 2)
  const dataBlob = new Blob([dataStr], { type: 'application/json' })
  const url = URL.createObjectURL(dataBlob)
  const link = document.createElement('a')
  link.href = url
  link.download = `agent-logs-${selectedAgent.value || 'all'}-${new Date().toISOString()}.json`
  link.click()
  URL.revokeObjectURL(url)
}

// Format timestamp
const formatTimestamp = (timestamp: string) => {
  return new Date(timestamp).toLocaleString('en-US', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false
  })
}

// Get level CSS class
const getLevelClass = (level: string) => {
  switch (level) {
    case 'DEBUG':
      return 'bg-gray-700 text-gray-300'
    case 'INFO':
      return 'bg-blue-900 text-blue-300'
    case 'WARN':
      return 'bg-yellow-900 text-yellow-300'
    case 'ERROR':
      return 'bg-red-900 text-red-300'
    default:
      return 'bg-gray-700 text-gray-300'
  }
}

// Get agent name
const getAgentName = (agentId: string) => {
  const agent = agents.value.find(a => a.id === agentId)
  return agent ? agent.hostname : agentId
}

// Get log count by level
const getLogCountByLevel = (level: string) => {
  return logs.value.filter(log => log.level === level).length
}

// Lifecycle
onMounted(() => {
  loadAgents()
  loadLogs()
})

onUnmounted(() => {
  if (refreshInterval.value) {
    clearInterval(refreshInterval.value)
  }
})
</script>
