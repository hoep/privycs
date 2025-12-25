<template>
  <div class="bg-white dark:bg-gray-800 rounded-lg shadow p-4 hover:shadow-md transition-shadow">
    <!-- Category Header -->
    <div class="flex items-center justify-between mb-3">
      <div class="flex-1 min-w-0">
        <h3 class="text-sm font-medium text-gray-900 dark:text-white truncate">
          {{ category.category_name }}
        </h3>
        <p class="text-xs text-gray-500 dark:text-gray-400 truncate mt-0.5">
          {{ category.domain }}
        </p>
      </div>
      <div class="ml-3 flex-shrink-0">
        <span
          class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
          :style="{
            backgroundColor: category.color + '20',
            color: category.color
          }"
        >
          {{ category.count }}
        </span>
      </div>
    </div>

    <!-- Mini Bar Chart -->
    <div class="space-y-1.5">
      <div class="flex items-center gap-2">
        <div class="flex-1 bg-gray-200 dark:bg-gray-700 rounded-full h-2 overflow-hidden">
          <div
            class="h-full rounded-full transition-all duration-500"
            :style="{
              width: barWidth + '%',
              backgroundColor: category.color
            }"
          ></div>
        </div>
        <span class="text-xs font-medium text-gray-600 dark:text-gray-400 w-12 text-right">
          {{ barWidth }}%
        </span>
      </div>
    </div>

    <!-- Severity Badge -->
    <div class="mt-3 flex items-center justify-between">
      <span class="text-xs text-gray-500 dark:text-gray-400">
        {{ category.category_id }}
      </span>
      <span
        class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium"
        :class="severityClass"
      >
        {{ category.severity }}
      </span>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  category: {
    type: Object,
    required: true
  },
  maxCount: {
    type: Number,
    default: 0
  }
})

// Calculate bar width as percentage of max count
const barWidth = computed(() => {
  if (!props.maxCount || props.maxCount === 0) return 100
  return Math.round((props.category.count / props.maxCount) * 100)
})

// Severity badge styling
const severityClass = computed(() => {
  switch (props.category.severity?.toLowerCase()) {
    case 'critical':
      return 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400'
    case 'high':
      return 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400'
    case 'medium':
      return 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400'
    case 'low':
      return 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400'
    default:
      return 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-400'
  }
})
</script>
