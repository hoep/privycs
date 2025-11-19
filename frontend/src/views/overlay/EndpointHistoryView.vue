<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-blue-600 rounded-lg flex items-center justify-center">
                <ClockIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Endpoint History
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Track all provider switches and routing changes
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
        <!-- Interface Filter -->
        <div class="flex-1">
          <select
            v-model="filters.interfaceId"
            @change="loadHistory"
            class="block w-full rounded-md border-0 py-2 px-3 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-white dark:bg-gray-700"
          >
            <option value="">All Interfaces</option>
            <option v-for="iface in overlayInterfaces" :key="iface.id" :value="iface.id">
              {{ iface.interface_name }}
            </option>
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

      <!-- Loading State -->
      <div v-if="loading" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-12 text-center">
        <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
        <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading history...</p>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-12 text-center">
        <p class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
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
                  Interface
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                  Provider
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                  Event
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                  Trigger
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                  Details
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
                <td class="whitespace-nowrap px-6 py-4 text-sm text-gray-700 dark:text-gray-300">
                  {{ getInterfaceName(entry.interface_id) }}
                </td>
                <td class="whitespace-nowrap px-6 py-4 text-sm">
                  <div v-if="entry.provider_id" class="flex items-center gap-2">
                    <span class="text-lg">{{ getCountryFlag(entry.country_code) }}</span>
                    <span class="font-medium text-gray-900 dark:text-white">{{ entry.provider_name }}</span>
                  </div>
                  <span v-else class="text-gray-400">N/A</span>
                </td>
                <td class="whitespace-nowrap px-6 py-4 text-sm">
                  <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset" :class="getEventBadgeClass(entry.event_type)">
                    {{ entry.event_type }}
                  </span>
                </td>
                <td class="whitespace-nowrap px-6 py-4 text-sm">
                  <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset" :class="getTriggerBadgeClass(entry.trigger_type)">
                    {{ entry.trigger_type }}
                  </span>
                </td>
                <td class="px-6 py-4 text-sm text-gray-500 dark:text-gray-400">
                  <button
                    v-if="entry.metadata && Object.keys(entry.metadata).length > 0"
                    @click="showMetadata(entry)"
                    class="text-primary-600 dark:text-primary-400 hover:text-primary-500"
                  >
                    View Details
                  </button>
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
          Provider switch history will appear here once overlay routing is active.
        </p>
      </div>
    </div>

    <!-- Metadata Modal -->
    <div v-if="selectedEntry" class="fixed inset-0 z-50 overflow-y-auto">
      <div class="flex min-h-screen items-center justify-center p-4">
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 dark:bg-gray-900 dark:bg-opacity-80 transition-opacity" @click="selectedEntry = null"></div>
        <div class="relative bg-white dark:bg-gray-800 rounded-lg p-6 max-w-lg w-full shadow-xl">
          <div class="flex items-start justify-between mb-4">
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Entry Details</h3>
            <button @click="selectedEntry = null" class="text-gray-400 hover:text-gray-500">
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>
          <pre class="bg-gray-50 dark:bg-gray-900 rounded-lg p-4 text-xs text-gray-900 dark:text-white overflow-x-auto">{{ JSON.stringify(selectedEntry.metadata, null, 2) }}</pre>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import {
  ClockIcon,
  ArrowDownTrayIcon,
  ArrowPathIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import overlayApi from '@/services/overlayApi'
import interfacesApi from '@/services/interfacesApi'

const loading = ref(false)
const error = ref(null)
const history = ref([])
const totalCount = ref(0)
const currentPage = ref(1)
const pageSize = ref(50)
const overlayInterfaces = ref([])
const selectedEntry = ref(null)

const filters = ref({
  interfaceId: ''
})

const loadHistory = async () => {
  loading.value = true
  error.value = null

  try {
    const params = {
      limit: pageSize.value,
      offset: (currentPage.value - 1) * pageSize.value
    }

    if (filters.value.interfaceId) {
      params.interface_id = filters.value.interfaceId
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

const loadInterfaces = async () => {
  try {
    const response = await interfacesApi.getInterfaces({ role: 'overlay' })
    overlayInterfaces.value = response.interfaces || []
  } catch (err) {
    console.error('Failed to load interfaces:', err)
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
  const headers = ['Timestamp', 'Interface', 'Provider', 'Event', 'Trigger', 'Metadata']
  const rows = history.value.map(entry => [
    new Date(entry.created_at).toISOString(),
    getInterfaceName(entry.interface_id),
    entry.provider_name || 'N/A',
    entry.event_type,
    entry.trigger_type,
    JSON.stringify(entry.metadata || {})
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

const showMetadata = (entry) => {
  selectedEntry.value = entry
}

const getInterfaceName = (id) => {
  const iface = overlayInterfaces.value.find(i => i.id === id)
  return iface ? iface.interface_name : `Interface ${id}`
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
  if (!countryCode || countryCode.length !== 2) return '🌐'
  const codePoints = countryCode
    .toUpperCase()
    .split('')
    .map(char => 127397 + char.charCodeAt(0))
  return String.fromCodePoint(...codePoints)
}

const getEventBadgeClass = (eventType) => {
  const classes = {
    activated: 'text-green-700 bg-green-50 ring-green-600/20 dark:text-green-400 dark:bg-green-400/10',
    deactivated: 'text-gray-700 bg-gray-50 ring-gray-600/20 dark:text-gray-400 dark:bg-gray-400/10',
    failed: 'text-red-700 bg-red-50 ring-red-600/20 dark:text-red-400 dark:bg-red-400/10'
  }
  return classes[eventType] || classes.deactivated
}

const getTriggerBadgeClass = (triggerType) => {
  const classes = {
    manual: 'text-blue-700 bg-blue-50 ring-blue-600/20 dark:text-blue-400 dark:bg-blue-400/10',
    automatic: 'text-purple-700 bg-purple-50 ring-purple-600/20 dark:text-purple-400 dark:bg-purple-400/10',
    rotation: 'text-indigo-700 bg-indigo-50 ring-indigo-600/20 dark:text-indigo-400 dark:bg-indigo-400/10',
    failover: 'text-amber-700 bg-amber-50 ring-amber-600/20 dark:text-amber-400 dark:bg-amber-400/10'
  }
  return classes[triggerType] || classes.manual
}

onMounted(() => {
  loadInterfaces()
  loadHistory()
})
</script>
