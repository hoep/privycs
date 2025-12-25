<template>
  <div>
    <div class="mb-6 flex flex-col sm:flex-row sm:items-center gap-4">
      <div class="flex-1">
        <h3 class="text-lg font-medium text-gray-900 dark:text-white">Endpoint History</h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          Track provider activations, health changes, and routing events.
        </p>
      </div>
      <div class="flex items-center gap-3">
        <select
          v-model="dateRange"
          @change="loadHistory"
          class="rounded-md border-0 py-1.5 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-primary-600 sm:text-sm bg-white dark:bg-gray-800 dark:text-white dark:ring-gray-600"
        >
          <option value="1h">Last Hour</option>
          <option value="24h">Last 24 Hours</option>
          <option value="7d">Last 7 Days</option>
          <option value="30d">Last 30 Days</option>
        </select>
        <button
          @click="loadHistory"
          :disabled="loading"
          class="inline-flex items-center px-3 py-1.5 text-sm rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700"
        >
          <ArrowPathIcon :class="['h-4 w-4', loading ? 'animate-spin' : '']" />
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex justify-center items-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- Empty State -->
    <div v-else-if="events.length === 0" class="text-center py-12 bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700">
      <ClockIcon class="mx-auto h-12 w-12 text-gray-400" />
      <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No events</h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Events will appear here as providers change status.</p>
    </div>

    <!-- Event Timeline -->
    <div v-else class="flow-root">
      <ul class="-mb-8">
        <li v-for="(event, index) in events" :key="event.id">
          <div class="relative pb-8">
            <span
              v-if="index !== events.length - 1"
              class="absolute left-5 top-5 -ml-px h-full w-0.5 bg-gray-200 dark:bg-gray-700"
            ></span>
            <div class="relative flex items-start space-x-3">
              <div
                :class="[
                  'relative flex h-10 w-10 items-center justify-center rounded-full ring-8 ring-white dark:ring-gray-900',
                  getEventIconClass(event.event_type)
                ]"
              >
                <component :is="getEventIcon(event.event_type)" class="h-5 w-5 text-white" />
              </div>
              <div class="flex-1 min-w-0">
                <div class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 p-4">
                  <div class="flex items-center justify-between mb-2">
                    <span
                      :class="[
                        'inline-flex items-center px-2 py-0.5 rounded text-xs font-medium',
                        getEventBadgeClass(event.event_type)
                      ]"
                    >
                      {{ formatEventType(event.event_type) }}
                    </span>
                    <time class="text-xs text-gray-500 dark:text-gray-400">
                      {{ formatTime(event.created_at) }}
                    </time>
                  </div>
                  <p class="text-sm font-medium text-gray-900 dark:text-white">
                    {{ event.provider_name || event.peer_name || 'Unknown Provider' }}
                  </p>
                  <p v-if="event.details" class="mt-1 text-sm text-gray-600 dark:text-gray-400">
                    {{ event.details }}
                  </p>
                </div>
              </div>
            </div>
          </div>
        </li>
      </ul>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import {
  ArrowPathIcon,
  ClockIcon,
  CheckCircleIcon,
  XCircleIcon,
  ArrowsRightLeftIcon,
  ExclamationTriangleIcon,
  BoltIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { formatDistanceToNow, parseISO } from 'date-fns'

const loading = ref(false)
const events = ref([])
const dateRange = ref('24h')

const loadHistory = async () => {
  loading.value = true
  try {
    const range = dateRange.value === '1h' ? '1 hour' :
                  dateRange.value === '24h' ? '24 hours' :
                  dateRange.value === '7d' ? '7 days' : '30 days'
    const data = await apiRequest(`/api/v1/overlay/history?range=${encodeURIComponent(range)}&limit=50`)
    events.value = data.events || []
  } catch (err) {
    console.error('Failed to load history:', err)
    events.value = []
  } finally {
    loading.value = false
  }
}

const getEventIcon = (type) => {
  switch (type) {
    case 'health_change': return ExclamationTriangleIcon
    case 'activated': return CheckCircleIcon
    case 'deactivated': return XCircleIcon
    case 'rotated': return ArrowsRightLeftIcon
    default: return BoltIcon
  }
}

const getEventIconClass = (type) => {
  switch (type) {
    case 'health_change': return 'bg-warning-500'
    case 'activated': return 'bg-success-500'
    case 'deactivated': return 'bg-error-500'
    case 'rotated': return 'bg-info-500'
    default: return 'bg-gray-500'
  }
}

const getEventBadgeClass = (type) => {
  switch (type) {
    case 'health_change': return 'bg-warning-100 dark:bg-warning-900/30 text-warning-800 dark:text-warning-300'
    case 'activated': return 'bg-success-100 dark:bg-success-900/30 text-success-800 dark:text-success-300'
    case 'deactivated': return 'bg-error-100 dark:bg-error-900/30 text-error-800 dark:text-error-300'
    case 'rotated': return 'bg-info-100 dark:bg-info-900/30 text-info-800 dark:text-info-300'
    default: return 'bg-gray-100 dark:bg-gray-700 text-gray-800 dark:text-gray-300'
  }
}

const formatEventType = (type) => {
  switch (type) {
    case 'health_change': return 'Health Change'
    case 'activated': return 'Activated'
    case 'deactivated': return 'Deactivated'
    case 'rotated': return 'Rotated'
    default: return type
  }
}

const formatTime = (timestamp) => {
  if (!timestamp) return 'Unknown'
  try {
    return formatDistanceToNow(parseISO(timestamp), { addSuffix: true })
  } catch {
    return timestamp
  }
}

onMounted(() => {
  loadHistory()
})
</script>
