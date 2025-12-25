<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center space-x-4">
          <div class="w-10 h-10 bg-gradient-to-r from-secondary-600 to-indigo-600 rounded-lg flex items-center justify-center">
            <SparklesIcon class="w-6 h-6 text-white" />
          </div>
          <div>
            <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
              Multi-Hop Setup Wizard
            </h1>
            <p class="text-sm text-gray-600 dark:text-gray-400">
              Configure overlay routing in 5 easy steps
            </p>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-4xl mx-auto px-6 py-8">
      <!-- Progress Steps -->
      <nav aria-label="Progress" class="mb-8">
        <ol class="flex items-center">
          <li v-for="(step, index) in steps" :key="step.id" :class="[index !== steps.length - 1 ? 'pr-8 sm:pr-20' : '', 'relative']">
            <template v-if="index !== steps.length - 1">
              <div class="absolute inset-0 flex items-center" aria-hidden="true">
                <div class="h-0.5 w-full" :class="index < currentStep ? 'bg-primary-600' : 'bg-gray-200 dark:bg-gray-700'"></div>
              </div>
            </template>
            <div class="relative flex h-8 w-8 items-center justify-center rounded-full" :class="[
              index < currentStep ? 'bg-primary-600' : index === currentStep ? 'border-2 border-primary-600 bg-white dark:bg-gray-800' : 'border-2 border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800'
            ]">
              <CheckIcon v-if="index < currentStep" class="h-5 w-5 text-white" />
              <span v-else class="text-sm font-medium" :class="index === currentStep ? 'text-primary-600' : 'text-gray-500 dark:text-gray-400'">
                {{ index + 1 }}
              </span>
            </div>
            <div class="mt-2 text-xs font-medium" :class="index <= currentStep ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400'">
              {{ step.name }}
            </div>
          </li>
        </ol>
      </nav>

      <!-- Wizard Content -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6">
          <!-- Step 1: Select Interface -->
          <div v-if="currentStep === 0">
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">Select Overlay Interface</h3>
            <p class="text-sm text-gray-500 dark:text-gray-400 mb-6">
              Choose the overlay interface you want to configure for multi-hop routing.
            </p>
            <select
              v-model="form.interfaceId"
              class="block w-full rounded-md border-0 py-2 px-3 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-white dark:bg-gray-700"
            >
              <option value="" disabled>Select an interface...</option>
              <option v-for="iface in overlayInterfaces" :key="iface.id" :value="iface.id">
                {{ iface.interface_name }} ({{ iface.agent_id }})
              </option>
            </select>
          </div>

          <!-- Step 2: Choose Strategy -->
          <div v-if="currentStep === 1">
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">Choose Selection Strategy</h3>
            <p class="text-sm text-gray-500 dark:text-gray-400 mb-6">
              Select how overlay providers should be chosen for this interface.
            </p>
            <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <div
                v-for="strategy in strategies"
                :key="strategy.value"
                @click="form.selectionStrategy = strategy.value"
                class="relative flex cursor-pointer rounded-lg border p-4 focus:outline-none"
                :class="form.selectionStrategy === strategy.value
                  ? 'border-primary-600 bg-primary-50 dark:bg-primary-900/20 ring-2 ring-primary-600'
                  : 'border-gray-300 dark:border-gray-600 hover:border-gray-400 dark:hover:border-gray-500'"
              >
                <div class="flex flex-col flex-1">
                  <div class="flex items-center gap-2 mb-2">
                    <component :is="strategy.icon" class="h-6 w-6" :class="form.selectionStrategy === strategy.value ? 'text-primary-600 dark:text-primary-400' : 'text-gray-400'" />
                    <span class="font-medium text-gray-900 dark:text-white">{{ strategy.label }}</span>
                  </div>
                  <p class="text-sm text-gray-500 dark:text-gray-400">{{ strategy.description }}</p>
                </div>
                <CheckCircleIcon
                  v-if="form.selectionStrategy === strategy.value"
                  class="h-6 w-6 text-primary-600 dark:text-primary-400 flex-shrink-0 ml-2"
                />
              </div>
            </div>
          </div>

          <!-- Step 3: Strategy Configuration -->
          <div v-if="currentStep === 2">
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">Configure Strategy</h3>

            <!-- Manual -->
            <div v-if="form.selectionStrategy === 'manual'">
              <div class="rounded-lg bg-info-50 dark:bg-info-900/20 p-6 text-center">
                <HandRaisedIcon class="mx-auto h-12 w-12 text-info-600 dark:text-info-400 mb-3" />
                <p class="text-sm text-gray-700 dark:text-gray-300">
                  Manual mode requires no additional configuration. You will manually select providers from the Overlay Providers page.
                </p>
              </div>
            </div>

            <!-- Lowest Latency -->
            <div v-if="form.selectionStrategy === 'lowest_latency'">
              <div class="rounded-lg bg-info-50 dark:bg-info-900/20 p-6 text-center">
                <BoltIcon class="mx-auto h-12 w-12 text-info-600 dark:text-info-400 mb-3" />
                <p class="text-sm text-gray-700 dark:text-gray-300">
                  Lowest Latency mode automatically selects the provider with the best ping time. No additional configuration needed.
                </p>
              </div>
            </div>

            <!-- Country Preference -->
            <div v-if="form.selectionStrategy === 'country_preference'">
              <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">
                Select your preferred countries in order of priority. The system will try to use providers from the first country, then fallback to the next.
              </p>
              <CountryMultiSelect
                v-model="form.preferredCountries"
                :available-countries="availableCountries"
              />
            </div>

            <!-- Round Robin -->
            <div v-if="form.selectionStrategy === 'round_robin'">
              <div class="rounded-lg bg-info-50 dark:bg-info-900/20 p-6 text-center">
                <ArrowPathIcon class="mx-auto h-12 w-12 text-info-600 dark:text-info-400 mb-3" />
                <p class="text-sm text-gray-700 dark:text-gray-300">
                  Round Robin mode cycles through all available providers in sequence. No additional configuration needed.
                </p>
              </div>
            </div>

            <!-- Random -->
            <div v-if="form.selectionStrategy === 'random'">
              <div class="rounded-lg bg-info-50 dark:bg-info-900/20 p-6 text-center">
                <SparklesIcon class="mx-auto h-12 w-12 text-info-600 dark:text-info-400 mb-3" />
                <p class="text-sm text-gray-700 dark:text-gray-300">
                  Random mode selects a provider randomly each time. No additional configuration needed.
                </p>
              </div>
            </div>
          </div>

          <!-- Step 4: Rotation Settings -->
          <div v-if="currentStep === 3">
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">Auto-Rotation Settings</h3>
            <p class="text-sm text-gray-500 dark:text-gray-400 mb-6">
              Configure automatic provider rotation to enhance privacy and security.
            </p>
            <div class="space-y-4">
              <div>
                <label for="rotation-interval" class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                  Rotation Interval (minutes)
                </label>
                <input
                  type="number"
                  id="rotation-interval"
                  v-model.number="form.rotationIntervalMinutes"
                  min="0"
                  step="5"
                  class="block w-full rounded-md border-0 py-2 px-3 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-white dark:bg-gray-700"
                />
                <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
                  Set to 0 to disable automatic rotation. Recommended: 30-60 minutes for enhanced privacy.
                </p>
              </div>

              <div class="rounded-lg bg-warning-50 dark:bg-warning-900/20 p-4">
                <div class="flex">
                  <InformationCircleIcon class="h-5 w-5 text-warning-400 flex-shrink-0" />
                  <div class="ml-3">
                    <h4 class="text-sm font-medium text-warning-800 dark:text-warning-300">How rotation works</h4>
                    <p class="mt-1 text-sm text-warning-700 dark:text-warning-400">
                      When rotation is enabled, the system will automatically switch to a new provider at the specified interval based on your selection strategy.
                    </p>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Step 5: Review & Confirm -->
          <div v-if="currentStep === 4">
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">Review Configuration</h3>
            <p class="text-sm text-gray-500 dark:text-gray-400 mb-6">
              Review your multi-hop configuration before applying.
            </p>
            <dl class="space-y-4">
              <div class="bg-gray-50 dark:bg-gray-700/50 rounded-lg p-4">
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Interface</dt>
                <dd class="mt-1 text-sm text-gray-900 dark:text-white font-medium">
                  {{ getInterfaceName(form.interfaceId) }}
                </dd>
              </div>
              <div class="bg-gray-50 dark:bg-gray-700/50 rounded-lg p-4">
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Selection Strategy</dt>
                <dd class="mt-1 text-sm text-gray-900 dark:text-white font-medium">
                  {{ getStrategyLabel(form.selectionStrategy) }}
                </dd>
              </div>
              <div v-if="form.selectionStrategy === 'country_preference' && form.preferredCountries.length > 0" class="bg-gray-50 dark:bg-gray-700/50 rounded-lg p-4">
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Preferred Countries</dt>
                <dd class="mt-1 flex flex-wrap gap-2">
                  <span
                    v-for="(country, index) in form.preferredCountries"
                    :key="country"
                    class="inline-flex items-center gap-2 rounded-md bg-primary-100 dark:bg-primary-900/30 px-2 py-1 text-xs font-medium text-primary-700 dark:text-primary-300"
                  >
                    <span class="text-sm">{{ getCountryFlag(country) }}</span>
                    {{ index + 1 }}. {{ country }}
                  </span>
                </dd>
              </div>
              <div class="bg-gray-50 dark:bg-gray-700/50 rounded-lg p-4">
                <dt class="text-sm font-medium text-gray-500 dark:text-gray-400">Auto-Rotation</dt>
                <dd class="mt-1 text-sm text-gray-900 dark:text-white font-medium">
                  {{ form.rotationIntervalMinutes === 0 ? 'Disabled' : `Every ${form.rotationIntervalMinutes} minutes` }}
                </dd>
              </div>
            </dl>

            <!-- Error Display -->
            <div v-if="error" class="mt-6 rounded-md bg-error-50 dark:bg-error-900/20 p-4">
              <div class="flex">
                <ExclamationCircleIcon class="h-5 w-5 text-error-400 flex-shrink-0" />
                <div class="ml-3">
                  <p class="text-sm text-error-800 dark:text-error-300">{{ error }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Navigation Buttons -->
        <div class="px-6 py-4 bg-gray-50 dark:bg-gray-900/50 border-t border-gray-200 dark:border-gray-700 flex items-center justify-between">
          <button
            v-if="currentStep > 0"
            @click="previousStep"
            :disabled="saving"
            class="inline-flex items-center gap-x-1.5 rounded-md bg-white dark:bg-gray-700 px-4 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <ChevronLeftIcon class="h-4 w-4" />
            Previous
          </button>
          <div v-else></div>

          <button
            v-if="currentStep < steps.length - 1"
            @click="nextStep"
            :disabled="!canProceed"
            class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            Next
            <ChevronRightIcon class="h-4 w-4" />
          </button>
          <button
            v-else
            @click="completeSetup"
            :disabled="saving"
            class="inline-flex items-center gap-x-1.5 rounded-md bg-success-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-success-500 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <span v-if="saving" class="flex items-center">
              <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              Applying...
            </span>
            <span v-else class="flex items-center">
              <CheckIcon class="h-4 w-4 mr-1" />
              Complete Setup
            </span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  SparklesIcon,
  CheckIcon,
  CheckCircleIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  HandRaisedIcon,
  BoltIcon,
  GlobeAltIcon,
  ArrowPathIcon,
  InformationCircleIcon,
  ExclamationCircleIcon
} from '@heroicons/vue/24/outline'
import overlayApi from '@/services/overlayApi'
import interfacesApi from '@/services/interfacesApi'
import CountryMultiSelect from '@/components/overlay/CountryMultiSelect.vue'

