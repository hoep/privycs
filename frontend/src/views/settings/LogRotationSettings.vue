<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
      <div class="flex items-center justify-between mb-6">
        <div>
          <h2 class="text-2xl font-bold text-text">Gateway Log Rotation</h2>
          <p class="mt-1 text-sm text-text-secondary">
            Configure automatic rotation for the gateway log file
          </p>
        </div>
        <div class="flex items-center space-x-3">
          <button
            @click="loadConfig"
            :disabled="loading"
            class="inline-flex items-center px-3 py-2 border border-border rounded-lg text-sm font-medium text-text-secondary bg-surface hover:bg-surface-hover disabled:opacity-50"
          >
            <ArrowPathIcon class="h-4 w-4 mr-2" :class="{ 'animate-spin': loading }" />
            Refresh
          </button>
          <button
            @click="saveConfig"
            :disabled="saving || !hasChanges"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50"
          >
            <CheckIcon v-if="!saving" class="h-4 w-4 mr-2" />
            <ArrowPathIcon v-else class="h-4 w-4 mr-2 animate-spin" />
            {{ saving ? 'Saving...' : 'Save Changes' }}
          </button>
        </div>
      </div>

      <!-- Current Log Size -->
      <div v-if="config?.current_sizes" class="grid grid-cols-2 gap-4 mb-6">
        <div class="bg-surface-secondary rounded-lg p-4">
          <div class="flex items-center space-x-2 mb-1">
            <DocumentTextIcon class="h-4 w-4 text-text-tertiary" />
            <span class="text-xs text-text-tertiary">gateway.log</span>
          </div>
          <div class="text-lg font-bold text-text">{{ config.current_sizes.gateway_log_human || '0 B' }}</div>
        </div>
        <div class="bg-surface-secondary rounded-lg p-4">
          <div class="flex items-center space-x-2 mb-1">
            <ArchiveBoxIcon class="h-4 w-4 text-text-tertiary" />
            <span class="text-xs text-text-tertiary">Rotated Files</span>
          </div>
          <div class="text-lg font-bold text-text">{{ config.current_sizes.rotated_files || 0 }}</div>
        </div>
      </div>

      <!-- Configuration Form -->
      <div class="space-y-5">
        <!-- Enabled Toggle -->
        <div class="flex items-center justify-between py-3 border-b border-border">
          <div>
            <span class="text-sm font-medium text-text">Enable Log Rotation</span>
            <p class="text-xs text-text-tertiary mt-0.5">Automatically rotate the gateway log file</p>
          </div>
          <button
            @click="form.enabled = !form.enabled"
            :class="[
              form.enabled ? 'bg-primary-600' : 'bg-surface-tertiary',
              'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2'
            ]"
          >
            <span
              :class="[
                form.enabled ? 'translate-x-5' : 'translate-x-0',
                'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
              ]"
            />
          </button>
        </div>

        <template v-if="form.enabled">
          <!-- Frequency -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Rotation Frequency</label>
            <div class="flex space-x-3">
              <button
                v-for="freq in frequencies"
                :key="freq.value"
                @click="form.frequency = freq.value"
                :class="[
                  form.frequency === freq.value
                    ? 'bg-primary-100 dark:bg-primary-900/30 border-primary-500 text-primary-700 dark:text-primary-300'
                    : 'bg-surface border-border text-text-secondary hover:bg-surface-hover',
                  'px-4 py-2 rounded-lg border text-sm font-medium transition-colors'
                ]"
              >
                {{ freq.label }}
              </button>
            </div>
          </div>

          <!-- Retention Days -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">
              Retention (number of old log files to keep)
            </label>
            <div class="flex items-center space-x-3">
              <input
                v-model.number="form.retention_days"
                type="number"
                min="1"
                max="365"
                class="w-24 rounded-lg border border-border bg-surface px-3 py-2 text-sm text-text focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
              />
              <span class="text-sm text-text-secondary">rotated files</span>
            </div>
            <p class="text-xs text-text-tertiary mt-1">
              Keep {{ form.retention_days }} rotated log files before deleting the oldest
            </p>
          </div>

          <!-- Max Size -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">
              Maximum File Size (before forced rotation)
            </label>
            <div class="flex items-center space-x-3">
              <input
                v-model.number="form.max_size_mb"
                type="number"
                min="1"
                max="10240"
                class="w-24 rounded-lg border border-border bg-surface px-3 py-2 text-sm text-text focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
              />
              <span class="text-sm text-text-secondary">MB</span>
            </div>
            <p class="text-xs text-text-tertiary mt-1">
              Rotate the log file if it exceeds {{ form.max_size_mb }} MB, even before the scheduled rotation
            </p>
          </div>

          <!-- Compress -->
          <div class="flex items-center justify-between py-3 border-t border-border">
            <div>
              <span class="text-sm font-medium text-text">Compress Rotated Logs</span>
              <p class="text-xs text-text-tertiary mt-0.5">Compress old log files with gzip to save disk space</p>
            </div>
            <button
              @click="form.compress = !form.compress"
              :class="[
                form.compress ? 'bg-primary-600' : 'bg-surface-tertiary',
                'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2'
              ]"
            >
              <span
                :class="[
                  form.compress ? 'translate-x-5' : 'translate-x-0',
                  'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                ]"
              />
            </button>
          </div>
        </template>
      </div>
    </div>

    <!-- Info Card -->
    <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
      <div class="flex items-start space-x-3">
        <InformationCircleIcon class="h-5 w-5 text-info-500 flex-shrink-0 mt-0.5" />
        <div class="text-sm text-text-secondary space-y-1">
          <p>Log rotation uses the system <code class="text-xs bg-surface-secondary px-1.5 py-0.5 rounded">logrotate</code> utility with <code class="text-xs bg-surface-secondary px-1.5 py-0.5 rounded">copytruncate</code> mode (no service restart required).</p>
          <p>Logs are located at <code class="text-xs bg-surface-secondary px-1.5 py-0.5 rounded">logs/gateway.log</code> and <code class="text-xs bg-surface-secondary px-1.5 py-0.5 rounded">logs/agent.log</code>.</p>
          <p>Agent-specific log rotation (CrowdSec, Suricata) is configured per-site under <strong>Sites &gt; Configuration &gt; Log Rotation</strong>.</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import {
  ArrowPathIcon,
  CheckIcon,
  DocumentTextIcon,
  ArchiveBoxIcon,
  InformationCircleIcon,
} from '@heroicons/vue/24/outline'

