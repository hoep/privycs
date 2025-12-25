<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-info-600 rounded-lg flex items-center justify-center">
                <ClockIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Endpoint History
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Track exit point health changes and client routing assignments
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center gap-3">
            <button
              @click="exportToCSV"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600"
            >
              <ArrowDownTrayIcon class="h-4 w-4" />
              Export CSV
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Filters -->
      <div class="mb-6 flex flex-col sm:flex-row gap-4">
        <!-- Event Type Filter -->
        <div class="flex-1">
          <select
            v-model="filters.eventType"
            @change="loadHistory"
            class="block w-full rounded-md border-0 py-2 px-3 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-white dark:bg-gray-700"
          >
            <option value="">All Events</option>
            <option value="health_change">Health Changes</option>
            <option value="client_assignment">Client Assignments</option>
            <option value="client_reroute">Client Reroutes</option>
          </select>
        </div>

        <!-- Time Range Filter -->
        <div class="flex-1">
          <select
            v-model="filters.hours"
            @change="loadHistory"
            class="block w-full rounded-md border-0 py-2 px-3 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-white dark:bg-gray-700"
          >
            <option value="1">Last Hour</option>
            <option value="6">Last 6 Hours</option>
            <option value="24">Last 24 Hours</option>
            <option value="72">Last 3 Days</option>
            <option value="168">Last 7 Days</option>
          </select>
        </div>

        <!-- Refresh Button -->
        <button
          @click="loadHistory"
          :disabled="loading"
          class="inline-flex items-center gap-x-1.5 rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': loading }" />
          Refresh
        </button>
      </div>

      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
        <div class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 p-4">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <HeartIcon class="h-8 w-8 text-success-500" />
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Health Changes</p>
              <p class="text-2xl font-semibold text-gray-900 dark:text-white">{{ stats.healthChanges }}</p>
            </div>
          </div>
        </div>
        <div class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 p-4">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <ArrowPathRoundedSquareIcon class="h-8 w-8 text-info-500" />
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Client Reroutes</p>
              <p class="text-2xl font-semibold text-gray-900 dark:text-white">{{ stats.reroutes }}</p>
            </div>
          </div>
        </div>
        <div class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 p-4">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <UserGroupIcon class="h-8 w-8 text-secondary-500" />
            </div>
            <div class="ml-4">
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">Assignments</p>
              <p class="text-2xl font-semibold text-gray-900 dark:text-white">{{ stats.assignments }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-12 text-center">
        <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
        <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading history...</p>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-12 text-center">
        <p class="text-sm text-error-600 dark:text-error-400">{{ error }}</p>
        <button
          @click="loadHistory"
          class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-500"
        >
          <ArrowPathIcon class="h-4 w-4" />
          Retry
        </button>
      </div>

      <!-- History Table -->
      <div v-else-if="history.length > 0" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">History Entries</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ totalCount }} total entries</p>
            </div>
          </div>
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                  Timestamp
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                  Event Type
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                  Summary
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                  Trigger
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                  Latency
                </th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr
                v-for="entry in history"
                :key="entry.id"
                class="hover:bg-gray-50 dark:hover:bg-gray-700/50"
              >
                <td class="whitespace-nowrap px-6 py-4 text-sm text-gray-900 dark:text-white">
                  <div class="flex flex-col">
                    <span class="font-medium">{{ formatDate(entry.created_at) }}</span>
                    <span class="text-xs text-gray-500 dark:text-gray-400">{{ formatTime(entry.created_at) }}</span>
                  </div>
                </td>
                <td class="whitespace-nowrap px-6 py-4 text-sm">
                  <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset" :class="getEventBadgeClass(entry.event_type)">
                    {{ formatEventType(entry.event_type) }}
                  </span>
                </td>
                <td class="px-6 py-4 text-sm">
                  <div class="flex items-center gap-2">
                    <span v-if="entry.exit_country" class="text-lg">{{ getCountryFlag(entry.exit_country) }}</span>
                    <span class="text-gray-900 dark:text-white">{{ entry.event_summary }}</span>
                  </div>
                  <div v-if="entry.exit_endpoint" class="text-xs text-gray-500 dark:text-gray-400 mt-1">
                    {{ entry.exit_endpoint }}
                  </div>
                </td>
                <td class="whitespace-nowrap px-6 py-4 text-sm">
                  <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset" :class="getTriggerBadgeClass(entry.trigger_reason)">
                    {{ formatTrigger(entry.trigger_reason) }}
                  </span>
                </td>
                <td class="whitespace-nowrap px-6 py-4 text-sm text-gray-700 dark:text-gray-300">
                  <span v-if="entry.latency_ms">{{ entry.latency_ms.toFixed(1) }} ms</span>
                  <span v-else class="text-gray-400">-</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Pagination -->
        <div class="px-6 py-4 border-t border-gray-200 dark:border-gray-700 flex items-center justify-between">
          <div class="text-sm text-gray-500 dark:text-gray-400">
            Showing {{ ((currentPage - 1) * pageSize) + 1 }} to {{ Math.min(currentPage * pageSize, totalCount) }} of {{ totalCount }} entries
          </div>
          <div class="flex items-center gap-2">
            <button
              @click="previousPage"
              :disabled="currentPage === 1"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <ChevronLeftIcon class="h-4 w-4" />
              Previous
            </button>
            <button
              @click="nextPage"
              :disabled="currentPage * pageSize >= totalCount"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              Next
              <ChevronRightIcon class="h-4 w-4" />
            </button>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-12 text-center">
        <ClockIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No history entries</h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          Exit point health changes and client routing will appear here once overlay routing is active.
        </p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import {
  ClockIcon,
  ArrowDownTrayIcon,
  ArrowPathIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  HeartIcon,
  ArrowPathRoundedSquareIcon,
  UserGroupIcon
} from '@heroicons/vue/24/outline'
import overlayApi from '@/services/overlayApi'

const loading = ref(false)
const error = ref(null)
const history = ref([])
const totalCount = ref(0)
const currentPage = ref(1)
const pageSize = ref(50)

const filters = ref({
  eventType: '',
  hours: '24'
})

// Compute stats from loaded history
const stats = computed(() => {
  const healthChanges = history.value.filter(e => e.event_type === 'health_change').length
  const reroutes = history.value.filter(e => e.event_type === 'client_reroute').length
  const assignments = history.value.filter(e => e.event_type === 'client_assignment').length
  return { healthChanges, reroutes, assignments }
})

const loadHistory = async () => {
  loading.value = true
  error.value = null

  try {
    const params = {
      limit: pageSize.value,
      offset: (currentPage.value - 1) * pageSize.value,
      hours: parseInt(filters.value.hours)
    }

    if (filters.value.eventType) {
      params.event_type = filters.value.eventType
    }

    const response = await overlayApi.getEndpointHistory(params)
    history.value = response.history || []
    totalCount.value = response.total_count || 0
  } catch (err) {
    error.value = err.message || 'Failed to load history'
  } finally {
    loading.value = false
  }
}

const previousPage = () => {
  if (currentPage.value > 1) {
    currentPage.value--
    loadHistory()
  }
}

const nextPage = () => {
  if (currentPage.value * pageSize.value < totalCount.value) {
    currentPage.value++
    loadHistory()
  }
}

const exportToCSV = () => {
  const headers = ['Timestamp', 'Event Type', 'Peer Name', 'Exit Point', 'Exit Country', 'Latency (ms)', 'Trigger', 'Summary']
  const rows = history.value.map(entry => [
    new Date(entry.created_at).toISOString(),
    entry.event_type,
    entry.peer_name || '',
    entry.exit_peer_name || '',
    entry.exit_country || '',
    entry.latency_ms ? entry.latency_ms.toFixed(1) : '',
    entry.trigger_reason || '',
    entry.event_summary || ''
  ])

  const csvContent = [
    headers.join(','),
    ...rows.map(row => row.map(cell => `"${cell}"`).join(','))
  ].join('\n')

  const blob = new Blob([csvContent], { type: 'text/csv' })
  const url = window.URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `endpoint-history-${new Date().toISOString()}.csv`
  a.click()
  window.URL.revokeObjectURL(url)
}

const formatDate = (timestamp) => {
  const date = new Date(timestamp)
  return date.toLocaleDateString()
}

const formatTime = (timestamp) => {
  const date = new Date(timestamp)
  return date.toLocaleTimeString()
}

const getCountryFlag = (countryCode) => {
  if (!countryCode || countryCode.length !== 2) return ''
  const codePoints = countryCode
    .toUpperCase()
    .split('')
    .map(char => 127397 + char.charCodeAt(0))
  return String.fromCodePoint(...codePoints)
}

const formatEventType = (eventType) => {
  const labels = {
    'health_change': 'Health Change',
    'client_assignment': 'Assignment',
    'client_reroute': 'Reroute'
  }
  return labels[eventType] || eventType
}

const formatTrigger = (trigger) => {
  const labels = {
    'health_check': 'Health Check',
    'unhealthy_exit': 'Unhealthy Exit',
    'round_robin_rotation': 'Round Robin',
    'manual': 'Manual'
  }
  return labels[trigger] || trigger || '-'
}

const getEventBadgeClass = (eventType) => {
  const classes = {
    'health_change': 'text-warning-700 bg-warning-50 ring-warning-600/20 dark:text-warning-400 dark:bg-warning-400/10',
    'client_assignment': 'text-info-700 bg-info-50 ring-info-600/20 dark:text-info-400 dark:bg-info-400/10',
    'client_reroute': 'text-secondary-700 bg-secondary-50 ring-secondary-600/20 dark:text-secondary-400 dark:bg-secondary-400/10'
  }
  return classes[eventType] || 'text-gray-700 bg-gray-50 ring-gray-600/20 dark:text-gray-400 dark:bg-gray-400/10'
}

const getTriggerBadgeClass = (trigger) => {
  const classes = {
    'health_check': 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10',
    'unhealthy_exit': 'text-error-700 bg-error-50 ring-error-600/20 dark:text-error-400 dark:bg-error-400/10',
    'round_robin_rotation': 'text-secondary-700 bg-secondary-50 ring-secondary-600/20 dark:text-secondary-400 dark:bg-secondary-400/10',
    'manual': 'text-info-700 bg-info-50 ring-info-600/20 dark:text-info-400 dark:bg-info-400/10'
  }
  return classes[trigger] || 'text-gray-700 bg-gray-50 ring-gray-600/20 dark:text-gray-400 dark:bg-gray-400/10'
}

onMounted(() => {
  loadHistory()
})
</script>