const router = useRouter()
const currentStep = ref(0)
const saving = ref(false)
const error = ref(null)
const overlayInterfaces = ref([])

const steps = [
  { id: 1, name: 'Interface' },
  { id: 2, name: 'Strategy' },
  { id: 3, name: 'Configure' },
  { id: 4, name: 'Rotation' },
  { id: 5, name: 'Review' }
]

const form = ref({
  interfaceId: '',
  selectionStrategy: 'lowest_latency',
  preferredCountries: [],
  rotationIntervalMinutes: 0
})

const strategies = [
  { value: 'manual', label: 'Manual', description: 'Manually select providers', icon: HandRaisedIcon },
  { value: 'lowest_latency', label: 'Lowest Latency', description: 'Auto-select fastest', icon: BoltIcon },
  { value: 'country_preference', label: 'Country Preference', description: 'Prefer specific countries', icon: GlobeAltIcon },
  { value: 'round_robin', label: 'Round Robin', description: 'Rotate through all', icon: ArrowPathIcon },
  { value: 'random', label: 'Random', description: 'Random selection', icon: SparklesIcon }
]

const availableCountries = computed(() => {
  return ['US', 'DE', 'FR', 'GB', 'NL', 'SE', 'CH', 'CA', 'AU', 'JP']
})

