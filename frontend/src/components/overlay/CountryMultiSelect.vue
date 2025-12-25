<template>
  <div class="space-y-4">
    <!-- Available Countries -->
    <div>
      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
        Available Countries
      </label>
      <div class="flex flex-wrap gap-2">
        <button
          v-for="country in availableOptions"
          :key="country"
          @click="addCountry(country)"
          class="inline-flex items-center gap-2 rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-medium text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 transition-colors"
        >
          <span class="text-lg">{{ getCountryFlag(country) }}</span>
          <span>{{ country }}</span>
          <PlusIcon class="h-4 w-4" />
        </button>
      </div>
    </div>

    <!-- Selected Countries (with drag to reorder) -->
    <div v-if="selectedCountries.length > 0">
      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
        Selected Countries (drag to reorder)
      </label>
      <div class="space-y-2">
        <div
          v-for="(country, index) in selectedCountries"
          :key="country"
          :draggable="true"
          @dragstart="handleDragStart(index)"
          @dragover.prevent
          @drop="handleDrop(index)"
          class="flex items-center justify-between rounded-lg bg-primary-50 dark:bg-primary-900/20 px-4 py-3 cursor-move hover:bg-primary-100 dark:hover:bg-primary-900/30 transition-colors border-2 border-transparent hover:border-primary-200 dark:hover:border-primary-800"
        >
          <div class="flex items-center gap-3">
            <div class="flex items-center gap-2">
              <Bars3Icon class="h-5 w-5 text-gray-400" />
              <span class="inline-flex items-center justify-center w-6 h-6 rounded-full bg-primary-600 text-white text-xs font-bold">
                {{ index + 1 }}
              </span>
            </div>
            <span class="text-2xl">{{ getCountryFlag(country) }}</span>
            <span class="font-medium text-gray-900 dark:text-white">{{ country }}</span>
          </div>
          <button
            @click="removeCountry(index)"
            class="inline-flex items-center rounded-md bg-error-600 px-2 py-1 text-xs font-semibold text-white hover:bg-error-500 transition-colors"
          >
            <XMarkIcon class="h-4 w-4" />
          </button>
        </div>
      </div>

      <!-- Reorder Help Text -->
      <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
        Countries are tried in order from top to bottom. Drag and drop to reorder.
      </p>
    </div>

    <!-- Empty State -->
    <div v-else class="rounded-lg border-2 border-dashed border-gray-300 dark:border-gray-600 p-6 text-center">
      <GlobeAltIcon class="mx-auto h-8 w-8 text-gray-400" />
      <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
        No countries selected. Click a country above to add it to your preference list.
      </p>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import {
  PlusIcon,
  XMarkIcon,
  Bars3Icon,
  GlobeAltIcon
} from '@heroicons/vue/24/outline'

const props = defineProps({
  modelValue: {
    type: Array,
    default: () => []
  },
  availableCountries: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['update:modelValue'])

const selectedCountries = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
})

const availableOptions = computed(() => {
  return props.availableCountries.filter(country => !selectedCountries.value.includes(country))
})

const draggedIndex = ref(null)

const addCountry = (country) => {
  if (!selectedCountries.value.includes(country)) {
    selectedCountries.value = [...selectedCountries.value, country]
  }
}

const removeCountry = (index) => {
  const newSelected = [...selectedCountries.value]
  newSelected.splice(index, 1)
  selectedCountries.value = newSelected
}

const handleDragStart = (index) => {
  draggedIndex.value = index
}

const handleDrop = (dropIndex) => {
  if (draggedIndex.value === null) return

  const newSelected = [...selectedCountries.value]
  const draggedItem = newSelected[draggedIndex.value]
  newSelected.splice(draggedIndex.value, 1)
  newSelected.splice(dropIndex, 0, draggedItem)
  selectedCountries.value = newSelected
  draggedIndex.value = null
}

const getCountryFlag = (countryCode) => {
  if (!countryCode || countryCode.length !== 2) return '🌐'
  const codePoints = countryCode
    .toUpperCase()
    .split('')
    .map(char => 127397 + char.charCodeAt(0))
  return String.fromCodePoint(...codePoints)
}
</script>
