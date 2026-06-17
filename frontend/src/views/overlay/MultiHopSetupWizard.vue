<template>
  <div class="set-scope min-h-screen">
    <!-- Header -->
    <div class="pt-2">
      <div class="py-6">
        <div class="flex items-center space-x-4">
          <div class="w-10 h-10 rounded-lg flex items-center justify-center" style="background:rgba(0,205,171,.12);color:var(--teal)">
            <SparklesIcon class="w-6 h-6" />
          </div>
          <div>
            <span class="kick">[ MULTIHOP SETUP WIZARD ]</span>
              <h1 class="text-[24px] font-bold text-text" style="letter-spacing:-.018em">
              Multi-Hop Setup Wizard
            </h1>
            <p class="text-sm text-text-secondary">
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
                <div class="h-0.5 w-full" :style="index < currentStep ? 'background:var(--teal)' : 'background:var(--line)'"></div>
              </div>
            </template>
            <div class="relative flex h-8 w-8 items-center justify-center rounded-full"
              :style="index < currentStep
                ? 'background:var(--teal);color:#04231d'
                : index === currentStep
                  ? 'border:2px solid var(--teal);background:var(--card)'
                  : 'border:2px solid var(--line);background:var(--card)'">
              <CheckIcon v-if="index < currentStep" class="h-5 w-5" />
              <span v-else class="text-sm font-medium" :style="index === currentStep ? 'color:var(--teal)' : 'color:var(--fg-3)'">
                {{ index + 1 }}
              </span>
            </div>
            <div class="mt-2 text-xs font-medium" :class="index <= currentStep ? 'text-text' : 'text-text-secondary'">
              {{ step.name }}
            </div>
          </li>
        </ol>
      </nav>

      <!-- Wizard Content -->
      <div style="background:var(--card);border:1px solid var(--line);border-radius:16px">
        <div class="p-6">
          <!-- Step 1: Select Interface -->
          <div v-if="currentStep === 0">
            <h3 class="text-[16px] font-bold text-text mb-4">Select Overlay Interface</h3>
            <p class="text-sm text-text-secondary mb-6">
              Choose the overlay interface you want to configure for multi-hop routing.
            </p>
            <AppListbox
              v-model="form.interfaceId"
              :options="overlayInterfaces.map(i => ({ value: i.id, label: `${i.interface_name} (${i.agent_id})` }))"
              placeholder="Select an interface..."
            />
          </div>

          <!-- Step 2: Choose Strategy -->
          <div v-if="currentStep === 1">
            <h3 class="text-[16px] font-bold text-text mb-4">Choose Selection Strategy</h3>
            <p class="text-sm text-text-secondary mb-6">
              Select how overlay providers should be chosen for this interface.
            </p>
            <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <div
                v-for="strategy in strategies"
                :key="strategy.value"
                @click="form.selectionStrategy = strategy.value"
                class="sel-card relative flex cursor-pointer p-4 focus:outline-none"
                :class="{ on: form.selectionStrategy === strategy.value }"
              >
                <div class="flex flex-col flex-1">
                  <div class="flex items-center gap-2 mb-2">
                    <component :is="strategy.icon" class="h-6 w-6" :style="form.selectionStrategy === strategy.value ? 'color:var(--teal)' : 'color:var(--fg-3)'" />
                    <span class="font-medium text-text">{{ strategy.label }}</span>
                  </div>
                  <p class="text-sm text-text-secondary">{{ strategy.description }}</p>
                </div>
                <CheckCircleIcon
                  v-if="form.selectionStrategy === strategy.value"
                  class="h-6 w-6 flex-shrink-0 ml-2"
                  style="color:var(--teal)"
                />
              </div>
            </div>
          </div>

          <!-- Step 3: Strategy Configuration -->
          <div v-if="currentStep === 2">
            <h3 class="text-[16px] font-bold text-text mb-4">Configure Strategy</h3>

            <!-- Manual -->
            <div v-if="form.selectionStrategy === 'manual'">
              <div class="p-6 text-center" style="background:rgba(0,205,171,.08);border:1px solid var(--line-teal);border-radius:12px">
                <HandRaisedIcon class="mx-auto h-12 w-12 mb-3" style="color:var(--teal)" />
                <p class="text-sm text-text">
                  Manual mode requires no additional configuration. You will manually select providers from the Overlay Providers page.
                </p>
              </div>
            </div>

            <!-- Lowest Latency -->
            <div v-if="form.selectionStrategy === 'lowest_latency'">
              <div class="p-6 text-center" style="background:rgba(0,205,171,.08);border:1px solid var(--line-teal);border-radius:12px">
                <BoltIcon class="mx-auto h-12 w-12 mb-3" style="color:var(--teal)" />
                <p class="text-sm text-text">
                  Lowest Latency mode automatically selects the provider with the best ping time. No additional configuration needed.
                </p>
              </div>
            </div>

            <!-- Country Preference -->
            <div v-if="form.selectionStrategy === 'country_preference'">
              <p class="text-sm text-text-secondary mb-4">
                Select your preferred countries in order of priority. The system will try to use providers from the first country, then fallback to the next.
              </p>
              <CountryMultiSelect
                v-model="form.preferredCountries"
                :available-countries="availableCountries"
              />
            </div>

            <!-- Round Robin -->
            <div v-if="form.selectionStrategy === 'round_robin'">
              <div class="p-6 text-center" style="background:rgba(0,205,171,.08);border:1px solid var(--line-teal);border-radius:12px">
                <ArrowPathIcon class="mx-auto h-12 w-12 mb-3" style="color:var(--teal)" />
                <p class="text-sm text-text">
                  Round Robin mode cycles through all available providers in sequence. No additional configuration needed.
                </p>
              </div>
            </div>

            <!-- Random -->
            <div v-if="form.selectionStrategy === 'random'">
              <div class="p-6 text-center" style="background:rgba(0,205,171,.08);border:1px solid var(--line-teal);border-radius:12px">
                <SparklesIcon class="mx-auto h-12 w-12 mb-3" style="color:var(--teal)" />
                <p class="text-sm text-text">
                  Random mode selects a provider randomly each time. No additional configuration needed.
                </p>
              </div>
            </div>
          </div>

          <!-- Step 4: Rotation Settings -->
          <div v-if="currentStep === 3">
            <h3 class="text-[16px] font-bold text-text mb-4">Auto-Rotation Settings</h3>
            <p class="text-sm text-text-secondary mb-6">
              Configure automatic provider rotation to enhance privacy and security.
            </p>
            <div class="space-y-4">
              <div>
                <label for="rotation-interval" class="fl">
                  Rotation Interval (minutes)
                </label>
                <NumberInput
                  v-model="form.rotationIntervalMinutes"
                  :min="0"
                  :step="5"
                />
                <p class="fh">
                  Set to 0 to disable automatic rotation. Recommended: 30-60 minutes for enhanced privacy.
                </p>
              </div>

              <div class="p-4" style="background:rgba(0,205,171,.08);border:1px solid var(--line-teal);border-radius:12px">
                <div class="flex">
                  <InformationCircleIcon class="h-5 w-5 flex-shrink-0" style="color:var(--teal)" />
                  <div class="ml-3">
                    <h4 class="text-sm font-semibold text-text">How rotation works</h4>
                    <p class="mt-1 text-sm text-text-secondary">
                      When rotation is enabled, the system will automatically switch to a new provider at the specified interval based on your selection strategy.
                    </p>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Step 5: Review & Confirm -->
          <div v-if="currentStep === 4">
            <h3 class="text-[16px] font-bold text-text mb-4">Review Configuration</h3>
            <p class="text-sm text-text-secondary mb-6">
              Review your multi-hop configuration before applying.
            </p>
            <dl class="space-y-4">
              <div class="p-4" style="background:var(--surface-2);border:1px solid var(--line);border-radius:12px">
                <dt class="fl">Interface</dt>
                <dd class="txt font-medium">
                  {{ getInterfaceName(form.interfaceId) }}
                </dd>
              </div>
              <div class="p-4" style="background:var(--surface-2);border:1px solid var(--line);border-radius:12px">
                <dt class="fl">Selection Strategy</dt>
                <dd class="txt font-medium">
                  {{ getStrategyLabel(form.selectionStrategy) }}
                </dd>
              </div>
              <div v-if="form.selectionStrategy === 'country_preference' && form.preferredCountries.length > 0" class="p-4" style="background:var(--surface-2);border:1px solid var(--line);border-radius:12px">
                <dt class="fl">Preferred Countries</dt>
                <dd class="mt-1 flex flex-wrap gap-2">
                  <span
                    v-for="(country, index) in form.preferredCountries"
                    :key="country"
                    class="inline-flex items-center gap-2 rounded-md px-2 py-1 text-xs font-semibold"
                    style="background:rgba(0,205,171,.12);color:var(--teal)"
                  >
                    <span class="text-sm">{{ getCountryFlag(country) }}</span>
                    {{ index + 1 }}. {{ country }}
                  </span>
                </dd>
              </div>
              <div class="p-4" style="background:var(--surface-2);border:1px solid var(--line);border-radius:12px">
                <dt class="fl">Auto-Rotation</dt>
                <dd class="txt font-medium">
                  {{ form.rotationIntervalMinutes === 0 ? 'Disabled' : `Every ${form.rotationIntervalMinutes} minutes` }}
                </dd>
              </div>
            </dl>

            <!-- Error Display -->
            <div v-if="error" class="mt-6 p-4" style="background:rgba(239,68,68,.1);border:1px solid rgba(239,68,68,.3);border-radius:12px">
              <div class="flex">
                <ExclamationCircleIcon class="h-5 w-5 flex-shrink-0" style="color:var(--danger-fg)" />
                <div class="ml-3">
                  <p class="text-sm" style="color:var(--danger-fg)">{{ error }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Navigation Buttons -->
        <div class="px-6 py-4 flex items-center justify-between" style="border-top:1px solid var(--line)">
          <button
            v-if="currentStep > 0"
            @click="previousStep"
            :disabled="saving"
            class="btn btn-ghost btn-sm"
          >
            <ChevronLeftIcon class="h-4 w-4" />
            Previous
          </button>
          <div v-else></div>

          <button
            v-if="currentStep < steps.length - 1"
            @click="nextStep"
            :disabled="!canProceed"
            class="btn btn-primary btn-sm"
          >
            Next
            <ChevronRightIcon class="h-4 w-4" />
          </button>
          <button
            v-else
            @click="completeSetup"
            :disabled="saving"
            class="btn btn-primary btn-sm"
          >
            <span v-if="saving" class="flex items-center">
              <svg class="animate-spin -ml-1 mr-2 h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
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
import NumberInput from '@/components/ui/NumberInput.vue'
import AppListbox from '@/components/ui/AppListbox.vue'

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

<style scoped>
/* Selection card (strategy picker) -- token-driven, mirrors the console card. */
.sel-card {
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--card);
  transition: border-color .2s, box-shadow .2s;
}
.sel-card:hover {
  border-color: var(--line-teal);
}
.sel-card.on {
  border-color: var(--teal);
  background: rgba(0, 205, 171, .08);
  box-shadow: 0 0 0 1px var(--teal);
}
</style>
