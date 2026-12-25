<template>
  <div>
    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
    </div>

    <template v-else>
      <!-- Section head -->
      <div class="sec-head">
        <h2>Log Rotation</h2>
        <p>Configure automatic log rotation for CrowdSec and Suricata services.</p>
      </div>

      <!-- Service banner -->
      <div class="svc-banner">
        <span class="svi">
          <ArrowPathIcon class="h-[22px] w-[22px]" />
        </span>
        <div class="svt">
          <b>Log Rotation Configuration</b>
          <span>Synced to the agent and written to /etc/logrotate.d/</span>
        </div>
        <div class="sva">
          <span
            class="pill"
            :class="{
              on: syncStatus === 'synced',
              warn: syncStatus === 'pending',
              err: syncStatus === 'failed'
            }"
          >
            <span class="pdot"></span> {{ syncStatusLabel || 'Unknown' }}
          </span>

          <button
            class="btn btn-ghost btn-sm"
            @click="saveConfig"
            :disabled="isSaving || !hasChanges"
          >
            <CheckIcon v-if="!isSaving" class="h-4 w-4 mr-1.5" />
            <ArrowPathIcon v-else class="h-4 w-4 mr-1.5 animate-spin" />
            {{ isSaving ? 'Saving...' : 'Save Configuration' }}
          </button>

          <AppTooltip text="Force sync configuration to agent">
            <button
              class="btn btn-primary btn-sm"
              @click="forceSync"
              :disabled="isSyncing"
            >
              <ArrowPathIcon :class="['h-4 w-4 mr-1.5', isSyncing && 'animate-spin']" />
              Sync Now
            </button>
          </AppTooltip>
        </div>
      </div>

      <!-- Rotation cards -->
      <div
        v-for="target in targets"
        :key="target.key"
        class="rotcard"
      >
        <div class="rotcard-h">
          <span class="ri">
            <component :is="target.icon" class="h-5 w-5" />
          </span>
          <div class="rt">
            <b>{{ target.title }}</b>
            <span>{{ target.description }}</span>
          </div>
          <span class="ren">
            <AppSwitch v-model="config[target.key].enabled" size="md" /> Enabled
          </span>
        </div>

        <div style="padding:18px">
          <!-- Frequency / Retention / Max Size -->
          <div class="row3">
            <div class="fld">
              <label class="fl">Rotation Frequency</label>
              <AppListbox
                v-model="config[target.key].frequency"
                :options="frequencyOptions"
                placeholder="Select frequency"
              />
            </div>
            <div class="fld">
              <label class="fl">Retention (Days)</label>
              <input
                v-model.number="config[target.key].retention_days"
                type="number"
                min="1"
                class="inp mono"
              />
            </div>
            <div class="fld">
              <label class="fl">Max Size (MB)</label>
              <input
                v-model.number="config[target.key].max_size_mb"
                type="number"
                min="1"
                class="inp mono"
              />
            </div>
          </div>

          <!-- Boolean toggles -->
          <div class="tg4">
            <div class="tgi">
              <span>Compress</span>
              <AppSwitch v-model="config[target.key].compress" size="md" />
            </div>
            <div class="tgi">
              <span>Delay Compress</span>
              <AppSwitch v-model="config[target.key].delay_compress" size="md" />
            </div>
            <div class="tgi">
              <span>Missing OK</span>
              <AppSwitch v-model="config[target.key].missingok" size="md" />
            </div>
            <div class="tgi">
              <span>Not If Empty</span>
              <AppSwitch v-model="config[target.key].notifempty" size="md" />
            </div>
          </div>

          <!-- File Mode / Owner / Group -->
          <div class="row3" style="margin-top:16px">
            <div class="fld">
              <label class="fl">File Mode</label>
              <input
                v-model="config[target.key].create_mode"
                type="text"
                class="inp mono"
              />
            </div>
            <div class="fld">
              <label class="fl">Owner</label>
              <input
                v-model="config[target.key].create_owner"
                type="text"
                class="inp mono"
              />
            </div>
            <div class="fld">
              <label class="fl">Group</label>
              <input
                v-model="config[target.key].create_group"
                type="text"
                class="inp mono"
              />
            </div>
          </div>

          <!-- Log Paths (the agent rotates its own log file itself) -->
          <div v-if="target.key === 'privycs'" class="fld" style="margin-top:6px">
            <label class="fl">Log File</label>
            <div class="fh">The agent rotates the file its own output goes to (copied and truncated, the agent keeps running).</div>
            <div v-if="statusMessage && syncStatus === 'synced'" class="fh" data-test="privycs-note">{{ statusMessage }}</div>
          </div>
          <div v-else class="fld" style="margin-top:6px">
            <label class="fl">Log Paths</label>
            <div
              v-for="(path, index) in config[target.key].log_paths"
              :key="index"
              class="lpath"
            >
              <input
                v-model="config[target.key].log_paths[index]"
                type="text"
                class="inp mono"
              />
              <button
                type="button"
                class="del"
                @click="removeLogPath(target.key, index)"
                title="Remove path"
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                  <path d="M5 7h14M9 7V5h6v2M7 7l1 13h8l1-13" />
                </svg>
              </button>
            </div>
            <button
              type="button"
              class="addbtn"
              @click="addLogPath(target.key)"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M12 5v14M5 12h14" />
              </svg>
              Add Path
            </button>
          </div>

          <!-- Postrotate Command (presets only: the file runs as root) -->
          <div v-if="target.key !== 'privycs'" class="fld" style="margin:0">
            <label class="fl">Postrotate Command</label>
            <AppListbox
              v-model="config[target.key].postrotate_command"
              :options="postrotateOptions"
              placeholder="Select action"
            />
            <div class="fh">Action after log rotation</div>
          </div>
        </div>
      </div>

      <!-- Error Message -->
      <div
        v-if="errorMessage"
        class="rotcard"
        style="padding:14px;border-color:var(--danger-fg);margin-bottom:16px"
      >
        <div class="flex items-center" style="gap:12px">
          <ExclamationTriangleIcon class="h-5 w-5" style="color:var(--danger-fg)" />
          <p style="font-size:13px;color:var(--danger-fg)">{{ errorMessage }}</p>
        </div>
      </div>

      <!-- Success Message -->
      <div
        v-if="successMessage"
        class="rotcard"
        style="padding:14px;border-color:var(--ok-fg);margin-bottom:16px"
      >
        <div class="flex items-center" style="gap:12px">
          <CheckCircleIcon class="h-5 w-5" style="color:var(--ok-fg)" />
          <p style="font-size:13px;color:var(--ok-fg)">{{ successMessage }}</p>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, reactive, computed, onMounted, markRaw } from 'vue'
