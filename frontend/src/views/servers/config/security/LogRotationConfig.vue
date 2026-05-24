<template>
  <div class="space-y-6">
    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
    </div>

    <template v-else>
      <!-- Header Card -->
      <div class="card overflow-hidden">
        <div class="px-6 py-5 border-b border-border">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-4">
              <div class="p-3 bg-primary-50 dark:bg-primary-900/30 rounded-lg">
                <ArrowPathIcon class="h-8 w-8 text-primary-600 dark:text-primary-400" />
              </div>
              <div>
                <h3 class="text-xl font-bold text-text">Log Rotation Configuration</h3>
                <p class="text-sm text-text-tertiary">
                  Configure automatic log rotation for CrowdSec and Suricata services
                </p>
              </div>
            </div>
            <div class="flex items-center space-x-3">
              <!-- Sync Status -->
              <span
                v-if="syncStatus"
                :class="[
                  syncStatus === 'synced'
                    ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300'
                    : syncStatus === 'pending'
                    ? 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-300'
                    : 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-300',
                  'inline-flex items-center px-3 py-1 rounded-full text-sm font-medium'
                ]"
              >
                <span
                  class="w-2 h-2 mr-2 rounded-full"
                  :class="[
                    syncStatus === 'synced' ? 'bg-success-500' :
                    syncStatus === 'pending' ? 'bg-warning-500 animate-pulse' : 'bg-error-500'
                  ]"
                ></span>
                {{ syncStatusLabel }}
              </span>

              <!-- Save Button -->
              <button
                @click="saveConfig"
                :disabled="isSaving || !hasChanges"
                class="inline-flex items-center px-4 py-2 text-sm font-semibold text-white bg-primary-600 hover:bg-primary-700 disabled:bg-surface-tertiary disabled:text-text-secondary disabled:opacity-60 disabled:cursor-not-allowed rounded-lg shadow-md transition-all"
              >
                <CheckIcon v-if="!isSaving" class="h-5 w-5 mr-2" />
                <ArrowPathIcon v-else class="h-5 w-5 mr-2 animate-spin" />
                {{ isSaving ? 'Saving...' : 'Save Configuration' }}
              </button>

              <!-- Force Sync Button -->
              <AppTooltip text="Force sync configuration to agent">
              <button
                @click="forceSync"
                :disabled="isSyncing"
                class="inline-flex items-center px-4 py-2 text-sm font-medium text-text bg-surface-secondary hover:bg-surface-tertiary border border-border rounded-lg transition-colors"
               
              >
                <ArrowPathIcon :class="['h-5 w-5 mr-2', isSyncing && 'animate-spin']" />
                Sync Now
              </button>
              </AppTooltip>
            </div>
          </div>
        </div>

        <!-- Info Banner -->
        <div class="px-6 py-4 border-t border-border">
          <div class="flex items-start space-x-3">
            <InformationCircleIcon class="h-5 w-5 text-info-500 flex-shrink-0 mt-0.5" />
            <div class="text-sm text-text-secondary">
              <p>
                Log rotation prevents log files from consuming all disk space.
                Configuration is synced to the agent and written to <code class="px-1.5 py-0.5 bg-surface-tertiary rounded text-xs font-mono">/etc/logrotate.d/</code>.
              </p>
            </div>
          </div>
        </div>
      </div>

      <!-- CrowdSec Log Rotation -->
      <ServiceLogRotationCard
        v-model="config.crowdsec"
        title="CrowdSec Logs"
        description="Rotate CrowdSec security daemon logs"
        :icon="ShieldCheckIcon"
        icon-class="text-primary-600 dark:text-primary-400"
        icon-bg-class="bg-primary-50 dark:bg-primary-900/30"
      />

      <!-- Suricata Log Rotation -->
      <ServiceLogRotationCard
        v-model="config.suricata"
        title="Suricata Logs"
        description="Rotate Suricata IDS/IPS logs including EVE JSON"
        :icon="EyeIcon"
        icon-class="text-primary-600 dark:text-primary-400"
        icon-bg-class="bg-warning-50 dark:bg-warning-900/30"
      />

      <!-- Privycs Agent Log Rotation -->
      <ServiceLogRotationCard
        v-model="config.privycs"
        title="Privycs Agent Logs"
        description="Rotate the Privycs agent log file (agent.log)"
        :icon="CommandLineIcon"
        icon-class="text-primary-600 dark:text-primary-400"
        icon-bg-class="bg-info-50 dark:bg-info-900/30"
      />

      <!-- Error Message -->
      <div
        v-if="errorMessage"
        class="card p-4 bg-error-50 dark:bg-error-900/30 border border-error-200 dark:border-error-800"
      >
        <div class="flex items-center space-x-3">
          <ExclamationTriangleIcon class="h-5 w-5 text-error-500" />
          <p class="text-sm text-primary-700 dark:text-primary-300">{{ errorMessage }}</p>
        </div>
      </div>

      <!-- Success Message -->
      <div
        v-if="successMessage"
        class="card p-4 bg-primary-50 dark:bg-primary-900/30 border border-primary-200 dark:border-primary-800"
      >
        <div class="flex items-center space-x-3">
          <CheckCircleIcon class="h-5 w-5 text-success-500" />
          <p class="text-sm text-success-700 dark:text-success-300">{{ successMessage }}</p>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { apiRequest } from '@/config/api.js'
import {
  ArrowPathIcon,
  CheckIcon,
  ShieldCheckIcon,
  EyeIcon,
  CommandLineIcon,
  InformationCircleIcon,
  ExclamationTriangleIcon,
  CheckCircleIcon
} from '@heroicons/vue/24/outline'
import ServiceLogRotationCard from '@/components/security/ServiceLogRotationCard.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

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
const originalConfig = ref(null)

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
    log_paths: ['/home/privycs/projects/privycs/logs/agent.log']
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
    case 'synced': return 'Synced'
    case 'pending': return 'Pending'
    case 'failed': return 'Failed'
    default: return ''
  }
})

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
    }

    // Store original config for change detection
    originalConfig.value = JSON.parse(JSON.stringify(config))
  } catch (error) {
    if (error.status !== 404) {
      console.error('Failed to load log rotation config:', error)
      errorMessage.value = 'Failed to load configuration'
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
      successMessage.value = 'Configuration saved and synced to agent'
      syncStatus.value = 'pending'
      originalConfig.value = JSON.parse(JSON.stringify(config))

      // Auto-hide success message
      setTimeout(() => {
        successMessage.value = ''
      }, 5000)
    }
  } catch (error) {
    console.error('Failed to save log rotation config:', error)
    errorMessage.value = error.message || 'Failed to save configuration'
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
    successMessage.value = 'Sync initiated'

    // Poll for sync completion
    pollSyncStatus()

    setTimeout(() => {
      successMessage.value = ''
    }, 3000)
  } catch (error) {
    console.error('Failed to trigger sync:', error)
    errorMessage.value = 'Failed to trigger sync'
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
