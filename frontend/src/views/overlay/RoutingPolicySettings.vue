<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-secondary-600 rounded-lg flex items-center justify-center">
                <Cog6ToothIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Routing Policy Settings
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Configure overlay provider selection strategy and rotation
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-4xl mx-auto px-6 py-8">
      <!-- Interface Selection -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6 mb-6">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">Select Interface</h3>
        <select
          v-model="selectedInterfaceId"
          @change="loadPolicyForInterface"
          class="block w-full rounded-md border-0 py-2 px-3 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-white dark:bg-gray-700"
        >
          <option value="" disabled>Select an overlay interface...</option>
          <option v-for="iface in overlayInterfaces" :key="iface.id" :value="iface.id">
            {{ iface.interface_name }} ({{ iface.agent_id }})
          </option>
        </select>
      </div>

      <!-- Policy Configuration Form -->
      <div v-if="selectedInterfaceId" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6 border-b border-gray-200 dark:border-gray-700">
          <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Policy Configuration</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Choose how overlay providers are selected</p>
        </div>

        <div class="p-6 space-y-6">
          <!-- Selection Strategy -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">
              Selection Strategy
            </label>
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div
                v-for="strategy in strategies"
                :key="strategy.value"
                @click="form.selectionStrategy = strategy.value"
                class="relative flex cursor-pointer rounded-lg border px-4 py-3 focus:outline-none"
                :class="form.selectionStrategy === strategy.value
                  ? 'border-primary-600 bg-primary-50 dark:bg-primary-900/20 ring-2 ring-primary-600'
                  : 'border-gray-300 dark:border-gray-600 hover:border-gray-400 dark:hover:border-gray-500'"
              >
                <div class="flex w-full items-center justify-between">
                  <div class="flex items-center">
                    <div class="text-sm">
                      <p class="font-medium text-gray-900 dark:text-white flex items-center gap-2">
                        <component :is="strategy.icon" class="h-5 w-5" :class="form.selectionStrategy === strategy.value ? 'text-primary-600 dark:text-primary-400' : 'text-gray-400'" />
                        {{ strategy.label }}
                      </p>
                      <p class="text-gray-500 dark:text-gray-400 text-xs mt-1">{{ strategy.description }}</p>
                    </div>
                  </div>
                  <CheckCircleIcon
                    v-if="form.selectionStrategy === strategy.value"
                    class="h-5 w-5 text-primary-600 dark:text-primary-400"
                  />
                </div>
              </div>
            </div>
          </div>

          <!-- Country Preference (conditional) -->
          <div v-if="form.selectionStrategy === 'country_preference'" class="rounded-lg bg-info-50 dark:bg-info-900/20 p-4">
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">
              Preferred Countries (in order of preference)
            </label>
            <CountryMultiSelect
              v-model="form.preferredCountries"
              :available-countries="availableCountries"
            />
          </div>

          <!-- Rotation Interval -->
          <div>
            <label for="rotation-interval" class="block text-sm font-medium text-gray-700 dark:text-gray-300">
              Auto-Rotation Interval
            </label>
            <div class="mt-2 flex items-center gap-3">
              <input
                type="number"
                id="rotation-interval"
                v-model.number="form.rotationIntervalMinutes"
                min="0"
                step="5"
                class="block w-32 rounded-md border-0 py-2 px-3 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-white dark:bg-gray-700"
              />
              <span class="text-sm text-gray-500 dark:text-gray-400">minutes (0 = disabled)</span>
            </div>
            <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
              Automatically switch to a new provider at the specified interval. Set to 0 to disable rotation.
            </p>
          </div>

          <!-- Strategy Explanation -->
          <div class="rounded-lg bg-gray-50 dark:bg-gray-700/50 p-4">
            <div class="flex">
              <div class="flex-shrink-0">
                <InformationCircleIcon class="h-5 w-5 text-gray-400" />
              </div>
              <div class="ml-3">
                <h4 class="text-sm font-medium text-gray-900 dark:text-white">{{ getStrategyLabel(form.selectionStrategy) }}</h4>
                <p class="mt-1 text-sm text-gray-600 dark:text-gray-300">{{ getStrategyExplanation(form.selectionStrategy) }}</p>
              </div>
            </div>
          </div>

          <!-- Save/Cancel Actions -->
          <div class="flex items-center justify-end gap-3 pt-4 border-t border-gray-200 dark:border-gray-700">
            <button
              type="button"
              @click="resetForm"
              :disabled="saving"
              class="rounded-md bg-white dark:bg-gray-700 px-4 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              Reset
            </button>
            <button
              type="button"
              @click="savePolicy"
              :disabled="saving"
              class="rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <span v-if="saving" class="flex items-center">
                <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                Saving...
              </span>
              <span v-else>Save Policy</span>
            </button>
          </div>

          <!-- Error Display -->
          <div v-if="error" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4">
            <div class="flex">
              <div class="flex-shrink-0">
                <ExclamationCircleIcon class="h-5 w-5 text-error-400" />
              </div>
              <div class="ml-3">
                <p class="text-sm text-error-800 dark:text-error-300">{{ error }}</p>
              </div>
            </div>
          </div>

          <!-- Success Display -->
          <div v-if="success" class="rounded-md bg-success-50 dark:bg-success-900/20 p-4">
            <div class="flex">
              <div class="flex-shrink-0">
                <CheckCircleIcon class="h-5 w-5 text-success-400" />
              </div>
              <div class="ml-3">
                <p class="text-sm text-success-800 dark:text-success-300">Policy saved successfully!</p>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-12 text-center">
        <Cog6ToothIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No interface selected</h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Select an overlay interface to configure its routing policy.</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import {
  Cog6ToothIcon,
  CheckCircleIcon,
  InformationCircleIcon,
  ExclamationCircleIcon,
  HandRaisedIcon,
  BoltIcon,
  GlobeAltIcon,
  ArrowPathIcon,
  SparklesIcon
} from '@heroicons/vue/24/outline'
import overlayApi from '@/services/overlayApi'
import interfacesApi from '@/services/interfacesApi'
import CountryMultiSelect from '@/components/overlay/CountryMultiSelect.vue'

