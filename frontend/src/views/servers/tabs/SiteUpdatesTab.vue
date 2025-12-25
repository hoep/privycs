<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <!-- Header with Refresh Button -->
    <div class="flex items-center justify-between mb-6">
      <div>
        <h2 class="text-lg font-semibold text-gray-900 dark:text-white">System Updates</h2>
        <p class="text-sm text-gray-500 dark:text-gray-400">
          Available updates for {{ serverData?.agent_hostname || serverId }}
        </p>
      </div>
      <div class="flex items-center gap-3">
        <button
          @click="checkForUpdates"
          :disabled="isCheckingUpdates || isUpgrading"
          class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          <ArrowPathIcon :class="['h-4 w-4', isCheckingUpdates ? 'animate-spin' : '']" />
          {{ isCheckingUpdates ? 'Checking...' : 'Check for Updates' }}
        </button>
        <button
          v-if="upgradablePackages.length > 0"
          @click="upgradeAll"
          :disabled="isUpgrading || isCheckingUpdates"
          class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-white bg-info-600 hover:bg-info-700 rounded-lg disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          <ArrowUpCircleIcon class="h-4 w-4" />
          {{ isUpgrading ? 'Upgrading...' : `Upgrade All (${upgradablePackages.length})` }}
        </button>
      </div>
    </div>

    <div class="space-y-6">
    <!-- Status Cards -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
      <!-- Last Check -->
      <div class="bg-gray-50 dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-700 p-4">
        <div class="flex items-center gap-3">
          <div class="p-2 bg-gray-100 dark:bg-gray-700 rounded-lg">
            <ClockIcon class="h-5 w-5 text-gray-600 dark:text-gray-400" />
          </div>
          <div>
            <p class="text-xs text-gray-500 dark:text-gray-400">Last Check</p>
            <p class="text-sm font-medium text-gray-900 dark:text-white">
              {{ lastCheckTime ? formatRelativeTime(lastCheckTime) : 'Never' }}
            </p>
          </div>
        </div>
      </div>

      <!-- Available Updates -->
      <div class="bg-gray-50 dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-700 p-4">
        <div class="flex items-center gap-3">
          <div :class="[
            'p-2 rounded-lg',
            upgradablePackages.length > 0
              ? 'bg-warning-100 dark:bg-warning-900/30'
              : 'bg-success-100 dark:bg-success-900/30'
          ]">
            <ArrowUpCircleIcon :class="[
              'h-5 w-5',
              upgradablePackages.length > 0
                ? 'text-warning-600 dark:text-warning-400'
                : 'text-success-600 dark:text-success-400'
            ]" />
          </div>
          <div>
            <p class="text-xs text-gray-500 dark:text-gray-400">Available Updates</p>
            <p class="text-sm font-medium text-gray-900 dark:text-white">
              {{ upgradablePackages.length }} package{{ upgradablePackages.length !== 1 ? 's' : '' }}
            </p>
          </div>
        </div>
      </div>

      <!-- OS Version -->
      <div class="bg-gray-50 dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-700 p-4">
        <div class="flex items-center gap-3">
          <div class="p-2 bg-info-100 dark:bg-info-900/30 rounded-lg">
            <ServerIcon class="h-5 w-5 text-info-600 dark:text-info-400" />
          </div>
          <div>
            <p class="text-xs text-gray-500 dark:text-gray-400">Operating System</p>
            <p class="text-sm font-medium text-gray-900 dark:text-white">
              {{ osInfo || 'Unknown' }}
            </p>
          </div>
        </div>
      </div>
    </div>

    <!-- Upgrade Output Terminal (shown during upgrade) -->
    <div v-if="isUpgrading || upgradeOutput.length > 0" class="bg-gray-900 rounded-xl border border-gray-700 overflow-hidden">
      <div class="flex items-center justify-between px-4 py-2 bg-gray-800 border-b border-gray-700">
        <div class="flex items-center gap-2">
          <div :class="[
            'w-3 h-3 rounded-full',
            isUpgrading ? 'bg-success-500 animate-pulse' : (upgradeSuccess ? 'bg-success-500' : 'bg-error-500')
          ]"></div>
          <span class="text-sm font-medium text-gray-200">
            {{ isUpgrading ? 'Upgrade in Progress...' : (upgradeSuccess ? 'Upgrade Complete' : 'Upgrade Failed') }}
          </span>
        </div>
        <button
          v-if="!isUpgrading"
          @click="clearOutput"
          class="text-xs text-gray-400 hover:text-gray-200 transition-colors"
        >
          Clear
        </button>
      </div>
      <div ref="terminalRef" class="p-4 h-80 overflow-y-auto font-mono text-sm">
        <div
          v-for="(line, index) in upgradeOutput"
          :key="index"
          :class="[
            'whitespace-pre-wrap',
            line.type === 'error' ? 'text-error-400' :
            line.type === 'success' ? 'text-success-400' :
            line.type === 'warning' ? 'text-warning-400' :
            'text-gray-300'
          ]"
        >{{ line.text }}</div>
        <span v-if="isUpgrading" class="inline-block w-2 h-4 bg-success-400 animate-pulse ml-1"></span>
      </div>
    </div>

    <!-- Upgradable Packages List -->
    <div v-if="upgradablePackages.length > 0 && !isUpgrading" class="bg-gray-50 dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-700">
      <div class="px-4 py-3 border-b border-gray-200 dark:border-gray-700">
        <h3 class="text-sm font-medium text-gray-900 dark:text-white">Upgradable Packages</h3>
      </div>
      <div class="divide-y divide-gray-200 dark:divide-gray-700 max-h-96 overflow-y-auto">
        <div
          v-for="pkg in upgradablePackages"
          :key="pkg.name"
          class="px-4 py-3 flex items-center justify-between hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors"
        >
          <div class="flex items-center gap-3">
            <CubeIcon class="h-5 w-5 text-gray-400" />
            <div>
              <p class="text-sm font-medium text-gray-900 dark:text-white">{{ pkg.name }}</p>
              <p class="text-xs text-gray-500 dark:text-gray-400">{{ pkg.arch }}</p>
            </div>
          </div>
          <div class="text-right">
            <p class="text-sm text-gray-600 dark:text-gray-300">
              <span class="text-gray-400">{{ pkg.currentVersion }}</span>
              <ArrowRightIcon class="inline h-3 w-3 mx-1 text-gray-400" />
              <span class="text-success-600 dark:text-success-400">{{ pkg.newVersion }}</span>
            </p>
            <p v-if="pkg.source" class="text-xs text-gray-400">{{ pkg.source }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else-if="!isCheckingUpdates && upgradablePackages.length === 0 && lastCheckTime" class="bg-gray-50 dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-700 p-12 text-center">
      <CheckCircleIcon class="mx-auto h-12 w-12 text-success-500" />
      <h3 class="mt-4 text-lg font-medium text-gray-900 dark:text-white">System is up to date</h3>
      <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
        All packages are at their latest versions.
      </p>
    </div>

    <!-- Initial State -->
    <div v-else-if="!isCheckingUpdates && !lastCheckTime" class="bg-gray-50 dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-700 p-12 text-center">
      <ArrowPathIcon class="mx-auto h-12 w-12 text-gray-400" />
      <h3 class="mt-4 text-lg font-medium text-gray-900 dark:text-white">No update check performed</h3>
      <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
        Click "Check for Updates" to scan for available package updates.
      </p>
    </div>

    <!-- Loading State -->
    <div v-if="isCheckingUpdates" class="bg-gray-50 dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-700 p-12 text-center">
      <div class="flex flex-col items-center">
        <ArrowPathIcon class="h-12 w-12 text-info-500 animate-spin" />
        <h3 class="mt-4 text-lg font-medium text-gray-900 dark:text-white">Checking for updates...</h3>
        <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
          This may take a few moments.
        </p>
      </div>
    </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, nextTick, onMounted, onUnmounted } from 'vue'
