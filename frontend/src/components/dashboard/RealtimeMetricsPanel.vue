<template>
  <div class="bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 overflow-hidden">
    <!-- Connection Status Header -->
    <div class="flex items-center justify-between p-6 border-b border-gray-100 dark:border-gray-700/50 bg-gradient-to-r from-blue-50 to-indigo-50 dark:from-gray-800 dark:to-gray-900">
      <div class="flex items-center space-x-3">
        <div class="flex items-center space-x-2">
          <div class="p-2 bg-gradient-to-br from-blue-500 to-blue-600 rounded-lg">
            <svg class="w-5 h-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z"></path>
            </svg>
          </div>
          <h3 class="text-xl font-semibold text-gray-900 dark:text-white">Real-time System Metrics</h3>
        </div>
        <div :class="connectionStatusClass" class="flex items-center space-x-2 px-3 py-1 rounded-full">
          <div :class="statusIndicatorClass" class="w-2 h-2 rounded-full"></div>
          <span class="text-xs font-medium">{{ connectionStatusText }}</span>
        </div>
      </div>
      <div class="flex items-center space-x-3">
        <button
          v-if="!isConnected"
          @click="connect"
          class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-lg text-white bg-gradient-to-r from-blue-600 to-blue-700 hover:from-blue-700 hover:to-blue-800 transition-all duration-200"
        >
          Connect
        </button>
        <button
          v-else
          @click="disconnect"
          class="inline-flex items-center px-4 py-2 border border-gray-300 dark:border-gray-600 text-sm font-medium rounded-lg text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 transition-all duration-200"
        >
          Disconnect
        </button>
        <div v-if="lastUpdate" class="text-xs text-gray-500 dark:text-gray-400 bg-gray-100 dark:bg-gray-700 px-2 py-1 rounded">
          {{ timeAgo(lastUpdate) }}
        </div>
      </div>
    </div>

    <!-- Metrics Content -->
    <div v-if="hasMetrics" class="p-6 space-y-8">
      <!-- System Health Score -->
      <div class="bg-gradient-to-br from-blue-50 via-indigo-50 to-purple-50 dark:from-gray-800 dark:via-gray-900 dark:to-gray-800 rounded-2xl p-6 border border-blue-100 dark:border-gray-700">
        <div class="flex items-center justify-between">
          <div class="flex-1">
            <h4 class="text-lg font-semibold text-gray-900 dark:text-white mb-2">System Health Score</h4>
            <div class="flex items-center space-x-4">
              <div class="text-4xl font-bold" :class="healthScoreColor">
                {{ systemHealth.score }}
              </div>
              <div class="flex flex-col">
                <div class="text-sm text-gray-500 dark:text-gray-400">/100</div>
                <div :class="healthStatusBadgeClass" class="px-3 py-1 rounded-full text-xs font-semibold mt-1">
                  {{ systemHealth.status.toUpperCase() }}
                </div>
              </div>
            </div>
          </div>
          <div class="relative w-24 h-24">
            <svg class="w-24 h-24 transform -rotate-90" viewBox="0 0 96 96">
              <circle
                cx="48"
                cy="48"
                r="40"
                stroke="currentColor"
                stroke-width="8"
                fill="none"
                class="text-gray-200 dark:text-gray-700"
              />
              <circle
                cx="48"
                cy="48"
                r="40"
                stroke="currentColor"
                stroke-width="8"
                fill="none"
                :stroke-dasharray="`${(systemHealth.score / 100) * 251.2} 251.2`"
                :class="healthScoreColor"
                class="transition-all duration-1000 drop-shadow-sm"
              />
            </svg>
            <div class="absolute inset-0 flex items-center justify-center">
              <component :is="healthIcon" class="w-8 h-8" :class="healthScoreColor" />
            </div>
          </div>
        </div>
        
        <!-- Health Issues -->
        <div v-if="systemHealth.issues.length > 0" class="mt-6 p-4 bg-amber-50 dark:bg-amber-900/20 rounded-xl border border-amber-200 dark:border-amber-800">
          <h5 class="text-sm font-semibold text-amber-800 dark:text-amber-300 mb-3">System Issues:</h5>
          <div class="space-y-2">
            <div
              v-for="issue in systemHealth.issues"
              :key="issue"
              class="flex items-center space-x-2 text-sm text-amber-700 dark:text-amber-300"
            >
              <ExclamationTriangleIcon class="w-4 h-4" />
              <span>{{ issue }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Enhanced Key Metrics Grid -->
      <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-6">
        <!-- CPU Usage -->
        <div class="group bg-gradient-to-br from-blue-50 to-blue-100 dark:from-blue-900/50 dark:to-blue-800/30 rounded-2xl shadow-lg border border-blue-200/50 dark:border-blue-700/30 p-6 hover:shadow-xl hover:scale-105 transition-all duration-300">
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 bg-gradient-to-br from-blue-500 to-blue-600 rounded-xl shadow-lg">
                <CpuChipIcon class="w-6 h-6 text-white" />
              </div>
              <span class="text-lg font-semibold text-gray-900 dark:text-white">CPU</span>
            </div>
            <div :class="getStatusBadge(performanceMetrics.cpu.status)" class="text-xs px-3 py-1 rounded-full font-semibold">
              {{ performanceMetrics.cpu.status.toUpperCase() }}
            </div>
          </div>
          <div>
            <div class="flex items-end space-x-2 mb-3">
              <span class="text-3xl font-bold text-gray-900 dark:text-white">
                {{ performanceMetrics.cpu.current.toFixed(1) }}
              </span>
              <span class="text-lg text-gray-500 dark:text-gray-400 mb-1">%</span>
            </div>
            <div class="w-full bg-white/60 dark:bg-gray-700/60 rounded-full h-4 overflow-hidden shadow-inner">
              <div
                class="h-4 rounded-full transition-all duration-1000 bg-gradient-to-r from-blue-500 via-blue-600 to-blue-700 shadow-md"
                :style="{ width: `${Math.min(performanceMetrics.cpu.current, 100)}%` }"
              ></div>
            </div>
            <div class="text-xs text-gray-600 dark:text-gray-400 mt-2 font-medium">
              System Performance
            </div>
          </div>
        </div>

        <!-- Memory Usage -->
        <div class="group bg-gradient-to-br from-emerald-50 to-emerald-100 dark:from-emerald-900/50 dark:to-emerald-800/30 rounded-2xl shadow-lg border border-emerald-200/50 dark:border-emerald-700/30 p-6 hover:shadow-xl hover:scale-105 transition-all duration-300">
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 bg-gradient-to-br from-emerald-500 to-emerald-600 rounded-xl shadow-lg">
                <ServerIcon class="w-6 h-6 text-white" />
              </div>
              <span class="text-lg font-semibold text-gray-900 dark:text-white">Memory</span>
            </div>
            <div :class="getStatusBadge(performanceMetrics.memory.status)" class="text-xs px-3 py-1 rounded-full font-semibold">
              {{ performanceMetrics.memory.status.toUpperCase() }}
            </div>
          </div>
          <div>
            <div class="flex items-end space-x-2 mb-3">
              <span class="text-3xl font-bold text-gray-900 dark:text-white">
                {{ performanceMetrics.memory.current.toFixed(1) }}
              </span>
              <span class="text-lg text-gray-500 dark:text-gray-400 mb-1">%</span>
            </div>
            <div class="w-full bg-white/60 dark:bg-gray-700/60 rounded-full h-4 overflow-hidden shadow-inner">
              <div
                class="h-4 rounded-full transition-all duration-1000 bg-gradient-to-r from-emerald-500 via-emerald-600 to-emerald-700 shadow-md"
                :style="{ width: `${Math.min(performanceMetrics.memory.current, 100)}%` }"
              ></div>
            </div>
            <div class="text-xs text-gray-600 dark:text-gray-400 mt-2 font-medium">
              Memory Utilization
            </div>
          </div>
        </div>

        <!-- Network Activity -->
        <div class="group bg-gradient-to-br from-purple-50 to-purple-100 dark:from-purple-900/50 dark:to-purple-800/30 rounded-2xl shadow-lg border border-purple-200/50 dark:border-purple-700/30 p-6 hover:shadow-xl hover:scale-105 transition-all duration-300">
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 bg-gradient-to-br from-purple-500 to-purple-600 rounded-xl shadow-lg">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <span class="text-lg font-semibold text-gray-900 dark:text-white">Network</span>
            </div>
            <div class="text-xs px-3 py-1 rounded-full font-semibold bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200">
              {{ performanceMetrics.network.interfaces }} INTERFACES
            </div>
          </div>
          <div>
            <div class="mb-3">
              <div class="text-sm text-gray-600 dark:text-gray-400 font-medium mb-1">Total Traffic</div>
              <div class="text-2xl font-bold text-gray-900 dark:text-white">{{ performanceMetrics.network.totalTraffic }}</div>
            </div>
            <div class="grid grid-cols-1 gap-2">
              <div class="flex justify-between items-center bg-white/60 dark:bg-gray-700/60 rounded-lg px-3 py-2">
                <span class="text-xs text-gray-600 dark:text-gray-400 font-medium">Active Connections</span>
                <span class="text-sm font-bold text-gray-900 dark:text-white">{{ performanceMetrics.network.connections }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- VPN Status -->
        <div class="group bg-gradient-to-br from-indigo-50 to-indigo-100 dark:from-indigo-900/50 dark:to-indigo-800/30 rounded-2xl shadow-lg border border-indigo-200/50 dark:border-indigo-700/30 p-6 hover:shadow-xl hover:scale-105 transition-all duration-300">
          <div class="flex items-center justify-between mb-4">
            <div class="flex items-center space-x-3">
              <div class="p-3 bg-gradient-to-br from-indigo-500 to-indigo-600 rounded-xl shadow-lg">
                <ShieldCheckIcon class="w-6 h-6 text-white" />
              </div>
              <span class="text-lg font-semibold text-gray-900 dark:text-white">VPN</span>
            </div>
            <div class="text-xs px-3 py-1 rounded-full font-semibold bg-emerald-100 text-emerald-800 dark:bg-emerald-900 dark:text-emerald-200">
              {{ performanceMetrics.vpn.availability }}
            </div>
          </div>
          <div>
            <div class="grid grid-cols-2 gap-3">
              <div class="bg-white/60 dark:bg-gray-700/60 rounded-lg px-3 py-2">
                <div class="text-xs text-gray-600 dark:text-gray-400 font-medium">Connections</div>
                <div class="text-lg font-bold text-gray-900 dark:text-white">{{ performanceMetrics.vpn.connections }}</div>
              </div>
              <div class="bg-white/60 dark:bg-gray-700/60 rounded-lg px-3 py-2">
                <div class="text-xs text-gray-600 dark:text-gray-400 font-medium">Peers</div>
                <div class="text-lg font-bold text-gray-900 dark:text-white">{{ performanceMetrics.vpn.peers }}</div>
              </div>
              <div class="bg-white/60 dark:bg-gray-700/60 rounded-lg px-3 py-2">
                <div class="text-xs text-gray-600 dark:text-gray-400 font-medium">Throughput</div>
                <div class="text-sm font-bold text-gray-900 dark:text-white">{{ performanceMetrics.vpn.throughput }}</div>
              </div>
              <div class="bg-white/60 dark:bg-gray-700/60 rounded-lg px-3 py-2">
                <div class="text-xs text-gray-600 dark:text-gray-400 font-medium">Latency</div>
                <div class="text-sm font-bold text-gray-900 dark:text-white">{{ performanceMetrics.vpn.latency }}</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Network Interfaces - Only show if available -->
      <div v-if="metrics?.system?.network?.interfaces?.length > 0" class="bg-white/50 dark:bg-gray-800/50 rounded-2xl p-6 border border-gray-200/50 dark:border-gray-700/30">
        <h4 class="text-lg font-semibold text-gray-900 dark:text-white mb-4 flex items-center space-x-2">
          <GlobeAltIcon class="w-5 h-5 text-blue-600" />
          <span>Network Interfaces</span>
        </h4>
        <div class="space-y-3">
          <div
            v-for="networkInterface in metrics.system.network.interfaces"
            :key="networkInterface.name"
            class="flex items-center justify-between p-4 bg-white/80 dark:bg-gray-800/80 rounded-xl border border-gray-200/50 dark:border-gray-700/30 hover:shadow-md transition-all duration-200"
          >
            <div class="flex items-center space-x-3">
              <div
                :class="[
                  'w-3 h-3 rounded-full shadow-md',
                  networkInterface.status === 'up' 
                    ? 'bg-emerald-500 animate-pulse shadow-emerald-500/50' 
                    : 'bg-red-500 shadow-red-500/50'
                ]"
              ></div>
              <div>
                <div class="text-sm font-semibold text-gray-900 dark:text-white">{{ networkInterface.name }}</div>
                <div class="text-xs text-gray-500 dark:text-gray-400">
                  {{ formatBytes(networkInterface.speed_mbps * 1024 * 1024) }}/s capacity
                </div>
              </div>
            </div>
            <div class="text-right">
              <div class="text-xs text-gray-500 dark:text-gray-400 font-medium">RX / TX</div>
              <div class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ formatBytes(networkInterface.rx_bytes) }} / {{ formatBytes(networkInterface.tx_bytes) }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- VPN Interfaces - Only show if available -->
      <div v-if="metrics?.system?.vpn?.interfaces?.length > 0" class="bg-gradient-to-br from-indigo-50 to-purple-50 dark:from-indigo-900/30 dark:to-purple-900/30 rounded-2xl p-6 border border-indigo-200/50 dark:border-indigo-700/30">
        <h4 class="text-lg font-semibold text-gray-900 dark:text-white mb-4 flex items-center space-x-2">
          <ShieldCheckIcon class="w-5 h-5 text-indigo-600" />
          <span>VPN Interfaces</span>
        </h4>
        <div class="space-y-3">
          <div
            v-for="vpnInterface in metrics.system.vpn.interfaces"
            :key="vpnInterface.name"
            class="flex items-center justify-between p-4 bg-white/80 dark:bg-gray-800/80 rounded-xl border border-indigo-200/50 dark:border-indigo-700/30 hover:shadow-md transition-all duration-200"
          >
            <div class="flex items-center space-x-3">
              <ShieldCheckIcon class="w-5 h-5 text-indigo-500" />
              <div>
                <div class="text-sm font-semibold text-gray-900 dark:text-white">{{ vpnInterface.name }}</div>
                <div class="text-xs text-gray-500 dark:text-gray-400">
                  {{ vpnInterface.peers_count }} peers connected
                </div>
              </div>
            </div>
            <div class="text-right">
              <div class="text-xs text-gray-500 dark:text-gray-400 font-medium">Traffic</div>
              <div class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ formatBytes(vpnInterface.total_rx) }} / {{ formatBytes(vpnInterface.total_tx) }}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-else class="p-12 text-center">
      <div class="animate-spin rounded-full h-12 w-12 border-4 border-blue-500 border-t-transparent mx-auto mb-4"></div>
      <p class="text-gray-500 dark:text-gray-400 font-medium">
        {{ isConnecting ? 'Connecting to metrics stream...' : 'No metrics data available' }}
      </p>
      <p class="text-sm text-gray-400 dark:text-gray-500 mt-2">
        Ensure the agent is running and WebSocket connection is active
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch, onMounted, onUnmounted } from 'vue'
import {
  CpuChipIcon,
  ServerIcon,
  GlobeAltIcon,
  ShieldCheckIcon,
  ExclamationTriangleIcon,
  CheckCircleIcon,
  XCircleIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'

import { useRealtimeMetrics } from '@/composables/useRealtimeMetrics'
import { useToast } from '@/composables/useToast'

// Composables
const { showToast } = useToast()
const {
  metrics,
  performanceMetrics, 
  systemHealth,
  isConnected,
  isConnecting,
  connectionError,
  lastUpdate,
  connect,
  disconnect
} = useRealtimeMetrics()

// Auto-connect on mount
onMounted(() => {
  if (!isConnected.value) {
    connect()
  }
})

// Connection status styling
const connectionStatusClass = computed(() => {
  if (isConnected.value) return 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900 dark:text-emerald-200'
  if (isConnecting.value) return 'bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-200'
  if (connectionError.value) return 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200'
  return 'bg-gray-100 text-gray-800 dark:bg-gray-800 dark:text-gray-300'
})

const statusIndicatorClass = computed(() => {
  if (isConnected.value) return 'bg-emerald-500 animate-pulse'
  if (isConnecting.value) return 'bg-amber-500 animate-spin'
  if (connectionError.value) return 'bg-red-500'
  return 'bg-gray-400'
})

const connectionStatusText = computed(() => {
  if (isConnected.value) return 'Connected'
  if (isConnecting.value) return 'Connecting...'
  if (connectionError.value) return 'Connection Error'
  return 'Disconnected'
})

// Health score styling
const healthScoreColor = computed(() => {
  const score = systemHealth.value?.score || 0
  if (score >= 80) return 'text-emerald-600 dark:text-emerald-400'
  if (score >= 60) return 'text-amber-600 dark:text-amber-400'
  return 'text-red-600 dark:text-red-400'
})

const healthStatusBadgeClass = computed(() => {
  const status = systemHealth.value?.status || 'unknown'
  if (status === 'excellent') return 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900 dark:text-emerald-200'
  if (status === 'good') return 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200'
  if (status === 'warning') return 'bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-200'
  return 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200'
})

const healthIcon = computed(() => {
  const status = systemHealth.value?.status || 'unknown'
  if (status === 'excellent' || status === 'good') return CheckCircleIcon
  if (status === 'warning') return ExclamationTriangleIcon
  return XCircleIcon
})

// Metrics availability
const hasMetrics = computed(() => {
  return metrics.value && performanceMetrics.value && systemHealth.value
})

// Status badge helper
const getStatusBadge = (status: string) => {
  switch (status.toLowerCase()) {
    case 'excellent':
    case 'good':
      return 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900 dark:text-emerald-200'
    case 'warning':
      return 'bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-200'
    case 'critical':
      return 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200'
    default:
      return 'bg-gray-100 text-gray-800 dark:bg-gray-800 dark:text-gray-200'
  }
}

// Time ago helper
const timeAgo = (date: Date) => {
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffSecs = Math.floor(diffMs / 1000)
  
  if (diffSecs < 60) return `${diffSecs}s ago`
  if (diffSecs < 3600) return `${Math.floor(diffSecs / 60)}m ago`
  return `${Math.floor(diffSecs / 3600)}h ago`
}

// Byte formatter
const formatBytes = (bytes: number) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

// Error monitoring
watch(connectionError, (error) => {
  if (error) {
    showToast(`WebSocket connection error: ${error}`, 'error')
  }
})

// Success notification on first connect
watch(isConnected, (connected) => {
  if (connected) {
    showToast('Real-time metrics connected', 'success')
  }
})
</script>

<style scoped>
/* Custom animations */
@keyframes shimmer {
  0% { background-position: -200px 0; }
  100% { background-position: calc(200px + 100%) 0; }
}

.shimmer {
  background: linear-gradient(90deg, transparent, rgba(255,255,255,0.4), transparent);
  background-size: 200px 100%;
  animation: shimmer 2s infinite;
}

/* Glassmorphism enhancements */
.backdrop-blur-sm {
  backdrop-filter: blur(12px);
}

/* Progress bar glow effects */
.progress-glow {
  box-shadow: 0 0 20px rgba(59, 130, 246, 0.3);
}
</style>