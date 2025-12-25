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
            <DialogPanel class="w-full max-w-md transform overflow-hidden rounded-2xl bg-white dark:bg-gray-800 p-6 shadow-xl transition-all">
              <DialogTitle as="h3" class="text-lg font-medium leading-6 text-gray-900 dark:text-white mb-4">
                Trigger Data Aggregation
              </DialogTitle>

              <div class="space-y-4">
                <!-- Tier Selection -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                    Aggregation Tier
                  </label>
                  <div class="space-y-2">
                    <label
                      v-for="tier in tiers"
                      :key="tier.value"
                      class="flex items-start p-3 border rounded-lg cursor-pointer transition-all"
                      :class="[
                        selectedTier === tier.value
                          ? 'border-info-500 bg-info-50 dark:bg-info-900/20'
                          : 'border-gray-200 dark:border-gray-700 hover:border-gray-300 dark:hover:border-gray-600'
                      ]"
                    >
                      <input
                        type="radio"
                        :value="tier.value"
                        v-model="selectedTier"
                        class="mt-0.5 h-4 w-4 text-info-600 focus:ring-info-500 border-gray-300"
                      />
                      <div class="ml-3 flex-1">
                        <div class="text-sm font-medium text-gray-900 dark:text-white">
                          {{ tier.label }}
                        </div>
                        <div class="text-xs text-gray-500 dark:text-gray-400 mt-1">
                          {{ tier.description }}
                        </div>
                      </div>
                    </label>
                  </div>
                </div>

                <!-- Dry Run Option -->
                <div class="flex items-start">
                  <div class="flex items-center h-5">
                    <input
                      id="dry-run"
                      v-model="dryRun"
                      type="checkbox"
                      class="h-4 w-4 text-info-600 focus:ring-info-500 border-gray-300 rounded"
                    />
                  </div>
                  <div class="ml-3">
                    <label for="dry-run" class="text-sm font-medium text-gray-700 dark:text-gray-300">
                      Dry run (simulate only)
                    </label>
                    <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">
                      Test the aggregation without actually modifying data
                    </p>
                  </div>
                </div>

                <!-- Warning Box -->
                <div class="rounded-md bg-warning-50 dark:bg-warning-900/20 p-4">
                  <div class="flex">
                    <ExclamationTriangleIcon class="h-5 w-5 text-warning-400" />
                    <div class="ml-3">
                      <h3 class="text-sm font-medium text-warning-800 dark:text-warning-200">
                        Important
                      </h3>
                      <div class="mt-2 text-sm text-warning-700 dark:text-warning-300">
                        <ul class="list-disc list-inside space-y-1">
                          <li>Aggregation may take several minutes for large datasets</li>
                          <li>Only one aggregation per tier can run at a time</li>
                          <li v-if="!dryRun">This will permanently aggregate raw data</li>
                        </ul>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Error Display -->
                <div v-if="error" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4">
                  <div class="flex">
                    <ExclamationTriangleIcon class="h-5 w-5 text-error-400" />
                    <div class="ml-3">
                      <p class="text-sm text-error-700 dark:text-error-400">{{ error }}</p>
                    </div>
                  </div>
                </div>

                <!-- Success Display -->
                <div v-if="success" class="rounded-md bg-success-50 dark:bg-success-900/20 p-4">
                  <div class="flex">
                    <CheckCircleIcon class="h-5 w-5 text-success-400" />
                    <div class="ml-3">
                      <h3 class="text-sm font-medium text-success-800 dark:text-success-200">
                        Aggregation Started
                      </h3>
                      <div class="mt-2 text-sm text-success-700 dark:text-success-300">
                        <p>Job ID: {{ jobResult?.job_log?.id }}</p>
                        <p v-if="jobResult?.rows_processed">
                          Processed: {{ jobResult.rows_processed.toLocaleString() }} rows
                        </p>
                        <p v-if="jobResult?.duration_ms">
                          Duration: {{ formatDuration(jobResult.duration_ms) }}
                        </p>
                      </div>
                    </div>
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
                  {{ success ? 'Close' : 'Cancel' }}
                </button>
                <button
                  v-if="!success"
                  @click="triggerAggregation"
                  :disabled="loading || !selectedTier"
                  class="px-4 py-2 text-sm font-medium text-white bg-info-600 border border-transparent rounded-md hover:bg-info-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500 disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  <span v-if="loading" class="flex items-center">
                    <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                    </svg>
                    Running...
                  </span>
                  <span v-else>Start Aggregation</span>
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
import { ref } from 'vue'
import { TransitionRoot, TransitionChild, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import { ExclamationTriangleIcon, CheckCircleIcon } from '@heroicons/vue/24/solid'
import { triggerAggregation as triggerAggregationApi, formatDuration } from '../../services/dataRetentionApi'

const emit = defineEmits(['close', 'triggered'])

const tiers = [
  {
    value: 'raw',
    label: 'Raw → 1-Minute',
    description: 'Aggregate raw data to 1-minute intervals'
  },
  {
    value: '1min',
    label: 'Raw → 1-Minute',
    description: 'Same as raw tier (backwards compatibility)'
  },
  {
    value: '5min',
    label: '1-Minute → 5-Minute',
    description: 'Aggregate 1-minute data to 5-minute intervals'
  },
  {
    value: 'hourly',
    label: '5-Minute → Hourly',
    description: 'Aggregate 5-minute data to hourly intervals'
  },
  {
    value: 'all',
    label: 'All Tiers',
    description: 'Run all aggregation tiers in sequence'
  }
]

const selectedTier = ref('all')
const dryRun = ref(false)
const loading = ref(false)
const error = ref('')
const success = ref(false)
const jobResult = ref(null)

async function triggerAggregation() {
  if (!selectedTier.value) return

  loading.value = true
  error.value = ''
  success.value = false
  jobResult.value = null

  try {
    const payload = {
      tier: selectedTier.value,
      triggered_by_user: 'admin@privycs.com', // TODO: Get from auth context
      dry_run: dryRun.value
    }
    console.log('[AggregationModal] Sending payload:', JSON.stringify(payload))
    const result = await triggerAggregationApi(payload)

    jobResult.value = result
    success.value = true

    // Emit triggered event after 2 seconds to allow user to see result
    setTimeout(() => {
      emit('triggered')
    }, 2000)
  } catch (err) {
    error.value = err.response?.data?.error || err.message || 'Failed to trigger aggregation'
  } finally {
    loading.value = false
  }
}
</script>
