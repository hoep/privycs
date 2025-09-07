<template>
  <div class="realtime-metrics-panel">
    <!-- Connection Status Header -->
    <div class="flex items-center justify-between p-4 border-b border-gray-200 dark:border-gray-700">
      <div class="flex items-center space-x-3">
        <h3 class="text-lg font-medium text-text">Real-time System Metrics</h3>
        <div :class="connectionStatusClass" class="flex items-center space-x-2">
          <div class="status-indicator"></div>
          <span class="text-xs font-medium">{{ connectionStatusText }}</span>
        </div>
      </div>
      <div class="flex items-center space-x-2">
        <button
          v-if="!isConnected"
          @click="connect"
          class="btn btn-sm btn-primary"
        >
          Connect
        </button>
        <button
          v-else
          @click="disconnect"
          class="btn btn-sm btn-secondary"
        >
          Disconnect
        </button>
        <div v-if="lastUpdate" class="text-xs text-text-secondary">
          Updated {{ timeAgo(lastUpdate) }}
        </div>
      </div>
    </div>

    <!-- Metrics Content -->
    <div v-if="hasMetrics" class="p-6 space-y-6">
      <!-- System Health Score -->
      <div class="system-health-card">
        <div class="flex items-center justify-between">
          <div>
            <h4 class="text-sm font-medium text-text-secondary">System Health</h4>
            <div class="flex items-center space-x-2 mt-1">
              <div class="text-2xl font-bold" :class="healthScoreColor">
                {{ systemHealth.score }}
              </div>
              <div class="text-sm text-text-secondary">/100</div>
              <div :class="healthStatusClass" class="px-2 py-1 rounded text-xs font-medium">
                {{ systemHealth.status }}
              </div>
            </div>
          </div>
          <div class="relative w-16 h-16">
            <svg class="w-16 h-16 transform -rotate-90" viewBox="0 0 64 64">
              <circle
                cx="32"
                cy="32"
                r="28"
                stroke="currentColor"
                stroke-width="8"
                fill="none"
                class="text-gray-200 dark:text-gray-700"
              />
              <circle
                cx="32"
                cy="32"
                r="28"
                stroke="currentColor"
                stroke-width="8"
                fill="none"
                :stroke-dasharray="`${(systemHealth.score / 100) * 175.9} 175.9`"
                :class="healthScoreColor"
                class="transition-all duration-500"
              />
            </svg>
            <div class="absolute inset-0 flex items-center justify-center">
              <component :is="healthIcon" class="w-6 h-6" :class="healthScoreColor" />
            </div>
          </div>
        </div>
        
        <!-- Health Issues -->
        <div v-if="systemHealth.issues.length > 0" class="mt-4">
          <h5 class="text-xs font-medium text-text-secondary mb-2">Issues:</h5>
          <div class="space-y-1">
            <div
              v-for="issue in systemHealth.issues"
              :key="issue"
              class="flex items-center space-x-2 text-xs text-warning-600"
            >
              <ExclamationTriangleIcon class="w-3 h-3" />
              <span>{{ issue }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Key Metrics Grid -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <!-- CPU Usage -->
        <div class="metric-card">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-2">
              <CpuChipIcon class="w-5 h-5 text-blue-500" />
              <span class="text-sm font-medium text-text">CPU</span>
            </div>
            <div :class="getStatusColor(performanceMetrics.cpu.status)" class="text-xs px-2 py-1 rounded font-medium">
              {{ performanceMetrics.cpu.status }}
            </div>
          </div>
          <div class="mt-3">
            <div class="flex items-end space-x-1">
              <span class="text-2xl font-bold text-text">
                {{ performanceMetrics.cpu.current.toFixed(1) }}
              </span>
              <span class="text-sm text-text-secondary">%</span>
            </div>
            <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2 mt-2">
              <div
                class="h-2 rounded-full transition-all duration-500"
                :class="getCPUBarColor(performanceMetrics.cpu.current)"
                :style="{ width: `${performanceMetrics.cpu.current}%` }"
              ></div>
            </div>
          </div>
        </div>

        <!-- Memory Usage -->
        <div class="metric-card">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-2">
              <ServerIcon class="w-5 h-5 text-green-500" />
              <span class="text-sm font-medium text-text">Memory</span>
            </div>
            <div :class="getStatusColor(performanceMetrics.memory.status)" class="text-xs px-2 py-1 rounded font-medium">
              {{ performanceMetrics.memory.status }}
            </div>
          </div>
          <div class="mt-3">
            <div class="flex items-end space-x-1">
              <span class="text-2xl font-bold text-text">
                {{ performanceMetrics.memory.current.toFixed(1) }}
              </span>
              <span class="text-sm text-text-secondary">%</span>
            </div>
            <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2 mt-2">
              <div
                class="h-2 rounded-full transition-all duration-500"
                :class="getMemoryBarColor(performanceMetrics.memory.current)"
                :style="{ width: `${performanceMetrics.memory.current}%` }"
              ></div>
            </div>
          </div>
        </div>

        <!-- Network Activity -->
        <div class="metric-card">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-2">
              <GlobeAltIcon class="w-5 h-5 text-purple-500" />
              <span class="text-sm font-medium text-text">Network</span>
            </div>
            <div class="text-xs px-2 py-1 rounded font-medium bg-blue-50 text-blue-600 dark:bg-blue-900 dark:text-blue-300">
              {{ performanceMetrics.network.interfaces }} interfaces
            </div>
          </div>
          <div class="mt-3">
            <div class="text-sm text-text-secondary mb-1">Total Traffic</div>
            <div class="text-lg font-bold text-text">{{ performanceMetrics.network.totalTraffic }}</div>
            <div class="text-xs text-text-secondary">
              {{ performanceMetrics.network.connections }} active connections
            </div>
          </div>
        </div>

        <!-- VPN Status -->
        <div class="metric-card">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-2">
              <ShieldCheckIcon class="w-5 h-5 text-indigo-500" />
              <span class="text-sm font-medium text-text">VPN</span>
            </div>
            <div class="text-xs px-2 py-1 rounded font-medium bg-green-50 text-green-600 dark:bg-green-900 dark:text-green-300">
              {{ performanceMetrics.vpn.availability }}
            </div>
          </div>
          <div class="mt-3">
            <div class="grid grid-cols-2 gap-2 text-xs">
              <div>
                <div class="text-text-secondary">Connections</div>
                <div class="font-medium text-text">{{ performanceMetrics.vpn.connections }}</div>
              </div>
              <div>
                <div class="text-text-secondary">Throughput</div>
                <div class="font-medium text-text">{{ performanceMetrics.vpn.throughput }}</div>
              </div>
              <div>
                <div class="text-text-secondary">Peers</div>
                <div class="font-medium text-text">{{ performanceMetrics.vpn.peers }}</div>
              </div>
              <div>
                <div class="text-text-secondary">Latency</div>
                <div class="font-medium text-text">{{ performanceMetrics.vpn.latency }}</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Detailed Network Interfaces -->
      <div class="network-interfaces-section">
        <h4 class="text-sm font-medium text-text mb-3">Network Interfaces</h4>
        <div class="space-y-2">
          <div
            v-for="networkInterface in metrics.system.network.interfaces"
            :key="networkInterface.name"
            class="flex items-center justify-between p-3 bg-gray-50 dark:bg-gray-800 rounded-lg"
          >
            <div class="flex items-center space-x-3">
              <div
                :class="networkInterface.status === 'up' ? 'bg-green-400' : 'bg-red-400'"
                class="w-2 h-2 rounded-full"
              ></div>
              <div>
                <div class="text-sm font-medium text-text">{{ networkInterface.name }}</div>
                <div class="text-xs text-text-secondary">
                  {{ formatBytes(networkInterface.speed_mbps * 1024 * 1024) }}/s
                </div>
              </div>
            </div>
            <div class="text-right">
              <div class="text-xs text-text-secondary">RX/TX</div>
              <div class="text-sm font-medium text-text">
                {{ formatBytes(networkInterface.rx_bytes) }} / {{ formatBytes(networkInterface.tx_bytes) }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- VPN Interfaces -->
      <div v-if="metrics.system.vpn.interfaces.length > 0" class="vpn-interfaces-section">
        <h4 class="text-sm font-medium text-text mb-3">VPN Interfaces</h4>
        <div class="space-y-2">
          <div
            v-for="vpnInterface in metrics.system.vpn.interfaces"
            :key="vpnInterface.name"
            class="flex items-center justify-between p-3 bg-indigo-50 dark:bg-indigo-900/20 rounded-lg"
          >
            <div class="flex items-center space-x-3">
              <ShieldCheckIcon class="w-4 h-4 text-indigo-500" />
              <div>
                <div class="text-sm font-medium text-text">{{ vpnInterface.name }}</div>
                <div class="text-xs text-text-secondary capitalize">
                  {{ vpnInterface.type }} • {{ vpnInterface.status }}
                </div>
              </div>
            </div>
            <div class="text-right">
              <div class="text-sm font-medium text-text">
                {{ vpnInterface.connected_peers }} peers
              </div>
              <div class="text-xs text-text-secondary">
                Last handshake: {{ timeAgo(vpnInterface.last_handshake) }}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-else-if="isConnecting" class="p-12 text-center">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto"></div>
      <p class="text-text-secondary mt-4">Connecting to metrics service...</p>
    </div>

    <!-- Error State -->
    <div v-else-if="connectionError" class="p-12 text-center">
      <ExclamationTriangleIcon class="h-12 w-12 text-danger-500 mx-auto" />
      <p class="text-text mt-4">Failed to connect to metrics service</p>
      <p class="text-text-secondary text-sm mt-1">{{ connectionError }}</p>
      <button @click="connect" class="btn btn-primary mt-4">
        Retry Connection
      </button>
    </div>

    <!-- No Connection State -->
    <div v-else class="p-12 text-center">
      <GlobeAltIcon class="h-12 w-12 text-text-secondary mx-auto" />
      <p class="text-text mt-4">Real-time metrics available</p>
      <p class="text-text-secondary text-sm mt-1">Connect to view live system metrics</p>
      <button @click="connect" class="btn btn-primary mt-4">
        Connect
      </button>
    </div>
  </div>
</template>

<script setup>
import { computed, watch } from 'vue'
import {
  CpuChipIcon,
  ServerIcon,
  GlobeAltIcon,
  ShieldCheckIcon,
  ExclamationTriangleIcon,
  CheckCircleIcon,
  SignalIcon,
  ExclamationCircleIcon,
} from '@heroicons/vue/24/outline'

import { useRealtimeMetrics } from '@/composables/useRealtimeMetrics'
import { useRealtimeAlerts } from '@/composables/useRealtimeAlerts'

// Initialize real-time metrics
const {
  isConnected,
  isConnecting,
  connectionError,
  lastUpdate,
  metrics,
  systemHealth,
  performanceMetrics,
  hasMetrics,
  connect,
  disconnect
} = useRealtimeMetrics()

// Initialize alerts monitoring
const { monitorMetrics } = useRealtimeAlerts()

// Monitor metrics for alerts when they change
watch(metrics, (newMetrics) => {
  if (newMetrics) {
    monitorMetrics(newMetrics)
  }
}, { immediate: true })

// Connection status styling
const connectionStatusClass = computed(() => {
  const base = 'px-3 py-1 rounded-full text-xs'
  if (isConnected.value) return `${base} bg-green-50 text-green-700 dark:bg-green-900 dark:text-green-300`
  if (isConnecting.value) return `${base} bg-yellow-50 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300`
  if (connectionError.value) return `${base} bg-red-50 text-red-700 dark:bg-red-900 dark:text-red-300`
  return `${base} bg-gray-50 text-gray-700 dark:bg-gray-800 dark:text-gray-300`
})

const connectionStatusText = computed(() => {
  if (isConnected.value) return 'Connected'
  if (isConnecting.value) return 'Connecting'
  if (connectionError.value) return 'Error'
  return 'Disconnected'
})

// Health status styling
const healthScoreColor = computed(() => {
  if (!systemHealth.value) return 'text-gray-500'
  const score = systemHealth.value.score
  if (score > 80) return 'text-green-500'
  if (score > 60) return 'text-yellow-500'
  if (score > 40) return 'text-orange-500'
  return 'text-red-500'
})

const healthStatusClass = computed(() => {
  if (!systemHealth.value) return 'bg-gray-100 text-gray-700'
  const status = systemHealth.value.status
  const classes = {
    'excellent': 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    'good': 'bg-blue-100 text-blue-700 dark:bg-blue-900 dark:text-blue-300',
    'warning': 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300',
    'critical': 'bg-red-100 text-red-700 dark:bg-red-900 dark:text-red-300'
  }
  return classes[status] || 'bg-gray-100 text-gray-700'
})

const healthIcon = computed(() => {
  if (!systemHealth.value) return ExclamationCircleIcon
  const status = systemHealth.value.status
  const icons = {
    'excellent': CheckCircleIcon,
    'good': CheckCircleIcon,
    'warning': ExclamationTriangleIcon,
    'critical': ExclamationCircleIcon
  }
  return icons[status] || ExclamationCircleIcon
})

// Utility functions
function getStatusColor(status) {
  const colors = {
    'good': 'bg-green-50 text-green-700 dark:bg-green-900 dark:text-green-300',
    'moderate': 'bg-blue-50 text-blue-700 dark:bg-blue-900 dark:text-blue-300',
    'warning': 'bg-yellow-50 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300',
    'critical': 'bg-red-50 text-red-700 dark:bg-red-900 dark:text-red-300'
  }
  return colors[status] || 'bg-gray-50 text-gray-700'
}

function getCPUBarColor(usage) {
  if (usage > 90) return 'bg-red-500'
  if (usage > 75) return 'bg-orange-500'
  if (usage > 50) return 'bg-yellow-500'
  return 'bg-green-500'
}

function getMemoryBarColor(usage) {
  if (usage > 95) return 'bg-red-500'
  if (usage > 85) return 'bg-orange-500'
  if (usage > 75) return 'bg-yellow-500'
  return 'bg-blue-500'
}

function formatBytes(bytes) {
  if (bytes === 0) return '0 Bytes'
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

function timeAgo(date) {
  if (!date) return 'never'
  const now = new Date()
  const diffInSeconds = Math.floor((now - new Date(date)) / 1000)
  
  if (diffInSeconds < 60) return `${diffInSeconds}s ago`
  if (diffInSeconds < 3600) return `${Math.floor(diffInSeconds / 60)}m ago`
  if (diffInSeconds < 86400) return `${Math.floor(diffInSeconds / 3600)}h ago`
  return `${Math.floor(diffInSeconds / 86400)}d ago`
}
</script>

<style scoped>
.realtime-metrics-panel {
  @apply bg-white dark:bg-gray-900 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700;
}

.system-health-card {
  @apply p-4 bg-gradient-to-r from-blue-50 to-indigo-50 dark:from-blue-900/20 dark:to-indigo-900/20 rounded-lg border border-blue-200 dark:border-blue-800;
}

.metric-card {
  @apply p-4 bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow;
}

.status-indicator {
  @apply w-2 h-2 rounded-full animate-pulse;
  background-color: currentColor;
}

.network-interfaces-section,
.vpn-interfaces-section {
  @apply border-t border-gray-200 dark:border-gray-700 pt-6;
}
</style>