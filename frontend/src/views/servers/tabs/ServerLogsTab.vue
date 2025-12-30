<template>
  <div class="space-y-6">
    <!-- Header with Time Filter -->
    <div class="card p-6">
      <div class="flex items-center justify-between mb-6">
        <div class="flex items-center space-x-4">
          <h2 class="text-2xl font-bold text-text">Agent Logs</h2>

          <!-- Level Filter (Headless UI) -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-lg bg-surface px-4 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
              {{ selectedLevel ? levelOptions.find(l => l.value === selectedLevel)?.label : 'All Levels' }}
              <ChevronDownIcon class="-mr-1 h-5 w-5 text-text-tertiary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left rounded-md bg-surface shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none border border-border">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="selectedLevel = ''; loadLogs()" :class="[active ? 'bg-surface-secondary text-text' : 'text-text-secondary', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      All Levels
                    </button>
                  </MenuItem>
                  <MenuItem v-for="option in levelOptions" :key="option.value" v-slot="{ active }">
                    <button @click="selectedLevel = option.value; loadLogs()" :class="[active ? 'bg-surface-secondary text-text' : 'text-text-secondary', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <span :class="[option.colorClass, 'w-2 h-2 rounded-full mr-3']"></span>
                      {{ option.label }}
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>

        <!-- Time Filter and Actions -->
        <div class="flex items-center space-x-3">
          <!-- Time Range Selector -->
          <div class="flex items-center space-x-2 bg-surface-secondary rounded-lg p-1">
            <button
              v-for="range in timeRanges"
              :key="range.value"
              @click="selectTimeRange(range.value)"
              :class="[
                'px-3 py-1.5 text-xs font-medium rounded-md transition-colors',
                selectedTimeRange === range.value
                  ? 'bg-surface text-primary-600 dark:text-primary-400 shadow-sm'
                  : 'text-text-tertiary hover:text-text'
              ]"
            >
              {{ range.label }}
            </button>
          </div>

          <!-- Refresh Button -->
          <button
            @click="loadLogs"
            :disabled="loading"
            class="p-2 bg-surface-secondary text-text-tertiary rounded-lg hover:bg-surface-tertiary transition-colors disabled:opacity-50"
            :title="'Refresh logs'"
          >
            <ArrowPathIcon :class="['w-5 h-5', loading && 'animate-spin']" />
          </button>

          <!-- Export Button -->
          <button
            @click="exportLogs"
            class="px-4 py-2 bg-primary-600 text-white rounded-lg text-sm font-medium hover:bg-primary-700 transition-colors flex items-center space-x-2"
          >
            <ArrowDownTrayIcon class="w-4 h-4" />
            <span>Export</span>
          </button>
        </div>
      </div>

      <!-- Search Bar -->
      <div class="relative">
        <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-5 w-5 text-text-tertiary" />
        <input
          v-model="searchQuery"
          @input="filterLogs"
          type="text"
          placeholder="Search logs..."
          class="w-full pl-10 pr-4 py-2 rounded-lg border border-border bg-surface text-text placeholder-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500"
        />
      </div>
    </div>

    <!-- Log Viewer -->
    <div class="card overflow-hidden">
      <!-- Loading State -->
      <div v-if="loading && logs.length === 0" class="flex items-center justify-center h-96">
        <div class="flex flex-col items-center space-y-3">
          <div class="w-12 h-12 border-4 border-primary-600 border-t-transparent rounded-full animate-spin"></div>
          <p class="text-sm text-text-tertiary">Loading logs...</p>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else-if="filteredLogs.length === 0" class="flex items-center justify-center h-96">
        <div class="text-center">
          <DocumentTextIcon class="w-16 h-16 text-text-tertiary mx-auto mb-4" />
          <p class="text-lg font-medium text-text mb-2">No logs found</p>
          <p class="text-sm text-text-tertiary">
            {{ searchQuery || selectedLevel ? 'Try adjusting your filters' : 'No logs available for the selected time range' }}
          </p>
        </div>
      </div>

      <!-- Log Entries -->
      <div v-else class="bg-surface-inverse p-4 h-[600px] overflow-y-auto font-mono text-sm">
        <div
          v-for="(log, index) in paginatedLogs"
          :key="index"
          class="mb-2 hover:bg-white/5 p-2 rounded transition-colors"
        >
          <div class="flex items-start space-x-3">
            <!-- Timestamp -->
            <span class="text-text-tertiary flex-shrink-0 w-[180px]">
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
            <span class="text-secondary-400 flex-shrink-0 w-[120px] truncate" :title="log.component">
              {{ log.component }}
            </span>

            <!-- Message -->
            <span class="text-white/80 flex-1">
              {{ log.message }}
            </span>

            <!-- Source (if available) -->
            <span v-if="log.source" class="text-secondary-400 flex-shrink-0 text-xs">
              {{ log.source }}
            </span>
          </div>

          <!-- Stack Trace (if available) -->
          <div v-if="log.stack_trace" class="mt-2 ml-[180px] text-error-400 text-xs whitespace-pre-wrap">
            {{ log.stack_trace }}
          </div>

          <!-- Context (if available) -->
          <div v-if="log.context && Object.keys(log.context).length > 0" class="mt-2 ml-[180px] text-warning-400 text-xs">
            {{ JSON.stringify(log.context, null, 2) }}
          </div>
        </div>
      </div>

      <!-- Pagination Controls -->
      <div class="bg-surface-secondary border-t border-border px-4 py-3">
        <div class="flex items-center justify-between">
          <!-- Stats -->
          <div class="flex items-center space-x-6">
            <div class="text-sm text-text-tertiary">
              Showing {{ ((currentPage - 1) * pageSize) + 1 }}-{{ Math.min(currentPage * pageSize, filteredLogs.length) }} of {{ filteredLogs.length }} logs
            </div>
            <div class="flex items-center space-x-4 text-xs text-text-tertiary">
              <div class="flex items-center space-x-1.5">
                <div class="w-2 h-2 bg-error-500 rounded-full"></div>
                <span>{{ getLogCountByLevel('ERROR') }} Errors</span>
              </div>
              <div class="flex items-center space-x-1.5">
                <div class="w-2 h-2 bg-warning-500 rounded-full"></div>
                <span>{{ getLogCountByLevel('WARNING') }} Warnings</span>
              </div>
              <div class="flex items-center space-x-1.5">
                <div class="w-2 h-2 bg-info-500 rounded-full"></div>
                <span>{{ getLogCountByLevel('INFO') }} Info</span>
              </div>
              <div class="flex items-center space-x-1.5">
                <div class="w-2 h-2 bg-text-tertiary rounded-full"></div>
                <span>{{ getLogCountByLevel('DEBUG') }} Debug</span>
              </div>
            </div>
          </div>

          <!-- Pagination Buttons -->
          <div class="flex items-center space-x-2">
            <button
              @click="prevPage"
              :disabled="currentPage === 1"
              class="px-3 py-1.5 text-sm font-medium rounded-md bg-surface text-text-secondary border border-border hover:bg-surface-secondary disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            >
              Previous
            </button>

            <div class="flex items-center space-x-1">
              <template v-if="totalPages <= 7">
                <button
                  v-for="page in totalPages"
                  :key="page"
                  @click="goToPage(page)"
                  :class="[
                    'px-3 py-1.5 text-sm font-medium rounded-md transition-colors',
                    currentPage === page
                      ? 'bg-primary-600 text-white'
                      : 'bg-surface text-text-secondary border border-border hover:bg-surface-secondary'
                  ]"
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
                  :class="[
                    'px-3 py-1.5 text-sm font-medium rounded-md transition-colors',
                    currentPage === page
                      ? 'bg-primary-600 text-white'
                      : page === '...'
                      ? 'bg-surface text-text-tertiary border border-border cursor-default'
                      : 'bg-surface text-text-secondary border border-border hover:bg-surface-secondary'
                  ]"
                >
                  {{ page }}
                </button>
              </template>
            </div>

            <button
              @click="nextPage"
              :disabled="currentPage === totalPages"
              class="px-3 py-1.5 text-sm font-medium rounded-md bg-surface text-text-secondary border border-border hover:bg-surface-secondary disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            >
              Next
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  DocumentTextIcon,
  ChevronDownIcon,
  MagnifyingGlassIcon,
  ArrowPathIcon,
  ArrowDownTrayIcon
} from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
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

// Get log count by level
const getLogCountByLevel = (level: string) => {
  return logs.value.filter(log => log.level === level).length
}

// Lifecycle
onMounted(() => {
  loadLogs()
})
</script>
