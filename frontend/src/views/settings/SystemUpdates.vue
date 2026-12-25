<template>
  <div class="set-pane">
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ SYSTEM ]</span>
        <h2>System Updates</h2>
        <p>Manage system updates for the main Privycs gateway server.</p>
      </div>
      <div class="btnbar" style="margin:0">
        <button @click="checkForUpdates" :disabled="isCheckingUpdates || isUpgrading" class="btn btn-ghost btn-sm">
          <ArrowPathIcon :class="['h-4 w-4', isCheckingUpdates ? 'animate-spin' : '']" />
          {{ isCheckingUpdates ? 'Checking…' : 'Check for Updates' }}
        </button>
        <button
          v-if="upgradablePackages.length > 0"
          @click="upgradeAll"
          :disabled="isUpgrading || isCheckingUpdates"
          class="btn btn-primary btn-sm"
        >
          <ArrowUpCircleIcon class="h-4 w-4" />
          {{ isUpgrading ? 'Upgrading…' : `Upgrade All (${upgradablePackages.length})` }}
        </button>
      </div>
    </div>

    <!-- Status Tiles -->
    <div class="stiles" style="grid-template-columns:repeat(3,1fr);margin-bottom:18px">
      <div class="stile">
        <div class="l"><ClockIcon /> Last Check</div>
        <div class="v sm">{{ lastCheckTime ? formatRelativeTime(lastCheckTime) : 'Never' }}</div>
      </div>
      <div class="stile">
        <div class="l"><ArrowUpCircleIcon /> Available Updates</div>
        <div class="v sm" :class="upgradablePackages.length > 0 ? 'teal' : ''">{{ upgradablePackages.length }} package{{ upgradablePackages.length !== 1 ? 's' : '' }}</div>
      </div>
      <div class="stile">
        <div class="l"><ServerIcon /> Operating System</div>
        <div class="v sm">{{ osInfo || 'Unknown' }}</div>
      </div>
    </div>

    <!-- Upgrade Output Terminal (shown during upgrade) -->
    <div v-if="isUpgrading || upgradeOutput.length > 0" class="scard">
      <div class="scard-h">
        <span :class="['w-2.5 h-2.5 rounded-full flex-none', isUpgrading ? 'bg-success-500 animate-pulse' : (upgradeSuccess ? 'bg-success-500' : 'bg-error-500')]"></span>
        <div><b>{{ isUpgrading ? 'Upgrade in Progress…' : (upgradeSuccess ? 'Upgrade Complete' : (upgradePending ? 'Upgrade Continues in Background' : 'Upgrade Failed')) }}</b></div>
        <button v-if="!isUpgrading" @click="clearOutput" class="btn btn-ghost btn-sm" style="margin-left:auto">Clear</button>
      </div>
      <div ref="terminalRef" class="codebox" style="height:320px;overflow-y:auto;margin:0;border:0;border-radius:0">
        <div
          v-for="(line, index) in upgradeOutput"
          :key="index"
          :class="[
            'whitespace-pre-wrap',
            line.type === 'error' ? 'text-error-400' :
            line.type === 'success' ? 'text-success-400' :
            line.type === 'warning' ? 'text-warning-400' :
            'text-text-secondary'
          ]"
        >{{ line.text }}</div>
        <span v-if="isUpgrading" class="inline-block w-2 h-4 bg-success-400 animate-pulse ml-1"></span>
      </div>
    </div>

    <!-- Upgradable Packages List -->
    <div v-if="upgradablePackages.length > 0 && !isUpgrading" class="scard">
      <div class="scard-h">
        <span class="ci"><CubeIcon class="h-5 w-5" /></span>
        <div><b>Upgradable Packages</b><div class="sub">{{ upgradablePackages.length }} package{{ upgradablePackages.length !== 1 ? 's' : '' }} ready to update</div></div>
      </div>
      <div v-scroll-hint class="set-list" style="max-height:384px">
        <div v-for="pkg in upgradablePackages" :key="pkg.name" class="prow">
          <span class="pi"><CubeIcon class="h-5 w-5" /></span>
          <div class="pm">
            <b>{{ pkg.name }}</b>
            <span>{{ pkg.arch }}</span>
          </div>
          <div style="margin-left:auto;text-align:right">
            <div class="mono txt">
              <span style="color:var(--fg-3)">{{ pkg.currentVersion }}</span>
              <ArrowRightIcon class="inline h-3 w-3 mx-1" style="color:var(--fg-4)" />
              <span style="color:var(--teal)">{{ pkg.newVersion }}</span>
            </div>
            <div v-if="pkg.source" class="fh" style="margin-top:2px">{{ pkg.source }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else-if="!isCheckingUpdates && upgradablePackages.length === 0 && lastCheckTime" class="scard">
      <div class="scard-b" style="text-align:center;padding:48px 24px">
        <CheckCircleIcon class="mx-auto h-12 w-12 text-success-500" />
        <h3 class="ttl" style="margin-top:14px">System is up to date</h3>
        <p class="fh" style="margin-top:6px">All packages are at their latest versions.</p>
      </div>
    </div>

    <!-- Initial State -->
    <div v-else-if="!isCheckingUpdates && !lastCheckTime" class="scard">
      <div class="scard-b" style="text-align:center;padding:48px 24px">
        <ArrowPathIcon class="mx-auto h-12 w-12" style="color:var(--fg-4)" />
        <h3 class="ttl" style="margin-top:14px">No update check performed</h3>
        <p class="fh" style="margin-top:6px">Click "Check for Updates" to scan for available package updates.</p>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isCheckingUpdates" class="scard">
      <div class="scard-b" style="text-align:center;padding:48px 24px">
        <ArrowPathIcon class="mx-auto h-12 w-12 animate-spin" style="color:var(--teal)" />
        <h3 class="ttl" style="margin-top:14px">Checking for updates…</h3>
        <p class="fh" style="margin-top:6px">This may take a few moments.</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { serverText, tr } from '@/i18n'
import { showDate } from '@/utils/dateTime'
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
const upgradePending = ref(false)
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

  if (diffMins < 1) return tr('Just now')
  if (diffMins < 60) return tr('{0}m ago', [diffMins])
  if (diffHours < 24) return tr('{0}h ago', [diffHours])
  return showDate(date)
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

    if (response.warning) {
      showToast(response.warning, 'warning')
    } else if (upgradablePackages.value.length === 0) {
      showToast(tr('System is up to date'), 'success')
    } else {
      showToast(tr('Found {0} available updates', [upgradablePackages.value.length]), 'info')
    }
  } catch (error: any) {
    showToast(error.message || tr('Failed to check for updates'), 'error')
  } finally {
    isCheckingUpdates.value = false
  }
}

