<template>
  <!-- WireGuard: distinctive "W" in circle -->
  <svg v-if="protocol === 'wireguard'" :class="sizeClass" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
    <circle cx="12" cy="12" r="11" :stroke="color || 'currentColor'" stroke-width="1.5" fill="none" />
    <path d="M5.5 9L8.5 16L12 11L15.5 16L18.5 9" :stroke="color || 'currentColor'" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" fill="none" />
  </svg>

  <!-- OpenVPN: key in shield -->
  <svg v-else-if="protocol === 'openvpn'" :class="sizeClass" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
    <path d="M12 2L3 7v6c0 5.25 3.75 10.15 9 11.25C17.25 23.15 21 18.25 21 13V7l-9-5z" :stroke="color || 'currentColor'" stroke-width="1.5" fill="none" />
    <circle cx="12" cy="10" r="2.5" :stroke="color || 'currentColor'" stroke-width="1.5" fill="none" />
    <path d="M12 12.5V17" :stroke="color || 'currentColor'" stroke-width="1.5" stroke-linecap="round" />
    <path d="M10.5 15h3" :stroke="color || 'currentColor'" stroke-width="1.5" stroke-linecap="round" />
  </svg>

  <!-- IPSec: lock in shield -->
  <svg v-else-if="protocol === 'ipsec'" :class="sizeClass" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
    <path d="M12 2L3 7v6c0 5.25 3.75 10.15 9 11.25C17.25 23.15 21 18.25 21 13V7l-9-5z" :stroke="color || 'currentColor'" stroke-width="1.5" fill="none" />
    <rect x="9" y="11" width="6" height="5" rx="1" :stroke="color || 'currentColor'" stroke-width="1.5" fill="none" />
    <path d="M10 11V9a2 2 0 014 0v2" :stroke="color || 'currentColor'" stroke-width="1.5" stroke-linecap="round" fill="none" />
  </svg>

  <!-- Default: globe outline -->
  <svg v-else :class="sizeClass" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
    <circle cx="12" cy="12" r="10" :stroke="color || 'currentColor'" stroke-width="1.5" fill="none" />
    <path d="M2 12h20M12 2c2.5 2.5 4 5.5 4 10s-1.5 7.5-4 10c-2.5-2.5-4-5.5-4-10s1.5-7.5 4-10z" :stroke="color || 'currentColor'" stroke-width="1.5" fill="none" />
  </svg>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  protocol: { type: String, default: 'default' },
  size: { type: String, default: 'md' },
  color: { type: String, default: null }
})

const sizeClass = computed(() => {
  switch (props.size) {
    case 'xs': return 'w-3.5 h-3.5'
    case 'sm': return 'w-4 h-4'
    case 'md': return 'w-5 h-5'
    case 'lg': return 'w-6 h-6'
    default: return 'w-5 h-5'
  }
})
</script>
