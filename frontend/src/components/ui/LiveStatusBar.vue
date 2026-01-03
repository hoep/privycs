<template>
  <div class="flex items-center space-x-3">
    <!-- Mass Delete Indicator (appears left of Live when active) -->
    <MassDeleteIndicator />

    <!-- Live Connection Indicator -->
    <div class="flex items-center space-x-2 text-sm text-text-secondary">
      <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
      <span>Live</span>
    </div>

    <!-- Optional Refresh Button -->
    <button
      v-if="showRefresh"
      @click="$emit('refresh')"
      class="p-1.5 rounded-md hover:bg-surface-secondary transition-colors"
      :class="{ 'animate-spin': isRefreshing }"
      :disabled="isRefreshing"
      title="Refresh"
    >
      <ArrowPathIcon class="h-4 w-4 text-text-secondary" />
    </button>
  </div>
</template>

<script setup>
import { ArrowPathIcon } from '@heroicons/vue/24/outline'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'

defineProps({
  showRefresh: {
    type: Boolean,
    default: false
  },
  isRefreshing: {
    type: Boolean,
    default: false
  }
})

defineEmits(['refresh'])
</script>
