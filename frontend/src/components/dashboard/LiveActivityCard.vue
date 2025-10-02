<template>
  <div class="bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 overflow-hidden">
    <!-- Header -->
    <div class="p-6 border-b border-gray-100 dark:border-gray-700/50">
      <div class="flex items-center justify-between">
        <h3 class="text-xl font-semibold text-gray-900 dark:text-white flex items-center space-x-2">
          <component :is="ClockIcon" class="h-6 w-6 text-purple-600" />
          <span>Live Activity</span>
        </h3>
        <!-- Time Range Filters -->
        <div class="flex items-center space-x-2">
          <button
            v-for="range in timeRanges"
            :key="range.value"
            @click="selectedRange = range.value; loadActivity()"
            :class="[
              'px-3 py-1 text-sm font-medium rounded-lg transition-colors',
              selectedRange === range.value
                ? 'bg-purple-600 text-white'
                : 'bg-gray-100 dark:bg-gray-700 text-gray-700 dark:text-gray-300 hover:bg-gray-200 dark:hover:bg-gray-600'
            ]"
          >
            {{ range.label }}
          </button>
        </div>
      </div>
    </div>

    <!-- Activity Timeline -->
    <div class="p-6">
      <div v-if="isLoading" class="text-center py-8">
        <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-purple-600 border-r-transparent"></div>
        <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading activity...</p>
      </div>

      <div v-else-if="activities.length === 0" class="text-center py-12">
        <component :is="ClockIcon" class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-4 text-sm font-medium text-gray-900 dark:text-white">No recent activity</h3>
        <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
          Activity events will appear here in real-time
        </p>
      </div>

      <div v-else class="space-y-3 max-h-96 overflow-y-auto scrollbar-hide">
        <div
          v-for="activity in activities"
          :key="activity.id"
          class="flex items-start space-x-3 p-3 rounded-xl bg-gray-50/80 dark:bg-gray-700/50 hover:bg-white dark:hover:bg-gray-700 transition-all duration-200 border border-transparent hover:border-gray-200 dark:hover:border-gray-600"
        >
          <!-- Icon -->
          <div
            :class="[
              'flex-shrink-0 h-8 w-8 rounded-full flex items-center justify-center text-xs font-medium',
              getActivityColor(activity.event_type)
            ]"
          >
            <component :is="getActivityIcon(activity.type, activity.event_type)" class="h-4 w-4" />
          </div>

          <!-- Content -->
          <div class="flex-1 min-w-0">
            <p class="text-sm font-medium text-gray-900 dark:text-white">
              {{ getActivityMessage(activity) }}
            </p>
            <div class="flex items-center space-x-2 mt-1">
              <p class="text-xs text-gray-500 dark:text-gray-400">
                {{ getRelativeTime(activity.timestamp) }}
              </p>
              <span class="text-xs text-gray-400">•</span>
              <p class="text-xs text-gray-500 dark:text-gray-400">
                {{ activity.interface_name }}
              </p>
              <span v-if="activity.peer_endpoint" class="text-xs text-gray-400">•</span>
              <p v-if="activity.peer_endpoint" class="text-xs text-gray-500 dark:text-gray-400">
                {{ activity.peer_endpoint }}
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '@/config/api.js'
import { useWebSocket } from '@/composables/useWebSocket.js'
import {
  ClockIcon,
  SignalIcon,
  SignalSlashIcon,
  ArrowUpIcon,
  ArrowDownIcon,
  ArrowPathIcon,
  GlobeAltIcon
} from '@heroicons/vue/24/outline'

// State
const activities = ref([])
const isLoading = ref(false)
const selectedRange = ref('1h')

const timeRanges = [
  { label: '1h', value: '1h' },
  { label: '24h', value: '24h' },
  { label: '7d', value: '7d' },
  { label: 'All', value: 'all' }
]

// WebSocket setup for real-time updates
const { connected, connect, disconnect, on } = useWebSocket()

// Load activity from API
const loadActivity = async () => {
  isLoading.value = true
  try {
    const response = await apiRequest(`/api/v1/activity?range=${selectedRange.value}&limit=20`)
    if (response.status === 'success') {
      activities.value = response.events || []
    }
  } catch (error) {
    console.error('[LiveActivity] Failed to load activity:', error)
  } finally {
    isLoading.value = false
  }
}