import {
  ArrowPathIcon,
  ArrowUpCircleIcon,
  ClockIcon,
  ServerIcon,
  CubeIcon,
  ArrowRightIcon,
  CheckCircleIcon
} from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'

interface Package {
  name: string
  currentVersion: string
  newVersion: string
  arch: string
  source?: string
}

interface OutputLine {
  text: string
  type: 'info' | 'error' | 'success' | 'warning'
}

const props = defineProps<{
  serverId: string
  serverData: any
}>()

const { showToast } = useToast()

// State
const isCheckingUpdates = ref(false)
const isUpgrading = ref(false)
const upgradeSuccess = ref(false)
const lastCheckTime = ref<Date | null>(null)
const osInfo = ref('')
const upgradablePackages = ref<Package[]>([])
const upgradeOutput = ref<OutputLine[]>([])
const terminalRef = ref<HTMLElement | null>(null)

// WebSocket connection
let ws: WebSocket | null = null

// Storage key for persistence
const storageKey = `updates-site-${props.serverId}`

// Load persisted state from localStorage
const loadPersistedState = () => {
  try {
    const saved = localStorage.getItem(storageKey)
    if (saved) {
      const data = JSON.parse(saved)
      if (data.lastCheckTime) {
        lastCheckTime.value = new Date(data.lastCheckTime)
      }
      if (data.osInfo) {
        osInfo.value = data.osInfo
      }
      if (data.packages) {
        upgradablePackages.value = data.packages
      }
    }
  } catch (e) {
    console.error('[SiteUpdates] Failed to load persisted state:', e)
  }
}

