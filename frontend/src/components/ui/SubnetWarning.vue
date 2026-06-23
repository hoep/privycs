<template>
  <p v-if="warning" class="mt-1.5 flex items-start gap-1 text-xs text-warning-600 dark:text-warning-400">
    <svg class="mt-0.5 h-3.5 w-3.5 flex-shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
      <path d="M12 9v4M12 17h.01M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z" />
    </svg>
    <span>{{ warning }}</span>
  </p>
</template>

<script setup>
import { computed } from 'vue'
import { smallSubnetWarning } from '@/utils/subnet'

const props = defineProps({
  cidr: { type: String, default: '' }
})

const warning = computed(() => smallSubnetWarning(props.cidr))
</script>