import { apiRequest } from '@/config/api.js'
import {
  ArrowPathIcon,
  CheckIcon,
  ShieldCheckIcon,
  EyeIcon,
  CommandLineIcon,
  ExclamationTriangleIcon,
  CheckCircleIcon
} from '@heroicons/vue/24/outline'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'

const props = defineProps({
  serverId: {
    type: String,
    required: true
  }
})

// State
const isLoading = ref(true)
const isSaving = ref(false)
const isSyncing = ref(false)
const errorMessage = ref('')
const successMessage = ref('')
const syncStatus = ref('')
const statusMessage = ref('')
const originalConfig = ref(null)

// Postrotate presets: the only commands the gateway and the agent accept
// (pkg/logrotatecheck).
const postrotateOptions = [
  { value: '', label: tr('None') },
  { value: 'systemctl reload crowdsec 2>/dev/null || true', label: tr('Reload CrowdSec') },
  { value: 'suricatasc -c reopen-log-files 2>/dev/null || systemctl reload suricata 2>/dev/null || true', label: tr('Reopen Suricata log files') }
]

// Select options
const frequencyOptions = [
  { value: 'daily', label: tr('Daily') },
  { value: 'weekly', label: tr('Weekly') },
  { value: 'monthly', label: tr('Monthly') }
]

// Log rotation targets (icon + copy per service)
const targets = [
  {
    key: 'crowdsec',
    title: tr('CrowdSec Logs'),
    description: tr('Rotate CrowdSec security daemon logs'),
    icon: markRaw(ShieldCheckIcon)
  },
  {
    key: 'suricata',
    title: tr('Suricata Logs'),
    description: tr('Rotate Suricata IDS/IPS logs including EVE JSON'),
    icon: markRaw(EyeIcon)
  },
  {
    key: 'privycs',
    title: tr('Privycs Agent Logs'),
    description: tr('Rotate the Privycs agent log file (agent.log)'),
    icon: markRaw(CommandLineIcon)
  }
]

// Default configuration
const getDefaultConfig = () => ({
  crowdsec: {
    enabled: true,
    frequency: 'daily',
    retention_days: 30,
    max_size_mb: 100,
    compress: true,
    delay_compress: true,
    missingok: true,
    notifempty: true,
    create_mode: '0640',
    create_owner: 'root',
    create_group: 'adm',
    postrotate_command: 'systemctl reload crowdsec 2>/dev/null || true',
    log_paths: ['/var/log/crowdsec.log', '/var/log/crowdsec_api.log']
  },
  suricata: {
    enabled: true,
    frequency: 'daily',
    retention_days: 14,
    max_size_mb: 500,
    compress: true,
    delay_compress: true,
    missingok: true,
    notifempty: true,
    create_mode: '0640',
    create_owner: 'suricata',
    create_group: 'suricata',
    postrotate_command: 'suricatasc -c reopen-log-files 2>/dev/null || systemctl reload suricata 2>/dev/null || true',
    log_paths: ['/var/log/suricata/eve.json', '/var/log/suricata/fast.log', '/var/log/suricata/stats.log', '/var/log/suricata/suricata.log']
  },
  privycs: {
    enabled: true,
    frequency: 'daily',
    retention_days: 14,
    max_size_mb: 50,
    compress: true,
    delay_compress: true,
    missingok: true,
    notifempty: true,
    create_mode: '0644',
    create_owner: 'privycs',
    create_group: 'privycs',
    postrotate_command: '',
    log_paths: []
  }
})