const { showToast } = useToast()

const loading = ref(false)
const saving = ref(false)
const config = ref<any>(null)

const form = reactive({
  enabled: true,
  frequency: 'daily',
  retention_days: 14,
  max_size_mb: 50,
  compress: true,
})

const originalForm = ref<string>('')

const frequencies = [
  { value: 'daily', label: 'Daily' },
  { value: 'weekly', label: 'Weekly' },
  { value: 'monthly', label: 'Monthly' },
]

const hasChanges = computed(() => {
  return JSON.stringify(form) !== originalForm.value
})

async function loadConfig() {
  loading.value = true
  try {
    const data = await apiRequest('/api/v1/settings/log-rotation')
    if (data.success && data.config) {
      config.value = data.config
      Object.assign(form, {
        enabled: data.config.enabled ?? true,
        frequency: data.config.frequency || 'daily',
        retention_days: data.config.retention_days || 14,
        max_size_mb: data.config.max_size_mb || 50,
        compress: data.config.compress ?? true,
      })
      originalForm.value = JSON.stringify(form)
    }
  } catch (error) {
    showToast('Failed to load log rotation configuration', 'error')
  } finally {
    loading.value = false
  }
}

async function saveConfig() {
  saving.value = true
  try {
    const data = await apiRequest('/api/v1/settings/log-rotation', {
      method: 'PUT',
      data: { ...form },
    })
    if (data.success) {
      config.value = data.config
      originalForm.value = JSON.stringify(form)
      showToast('Log rotation configuration saved', 'success')
    } else {
      showToast(data.message || 'Failed to save configuration', 'error')
    }
  } catch (error: any) {
    showToast(error.message || 'Failed to save configuration', 'error')
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  loadConfig()
})
</script>
