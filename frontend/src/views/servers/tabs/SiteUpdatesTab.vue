<template>
  <div class="su-root">
    <!-- ===== UP-TO-DATE STATE (compact empty2 card) ===== -->
    <div
      v-if="!isCheckingUpdates && upgradablePackages.length === 0 && lastCheckTime && !isUpgrading && upgradeOutput.length === 0"
      class="empty2"
    >
      <div class="ei">
        <CheckCircleIcon class="su-ei-icon" />
      </div>
      <h3>Agent is up to date</h3>
      <p>
        Running on {{ osInfo || 'Unknown' }} for {{ serverData?.agent_hostname || serverId }}.
        The agent checks for updates automatically and applies them during the maintenance window.
      </p>
      <button
        class="btn btn-ghost btn-sm"
        @click="checkForUpdates"
        :disabled="isCheckingUpdates || isUpgrading"
      >
        <ArrowPathIcon class="su-btn-icon" />
        Check for updates
      </button>
    </div>

    <!-- ===== INITIAL STATE (no check yet, compact empty2 card) ===== -->
    <div
      v-else-if="!isCheckingUpdates && !lastCheckTime && !isUpgrading && upgradeOutput.length === 0"
      class="empty2"
    >
      <div class="ei">
        <ArrowPathIcon class="su-ei-icon" />
      </div>
      <h3>No update check performed</h3>
      <p>
        Scan {{ serverData?.agent_hostname || serverId }} for available package updates.
        Updates are applied automatically during the maintenance window.
      </p>
      <button
        class="btn btn-ghost btn-sm"
        @click="checkForUpdates"
        :disabled="isCheckingUpdates || isUpgrading"
      >
        <ArrowPathIcon class="su-btn-icon" />
        Check for updates
      </button>
    </div>

    <!-- ===== LOADING STATE (compact empty2 card) ===== -->
    <div v-else-if="isCheckingUpdates" class="empty2">
      <div class="ei">
        <ArrowPathIcon class="su-ei-icon su-spin" />
      </div>
      <h3>Checking for updates&hellip;</h3>
      <p>Scanning {{ serverData?.agent_hostname || serverId }} for available package updates. This may take a few moments.</p>
    </div>

    <!-- ===== UPDATE-AVAILABLE / IN-PROGRESS STATE (compact panels) ===== -->
    <template v-else>
      <!-- Counters -->
      <div class="su-statrow">
        <div class="statc">
          <div class="v amber">{{ upgradablePackages.length }}</div>
          <div class="k">Available update{{ upgradablePackages.length !== 1 ? 's' : '' }}</div>
        </div>
        <div class="statc">
          <div class="v">{{ lastCheckTime ? formatRelativeTime(lastCheckTime) : 'Never' }}</div>
          <div class="k">Last check</div>
        </div>
        <div class="statc">
          <div class="v su-osv">{{ osInfo || 'Unknown' }}</div>
          <div class="k">Operating system</div>
        </div>
      </div>

      <!-- Available updates panel -->
      <div v-if="upgradablePackages.length > 0 && !isUpgrading" class="pnl">
        <div class="pnl-h">
          <span class="pi">
            <ArrowUpCircleIcon class="su-pi-icon" />
          </span>
          <div class="pt">
            <b>Updates available</b>
            <span>{{ upgradablePackages.length }} package{{ upgradablePackages.length !== 1 ? 's' : '' }} for {{ serverData?.agent_hostname || serverId }}</span>
          </div>
          <div class="ph-act">
            <button
              class="btn btn-ghost btn-sm"
              @click="checkForUpdates"
              :disabled="isCheckingUpdates || isUpgrading"
            >
              <ArrowPathIcon :class="['su-btn-icon', isCheckingUpdates ? 'su-spin' : '']" />
              {{ isCheckingUpdates ? 'Checking…' : 'Check for updates' }}
            </button>
            <button
              class="btn btn-primary btn-sm"
              @click="upgradeAll"
              :disabled="isUpgrading || isCheckingUpdates"
            >
              <ArrowUpCircleIcon class="su-btn-icon" />
              {{ isUpgrading ? 'Upgrading…' : `Upgrade all (${upgradablePackages.length})` }}
            </button>
          </div>
        </div>
        <div class="pnl-b su-pkg-b">
          <div
            v-for="pkg in upgradablePackages"
            :key="pkg.name"
            class="su-pkg"
          >
            <div class="su-pkg-id">
              <CubeIcon class="su-pkg-icon" />
              <div>
                <div class="su-pkg-name">{{ pkg.name }}</div>
                <div class="fh">{{ pkg.arch }}</div>
              </div>
            </div>
            <div class="su-pkg-ver">
              <span class="mono">
                <span class="su-vold">{{ pkg.currentVersion }}</span>
                <ArrowRightIcon class="su-arrow" />
                <span class="su-vnew">{{ pkg.newVersion }}</span>
              </span>
              <div v-if="pkg.source" class="fh">{{ pkg.source }}</div>
            </div>
          </div>
        </div>
      </div>

      <!-- Upgrade output / history panel -->
      <div v-if="isUpgrading || upgradeOutput.length > 0" class="pnl">
        <div class="pnl-h">
          <span class="pi">
            <ArrowUpCircleIcon class="su-pi-icon" />
          </span>
          <div class="pt">
            <b>{{ isUpgrading ? 'Upgrade in progress' : (upgradeSuccess ? 'Upgrade complete' : 'Upgrade failed') }}</b>
            <span>{{ serverData?.agent_hostname || serverId }}</span>
          </div>
          <div class="ph-act">
            <span v-if="isUpgrading" class="dx-live"><span class="pdot"></span> Live</span>
            <button
              v-if="!isUpgrading"
              class="btn btn-ghost btn-sm"
              @click="clearOutput"
            >
              Clear
            </button>
          </div>
        </div>
        <div class="pnl-b">
          <div ref="terminalRef" class="su-term">
            <div
              v-for="(line, index) in upgradeOutput"
              :key="index"
              :class="[
                'su-term-line',
                line.type === 'error' ? 'su-l-error' :
                line.type === 'success' ? 'su-l-success' :
                line.type === 'warning' ? 'su-l-warning' :
                'su-l-info'
              ]"
            >{{ line.text }}</div>
            <span v-if="isUpgrading" class="su-cursor"></span>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, nextTick, onMounted, onUnmounted } from 'vue'
