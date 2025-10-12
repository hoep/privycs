<template>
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
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  countryCode: {
    type: String,
    required: true
  },
  size: {
    type: String,
    default: 'md', // 'sm', 'md', 'lg', 'xl'
    validator: (value) => ['sm', 'md', 'lg', 'xl'].includes(value)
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
