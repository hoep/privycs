<template>
  <div>
    <div class="mb-6 flex flex-col sm:flex-row sm:items-center gap-4">
      <div class="flex-1">
        <h3 class="text-lg font-medium text-text">Endpoint History</h3>
        <p class="mt-1 text-sm text-text-secondary">
          Track provider activations, health changes, and routing events.
        </p>
      </div>
      <div class="flex items-center gap-3">
        <AppListbox
          v-model="dateRange"
          @update:model-value="loadHistory"
          :options="[
            { value: '1h', label: 'Last Hour' },
            { value: '24h', label: 'Last 24 Hours' },
            { value: '7d', label: 'Last 7 Days' },
            { value: '30d', label: 'Last 30 Days' },
          ]"
          placeholder="Select range..."
          button-class="min-w-[10rem]"
        />
        <button
          @click="loadHistory"
          :disabled="loading"
          class="inline-flex items-center px-3 py-1.5 text-sm rounded-md border border-border bg-surface text-text hover:bg-surface-secondary"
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
    <div v-else-if="events.length === 0" class="text-center py-12 card">
      <ClockIcon class="mx-auto h-12 w-12 text-text-secondary" />
      <h3 class="mt-2 text-sm font-semibold text-text">No events</h3>
      <p class="mt-1 text-sm text-text-secondary">Events will appear here as providers change status.</p>
    </div>

    <!-- Event Timeline -->
    <div v-else class="flow-root">
      <ul class="-mb-8">
        <li v-for="(event, index) in events" :key="event.id">
          <div class="relative pb-8">
            <span
              v-if="index !== events.length - 1"
              class="absolute left-5 top-5 -ml-px h-full w-0.5 bg-border"
            ></span>
            <div class="relative flex items-start space-x-3">
              <div
                :class="[
                  'relative flex h-10 w-10 items-center justify-center rounded-full ring-8 ring-surface',
                  getEventIconClass(event.event_type)
                ]"
              >
                <component :is="getEventIcon(event.event_type)" class="h-5 w-5 text-white" />
              </div>
              <div class="flex-1 min-w-0">
                <div class="card p-4">
                  <div class="flex items-center justify-between mb-2">
                    <span
                      :class="[
                        'inline-flex items-center px-2 py-0.5 rounded text-xs font-medium',
                        getEventBadgeClass(event.event_type)
                      ]"
                    >
                      {{ formatEventType(event.event_type) }}
                    </span>
                    <time class="text-xs text-text-secondary">
                      {{ formatTime(event.created_at) }}
                    </time>
                  </div>
                  <p class="text-sm font-medium text-text">
                    {{ event.provider_name || event.peer_name || 'Unknown Provider' }}
                  </p>
                  <p v-if="event.details" class="mt-1 text-sm text-text-secondary">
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
import AppListbox from '@/components/ui/AppListbox.vue'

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
    case 'health_change': return 'bg-primary-500'
    case 'activated': return 'bg-primary-500'
    case 'deactivated': return 'bg-primary-500'
    case 'rotated': return 'bg-primary-500'
    default: return 'bg-surface-tertiary'
  }
}

const getEventBadgeClass = (type) => {
  switch (type) {
    case 'health_change': return 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300'
    case 'activated': return 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300'
    case 'deactivated': return 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300'
    case 'rotated': return 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300'
    default: return 'bg-surface-tertiary text-text-secondary'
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
