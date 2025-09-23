<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog class="relative z-50" @close="closeModal">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-surface-secondary/75 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6 border border-border">
              <div>
                <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/20">
                  <GlobeAltIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:mt-5">
                  <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">
                    Select Timezone
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-text-secondary">
                      Choose your geographic region and timezone for accurate time display.
                    </p>
                  </div>
                </div>
              </div>

              <!-- Geographic Area Selection -->
              <div class="mt-5 space-y-4">
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Geographic Region
                  </label>
                  <select
                    v-model="selectedArea"
                    @change="onAreaChange"
                    class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                  >
                    <option value="">Select a region...</option>
                    <option
                      v-for="area in geographicAreas"
                      :key="area"
                      :value="area"
                    >
                      {{ formatAreaName(area) }}
                    </option>
                  </select>
                </div>

                <!-- Timezone Selection -->
                <div v-if="selectedArea && availableTimezones.length > 0">
                  <label class="block text-sm font-medium text-text mb-2">
                    Timezone
                  </label>
                  <select
                    v-model="selectedTimezone"
                    class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                  >
                    <option value="">Select a timezone...</option>
                    <option
                      v-for="timezone in availableTimezones"
                      :key="timezone.value"
                      :value="timezone.value"
                    >
                      {{ timezone.label }}
                    </option>
                  </select>
                </div>

                <!-- Current Selection Display -->
                <div v-if="selectedTimezone" class="mt-4 p-3 bg-primary-50 dark:bg-primary-900/20 rounded-md border border-primary-200 dark:border-primary-800">
                  <div class="text-sm">
                    <span class="font-medium text-primary-800 dark:text-primary-200">Selected:</span>
                    <span class="text-primary-700 dark:text-primary-300 ml-1">{{ selectedTimezone }}</span>
                  </div>
                  <div class="text-xs text-primary-600 dark:text-primary-400 mt-1">
                    Current time: {{ currentTimeInTimezone }}
                  </div>
                </div>
              </div>

              <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
                <button
                  type="button"
                  :disabled="!selectedTimezone"
                  @click="confirmSelection"
                  :class="[
                    'inline-flex w-full justify-center rounded-md px-3 py-2 text-sm font-semibold shadow-sm transition-colors sm:col-start-2',
                    selectedTimezone
                      ? 'bg-primary-600 hover:bg-primary-500 text-white focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600'
                      : 'bg-surface-secondary text-text-tertiary cursor-not-allowed'
                  ]"
                >
                  Confirm
                </button>
                <button
                  type="button"
                  @click="closeModal"
                  class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary sm:col-start-1 sm:mt-0"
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

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { GlobeAltIcon } from '@heroicons/vue/24/outline'

// Props
interface Props {
  isOpen: boolean
  currentTimezone?: string
}

const props = withDefaults(defineProps<Props>(), {
  currentTimezone: 'UTC'
})

// Emits
const emit = defineEmits<{
  close: []
  select: [timezone: string]
}>()

// State
const selectedArea = ref('')
const selectedTimezone = ref(props.currentTimezone)

// Geographic areas (similar to Debian dpkg-reconfigure tzdata)
const geographicAreas = [
  'Africa',
  'America',
  'Antarctica', 
  'Asia',
  'Atlantic',
  'Australia',
  'Europe',
  'Indian',
  'Pacific',
  'UTC'
]

