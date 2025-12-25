<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <!-- Page Header -->
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-gray-900 dark:text-white">System Updates</h2>
      <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
        Manage system updates for the main Privycs gateway server
      </p>
    </div>

    <div class="space-y-6">
    <!-- Action Buttons -->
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
import { ref, nextTick } from 'vue'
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
import { apiRequest } from '@/config/api'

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

// Storage key for persistence
const storageKey = 'updates-gateway'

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
    console.error('[SystemUpdates] Failed to load persisted state:', e)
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
    console.error('[SystemUpdates] Failed to save state:', e)
  }
}

// Load state on component mount
loadPersistedState()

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

// Check for updates (local execution on gateway)
const checkForUpdates = async () => {
  isCheckingUpdates.value = true
  upgradeOutput.value = []

  try {
    const response = await apiRequest('/api/v1/system/updates/check', {
      method: 'POST'
    })

    lastCheckTime.value = new Date()
    osInfo.value = response.os_info || ''
    upgradablePackages.value = response.packages || []
    savePersistedState()

    if (upgradablePackages.value.length === 0) {
      showToast('System is up to date', 'success')
    } else {
      showToast(`Found ${upgradablePackages.value.length} available updates`, 'info')
    }
  } catch (error: any) {
    showToast(error.message || 'Failed to check for updates', 'error')
  } finally {
    isCheckingUpdates.value = false
  }
}

// Upgrade all packages (local execution with streaming output)
const upgradeAll = async () => {
  isUpgrading.value = true
  upgradeSuccess.value = false
  upgradeOutput.value = [{ text: 'Starting system upgrade...', type: 'info' }]
  scrollTerminalToBottom()

  try {
    const token = localStorage.getItem('auth-token')

    // Use fetch with streaming response for real-time output
    const response = await fetch('/api/v1/system/updates/upgrade', {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${token}`,
        'Content-Type': 'application/json'
      }
    })

    if (!response.ok) {
      throw new Error('Failed to initiate upgrade')
    }

    // Read streaming response
    const reader = response.body?.getReader()
    const decoder = new TextDecoder()

    if (reader) {
      while (true) {
        const { done, value } = await reader.read()
        if (done) break

        const text = decoder.decode(value)
        const lines = text.split('\n').filter(line => line.trim())

        for (const line of lines) {
          try {
            const data = JSON.parse(line)
            if (data.line) {
              upgradeOutput.value.push({
                text: data.line,
                type: data.type || 'info'
              })
              scrollTerminalToBottom()
            }
            if (data.complete) {
              upgradeSuccess.value = data.success
              if (data.success) {
                showToast('System upgrade completed successfully', 'success')
                // Refresh package list after upgrade
                setTimeout(() => checkForUpdates(), 2000)
              } else {
                showToast(data.error || 'System upgrade failed', 'error')
              }
            }
          } catch {
            // Plain text line
            upgradeOutput.value.push({ text: line, type: 'info' })
            scrollTerminalToBottom()
          }
        }
      }
    }
  } catch (error: any) {
    upgradeOutput.value.push({ text: error.message || 'Failed to start upgrade', type: 'error' })
    showToast(error.message || 'Failed to start upgrade', 'error')
  } finally {
    isUpgrading.value = false
  }
}

// Clear output terminal
const clearOutput = () => {
  upgradeOutput.value = []
}
</script>
