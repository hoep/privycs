<template>
  <div class="realtime-alerts-panel bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 overflow-hidden">
    <!-- Header -->
    <div class="flex items-center justify-between p-6 border-b border-gray-100 dark:border-gray-700/50">
      <div class="flex items-center space-x-3">
        <div class="p-3 bg-gradient-to-br from-error-500 to-warning-600 rounded-xl text-white">
          <ExclamationTriangleIcon class="h-6 w-6" />
        </div>
        <div>
          <h3 class="text-xl font-semibold text-gray-900 dark:text-white">System Alerts</h3>
          <div :class="systemStatusClass" class="flex items-center space-x-2 mt-1">
            <div class="status-indicator"></div>
            <span class="text-xs font-medium capitalize">{{ systemStatus }}</span>
          </div>
        </div>
      </div>
      <div class="flex items-center space-x-2">
        <div class="text-sm text-gray-500 dark:text-gray-400">
          {{ alertStats.total }} alerts • {{ alertStats.last24h }} today
        </div>
        <div class="relative">
          <button
            @click="showAlertMenu = !showAlertMenu"
            class="p-1 text-gray-400 hover:text-gray-600 dark:hover:text-gray-200 rounded"
          >
            <EllipsisVerticalIcon class="w-4 h-4" />
          </button>
          <div
            v-if="showAlertMenu"
            class="absolute right-0 top-8 w-48 bg-white dark:bg-gray-800 rounded-lg shadow-lg border border-gray-200 dark:border-gray-700 z-10"
          >
            <div class="p-2">
              <button
                @click="clearResolvedAlerts"
                class="w-full text-left px-3 py-2 text-sm text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700 rounded"
              >
                Clear Resolved
              </button>
              <button
                @click="clearAllAlerts"
                class="w-full text-left px-3 py-2 text-sm text-error-600 hover:bg-error-50 dark:hover:bg-error-900/20 rounded"
              >
                Clear All
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Alert Statistics -->
    <div class="p-6 bg-gradient-to-r from-gray-50 to-gray-100 dark:from-gray-800/50 dark:to-gray-700/30 border-b border-gray-100 dark:border-gray-700/50">
      <div class="grid grid-cols-4 gap-3">
        <!-- Critical Mini Card -->
        <div class="p-3 bg-white/70 dark:bg-gray-700/50 rounded-lg border border-error-200 dark:border-error-800/30">
          <div class="text-center">
            <div class="text-xs text-error-600 dark:text-error-400 font-medium mb-1">Critical</div>
            <div class="text-xl font-bold text-gray-900 dark:text-white">{{ criticalAlertCount }}</div>
          </div>
        </div>
        <!-- Warning Mini Card -->
        <div class="p-3 bg-white/70 dark:bg-gray-700/50 rounded-lg border border-warning-200 dark:border-warning-800/30">
          <div class="text-center">
            <div class="text-xs text-warning-600 dark:text-warning-400 font-medium mb-1">Warning</div>
            <div class="text-xl font-bold text-gray-900 dark:text-white">{{ warningAlertCount }}</div>
          </div>
        </div>
        <!-- Last Hour Mini Card -->
        <div class="p-3 bg-white/70 dark:bg-gray-700/50 rounded-lg border border-info-200 dark:border-info-800/30">
          <div class="text-center">
            <div class="text-xs text-info-600 dark:text-info-400 font-medium mb-1">Last Hour</div>
            <div class="text-xl font-bold text-gray-900 dark:text-white">{{ alertStats.lastHour }}</div>
          </div>
        </div>
        <!-- Resolved Mini Card -->
        <div class="p-3 bg-white/70 dark:bg-gray-700/50 rounded-lg border border-success-200 dark:border-success-800/30">
          <div class="text-center">
            <div class="text-xs text-success-600 dark:text-success-400 font-medium mb-1">Resolved</div>
            <div class="text-xl font-bold text-gray-900 dark:text-white">{{ alertStats.resolved }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Active Alerts -->
    <div class="active-alerts-section p-6">
      <div v-if="hasActiveAlerts" class="divide-y divide-gray-100 dark:divide-gray-700/50">
        <div
          v-for="alert in activeAlerts"
          :key="alert.id"
          class="alert-item"
          :class="alertItemClass(alert)"
        >
          <div class="flex items-start space-x-3 p-4">
            <!-- Alert Icon -->
            <div class="flex-shrink-0 mt-0.5">
              <div :class="alertIconClass(alert)" class="p-2 rounded-full">
                <component :is="getAlertIcon(alert)" class="w-4 h-4" />
              </div>
            </div>

            <!-- Alert Content -->
            <div class="flex-1 min-w-0">
              <div class="flex items-start justify-between">
                <div class="flex-1">
                  <h4 class="text-sm font-medium text-gray-900 dark:text-white">{{ alert.title }}</h4>
                  <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">{{ alert.message }}</p>
                  <div class="flex items-center space-x-4 mt-2 text-xs text-gray-500 dark:text-gray-400">
                    <span>{{ formatAlertTime(alert.timestamp) }}</span>
                    <span class="capitalize">{{ alert.category }}</span>
                    <span v-if="alert.value !== undefined">
                      Value: {{ formatAlertValue(alert) }}
                    </span>
                  </div>
                </div>

                <!-- Alert Actions -->
                <div class="flex items-center space-x-1 ml-4">
                  <button
                    v-if="!alert.acknowledgedAt"
                    @click="acknowledgeAlert(alert.id)"
                    class="p-1 text-gray-400 hover:text-gray-600 dark:hover:text-gray-200 rounded"
                    title="Acknowledge"
                  >
                    <CheckIcon class="w-4 h-4" />
                  </button>
                  <button
                    @click="dismissAlert(alert.id)"
                    class="p-1 text-gray-400 hover:text-error-600 rounded"
                    title="Dismiss"
                  >
                    <XMarkIcon class="w-4 h-4" />
                  </button>
                </div>
              </div>

              <!-- Alert Actions -->
              <div v-if="alert.actions && alert.actions.length > 0" class="mt-3">
                <div class="flex flex-wrap gap-2">
                  <button
                    v-for="action in alert.actions"
                    :key="action.action"
                    @click="handleAlertAction(action, alert)"
                    class="text-xs px-2 py-1 bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300 rounded hover:bg-primary-100 dark:hover:bg-primary-900/30"
                  >
                    {{ action.label }}
                  </button>
                </div>
              </div>

              <!-- Acknowledged Status -->
              <div v-if="alert.acknowledgedAt" class="mt-2 flex items-center space-x-2 text-xs text-success-600">
                <CheckCircleIcon class="w-3 h-3" />
                <span>Acknowledged {{ formatAlertTime(alert.acknowledgedAt) }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- No Active Alerts -->
      <div v-else class="py-12 text-center">
        <ShieldCheckIcon class="h-12 w-12 text-success-500 mx-auto" />
        <p class="text-gray-900 dark:text-white mt-4 font-medium">All systems operational</p>
        <p class="text-gray-500 dark:text-gray-400 text-sm mt-1">No active alerts</p>
      </div>
    </div>

    <!-- Recent Resolved Alerts -->
    <div v-if="recentResolvedAlerts.length > 0" class="border-t border-gray-100 dark:border-gray-700/50">
      <div class="p-6">
        <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-3">Recently Resolved</h4>
        <div class="space-y-2">
          <div
            v-for="alert in recentResolvedAlerts"
            :key="alert.id"
            class="flex items-center justify-between p-2 bg-success-50 dark:bg-success-900/20 rounded text-xs"
          >
            <div class="flex items-center space-x-2">
              <CheckCircleIcon class="w-3 h-3 text-success-500" />
              <span class="text-gray-700 dark:text-gray-300">{{ alert.title }}</span>
            </div>
            <span class="text-gray-500 dark:text-gray-400">{{ formatAlertTime(alert.resolvedAt) }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import {
  ExclamationTriangleIcon,
  ExclamationCircleIcon,
  ShieldCheckIcon,
  CheckIcon,
  CheckCircleIcon,
  XMarkIcon,
  EllipsisVerticalIcon,
  CpuChipIcon,
  ServerIcon,
  GlobeAltIcon,
  SignalIcon,
  ClockIcon,
} from '@heroicons/vue/24/outline'

import { useRealtimeAlerts } from '@/composables/useRealtimeAlerts'

// Props
const props = defineProps({
  metrics: {
    type: Object,
    default: null
  }
})

// Initialize alerts system
const {
  alerts,
  activeAlerts,
  alertStats,
  systemStatus,
  monitorMetrics,
  acknowledgeAlert,
  dismissAlert,
  clearAllAlerts,
  clearResolvedAlerts,
  hasActiveAlerts,
  criticalAlertCount,
  warningAlertCount
} = useRealtimeAlerts()

// Component state
const showAlertMenu = ref(false)

// Monitor metrics when they change
watch(() => props.metrics, (newMetrics) => {
  if (newMetrics) {
    monitorMetrics(newMetrics)
  }
}, { immediate: true })

// Computed properties
const systemStatusClass = computed(() => {
  const base = 'px-3 py-1 rounded-full text-xs'
  const statusColors = {
    'healthy': `${base} bg-success-50 text-success-700 dark:bg-success-900 dark:text-success-300`,
    'warning': `${base} bg-warning-50 text-warning-700 dark:bg-warning-900 dark:text-warning-300`,
    'critical': `${base} bg-error-50 text-error-700 dark:bg-error-900 dark:text-error-300`
  }
  return statusColors[systemStatus.value] || statusColors['healthy']
})

const recentResolvedAlerts = computed(() => {
  return alerts.value
    .filter(alert => alert.resolved && alert.resolvedAt)
    .slice(0, 5)
    .sort((a, b) => b.resolvedAt - a.resolvedAt)
})

// Alert styling functions
function alertItemClass(alert) {
  const base = 'hover:bg-gray-50 dark:hover:bg-gray-800/50'
  if (alert.severity === 'critical') {
    return `${base} border-l-4 border-error-500 bg-error-50/30 dark:bg-error-900/10`
  } else if (alert.severity === 'warning') {
    return `${base} border-l-4 border-warning-500 bg-warning-50/30 dark:bg-warning-900/10`
  }
  return base
}

function alertIconClass(alert) {
  if (alert.severity === 'critical') {
    return 'bg-error-100 text-error-600 dark:bg-error-900 dark:text-error-300'
  } else if (alert.severity === 'warning') {
    return 'bg-warning-100 text-warning-600 dark:bg-warning-900 dark:text-warning-300'
  }
  return 'bg-info-100 text-info-600 dark:bg-info-900 dark:text-info-300'
}

function getAlertIcon(alert) {
  const iconMap = {
    'cpu': CpuChipIcon,
    'memory': ServerIcon,
    'network': GlobeAltIcon,
    'vpn': ShieldCheckIcon,
    'latency': ClockIcon,
    'packet_loss': SignalIcon,
    'availability': ShieldCheckIcon
  }
  return iconMap[alert.icon] || ExclamationTriangleIcon
}

// Utility functions
function formatAlertTime(timestamp) {
  if (!timestamp) return 'unknown'
  const date = new Date(timestamp)
  const now = new Date()
  const diffInSeconds = Math.floor((now - date) / 1000)

  if (diffInSeconds < 60) return `${diffInSeconds}s ago`
  if (diffInSeconds < 3600) return `${Math.floor(diffInSeconds / 60)}m ago`
  if (diffInSeconds < 86400) return `${Math.floor(diffInSeconds / 3600)}h ago`
  return date.toLocaleDateString()
}

function formatAlertValue(alert) {
  if (alert.value === undefined) return ''

  if (alert.type.includes('cpu') || alert.type.includes('memory')) {
    return `${alert.value.toFixed(1)}%`
  } else if (alert.type.includes('latency')) {
    return `${alert.value.toFixed(1)}ms`
  } else if (alert.type.includes('packet_loss')) {
    return `${alert.value.toFixed(2)}%`
  } else if (alert.type.includes('availability')) {
    return `${alert.value.toFixed(2)}%`
  }

  return alert.value.toString()
}

function handleAlertAction(action, alert) {

  // Handle predefined actions
  switch (action.action) {
    case 'view_processes':
      // Navigate to processes view
      break
    case 'view_cpu_details':
      // Navigate to CPU details
      break
    case 'view_memory_details':
      // Navigate to memory details
      break
    case 'free_memory':
      // Trigger memory cleanup
      break
    case 'check_vpn_config':
      // Navigate to VPN configuration
      break
    case 'restart_vpn':
      // Restart VPN service
      break
    case 'check_interface':
      // Check network interface
      break
    default:
  }
}

// Close menu when clicking outside
const menuRef = ref(null)

const handleClickOutside = (event) => {
  if (menuRef.value && !menuRef.value.contains(event.target)) {
    showAlertMenu.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.status-indicator {
  @apply w-2 h-2 rounded-full animate-pulse;
  background-color: currentColor;
}

.alert-item {
  @apply transition-all duration-200 hover:scale-[1.01];
}

/* Glassmorphism effect */
.realtime-alerts-panel {
  backdrop-filter: blur(8px);
}
</style>