// Handle real-time activity updates via WebSocket
const handleInterfaceStatusUpdate = (data) => {
  console.log('[LiveActivity] Interface status update:', data)

  // Create activity event from WebSocket data
  const newActivity = {
    id: `ws_${Date.now()}_${Math.random()}`,
    type: 'interface',
    event_type: data.state === 'up' ? 'state_change_up' : 'state_change_down',
    interface_name: data.interface_name,
    agent_id: data.agent_id,
    timestamp: new Date(data.timestamp * 1000),
    triggered_by: 'system',
    success: true
  }

  // Add to beginning of list
  activities.value.unshift(newActivity)

  // Keep only recent 20 events
  if (activities.value.length > 20) {
    activities.value = activities.value.slice(0, 20)
  }
}

const handlePeerActivityUpdate = (data) => {
  console.log('[LiveActivity] Peer activity update:', data)

  // Create peer activity event from WebSocket data
  const newActivity = {
    id: `ws_peer_${Date.now()}_${Math.random()}`,
    type: 'peer',
    event_type: data.event_type, // 'connected' or 'disconnected'
    interface_name: data.interface_name,
    agent_id: data.agent_id,
    peer_key: data.peer_key,
    peer_endpoint: data.peer_endpoint,
    timestamp: new Date(data.timestamp * 1000),
  }

  // Add to beginning of list
  activities.value.unshift(newActivity)

  // Keep only recent 20 events
  if (activities.value.length > 20) {
    activities.value = activities.value.slice(0, 20)
  }
}

// Activity helpers
const getActivityIcon = (type, eventType) => {
  if (type === 'peer') {
    return eventType === 'connected' ? SignalIcon : SignalSlashIcon
  } else {
    if (eventType === 'state_change_up' || eventType === 'start') return ArrowUpIcon
    if (eventType === 'state_change_down' || eventType === 'stop') return ArrowDownIcon
    if (eventType === 'restart') return ArrowPathIcon
    return GlobeAltIcon
  }
}

const getActivityColor = (eventType) => {
  if (eventType === 'connected' || eventType === 'state_change_up' || eventType === 'start') {
    return 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900 dark:text-emerald-200'
  }
  if (eventType === 'disconnected' || eventType === 'state_change_down' || eventType === 'stop') {
    return 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200'
  }
  if (eventType === 'restart') {
    return 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200'
  }
  return 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-200'
}

const getActivityMessage = (activity) => {
  if (activity.type === 'peer') {
    if (activity.event_type === 'connected') {
      return `Peer connected${activity.peer_key ? ' (' + activity.peer_key.substring(0, 8) + '...)' : ''}`
    }
    if (activity.event_type === 'disconnected') {
      const reason = activity.disconnect_reason ? ` (${activity.disconnect_reason})` : ''
      return `Peer disconnected${activity.peer_key ? ' (' + activity.peer_key.substring(0, 8) + '...)' : ''}${reason}`
    }
  } else {
    if (activity.event_type === 'state_change_up') {
      return 'Interface came up'
    }
    if (activity.event_type === 'state_change_down') {
      return 'Interface went down'
    }
    if (activity.event_type === 'start') {
      return 'Interface started'
    }
    if (activity.event_type === 'stop') {
      return 'Interface stopped'
    }
    if (activity.event_type === 'restart') {
      return 'Interface restarted'
    }
  }
  return activity.event_type
}

const getRelativeTime = (timestamp) => {
  const now = new Date()
  const then = new Date(timestamp)
  const diffMs = now - then
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)
  const diffDays = Math.floor(diffMs / 86400000)

  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffHours < 24) return `${diffHours}h ago`
  return `${diffDays}d ago`
}

onMounted(() => {
  // Load initial data
  loadActivity()

  // Subscribe to peer activity updates
  const unsubscribePeer = on('peer_activity_update', handlePeerActivityUpdate)

  // Connect to WebSocket and listen for activity events
  connect()
  const unsubscribe = on('interface_status_update', handleInterfaceStatusUpdate)

  // Cleanup on unmount
  onUnmounted(() => {
    unsubscribe()
    disconnect()
  })
})
</script>
