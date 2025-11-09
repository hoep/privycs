<template>
  <div class="inline-flex relative group">
    <span v-if="countryCode && countryCode !== 'XX'" :class="sizeClass" class="inline-flex items-center justify-center">
      <img
        :src="flagUrl"
        :alt="`${countryCode} flag`"
        class="rounded shadow-sm"
        :style="flagStyle"
      />
    </span>
    <span v-else :class="sizeClass" class="inline-flex items-center justify-center text-gray-400">
      🏳️
    </span>

    <!-- Tooltip with ASN/ISP information -->
    <div
      v-if="showTooltip && (countryName || organization || asn)"
      class="absolute z-50 invisible group-hover:visible opacity-0 group-hover:opacity-100 transition-opacity duration-200 bottom-full left-1/2 transform -translate-x-1/2 mb-2 px-3 py-2 text-sm bg-gray-900 dark:bg-gray-700 text-white rounded-lg shadow-lg whitespace-nowrap pointer-events-none"
    >
      <div class="space-y-1">
        <div v-if="countryName" class="font-semibold">{{ countryName }}</div>
        <div v-if="organization" class="text-gray-300 dark:text-gray-200">{{ organization }}</div>
        <div v-if="asn" class="text-gray-400 dark:text-gray-300 text-xs">{{ asn }}</div>
      </div>
      <!-- Tooltip arrow -->
      <div class="absolute top-full left-1/2 transform -translate-x-1/2 -mt-1">
        <div class="border-4 border-transparent border-t-gray-900 dark:border-t-gray-700"></div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  countryCode: {
    type: String,
    required: true
  },
  countryName: {
    type: String,
    default: ''
  },
  asn: {
    type: String,
    default: ''
  },
  organization: {
    type: String,
    default: ''
  },
  size: {
    type: String,
    default: 'md', // 'sm', 'md', 'lg', 'xl'
    validator: (value) => ['sm', 'md', 'lg', 'xl'].includes(value)
  },
  showTooltip: {
    type: Boolean,
    default: true
  }
})

const flagUrl = computed(() => {
  if (!props.countryCode || props.countryCode === 'XX') return ''
  const code = props.countryCode.toUpperCase()
  // Use country-flag-icons CDN for reliable flag images
  return `https://purecatamphetamine.github.io/country-flag-icons/3x2/${code}.svg`
})

const sizeMap = {
  'sm': { width: '16px', height: '12px', class: 'w-4 h-3' },
  'md': { width: '20px', height: '15px', class: 'w-5 h-4' },
  'lg': { width: '24px', height: '18px', class: 'w-6 h-5' },
  'xl': { width: '32px', height: '24px', class: 'w-8 h-6' }
}

const sizeClass = computed(() => sizeMap[props.size].class)

const flagStyle = computed(() => ({
  width: sizeMap[props.size].width,
  height: sizeMap[props.size].height,
  objectFit: 'cover'
}))
</script>