// Timezone data (comprehensive list)
const timezoneData = {
  Africa: [
    { value: 'Africa/Abidjan', label: 'Abidjan' },
    { value: 'Africa/Accra', label: 'Accra' },
    { value: 'Africa/Addis_Ababa', label: 'Addis Ababa' },
    { value: 'Africa/Algiers', label: 'Algiers' },
    { value: 'Africa/Cairo', label: 'Cairo' },
    { value: 'Africa/Casablanca', label: 'Casablanca' },
    { value: 'Africa/Johannesburg', label: 'Johannesburg' },
    { value: 'Africa/Lagos', label: 'Lagos' },
    { value: 'Africa/Nairobi', label: 'Nairobi' },
    { value: 'Africa/Tunis', label: 'Tunis' }
  ],
  America: [
    { value: 'America/New_York', label: 'New York (Eastern)' },
    { value: 'America/Chicago', label: 'Chicago (Central)' },
    { value: 'America/Denver', label: 'Denver (Mountain)' },
    { value: 'America/Los_Angeles', label: 'Los Angeles (Pacific)' },
    { value: 'America/Anchorage', label: 'Anchorage (Alaska)' },
    { value: 'America/Honolulu', label: 'Honolulu (Hawaii)' },
    { value: 'America/Toronto', label: 'Toronto' },
    { value: 'America/Vancouver', label: 'Vancouver' },
    { value: 'America/Mexico_City', label: 'Mexico City' },
    { value: 'America/Sao_Paulo', label: 'São Paulo' },
    { value: 'America/Buenos_Aires', label: 'Buenos Aires' },
    { value: 'America/Lima', label: 'Lima' },
    { value: 'America/Bogota', label: 'Bogotá' }
  ],
  Asia: [
    { value: 'Asia/Tokyo', label: 'Tokyo' },
    { value: 'Asia/Seoul', label: 'Seoul' },
    { value: 'Asia/Shanghai', label: 'Shanghai' },
    { value: 'Asia/Hong_Kong', label: 'Hong Kong' },
    { value: 'Asia/Singapore', label: 'Singapore' },
    { value: 'Asia/Bangkok', label: 'Bangkok' },
    { value: 'Asia/Jakarta', label: 'Jakarta' },
    { value: 'Asia/Manila', label: 'Manila' },
    { value: 'Asia/Kolkata', label: 'Kolkata (India)' },
    { value: 'Asia/Dubai', label: 'Dubai' },
    { value: 'Asia/Riyadh', label: 'Riyadh' },
    { value: 'Asia/Tehran', label: 'Tehran' },
    { value: 'Asia/Istanbul', label: 'Istanbul' }
  ],
  Australia: [
    { value: 'Australia/Sydney', label: 'Sydney (Eastern)' },
    { value: 'Australia/Melbourne', label: 'Melbourne (Eastern)' },
    { value: 'Australia/Brisbane', label: 'Brisbane (Eastern)' },
    { value: 'Australia/Adelaide', label: 'Adelaide (Central)' },
    { value: 'Australia/Perth', label: 'Perth (Western)' },
    { value: 'Australia/Darwin', label: 'Darwin (Central)' }
  ],
  Europe: [
    { value: 'Europe/London', label: 'London (GMT/BST)' },
    { value: 'Europe/Dublin', label: 'Dublin' },
    { value: 'Europe/Paris', label: 'Paris (CET/CEST)' },
    { value: 'Europe/Berlin', label: 'Berlin (CET/CEST)' },
    { value: 'Europe/Amsterdam', label: 'Amsterdam' },
    { value: 'Europe/Brussels', label: 'Brussels' },
    { value: 'Europe/Zurich', label: 'Zurich' },
    { value: 'Europe/Vienna', label: 'Vienna' },
    { value: 'Europe/Rome', label: 'Rome' },
    { value: 'Europe/Madrid', label: 'Madrid' },
    { value: 'Europe/Stockholm', label: 'Stockholm' },
    { value: 'Europe/Helsinki', label: 'Helsinki' },
    { value: 'Europe/Warsaw', label: 'Warsaw' },
    { value: 'Europe/Prague', label: 'Prague' },
    { value: 'Europe/Budapest', label: 'Budapest' },
    { value: 'Europe/Athens', label: 'Athens' },
    { value: 'Europe/Istanbul', label: 'Istanbul' },
    { value: 'Europe/Moscow', label: 'Moscow' }
  ],
  Pacific: [
    { value: 'Pacific/Honolulu', label: 'Honolulu' },
    { value: 'Pacific/Auckland', label: 'Auckland' },
    { value: 'Pacific/Fiji', label: 'Fiji' },
    { value: 'Pacific/Guam', label: 'Guam' }
  ],
  UTC: [
    { value: 'UTC', label: 'Coordinated Universal Time (UTC)' }
  ]
}

// Computed
const availableTimezones = computed(() => {
  if (!selectedArea.value || !timezoneData[selectedArea.value]) {
    return []
  }
  return timezoneData[selectedArea.value]
})

const currentTimeInTimezone = computed(() => {
  if (!selectedTimezone.value) return ''
  
  try {
    const now = new Date()
    const formatter = new Intl.DateTimeFormat('en-US', {
      timeZone: selectedTimezone.value,
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      hour12: false
    })
    return formatter.format(now)
  } catch (error) {
    return 'Invalid timezone'
  }
})

// Methods
const formatAreaName = (area: string) => {
  return area.replace(/_/g, ' ')
}

const onAreaChange = () => {
  selectedTimezone.value = ''
}

const closeModal = () => {
  emit('close')
}

const confirmSelection = () => {
  if (selectedTimezone.value) {
    emit('select', selectedTimezone.value)
    closeModal()
  }
}

// Watch for prop changes
watch(
  () => props.currentTimezone,
  (newTimezone) => {
    selectedTimezone.value = newTimezone
    
    // Auto-select area based on timezone
    if (newTimezone) {
      for (const [area, timezones] of Object.entries(timezoneData)) {
        if (timezones.some(tz => tz.value === newTimezone)) {
          selectedArea.value = area
          break
        }
      }
    }
  },
  { immediate: true }
)

// Watch for modal open/close to reset state
watch(
  () => props.isOpen,
  (isOpen) => {
    if (isOpen) {
      selectedTimezone.value = props.currentTimezone
      
      // Auto-select area based on current timezone
      if (props.currentTimezone) {
        for (const [area, timezones] of Object.entries(timezoneData)) {
          if (timezones.some(tz => tz.value === props.currentTimezone)) {
            selectedArea.value = area
            break
          }
        }
      }
    }
  }
)
</script>