// Upgrade all packages (local execution with streaming output)
const upgradeAll = async () => {
  isUpgrading.value = true
  upgradeSuccess.value = false
  upgradePending.value = false
  upgradeOutput.value = [{ text: tr('Starting system upgrade...'), type: 'info' }]
  scrollTerminalToBottom()

  try {
    // Streaming response is read incrementally via response.body.getReader(),
    // which apiRequest cannot support, so keep raw fetch and cookie-ify auth.
    const csrfToken = document.cookie.split('; ').find(c => c.startsWith('csrf-token='))?.split('=')[1] || ''

    // Use fetch with streaming response for real-time output
    const response = await fetch('/api/v1/system/updates/upgrade', {
      method: 'POST',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        'X-Requested-With': 'XMLHttpRequest',
        'X-CSRF-Token': csrfToken
      }
    })

    if (!response.ok) {
      let message = tr('Failed to initiate upgrade')
      try {
        const body = await response.json()
        message = serverText(body.message || body.error) || message
      } catch {
        // no JSON body
      }
      throw new Error(message)
    }

    // Read streaming response
    const reader = response.body?.getReader()
    const decoder = new TextDecoder()

    if (reader) {
      // A chunk can end in the middle of a line: keep the unfinished rest
      // and complete it with the next chunk. Splitting each chunk on its
      // own broke such lines into two unparseable halves.
      let pending = ''
      while (true) {
        const { done, value } = await reader.read()
        if (done) break

        pending += decoder.decode(value, { stream: true })
        const parts = pending.split('\n')
        pending = parts.pop() || ''
        const lines = parts.filter(line => line.trim())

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
            if (data.complete && data.pending) {
              upgradePending.value = true
              upgradeOutput.value.push({ text: data.error, type: 'warning' })
              showToast(data.error, 'info')
            } else if (data.complete) {
              upgradeSuccess.value = data.success
              if (data.success) {
                showToast(tr('System upgrade completed successfully'), 'success')
                // Refresh package list after upgrade
                setTimeout(() => checkForUpdates(), 2000)
              } else {
                showToast(data.error || tr('System upgrade failed'), 'error')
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
    upgradeOutput.value.push({ text: error.message || tr('Failed to start upgrade'), type: 'error' })
    showToast(error.message || tr('Failed to start upgrade'), 'error')
  } finally {
    isUpgrading.value = false
  }
}

// Clear output terminal
const clearOutput = () => {
  upgradeOutput.value = []
}
</script>
