<template>
  <TransitionRoot as="template" :show="true">
    <Dialog as="div" class="relative z-50" @close="$emit('close')">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
              <div class="sm:flex sm:items-start">
                <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-info-100 dark:bg-info-900 sm:mx-0 sm:h-10 sm:w-10">
                  <ClockIcon class="h-6 w-6 text-info-600 dark:text-info-400" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left w-full">
                  <DialogTitle as="h3" class="text-base font-semibold leading-6 text-gray-900 dark:text-white">
                    Configure Snapshot Interval
                  </DialogTitle>
                  <div class="mt-4">
                    <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">
                      Set how often storage snapshots should be recorded. The worker will automatically adjust without restart.
                    </p>

                    <!-- Interval Input -->
                    <div>
                      <label for="interval-minutes" class="block text-sm font-medium leading-6 text-gray-900 dark:text-gray-300">
                        Snapshot Interval (minutes)
                      </label>
                      <div class="relative mt-2">
                        <input
                          type="number"
                          id="interval-minutes"
                          v-model.number="intervalMinutes"
                          min="5"
                          max="1440"
                          class="block w-full rounded-md border-0 py-1.5 pr-20 text-gray-900 dark:text-white dark:bg-gray-700 ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-info-600 sm:text-sm sm:leading-6 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                          :class="{
                            'ring-red-300 dark:ring-red-500 focus:ring-red-500': validationError
                          }"
                          placeholder="Enter minutes (5-1440)"
                        />
                        <div class="absolute inset-y-0 right-0 flex items-center">
                          <div class="flex flex-col border-l border-gray-300 dark:border-gray-600">
                            <button
                              type="button"
                              @click="incrementInterval"
                              class="px-2 py-0.5 hover:bg-gray-100 dark:hover:bg-gray-600 border-b border-gray-300 dark:border-gray-600"
                            >
                              <ChevronUpIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                            </button>
                            <button
                              type="button"
                              @click="decrementInterval"
                              class="px-2 py-0.5 hover:bg-gray-100 dark:hover:bg-gray-600"
                            >
                              <ChevronDownIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                            </button>
                          </div>
                          <span class="px-3 text-gray-500 dark:text-gray-400 sm:text-sm">min</span>
                        </div>
                      </div>

                      <!-- Validation Error -->
                      <p v-if="validationError" class="mt-2 text-sm text-error-600 dark:text-error-400">
                        {{ validationError }}
                      </p>

                      <!-- Human-Readable Description -->
                      <p v-else-if="intervalMinutes >= 5 && intervalMinutes <= 1440" class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                        {{ formatIntervalDescription(intervalMinutes) }}
                      </p>
                    </div>

                    <!-- Quick Suggestions -->
                    <div class="mt-4">
                      <label class="block text-sm font-medium leading-6 text-gray-900 dark:text-gray-300 mb-2">
                        Quick Suggestions
                      </label>
                      <div class="grid grid-cols-3 gap-2">
                        <button
                          v-for="preset in quickPresets"
                          :key="preset.minutes"
                          @click="intervalMinutes = preset.minutes"
                          type="button"
                          class="rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-gray-200 shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600"
                        >
                          {{ preset.label }}
                        </button>
                      </div>
                    </div>

                    <!-- Change Reason (Optional) -->
                    <div class="mt-4">
                      <label for="change-reason" class="block text-sm font-medium leading-6 text-gray-900 dark:text-gray-300">
                        Change Reason (Optional)
                      </label>
                      <textarea
                        id="change-reason"
                        v-model="changeReason"
                        rows="2"
                        class="mt-2 block w-full rounded-md border-0 py-1.5 text-gray-900 dark:text-white dark:bg-gray-700 shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-info-600 sm:text-sm sm:leading-6"
                        placeholder="e.g., Adjusting for production load patterns"
                      ></textarea>
                    </div>
                  </div>
                </div>
              </div>
              <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                <button
                  type="button"
                  @click="applyInterval"
                  :disabled="!!validationError || applying"
                  class="inline-flex w-full justify-center rounded-md bg-info-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-info-500 sm:ml-3 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  <ArrowPathIcon v-if="applying" class="animate-spin -ml-1 mr-2 h-5 w-5" />
                  {{ applying ? 'Applying...' : 'Apply Configuration' }}
                </button>
                <button
                  type="button"
                  @click="$emit('close')"
                  :disabled="applying"
                  class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-gray-200 shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:mt-0 sm:w-auto disabled:opacity-50"
                >
                  Cancel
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
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { ClockIcon, ArrowPathIcon, ChevronUpIcon, ChevronDownIcon } from '@heroicons/vue/24/outline'
import { updateSnapshotConfig } from '../../services/dataRetentionApi'
import { useToast } from '../../composables/useToast'

const props = defineProps({
  currentInterval: {
    type: Number,
    required: true
  }
})

const emit = defineEmits(['close', 'applied'])

const { showToast } = useToast()
const intervalMinutes = ref(props.currentInterval)
const changeReason = ref('')
const applying = ref(false)

const quickPresets = [
  { minutes: 5, label: '5 min' },
  { minutes: 15, label: '15 min' },
  { minutes: 30, label: '30 min' },
  { minutes: 60, label: '1 hour' },
  { minutes: 120, label: '2 hours' },
  { minutes: 360, label: '6 hours' }
]

const validationError = computed(() => {
  if (!intervalMinutes.value) {
    return 'Interval is required'
  }
  if (intervalMinutes.value < 5) {
    return 'Minimum interval is 5 minutes'
  }
  if (intervalMinutes.value > 1440) {
    return 'Maximum interval is 1440 minutes (24 hours)'
  }
  return null
})

function formatIntervalDescription(minutes) {
  if (minutes < 60) {
    return `Snapshot recorded every ${minutes} minutes`
  } else if (minutes === 60) {
    return 'Snapshot recorded every hour'
  } else if (minutes < 1440) {
    const hours = Math.floor(minutes / 60)
    const remainingMinutes = minutes % 60
    if (remainingMinutes === 0) {
      return `Snapshot recorded every ${hours} hours`
    } else {
      return `Snapshot recorded every ${hours}h ${remainingMinutes}m`
    }
  } else {
    return 'Snapshot recorded once per day'
  }
}

function incrementInterval() {
  const newValue = intervalMinutes.value + 5
  if (newValue <= 1440) {
    intervalMinutes.value = newValue
  }
}

function decrementInterval() {
  const newValue = intervalMinutes.value - 5
  if (newValue >= 5) {
    intervalMinutes.value = newValue
  }
}

async function applyInterval() {
  if (validationError.value || applying.value) return

  applying.value = true
  try {
    const result = await updateSnapshotConfig({
      interval_minutes: intervalMinutes.value,
      updated_by: 'admin',
      change_reason: changeReason.value || `Manual interval change to ${intervalMinutes.value} minutes`
    })

    showToast(`Snapshot interval updated to ${intervalMinutes.value} minutes`, 'success')
    emit('applied', result)
    emit('close')
  } catch (error) {
    console.error('Failed to update snapshot interval:', error)
    showToast('Failed to update snapshot interval', 'error')
  } finally {
    applying.value = false
  }
}
</script>
