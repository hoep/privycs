<template>
  <div class="pnl" style="margin:0">
    <!-- Panel header: Live pill + Pause/Resume -->
    <div class="pnl-h">
      <div class="pt">
        <b>Live Agent Logs</b>
        <span>Streaming{{ serverData?.hostname ? ' · ' + serverData.hostname : '' }}</span>
      </div>
      <div class="ph-act">
        <span v-if="!paused" class="dx-live"><span class="pdot"></span> Live</span>
        <button class="btn btn-ghost btn-sm" @click="togglePause">
          {{ paused ? 'Resume' : 'Pause' }}
        </button>
      </div>
    </div>

    <div class="pnl-b">
      <!-- Toolbar: filters / search / time-range / actions -->
      <div style="display:flex;flex-wrap:wrap;align-items:flex-end;gap:14px;margin-bottom:16px">
        <!-- Level Filter -->
        <div class="fld" style="min-width:180px;margin-bottom:0">
          <label class="fl">Log Level</label>
          <AppListbox
            v-model="selectedLevel"
            :options="levelFilterOptions"
            placeholder="All Levels"
            @update:modelValue="loadLogs"
          />
        </div>

        <!-- Search -->
        <div class="fld" style="flex:1;min-width:200px;margin-bottom:0">
          <label class="fl">Search</label>
          <input
            v-model="searchQuery"
            @input="filterLogs"
            type="text"
            placeholder="Search logs..."
            class="inp"
          />
        </div>

        <!-- Time Range Selector -->
        <div class="fld" style="margin-bottom:0">
          <label class="fl">Time Range</label>
          <div class="btnrow" style="margin-top:0">
            <button
              v-for="range in timeRanges"
              :key="range.value"
              @click="selectTimeRange(range.value)"
              :class="['btn', 'btn-sm', selectedTimeRange === range.value ? 'btn-primary' : 'btn-ghost']"
            >
              {{ range.label }}
            </button>
          </div>
        </div>

        <!-- Actions -->
        <div class="fld" style="margin-bottom:0">
          <label class="fl">&nbsp;</label>
          <div class="btnrow" style="margin-top:0">
            <button class="btn btn-ghost btn-sm" :disabled="loading" @click="loadLogs">
              {{ loading ? 'Refreshing…' : 'Refresh' }}
            </button>
            <button class="btn btn-ghost btn-sm" @click="exportLogs">Export</button>
          </div>
        </div>
      </div>

      <!-- Mono terminal log stream -->
      <div
        style="font-family:var(--mono);font-size:12px;line-height:1.8;color:var(--fg-2);background:var(--surface-3);border:1px solid var(--line);border-radius:12px;padding:16px;max-height:420px;overflow:auto"
      >
        <!-- Loading State -->
        <div v-if="loading && logs.length === 0" class="empty2">Loading logs…</div>

        <!-- Empty State -->
        <div v-else-if="filteredLogs.length === 0" class="empty2">
          {{ searchQuery || selectedLevel ? 'No logs match your filters' : 'No logs available for the selected time range' }}
        </div>

        <!-- Log Entries -->
        <template v-else>
          <div v-for="(log, index) in paginatedLogs" :key="index">
            <div>
              <span :style="{ color: 'var(--fg-4)' }">{{ formatTimestamp(log.timestamp) }}</span>
              <span :style="{ color: getLevelColor(log.level), fontWeight: 600 }"> {{ padLevel(log.level) }}</span>
              <span v-if="log.component || log.source" :style="{ color: 'var(--teal)' }"> [{{ log.component || log.source }}]</span>
              {{ ' ' }}{{ log.message }}
            </div>

            <!-- Stack Trace (if available) -->
            <div v-if="log.stack_trace" style="white-space:pre-wrap;color:var(--danger-fg)">{{ log.stack_trace }}</div>

            <!-- Context (if available) -->
            <div v-if="log.context && Object.keys(log.context).length > 0" style="white-space:pre-wrap;color:var(--warn-fg)">{{ JSON.stringify(log.context, null, 2) }}</div>
          </div>
        </template>
      </div>

      <!-- Stats + Pagination -->
      <div style="display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:16px;margin-top:16px">
        <!-- Stats -->
        <div style="display:flex;flex-wrap:wrap;align-items:center;gap:18px">
          <span style="font-size:12px;color:var(--fg-3)">
            Showing {{ filteredLogs.length === 0 ? 0 : ((currentPage - 1) * pageSize) + 1 }}-{{ Math.min(currentPage * pageSize, filteredLogs.length) }} of {{ filteredLogs.length }} logs
          </span>
          <div style="display:flex;flex-wrap:wrap;align-items:center;gap:14px;font-size:12px;font-family:var(--mono)">
            <span :style="{ color: 'var(--danger-fg)' }">{{ getLogCountByLevel('ERROR') }} Errors</span>
            <span :style="{ color: 'var(--warn-fg)' }">{{ getLogCountByLevel('WARNING') }} Warnings</span>
            <span :style="{ color: 'var(--fg-3)' }">{{ getLogCountByLevel('INFO') }} Info</span>
            <span :style="{ color: 'var(--fg-4)' }">{{ getLogCountByLevel('DEBUG') }} Debug</span>
          </div>
        </div>

        <!-- Pagination Buttons -->
        <div class="btnrow" style="margin-top:0">
          <button class="btn btn-ghost btn-sm" :disabled="currentPage === 1" @click="prevPage">Previous</button>

          <template v-if="totalPages <= 7">
            <button
              v-for="page in totalPages"
              :key="page"
              @click="goToPage(page)"
              :class="['btn', 'btn-sm', currentPage === page ? 'btn-primary' : 'btn-ghost']"
            >
              {{ page }}
            </button>
          </template>
          <template v-else>
            <button
              v-for="page in paginationRange"
              :key="page"
              @click="page !== '...' ? goToPage(page) : null"
              :disabled="page === '...'"
              :class="['btn', 'btn-sm', currentPage === page ? 'btn-primary' : 'btn-ghost']"
            >
              {{ page }}
            </button>
          </template>

          <button class="btn btn-ghost btn-sm" :disabled="currentPage === totalPages" @click="nextPage">Next</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import { apiRequest } from '@/config/api.js'

