<template>
  <TransitionRoot appear :show="true" as="template">
    <Dialog as="div" @close="$emit('close')" class="relative z-50">
      <TransitionChild
        as="template"
        enter="duration-300 ease-out"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="duration-200 ease-in"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black bg-opacity-25" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="duration-300 ease-out"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="duration-200 ease-in"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-2xl bg-surface p-6 shadow-xl transition-all">
              <DialogTitle as="h3" class="text-lg font-medium leading-6 text-text mb-4">
                Configure Retention Policy
              </DialogTitle>

              <!-- Mode Selection -->
              <div class="mb-6">
                <div class="flex space-x-2 bg-surface-tertiary rounded-lg p-1">
                  <button
                    @click="mode = 'preset'"
                    :class="[
                      'flex-1 py-2 px-4 text-sm font-medium rounded-md transition-colors',
                      mode === 'preset'
                        ? 'bg-surface text-text shadow'
                        : 'text-text hover:text-text'
                    ]"
                  >
                    Preset Policies
                  </button>
                  <button
                    @click="mode = 'custom'"
                    :class="[
                      'flex-1 py-2 px-4 text-sm font-medium rounded-md transition-colors',
                      mode === 'custom'
                        ? 'bg-surface text-text shadow'
                        : 'text-text hover:text-text'
                    ]"
                  >
                    Custom Configuration
                  </button>
                </div>
              </div>

              <!-- Preset Mode -->
              <div v-if="mode === 'preset'" class="space-y-3">
                <div
                  v-for="preset in presets"
                  :key="preset.preset"
                  @click="selectedPreset = preset.preset"
                  class="border rounded-lg p-4 cursor-pointer transition-all"
                  :class="[
                    selectedPreset === preset.preset
                      ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                      : 'border-border hover:border-border'
                  ]"
                >
                  <div class="flex items-start justify-between">
                    <div class="flex-1">
                      <h4 class="text-sm font-medium text-text">
                        {{ preset.name }}
                      </h4>
                      <p class="mt-1 text-xs text-text-secondary">
                        {{ preset.description }}
                      </p>
                      <div class="mt-3 grid grid-cols-4 gap-2 text-xs">
                        <div>
                          <span class="text-text-secondary">Raw:</span>
                          <span class="ml-1 font-medium text-text">{{ preset.raw_hours }}h</span>
                        </div>
                        <div>
                          <span class="text-text-secondary">1min:</span>
                          <span class="ml-1 font-medium text-text">{{ preset.one_min_days }}d</span>
                        </div>
                        <div>
                          <span class="text-text-secondary">5min:</span>
                          <span class="ml-1 font-medium text-text">{{ preset.five_min_days }}d</span>
                        </div>
                        <div>
                          <span class="text-text-secondary">Hourly:</span>
                          <span class="ml-1 font-medium text-text">{{ preset.hourly_days }}d</span>
                        </div>
                        <div>
                          <span class="text-text-secondary">Daily:</span>
                          <span class="ml-1 font-medium text-text">{{ preset.daily_days || 0 }}d</span>
                        </div>
                        <div>
                          <span class="text-text-secondary">Logs:</span>
                          <span class="ml-1 font-medium text-text">30d</span>
                        </div>
                        <div>
                          <span class="text-text-secondary">Events:</span>
                          <span class="ml-1 font-medium text-text">{{ preset.non_aggregated_days }}d</span>
                        </div>
                      </div>
                      <div class="mt-2 flex items-center space-x-4 text-xs">
                        <span class="text-text-secondary">
                          Target: <span class="font-medium text-text">{{ preset.estimated_size_mb }} MB</span>
                        </span>
                        <span class="text-primary-600 dark:text-primary-400 font-medium">
                          {{ preset.estimated_savings_percent }}% savings
                        </span>
                      </div>
                    </div>
                    <div v-if="selectedPreset === preset.name" class="ml-4">
                      <CheckCircleIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                    </div>
                  </div>
                </div>
              </div>

              <!-- Custom Mode -->
              <div v-else class="space-y-4">
                <!-- Raw Retention -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Raw Data Retention (hours)
                  </label>
                  <NumberInput
                    v-model="customConfig.raw_retention_hours"
                    :min="6"
                    :max="48"
                    input-class="w-full px-3 py-2 border border-border rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 bg-surface text-text"
                  />
                  <p class="mt-1 text-xs text-text-secondary">Range: 6-48 hours</p>
                </div>

                <!-- 1-Minute Retention -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    1-Minute Aggregation Retention (days)
                  </label>
                  <NumberInput
                    v-model="customConfig.one_min_retention_days"
                    :min="3"
                    :max="14"
                    input-class="w-full px-3 py-2 border border-border rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 bg-surface text-text"
                  />
                  <p class="mt-1 text-xs text-text-secondary">Range: 3-14 days</p>
                </div>

                <!-- 5-Minute Retention -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    5-Minute Aggregation Retention (days)
                  </label>
                  <NumberInput
                    v-model="customConfig.five_min_retention_days"
                    :min="7"
                    :max="90"
                    input-class="w-full px-3 py-2 border border-border rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 bg-surface text-text"
                  />
                  <p class="mt-1 text-xs text-text-secondary">Range: 7-90 days</p>
                </div>

                <!-- Hourly Retention -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Hourly Aggregation Retention (days)
                  </label>
                  <NumberInput
                    v-model="customConfig.hourly_retention_days"
                    :min="0"
                    :max="730"
                    input-class="w-full px-3 py-2 border border-border rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 bg-surface text-text"
                  />
                  <p class="mt-1 text-xs text-text-secondary">Range: 0-730 days (0 = disabled)</p>
                </div>

                <!-- Daily Retention -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Daily Aggregation Retention (days)
                  </label>
                  <NumberInput
                    v-model="customConfig.daily_retention_days"
                    :min="0"
                    :max="1825"
                    input-class="w-full px-3 py-2 border border-border rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 bg-surface text-text"
                  />
                  <p class="mt-1 text-xs text-text-secondary">Range: 0-1825 days (0 = keep forever, 1825 = 5 years)</p>
                </div>

                <!-- Log Retention Policies -->
                <div class="border-t border-border pt-4 space-y-4">
                  <div class="text-sm font-medium text-text">Log Retention</div>

                  <!-- Agent Logs Retention -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      Agent Logs Retention (days)
                    </label>
                    <NumberInput
                      v-model="customConfig.agent_logs_retention_days"
                      :min="7"
                      :max="365"
                      input-class="w-full px-3 py-2 border border-border rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 bg-surface text-text"
                    />
                    <p class="mt-1 text-xs text-text-secondary">
                      Range: 7-365 days (Application logs from all agents)
                    </p>
                  </div>

                  <!-- Event Logs Retention -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      Security Events Retention (days)
                    </label>
                    <NumberInput
                      v-model="customConfig.non_aggregated_retention_days"
                      :min="30"
                      :max="2555"
                      input-class="w-full px-3 py-2 border border-secondary-300 dark:border-secondary-600 rounded-md shadow-sm focus:ring-primary-500 focus:border-secondary-500 bg-surface text-text"
                    />
                    <p class="mt-1 text-xs text-text-secondary">
                      Range: 30-2555 days (Suricata alerts, CrowdSec decisions, Health status)
                    </p>
                  </div>
                </div>

                <!-- Change Reason -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Reason for Change <span class="text-error-500">*</span>
                  </label>
                  <textarea
                    v-model="changeReason"
                    rows="2"
                    placeholder="e.g., Adjusting retention for compliance requirements"
                    class="w-full px-3 py-2 border border-border rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 bg-surface text-text"
                  ></textarea>
                </div>
              </div>

              <!-- Error Display -->
              <div v-if="error" class="mt-4 rounded-md bg-primary-50 dark:bg-primary-900/20 p-4">
                <div class="flex">
                  <ExclamationTriangleIcon class="h-5 w-5 text-error-400" />
                  <div class="ml-3">
                    <p class="text-sm text-error-700 dark:text-error-400">{{ error }}</p>
                  </div>
                </div>
              </div>

              <!-- Actions -->
              <div class="mt-6 flex justify-end space-x-3">
                <button
                  @click="$emit('close')"
                  type="button"
                  class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-md hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
                >
                  Cancel
                </button>
                <button
                  @click="applyConfiguration"
                  :disabled="loading || !isValid"
                  class="px-4 py-2 text-sm font-medium text-white bg-primary-600 border border-transparent rounded-md hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  <span v-if="loading" class="flex items-center">
                    <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                    </svg>
                    Applying...
                  </span>
                  <span v-else>Apply Configuration</span>
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed } from 'vue'
import { TransitionRoot, TransitionChild, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import { CheckCircleIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/solid'
import { applyPreset, updateConfig, updateRetentionPolicy } from '../../services/dataRetentionApi'
import NumberInput from '@/components/ui/NumberInput.vue'

const props = defineProps({
  currentConfig: Object,
  presets: Array
})

const emit = defineEmits(['close', 'applied'])

const mode = ref('preset')
const selectedPreset = ref(null)
const customConfig = ref({
  raw_retention_hours: props.currentConfig?.raw_retention_hours || 12,
  one_min_retention_days: props.currentConfig?.one_min_retention_days || 7,
  five_min_retention_days: props.currentConfig?.five_min_retention_days || 30,
  hourly_retention_days: props.currentConfig?.hourly_retention_days || 90,
  daily_retention_days: props.currentConfig?.daily_retention_days || 730,
  non_aggregated_retention_days: props.currentConfig?.non_aggregated_retention_days || 730,
  agent_logs_retention_days: props.currentConfig?.agent_logs_retention_days || 30
})
const changeReason = ref('')
const loading = ref(false)
const error = ref('')

const isValid = computed(() => {
  if (mode.value === 'preset') {
    return selectedPreset.value !== null
  }
  return changeReason.value.trim().length > 0
})

async function applyConfiguration() {
  if (!isValid.value) return

  loading.value = true
  error.value = ''

  try {
    if (mode.value === 'preset') {
      await applyPreset({
        preset: selectedPreset.value,
        updated_by: 'admin@privycs.com', // TODO: Get from auth context
        change_reason: `Applied ${selectedPreset.value} preset policy`
      })
      // Sync agent_logs per-table policy (30d for all presets)
      await updateRetentionPolicy({
        table_name: 'agent_logs',
        retention_days: 30,
        aggregation_tier: 'raw',
        enabled: true,
        description: 'Agent log entries (30 days)'
      })
    } else {
      const { agent_logs_retention_days, ...globalConfig } = customConfig.value
      await updateConfig({
        ...globalConfig,
        updated_by: 'admin@privycs.com', // TODO: Get from auth context
        change_reason: changeReason.value
      })
      // Also update agent_logs per-table policy
      if (agent_logs_retention_days) {
        await updateRetentionPolicy({
          table_name: 'agent_logs',
          retention_days: agent_logs_retention_days,
          aggregation_tier: 'raw',
          enabled: true,
          description: `Agent log entries (${agent_logs_retention_days} days)`
        })
      }
    }

    emit('applied')
  } catch (err) {
    console.error('Failed to apply retention configuration:', err)
    // Handle both fetch API errors and other errors
    error.value = err.message || 'Failed to apply configuration'
  } finally {
    loading.value = false
  }
}
</script>