// Save state to localStorage
const savePersistedState = () => {
  try {
    const data = {
      lastCheckTime: lastCheckTime.value?.toISOString(),
      osInfo: osInfo.value,
      packages: upgradablePackages.value
    }
    localStorage.setItem(storageKey, JSON.stringify(data))
  } catch (e) {
    console.error('[SiteUpdates] Failed to save state:', e)
  }
}

// Format relative time
const formatRelativeTime = (date: Date) => {
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMins / 60)

  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffHours < 24) return `${diffHours}h ago`
  return date.toLocaleDateString()
}

// Scroll terminal to bottom
const scrollTerminalToBottom = async () => {
  await nextTick()
  if (terminalRef.value) {
    terminalRef.value.scrollTop = terminalRef.value.scrollHeight
  }
}

// Connect to WebSocket for real-time updates
const connectWebSocket = () => {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const wsUrl = `${protocol}//${window.location.host}/ws/updates/${props.serverId}`

  console.log('[SiteUpdates] Connecting to WebSocket:', wsUrl)
  ws = new WebSocket(wsUrl)

  ws.onopen = () => {
    console.log('[SiteUpdates] WebSocket connected successfully')
  }

  ws.onmessage = (event) => {
    console.log('[SiteUpdates] WebSocket raw message:', event.data)
    try {
      const data = JSON.parse(event.data)
      handleWebSocketMessage(data)
    } catch (e) {
      console.error('[SiteUpdates] Failed to parse WebSocket message:', e)
    }
  }

  ws.onerror = (error) => {
    console.error('[SiteUpdates] WebSocket error:', error)
  }

  ws.onclose = (event) => {
    console.log('[SiteUpdates] WebSocket closed:', event.code, event.reason)
    // Reconnect after 5 seconds if still on the page
    setTimeout(() => {
      if (!isUpgrading.value) {
        connectWebSocket()
      }
    }, 5000)
  }
}

// Handle WebSocket messages
const handleWebSocketMessage = (data: any) => {
  console.log('[SiteUpdates] WebSocket message received:', data)
  switch (data.type) {
    case 'update_check_result':
      console.log('[SiteUpdates] Received update_check_result - packages:', data.packages?.length, 'os_info:', data.os_info)
      isCheckingUpdates.value = false
      lastCheckTime.value = new Date()
      osInfo.value = data.os_info || ''
      upgradablePackages.value = data.packages || []
      savePersistedState()
      break

    case 'update_check_error':
      isCheckingUpdates.value = false
      showToast(data.error || 'Failed to check for updates', 'error')
      break

    case 'upgrade_output':
      upgradeOutput.value.push({
        text: data.line,
        type: data.line_type || 'info'
      })
      scrollTerminalToBottom()
      break

    case 'upgrade_complete':
      isUpgrading.value = false
      upgradeSuccess.value = data.success
      if (data.success) {
        showToast('System upgrade completed successfully', 'success')
        // Refresh package list after upgrade
        setTimeout(() => checkForUpdates(), 2000)
      } else {
        showToast(data.error || 'System upgrade failed', 'error')
      }
      break
  }
}

// Check for updates via API (which sends command to agent via WebSocket)
const checkForUpdates = async () => {
  isCheckingUpdates.value = true
  upgradeOutput.value = []

  try {
    const token = localStorage.getItem('auth-token')
    const response = await fetch(`/api/v1/sites/${props.serverId}/updates/check`, {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${token}`,
        'Content-Type': 'application/json'
      }
    })

    if (!response.ok) {
      throw new Error('Failed to initiate update check')
    }

    // Result will come via WebSocket
  } catch (error: any) {
    isCheckingUpdates.value = false
    showToast(error.message || 'Failed to check for updates', 'error')
  }
}

// Upgrade all packages
const upgradeAll = async () => {
  isUpgrading.value = true
  upgradeSuccess.value = false
  upgradeOutput.value = [{ text: 'Starting system upgrade...', type: 'info' }]
  scrollTerminalToBottom()

  try {
    const token = localStorage.getItem('auth-token')
    const response = await fetch(`/api/v1/sites/${props.serverId}/updates/upgrade`, {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${token}`,
        'Content-Type': 'application/json'
      }
    })

    if (!response.ok) {
      throw new Error('Failed to initiate upgrade')
    }

    // Progress updates will come via WebSocket
  } catch (error: any) {
    isUpgrading.value = false
    upgradeOutput.value.push({ text: error.message || 'Failed to start upgrade', type: 'error' })
    showToast(error.message || 'Failed to start upgrade', 'error')
  }
}

// Clear output terminal
const clearOutput = () => {
  upgradeOutput.value = []
}

onMounted(() => {
  loadPersistedState()
  connectWebSocket()
})

onUnmounted(() => {
  if (ws) {
    ws.close()
  }
})
</script>
