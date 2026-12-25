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
        <div class="fixed inset-0 bg-overlay transition-opacity" />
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
            <DialogPanel class="dlg dlg--sm">
              <div class="dlg-head">
                <span class="gi">
                  <GlobeAltIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> TIMEZONE <span class="br">]</span></span>
                  <DialogTitle as="h3">Select Timezone</DialogTitle>
                  <p class="sub">Choose your geographic region and timezone for accurate time display.</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="closeModal">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <div class="dlg-body">
                <!-- Geographic Area Selection -->
                <div>
                  <label class="flabel">Geographic Region</label>
                  <ThemedSelect
                    v-model="selectedArea"
                    :options="geographicAreaOptions"
                    placeholder="Select a region..."
                    @change="onAreaChange"
                  />
                </div>

                <!-- Timezone Selection -->
                <div v-if="selectedArea && availableTimezones.length > 0" style="margin-top:18px">
                  <label class="flabel">Timezone</label>
                  <ThemedSelect
                    v-model="selectedTimezone"
                    :options="timezoneSelectOptions"
                    placeholder="Select a timezone..."
                  />
                </div>

                <!-- Current Selection Display -->
                <div
                  v-if="selectedTimezone"
                  class="flex items-center gap-3 rounded-xl px-4 py-3"
                  style="margin-top:18px;background:rgba(0,205,171,.06);border:1px solid var(--line-teal)"
                >
                  <div
                    class="flex-none rounded-lg flex items-center justify-center"
                    style="width:38px;height:38px;background:rgba(0,205,171,.12);color:var(--teal)"
                  >
                    <GlobeAltIcon class="h-5 w-5" aria-hidden="true" />
                  </div>
                  <div class="flex-1 min-w-0">
                    <b class="block" style="font-size:14.5px;font-weight:600;color:var(--teal)">{{ selectedTimezone }}</b>
                    <span class="fhint">Current time: <span style="font-family:var(--mono)">{{ currentTimeInTimezone }}</span></span>
                  </div>
                </div>
              </div>

              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button type="button" class="btn btn-ghost" @click="closeModal">
                    Cancel
                  </button>
                  <button
                    type="button"
                    class="btn btn-primary"
                    :disabled="!selectedTimezone"
                    :class="!selectedTimezone ? 'btn-disabled' : ''"
                    @click="confirmSelection"
                  >
                    Confirm
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, computed, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { GlobeAltIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import ThemedSelect from '@/components/ui/ThemedSelect.vue'

// Props
interface Props {
  isOpen: boolean
  currentTimezone?: string
}

const props = withDefaults(defineProps<Props>(), {
  currentTimezone: 'Europe/Vienna'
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
    { value: 'Africa/Abidjan', label: tr('Abidjan') },
    { value: 'Africa/Accra', label: tr('Accra') },
    { value: 'Africa/Addis_Ababa', label: tr('Addis Ababa') },
    { value: 'Africa/Algiers', label: tr('Algiers') },
    { value: 'Africa/Cairo', label: tr('Cairo') },
    { value: 'Africa/Casablanca', label: tr('Casablanca') },
    { value: 'Africa/Johannesburg', label: tr('Johannesburg') },
    { value: 'Africa/Lagos', label: tr('Lagos') },
    { value: 'Africa/Nairobi', label: tr('Nairobi') },
    { value: 'Africa/Tunis', label: tr('Tunis') }
  ],
  America: [
    { value: 'America/New_York', label: tr('New York (Eastern)') },
    { value: 'America/Chicago', label: tr('Chicago (Central)') },
    { value: 'America/Denver', label: tr('Denver (Mountain)') },
    { value: 'America/Los_Angeles', label: tr('Los Angeles (Pacific)') },
    { value: 'America/Anchorage', label: tr('Anchorage (Alaska)') },
    { value: 'America/Toronto', label: tr('Toronto') },
    { value: 'America/Vancouver', label: tr('Vancouver') },
    { value: 'America/Mexico_City', label: tr('Mexico City') },
    { value: 'America/Sao_Paulo', label: tr('São Paulo') },
    { value: 'America/Buenos_Aires', label: tr('Buenos Aires') },
    { value: 'America/Lima', label: tr('Lima') },
    { value: 'America/Bogota', label: tr('Bogotá') }
  ],
  Asia: [
    { value: 'Asia/Tokyo', label: tr('Tokyo') },
    { value: 'Asia/Seoul', label: tr('Seoul') },
    { value: 'Asia/Shanghai', label: tr('Shanghai') },
    { value: 'Asia/Hong_Kong', label: tr('Hong Kong') },
    { value: 'Asia/Singapore', label: tr('Singapore') },
    { value: 'Asia/Bangkok', label: tr('Bangkok') },
    { value: 'Asia/Jakarta', label: tr('Jakarta') },
    { value: 'Asia/Manila', label: tr('Manila') },
    { value: 'Asia/Kolkata', label: tr('Kolkata (India)') },
    { value: 'Asia/Dubai', label: tr('Dubai') },
    { value: 'Asia/Riyadh', label: tr('Riyadh') },
    { value: 'Asia/Tehran', label: tr('Tehran') },
    { value: 'Asia/Istanbul', label: tr('Istanbul') }
  ],
  Australia: [
    { value: 'Australia/Sydney', label: tr('Sydney (Eastern)') },
    { value: 'Australia/Melbourne', label: tr('Melbourne (Eastern)') },
    { value: 'Australia/Brisbane', label: tr('Brisbane (Eastern)') },
    { value: 'Australia/Adelaide', label: tr('Adelaide (Central)') },
    { value: 'Australia/Perth', label: tr('Perth (Western)') },
    { value: 'Australia/Darwin', label: tr('Darwin (Central)') }
  ],
  Europe: [
    { value: 'Europe/London', label: tr('London (GMT/BST)') },
    { value: 'Europe/Dublin', label: tr('Dublin') },
    { value: 'Europe/Paris', label: tr('Paris (CET/CEST)') },
    { value: 'Europe/Berlin', label: tr('Berlin (CET/CEST)') },
    { value: 'Europe/Amsterdam', label: tr('Amsterdam') },
    { value: 'Europe/Brussels', label: tr('Brussels') },
    { value: 'Europe/Zurich', label: tr('Zurich') },
    { value: 'Europe/Vienna', label: tr('Vienna') },
    { value: 'Europe/Rome', label: tr('Rome') },
    { value: 'Europe/Madrid', label: tr('Madrid') },
    { value: 'Europe/Stockholm', label: tr('Stockholm') },
    { value: 'Europe/Helsinki', label: tr('Helsinki') },
    { value: 'Europe/Warsaw', label: tr('Warsaw') },
    { value: 'Europe/Prague', label: tr('Prague') },
    { value: 'Europe/Budapest', label: tr('Budapest') },
    { value: 'Europe/Athens', label: tr('Athens') },
    { value: 'Europe/Istanbul', label: tr('Istanbul') },
    { value: 'Europe/Moscow', label: tr('Moscow') }
  ],
  Pacific: [
    { value: 'Pacific/Honolulu', label: tr('Honolulu') },
    { value: 'Pacific/Auckland', label: tr('Auckland') },
    { value: 'Pacific/Fiji', label: tr('Fiji') },
    { value: 'Pacific/Guam', label: tr('Guam') }
  ],
  UTC: [
    { value: 'UTC', label: tr('Coordinated Universal Time (UTC)') }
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
    return tr('Invalid timezone')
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
