<template>
  <div class="space-y-6">
    <!-- Header -->
    <div>
      <h2 class="text-2xl font-bold text-gray-900 dark:text-white">Monitoring Intervals</h2>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        Configure data collection and monitoring intervals for this agent
      </p>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-info-600"></div>
    </div>

    <!-- Configuration Form -->
    <div v-else class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
      <div class="p-6 space-y-6">

        <!-- System Metrics Collection -->
        <div class="pb-6 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-start justify-between">
            <div class="flex-1">
              <label class="block text-sm font-semibold text-gray-900 dark:text-white mb-1">
                System Metrics Collection Interval
              </label>
              <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">
                How often to collect CPU, RAM, disk, and network metrics
              </p>
              <div class="flex items-center space-x-4">
                <input
                  v-model="config.metrics_collection_interval"
                  type="text"
                  placeholder="e.g., 2s, 5s, 10s"
                  class="flex-1 max-w-xs px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500 focus:border-transparent"
                />
                <span class="text-sm text-gray-500 dark:text-gray-400">
                  Recommended: 2s-10s
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- WireGuard Monitor -->
        <div class="pb-6 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-start justify-between">
            <div class="flex-1">
              <label class="block text-sm font-semibold text-gray-900 dark:text-white mb-1">
                WireGuard Monitor Interval
              </label>
              <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">
                How often to check WireGuard configuration changes
              </p>
              <div class="flex items-center space-x-4">
                <input
                  v-model="config.wireguard_monitor_interval"
                  type="text"
                  placeholder="e.g., 2s, 5s, 10s"
                  class="flex-1 max-w-xs px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500 focus:border-transparent"
                />
                <span class="text-sm text-gray-500 dark:text-gray-400">
                  Recommended: 2s-10s
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- CrowdSec Reporting -->
        <div class="pb-6 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-start justify-between">
            <div class="flex-1">
              <label class="block text-sm font-semibold text-gray-900 dark:text-white mb-1">
                CrowdSec Report Interval
              </label>
              <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">
                How often to send CrowdSec alerts and decisions to gateway
              </p>
              <div class="flex items-center space-x-4">
                <input
                  v-model="config.crowdsec_report_interval"
                  type="text"
                  placeholder="e.g., 1m, 5m, 10m"
                  class="flex-1 max-w-xs px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500 focus:border-transparent"
                />
                <span class="text-sm text-gray-500 dark:text-gray-400">
                  Recommended: 1m-10m
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- Firewall Drift Detection -->
        <div>
          <div class="flex items-start justify-between">
            <div class="flex-1">
              <label class="block text-sm font-semibold text-gray-900 dark:text-white mb-1">
                Firewall Drift Check Interval
              </label>
              <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">
                How often to check for firewall configuration drift
              </p>
              <div class="flex items-center space-x-4">
                <input
                  v-model="config.firewall_drift_check_interval"
                  type="text"
                  placeholder="e.g., 30s, 1m, 5m"
                  class="flex-1 max-w-xs px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500 focus:border-transparent"
                />
                <span class="text-sm text-gray-500 dark:text-gray-400">
                  Recommended: 30s-5m
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- Info Box -->
        <div class="mt-6 bg-info-50 dark:bg-info-900/20 border border-info-200 dark:border-info-800 rounded-lg p-4">
          <div class="flex">
            <InformationCircleIcon class="h-5 w-5 text-info-600 dark:text-info-400 mt-0.5" />
            <div class="ml-3">
              <h3 class="text-sm font-medium text-info-800 dark:text-info-300">
                Interval Format
              </h3>
              <div class="mt-2 text-sm text-info-700 dark:text-info-400">
                <p>Use time duration format: <code class="px-1 py-0.5 bg-info-100 dark:bg-info-900/40 rounded">2s</code>, <code class="px-1 py-0.5 bg-info-100 dark:bg-info-900/40 rounded">1m</code>, <code class="px-1 py-0.5 bg-info-100 dark:bg-info-900/40 rounded">5m</code></p>
                <ul class="list-disc list-inside mt-2 space-y-1">
                  <li>s = seconds (e.g., 30s)</li>
                  <li>m = minutes (e.g., 5m)</li>
                  <li>h = hours (e.g., 1h)</li>
                </ul>
                <p class="mt-2 text-xs">Lower intervals increase system load and network traffic. Higher intervals reduce monitoring responsiveness.</p>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Actions -->
      <div class="bg-gray-50 dark:bg-gray-900/50 px-6 py-4 border-t border-gray-200 dark:border-gray-700 flex justify-between items-center">
        <button
          @click="resetToDefaults"
          :disabled="isSaving"
          class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          Reset to Defaults
        </button>
        <div class="flex space-x-3">
          <button
            @click="loadConfig"
            :disabled="isSaving"
            class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            Cancel
          </button>
          <button
            @click="saveConfig"
            :disabled="isSaving"
            class="px-4 py-2 text-sm font-medium text-white bg-info-600 rounded-lg hover:bg-info-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors flex items-center space-x-2"
          >
            <span v-if="isSaving">Saving...</span>
            <span v-else>Save Changes</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { InformationCircleIcon } from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api.js'

const props = defineProps<{
  serverId: string
}>()

const { showToast } = useToast()

const isLoading = ref(false)
const isSaving = ref(false)

const config = ref({
  metrics_collection_interval: '2s',
  wireguard_monitor_interval: '2s',
  crowdsec_report_interval: '5m',
  firewall_drift_check_interval: '30s'
})

const defaults = {
  metrics_collection_interval: '2s',
  wireguard_monitor_interval: '2s',
  crowdsec_report_interval: '5m',
  firewall_drift_check_interval: '30s'
}

// Load configuration from API
const loadConfig = async () => {
  isLoading.value = true
  try {
    const data = await apiRequest(`/api/v1/agent/${props.serverId}/intervals`, {
      method: 'GET'
    })

    if (data.success && data.intervals) {
      config.value = { ...config.value, ...data.intervals }
    }
  } catch (error) {
    console.error('Failed to load monitoring intervals:', error)
    showToast('Load Failed', 'Could not load monitoring intervals. Using defaults.', 'warning')
  } finally {
    isLoading.value = false
  }
}

// Save configuration to API
const saveConfig = async () => {
  isSaving.value = true
  try {
    const data = await apiRequest(`/api/v1/agent/${props.serverId}/intervals`, {
      method: 'PUT',
      body: JSON.stringify(config.value)
    })

    if (data.success) {
      showToast('Configuration Saved', 'Monitoring intervals updated successfully. Changes will be applied to the agent.', 'success')
      await loadConfig() // Reload to get server values
    } else {
      throw new Error(data.message || 'Save failed')
    }
  } catch (error) {
    console.error('Failed to save monitoring intervals:', error)
    showToast('Save Failed', 'Could not save monitoring intervals. Please try again.', 'error')
  } finally {
    isSaving.value = false
  }
}

// Reset to default values
const resetToDefaults = () => {
  config.value = { ...defaults }
  showToast('Reset to Defaults', 'Configuration has been reset to default values. Click Save to apply.', 'info')
}

onMounted(() => {
  loadConfig()
})
</script>