const config = reactive(getDefaultConfig())

// Computed
const hasChanges = computed(() => {
  if (!originalConfig.value) return false
  return JSON.stringify(config) !== JSON.stringify(originalConfig.value)
})

const syncStatusLabel = computed(() => {
  switch (syncStatus.value) {
    case 'synced': return tr('Synced')
    case 'pending': return tr('Pending')
    case 'failed': return tr('Failed')
    default: return ''
  }
})

// Log path helpers
const addLogPath = (key) => {
  config[key].log_paths.push('')
}

const removeLogPath = (key, index) => {
  config[key].log_paths.splice(index, 1)
}

// Methods
const loadConfig = async () => {
  isLoading.value = true
  errorMessage.value = ''

  try {
    const response = await apiRequest(`/api/v1/sites/${props.serverId}/log-rotation`)

    if (response.success && response.config) {
      const loadedConfig = response.config
      if (loadedConfig.crowdsec) {
        Object.assign(config.crowdsec, loadedConfig.crowdsec)
      }
      if (loadedConfig.suricata) {
        Object.assign(config.suricata, loadedConfig.suricata)
      }
      if (loadedConfig.privycs) {
        Object.assign(config.privycs, loadedConfig.privycs)
      }
      // Use sync_status from API response
      syncStatus.value = response.sync_status || 'synced'
      statusMessage.value = response.status_message || ''
    }

    // Store original config for change detection
    originalConfig.value = JSON.parse(JSON.stringify(config))
  } catch (error) {
    if (error.status !== 404) {
      console.error('Failed to load log rotation config:', error)
      errorMessage.value = tr('Failed to load configuration')
    }
    // Use defaults on 404
    originalConfig.value = JSON.parse(JSON.stringify(config))
  } finally {
    isLoading.value = false
  }
}

const saveConfig = async () => {
  isSaving.value = true
  errorMessage.value = ''
  successMessage.value = ''

  try {
    const response = await apiRequest(`/api/v1/sites/${props.serverId}/log-rotation`, {
      method: 'PUT',
      body: JSON.stringify({
        crowdsec: config.crowdsec,
        suricata: config.suricata,
        privycs: config.privycs
      })
    })

    if (response.success) {
      successMessage.value = tr('Configuration saved and synced to agent')
      syncStatus.value = 'pending'
      originalConfig.value = JSON.parse(JSON.stringify(config))

      // Auto-hide success message
      setTimeout(() => {
        successMessage.value = ''
      }, 5000)
    }
  } catch (error) {
    console.error('Failed to save log rotation config:', error)
    errorMessage.value = error.message || tr('Failed to save configuration')
  } finally {
    isSaving.value = false
  }
}

const forceSync = async () => {
  isSyncing.value = true
  errorMessage.value = ''

  try {
    await apiRequest(`/api/v1/sites/${props.serverId}/log-rotation/sync`, {
      method: 'POST'
    })

    syncStatus.value = 'pending'
    successMessage.value = tr('Sync initiated')

    // Poll for sync completion
    pollSyncStatus()

    setTimeout(() => {
      successMessage.value = ''
    }, 3000)
  } catch (error) {
    console.error('Failed to trigger sync:', error)
    errorMessage.value = tr('Failed to trigger sync')
  } finally {
    isSyncing.value = false
  }
}

// Poll sync status until completed or failed
const pollSyncStatus = async () => {
  let attempts = 0
  const maxAttempts = 10
  const pollInterval = 1000

  const poll = async () => {
    attempts++
    try {
      const response = await apiRequest(`/api/v1/sites/${props.serverId}/log-rotation`)
      if (response.success) {
        // Get sync status from API response
        if (response.sync_status) {
          syncStatus.value = response.sync_status
          statusMessage.value = response.status_message || ''
          if (response.sync_status === 'synced' || response.sync_status === 'failed') {
            return // Stop polling
          }
        }
      }
    } catch (error) {
      console.error('Failed to poll sync status:', error)
    }

    if (attempts < maxAttempts && syncStatus.value === 'pending') {
      setTimeout(poll, pollInterval)
    }
  }

  // Start polling after a short delay to allow sync to complete
  setTimeout(poll, 1500)
}

// Lifecycle
onMounted(() => {
  loadConfig()
})

// Watch for external sync status updates via WebSocket
// This would be connected to the global WebSocket store in a real implementation
</script>
