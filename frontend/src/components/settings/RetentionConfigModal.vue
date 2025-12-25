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
            <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-2xl bg-white dark:bg-gray-800 p-6 shadow-xl transition-all">
              <DialogTitle as="h3" class="text-lg font-medium leading-6 text-gray-900 dark:text-white mb-4">
                Configure Retention Policy
              </DialogTitle>

              <!-- Mode Selection -->
              <div class="mb-6">
                <div class="flex space-x-2 bg-gray-100 dark:bg-gray-700 rounded-lg p-1">
                  <button
                    @click="mode = 'preset'"
                    :class="[
                      'flex-1 py-2 px-4 text-sm font-medium rounded-md transition-colors',
                      mode === 'preset'
                        ? 'bg-white dark:bg-gray-600 text-gray-900 dark:text-white shadow'
                        : 'text-gray-700 dark:text-gray-300 hover:text-gray-900 dark:hover:text-white'
                    ]"
                  >
                    Preset Policies
                  </button>
                  <button
                    @click="mode = 'custom'"
                    :class="[
                      'flex-1 py-2 px-4 text-sm font-medium rounded-md transition-colors',
                      mode === 'custom'
                        ? 'bg-white dark:bg-gray-600 text-gray-900 dark:text-white shadow'
                        : 'text-gray-700 dark:text-gray-300 hover:text-gray-900 dark:hover:text-white'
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
                      ? 'border-info-500 bg-info-50 dark:bg-info-900/20'
                      : 'border-gray-200 dark:border-gray-700 hover:border-gray-300 dark:hover:border-gray-600'
                  ]"
                >
                  <div class="flex items-start justify-between">
                    <div class="flex-1">
                      <h4 class="text-sm font-medium text-gray-900 dark:text-white">
                        {{ preset.name }}
                      </h4>
                      <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                        {{ preset.description }}
                      </p>
                      <div class="mt-3 grid grid-cols-4 gap-2 text-xs">
                        <div>
                          <span class="text-gray-500 dark:text-gray-400">Raw:</span>
                          <span class="ml-1 font-medium text-gray-900 dark:text-white">{{ preset.raw_hours }}h</span>
                        </div>
                        <div>
                          <span class="text-gray-500 dark:text-gray-400">1min:</span>
                          <span class="ml-1 font-medium text-gray-900 dark:text-white">{{ preset.one_min_days }}d</span>
                        </div>
                        <div>
                          <span class="text-gray-500 dark:text-gray-400">5min:</span>
                          <span class="ml-1 font-medium text-gray-900 dark:text-white">{{ preset.five_min_days }}d</span>
                        </div>
                        <div>
                          <span class="text-gray-500 dark:text-gray-400">Hourly:</span>
                          <span class="ml-1 font-medium text-gray-900 dark:text-white">{{ preset.hourly_days }}d</span>
                        </div>
                        <div>
                          <span class="text-gray-500 dark:text-gray-400">Daily:</span>
                          <span class="ml-1 font-medium text-gray-900 dark:text-white">{{ preset.daily_days || 0 }}d</span>
                        </div>
                      </div>
                      <div class="mt-2 text-xs border-t border-gray-200 dark:border-gray-700 pt-2">
                        <span class="text-secondary-600 dark:text-secondary-400">Event Logs:</span>
                        <span class="ml-1 font-medium text-gray-900 dark:text-white">{{ preset.non_aggregated_days }}d</span>
                      </div>
                      <div class="mt-2 flex items-center space-x-4 text-xs">
                        <span class="text-gray-500 dark:text-gray-400">
                          Target: <span class="font-medium text-gray-900 dark:text-white">{{ preset.estimated_size_mb }} MB</span>
                        </span>
                        <span class="text-success-600 dark:text-success-400 font-medium">
                          {{ preset.estimated_savings_percent }}% savings
                        </span>
                      </div>
                    </div>
                    <div v-if="selectedPreset === preset.name" class="ml-4">
                      <CheckCircleIcon class="h-6 w-6 text-info-600 dark:text-info-400" />
                    </div>
                  </div>
                </div>
              </div>

              <!-- Custom Mode -->
              <div v-else class="space-y-4">
                <!-- Raw Retention -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                    Raw Data Retention (hours)
                  </label>
                  <input
                    v-model.number="customConfig.raw_retention_hours"
                    type="number"
                    min="6"
                    max="48"
                    class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm focus:ring-info-500 focus:border-info-500 dark:bg-gray-700 dark:text-white"
                  />
                  <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Range: 6-48 hours</p>
                </div>

                <!-- 1-Minute Retention -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                    1-Minute Aggregation Retention (days)
                  </label>
                  <input
                    v-model.number="customConfig.one_min_retention_days"
                    type="number"
                    min="3"
                    max="14"
                    class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm focus:ring-info-500 focus:border-info-500 dark:bg-gray-700 dark:text-white"
                  />
                  <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Range: 3-14 days</p>
                </div>

                <!-- 5-Minute Retention -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                    5-Minute Aggregation Retention (days)
                  </label>
                  <input
                    v-model.number="customConfig.five_min_retention_days"
                    type="number"
                    min="7"
                    max="90"
                    class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm focus:ring-info-500 focus:border-info-500 dark:bg-gray-700 dark:text-white"
                  />
                  <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Range: 7-90 days</p>
                </div>

                <!-- Hourly Retention -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                    Hourly Aggregation Retention (days)
                  </label>
                  <input
                    v-model.number="customConfig.hourly_retention_days"
                    type="number"
                    min="0"
                    max="730"
                    class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm focus:ring-info-500 focus:border-info-500 dark:bg-gray-700 dark:text-white"
                  />
                  <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Range: 0-730 days (0 = disabled)</p>
                </div>

                <!-- Daily Retention -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                    Daily Aggregation Retention (days)
                  </label>
                  <input
                    v-model.number="customConfig.daily_retention_days"
                    type="number"
                    min="0"
                    max="1825"
                    class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm focus:ring-info-500 focus:border-info-500 dark:bg-gray-700 dark:text-white"
                  />
                  <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Range: 0-1825 days (0 = keep forever, 1825 = 5 years)</p>
                </div>

                <!-- Non-Aggregated Event Logs Retention -->
                <div class="border-t border-gray-200 dark:border-gray-700 pt-4">
                  <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                    Event Logs Retention (Non-Aggregated) (days)
                  </label>
                  <input
                    v-model.number="customConfig.non_aggregated_retention_days"
                    type="number"
                    min="30"
                    max="2555"
                    class="w-full px-3 py-2 border border-secondary-300 dark:border-secondary-600 rounded-md shadow-sm focus:ring-secondary-500 focus:border-secondary-500 dark:bg-gray-700 dark:text-white"
                  />
                  <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                    Range: 30-2555 days (Suricata alerts, CrowdSec decisions, Health status)
                  </p>
                </div>

                <!-- Change Reason -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                    Reason for Change <span class="text-error-500">*</span>
                  </label>
                  <textarea
                    v-model="changeReason"
                    rows="2"
                    placeholder="e.g., Adjusting retention for compliance requirements"
                    class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm focus:ring-info-500 focus:border-info-500 dark:bg-gray-700 dark:text-white"
                  ></textarea>
                </div>
              </div>

              <!-- Error Display -->
              <div v-if="error" class="mt-4 rounded-md bg-error-50 dark:bg-error-900/20 p-4">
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
                  class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-md hover:bg-gray-50 dark:hover:bg-gray-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500"
                >
                  Cancel
                </button>
                <button
                  @click="applyConfiguration"
                  :disabled="loading || !isValid"
                  class="px-4 py-2 text-sm font-medium text-white bg-info-600 border border-transparent rounded-md hover:bg-info-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500 disabled:opacity-50 disabled:cursor-not-allowed"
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
import { applyPreset, updateConfig } from '../../services/dataRetentionApi'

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
  non_aggregated_retention_days: props.currentConfig?.non_aggregated_retention_days || 730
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
    } else {
      await updateConfig({
        ...customConfig.value,
        updated_by: 'admin@privycs.com', // TODO: Get from auth context
        change_reason: changeReason.value
      })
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
