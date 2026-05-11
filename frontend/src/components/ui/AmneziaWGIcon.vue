<template>
  <img
    :src="amneziaLogo"
    :alt="alt"
    class="inline-block"
    :class="sizeClass"
  />
</template>

<script setup>
import amneziaLogo from '@/assets/logos/amneziawg.svg'

const props = defineProps({
  alt: {
    type: String,
    default: 'AmneziaWG',
  },
  // Tailwind size class (override default h-4 w-4).
  sizeClass: {
    type: String,
    default: 'h-4 w-4',
  },
})
</script>