import {
  ArrowPathIcon,
  ArrowUpCircleIcon,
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

  ws = new WebSocket(wsUrl)

  ws.onopen = () => {
  }

  ws.onmessage = (event) => {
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
  switch (data.type) {
    case 'update_check_result':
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

<style scoped>
.su-root {
  display: flex;
  flex-direction: column;
}

.su-ei-icon {
  width: 26px;
  height: 26px;
}

.su-btn-icon {
  width: 15px;
  height: 15px;
}

.su-pi-icon {
  width: 18px;
  height: 18px;
}

.su-spin {
  animation: suSpin 1s linear infinite;
}

@keyframes suSpin {
  to { transform: rotate(360deg); }
}

/* ---- Counters ---- */
.su-statrow {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 14px;
  margin-bottom: 18px;
}

.su-statrow .statc .v {
  font-size: 30px;
  font-weight: 700;
  letter-spacing: -.02em;
}

.su-statrow .statc .v.su-osv {
  font-size: 17px;
  line-height: 1.35;
}

@media (max-width: 1100px) {
  .su-statrow {
    grid-template-columns: 1fr 1fr;
  }
}

/* ---- Upgradable packages list ---- */
.su-pkg-b {
  padding: 0;
  max-height: 340px;
  overflow-y: auto;
}

.su-pkg {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 11px 18px;
  border-bottom: 1px solid var(--line);
}

.su-pkg:last-child {
  border-bottom: none;
}

.su-pkg-id {
  display: flex;
  align-items: center;
  gap: 11px;
  min-width: 0;
}

.su-pkg-icon {
  width: 18px;
  height: 18px;
  color: var(--fg-4);
  flex: none;
}

.su-pkg-name {
  font-size: 13.5px;
  font-weight: 600;
  color: var(--fg);
}

.su-pkg-ver {
  text-align: right;
  flex: none;
}

.su-pkg-ver .mono {
  font-family: var(--mono);
  font-size: 12px;
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.su-vold {
  color: var(--fg-4);
}

.su-vnew {
  color: var(--teal);
}

.su-arrow {
  width: 12px;
  height: 12px;
  color: var(--fg-4);
}

/* ---- Upgrade output terminal ---- */
.su-term {
  font-family: var(--mono);
  font-size: 12px;
  line-height: 1.7;
  color: var(--fg-2);
  background: var(--surface-2);
  border: 1px solid var(--line);
  border-radius: 12px;
  padding: 14px 16px;
  max-height: 360px;
  overflow-y: auto;
}

.su-term-line {
  white-space: pre-wrap;
  word-break: break-word;
}

.su-l-info { color: var(--fg-3); }
.su-l-success { color: var(--ok-fg); }
.su-l-warning { color: var(--warn-fg); }
.su-l-error { color: var(--danger-fg); }

.su-cursor {
  display: inline-block;
  width: 7px;
  height: 14px;
  margin-left: 3px;
  background: var(--teal);
  vertical-align: middle;
  animation: suBlink 1.1s steps(2, start) infinite;
}

@keyframes suBlink {
  to { opacity: 0; }
}
</style>