const overlayInterfaces = ref([])
const selectedInterfaceId = ref('')
const saving = ref(false)
const error = ref(null)
const success = ref(null)

const form = ref({
  selectionStrategy: 'lowest_latency',
  preferredCountries: [],
  rotationIntervalMinutes: 0
})

const strategies = [
  {
    value: 'manual',
    label: 'Manual',
    description: 'Manually select providers',
    icon: HandRaisedIcon
  },
  {
    value: 'lowest_latency',
    label: 'Lowest Latency',
    description: 'Auto-select fastest provider',
    icon: BoltIcon
  },
  {
    value: 'country_preference',
    label: 'Country Preference',
    description: 'Prefer specific countries',
    icon: GlobeAltIcon
  },
  {
    value: 'round_robin',
    label: 'Round Robin',
    description: 'Rotate through all providers',
    icon: ArrowPathIcon
  },
  {
    value: 'random',
    label: 'Random',
    description: 'Randomly select providers',
    icon: SparklesIcon
  }
]

const availableCountries = computed(() => {
  return ['US', 'DE', 'FR', 'GB', 'NL', 'SE', 'CH', 'CA', 'AU', 'JP']
})

const loadInterfaces = async () => {
  try {
    const response = await interfacesApi.getInterfaces({ role: 'overlay' })
    overlayInterfaces.value = response.interfaces || []
  } catch (err) {
    error.value = 'Failed to load interfaces'
  }
}

const loadPolicyForInterface = async () => {
  if (!selectedInterfaceId.value) return

  error.value = null
  try {
    const policy = await overlayApi.getRoutingPolicy(selectedInterfaceId.value)
    form.value.selectionStrategy = policy.selection_strategy || 'lowest_latency'
    form.value.preferredCountries = policy.preferred_countries || []
    form.value.rotationIntervalMinutes = policy.rotation_interval_minutes || 0
  } catch (err) {
    error.value = 'Failed to load routing policy'
  }
}

const savePolicy = async () => {
  error.value = null
  success.value = null
  saving.value = true

  try {
    await overlayApi.setRoutingPolicy({
      interface_id: parseInt(selectedInterfaceId.value),
      selection_strategy: form.value.selectionStrategy,
      preferred_countries: form.value.preferredCountries,
      rotation_interval_minutes: form.value.rotationIntervalMinutes
    })
    success.value = true
    setTimeout(() => { success.value = null }, 3000)
  } catch (err) {
    error.value = err.message || 'Failed to save routing policy'
  } finally {
    saving.value = false
  }
}

const resetForm = () => {
  loadPolicyForInterface()
}

const getStrategyLabel = (strategy) => {
  const found = strategies.find(s => s.value === strategy)
  return found ? found.label : strategy
}

const getStrategyExplanation = (strategy) => {
  const explanations = {
    manual: 'Providers must be manually activated via the Overlay Providers page.',
    lowest_latency: 'The system automatically selects the provider with the lowest measured latency.',
    country_preference: 'Providers are selected based on your preferred country order.',
    round_robin: 'Providers are rotated in sequence, ensuring even distribution of traffic.',
    random: 'A random provider is selected each time, providing unpredictable routing.'
  }
  return explanations[strategy] || 'No explanation available'
}

onMounted(() => {
  loadInterfaces()
})
</script>