const canProceed = computed(() => {
  if (currentStep.value === 0) return form.value.interfaceId !== ''
  if (currentStep.value === 1) return form.value.selectionStrategy !== ''
  if (currentStep.value === 2) {
    if (form.value.selectionStrategy === 'country_preference') {
      return form.value.preferredCountries.length > 0
    }
    return true
  }
  return true
})

const loadInterfaces = async () => {
  try {
    const response = await interfacesApi.getInterfaces({ role: 'overlay' })
    overlayInterfaces.value = response.interfaces || []
  } catch (err) {
    error.value = 'Failed to load interfaces'
  }
}

const nextStep = () => {
  if (currentStep.value < steps.length - 1 && canProceed.value) {
    currentStep.value++
  }
}

const previousStep = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

const completeSetup = async () => {
  error.value = null
  saving.value = true

  try {
    await overlayApi.setRoutingPolicy({
      interface_id: parseInt(form.value.interfaceId),
      selection_strategy: form.value.selectionStrategy,
      preferred_countries: form.value.preferredCountries,
      rotation_interval_minutes: form.value.rotationIntervalMinutes
    })

    router.push('/overlay/providers')
  } catch (err) {
    error.value = err.message || 'Failed to configure overlay routing'
  } finally {
    saving.value = false
  }
}

const getInterfaceName = (id) => {
  const iface = overlayInterfaces.value.find(i => i.id === parseInt(id))
  return iface ? `${iface.interface_name} (${iface.agent_id})` : 'Unknown'
}

const getStrategyLabel = (strategy) => {
  const found = strategies.find(s => s.value === strategy)
  return found ? found.label : strategy
}

const getCountryFlag = (countryCode) => {
  if (!countryCode || countryCode.length !== 2) return '🌐'
  const codePoints = countryCode
    .toUpperCase()
    .split('')
    .map(char => 127397 + char.charCodeAt(0))
  return String.fromCodePoint(...codePoints)
}

onMounted(() => {
  loadInterfaces()
})
</script>