const props = defineProps<{
  serverId: string
  serverData: any
}>()

// State
const selectedAgent = ref(props.serverId)
const logs = ref([])
const filteredLogs = ref([])
const loading = ref(false)
const selectedLevel = ref('')
const searchQuery = ref('')
const selectedTimeRange = ref('1h')
const refreshInterval = ref(null)
const paused = ref(false)

// Pagination
const currentPage = ref(1)
const pageSize = ref(50)

// Time range options
const timeRanges = [
  { label: '1H', value: '1h' },
  { label: '1D', value: '24h' },
  { label: '1W', value: '7d' },
  { label: '1M', value: '30d' }
]

// Level filter options (using semantic theme colors)
// Note: Database stores 'WARNING' not 'WARN'
const levelOptions = [
  { value: 'DEBUG', label: 'Debug', colorClass: 'bg-text-tertiary' },
  { value: 'INFO', label: 'Info', colorClass: 'bg-info-500' },
  { value: 'WARNING', label: 'Warning', colorClass: 'bg-warning-500' },
  { value: 'ERROR', label: 'Error', colorClass: 'bg-error-500' }
]

// Level filter options for the AppListbox (includes "All Levels")
const levelFilterOptions = [
  { value: '', label: 'All Levels' },
  ...levelOptions.map(o => ({ value: o.value, label: o.label }))
]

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

  // Filter by level (client-side, in addition to server-side filtering)
  if (selectedLevel.value) {
    filtered = filtered.filter(log => log.level === selectedLevel.value)
  }

  // Filter by search query
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(log =>
      (log.message && log.message.toLowerCase().includes(query)) ||
      (log.component && log.component.toLowerCase().includes(query)) ||
      (log.source && log.source.toLowerCase().includes(query))
    )
  }

  filteredLogs.value = filtered

  // Reset to first page when filters change
  currentPage.value = 1
}

// Paginated logs computed property
const paginatedLogs = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return filteredLogs.value.slice(start, end)
})

// Total pages
const totalPages = computed(() => {
  return Math.ceil(filteredLogs.value.length / pageSize.value)
})

// Pagination range for display (with ellipsis)
const paginationRange = computed(() => {
  const range = []
  const total = totalPages.value
  const current = currentPage.value

  if (total <= 7) {
    for (let i = 1; i <= total; i++) {
      range.push(i)
    }
  } else {
    // Always show first page
    range.push(1)

    // Show ellipsis or pages around current
    if (current > 3) {
      range.push('...')
    }

    // Show pages around current page
    const start = Math.max(2, current - 1)
    const end = Math.min(total - 1, current + 1)

    for (let i = start; i <= end; i++) {
      range.push(i)
    }

    // Show ellipsis or last pages
    if (current < total - 2) {
      range.push('...')
    }

    // Always show last page
    range.push(total)
  }

  return range
})

// Pagination helpers
const goToPage = (page: number) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
  }
}

const nextPage = () => {
  if (currentPage.value < totalPages.value) {
    currentPage.value++
  }
}

const prevPage = () => {
  if (currentPage.value > 1) {
    currentPage.value--
  }
}

// Select time range
const selectTimeRange = (range: string) => {
  selectedTimeRange.value = range
  loadLogs()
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

// Get level CSS class (using semantic theme colors)
const getLevelClass = (level: string) => {
  switch (level) {
    case 'DEBUG':
      return 'bg-surface-tertiary text-text-secondary'
    case 'INFO':
      return 'bg-info-900 text-info-300'
    case 'WARNING':
      return 'bg-warning-900 text-warning-300'
    case 'ERROR':
      return 'bg-error-900 text-error-300'
    default:
      return 'bg-surface-tertiary text-text-secondary'
  }
}

// Map log level to terminal color token (agent-config-kit palette)
const getLevelColor = (level: string) => {
  switch (level) {
    case 'WARNING':
      return 'var(--warn-fg)'
    case 'ERROR':
      return 'var(--danger-fg)'
    case 'DEBUG':
      return 'var(--fg-4)'
    case 'INFO':
    default:
      return 'var(--fg-3)'
  }
}

// Pad level label for aligned mono columns (WARN/ERROR/INFO/DEBUG)
const padLevel = (level: string) => {
  return String(level || '').padEnd(7)
}

// Toggle live streaming pause/resume
const togglePause = () => {
  paused.value = !paused.value
  if (paused.value) {
    if (refreshInterval.value) {
      clearInterval(refreshInterval.value)
      refreshInterval.value = null
    }
  } else {
    startLiveRefresh()
    loadLogs()
  }
}

// Start the live polling loop
const startLiveRefresh = () => {
  if (refreshInterval.value) {
    clearInterval(refreshInterval.value)
  }
  refreshInterval.value = setInterval(() => {
    if (!paused.value) {
      loadLogs()
    }
  }, 5000)
}

// Get log count by level
const getLogCountByLevel = (level: string) => {
  return logs.value.filter(log => log.level === level).length
}

// Lifecycle
onMounted(() => {
  loadLogs()
  startLiveRefresh()
})

onUnmounted(() => {
  if (refreshInterval.value) {
    clearInterval(refreshInterval.value)
    refreshInterval.value = null
  }
})
</script>
