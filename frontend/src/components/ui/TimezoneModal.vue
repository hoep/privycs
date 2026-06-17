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
        <div class="fixed inset-0 bg-black/70 transition-opacity" />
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
            <DialogPanel class="set-scope tz-panel relative transform text-left transition-all sm:my-8 sm:w-full sm:max-w-lg">
              <div class="tz-head">
                <div class="tz-icon">
                  <GlobeAltIcon aria-hidden="true" />
                </div>
                <div class="tz-head-text">
                  <span class="kick">[ TIMEZONE ]</span>
                  <DialogTitle as="h3" class="ttl tz-title">
                    Select Timezone
                  </DialogTitle>
                  <p class="txt tz-sub">
                    Choose your geographic region and timezone for accurate time display.
                  </p>
                </div>
              </div>

              <div class="tz-body">
                <!-- Geographic Area Selection -->
                <div class="tz-field">
                  <label class="fl">
                    Geographic Region
                  </label>
                  <ThemedSelect
                    v-model="selectedArea"
                    :options="geographicAreaOptions"
                    placeholder="Select a region..."
                    @change="onAreaChange"
                  />
                </div>

                <!-- Timezone Selection -->
                <div v-if="selectedArea && availableTimezones.length > 0" class="tz-field">
                  <label class="fl">
                    Timezone
                  </label>
                  <ThemedSelect
                    v-model="selectedTimezone"
                    :options="timezoneSelectOptions"
                    placeholder="Select a timezone..."
                  />
                </div>

                <!-- Current Selection Display -->
                <div v-if="selectedTimezone" class="prow tz-selected">
                  <div class="pi">
                    <GlobeAltIcon aria-hidden="true" />
                  </div>
                  <div class="pm">
                    <b class="ttl">{{ selectedTimezone }}</b>
                    <span class="txt-xs tz-selected-meta">Current time: <span class="mono">{{ currentTimeInTimezone }}</span></span>
                  </div>
                </div>
              </div>

              <div class="tz-foot">
                <button
                  type="button"
                  @click="closeModal"
                  class="btn btn-ghost btn-sm"
                >
                  Cancel
                </button>
                <button
                  type="button"
                  :disabled="!selectedTimezone"
                  @click="confirmSelection"
                  class="btn btn-primary btn-sm"
                >
                  Confirm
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
import ThemedSelect from '@/components/ui/ThemedSelect.vue'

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

// Methods (defined early for computed use)
const formatAreaName = (area: string) => {
  return area.replace(/_/g, ' ')
}

// Computed options for ThemedSelect
const geographicAreaOptions = computed(() => {
  return geographicAreas.map(area => ({
    value: area,
    label: formatAreaName(area)
  }))
})

const timezoneSelectOptions = computed(() => {
  if (!selectedArea.value || !timezoneData[selectedArea.value]) {
    return []
  }
  return timezoneData[selectedArea.value]
})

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

<style scoped>
.tz-panel {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 22px;
}

.tz-head {
  display: flex;
  align-items: flex-start;
  gap: 14px;
}

.tz-icon {
  width: 42px;
  height: 42px;
  border-radius: 12px;
  background: rgba(0, 205, 171, .1);
  color: var(--teal);
  display: flex;
  align-items: center;
  justify-content: center;
  flex: none;
}

.tz-icon :deep(svg) {
  width: 22px;
  height: 22px;
}

.tz-head-text {
  min-width: 0;
}

.tz-title {
  margin: 6px 0 0;
}

.tz-sub {
  margin: 6px 0 0;
}

.tz-body {
  margin-top: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.tz-selected {
  padding: 14px;
  border: 1px solid var(--line-teal);
  border-radius: 12px;
  background: rgba(0, 205, 171, .06);
}

.tz-selected .pi {
  color: var(--teal);
  background: rgba(0, 205, 171, .12);
}

.tz-selected .pi :deep(svg) {
  width: 20px;
  height: 20px;
}

.tz-selected .ttl {
  display: block;
  color: var(--teal);
}

.tz-selected-meta {
  display: block;
  margin-top: 3px;
  color: var(--fg-3);
}

.tz-foot {
  margin-top: 22px;
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
