<template>
  <div v-if="metadata" class="inline-flex items-center gap-2">
    <!-- Badge -->
    <span
      :class="[
        'inline-flex items-center gap-1.5 px-2.5 py-1 text-xs font-medium rounded-md',
        badgeColorClasses
      ]"
    >
      <component :is="iconComponent" class="h-3.5 w-3.5" />
      <span>{{ label }}</span>
    </span>

    <!-- Info Tooltip -->
    <div class="relative group">
      <InformationCircleIcon
        class="h-4 w-4 text-gray-400 dark:text-gray-500 cursor-help"
      />
      <div
        class="absolute left-0 top-6 z-50 w-64 p-3 bg-gray-900 dark:bg-gray-800 text-white text-xs rounded-lg shadow-lg opacity-0 invisible group-hover:opacity-100 group-hover:visible transition-all duration-200"
      >
        <div class="space-y-1.5">
          <div class="flex items-center justify-between">
            <span class="font-medium">Table:</span>
            <span class="font-mono text-gray-300">{{ metadata.table_name }}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="font-medium">Granularity:</span>
            <span class="text-gray-300">{{ metadata.granularity }}</span>
          </div>
          <div v-if="metadata.reason" class="pt-1.5 border-t border-gray-700">
            <p class="text-gray-400 italic">{{ metadata.reason }}</p>
          </div>
        </div>
        <!-- Arrow -->
        <div class="absolute -top-1 left-4 w-2 h-2 bg-gray-900 dark:bg-gray-800 transform rotate-45"></div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import {
  InformationCircleIcon,
  CircleStackIcon,
  ClockIcon,
  ChartBarIcon,
  CalendarIcon
} from '@heroicons/vue/24/outline'

const props = defineProps({
  metadata: {
    type: Object,
    required: false,
    default: null
  }
})

// Determine badge color and icon based on table type
const badgeConfig = computed(() => {
  if (!props.metadata) return null

  const type = props.metadata.table_type

  const configs = {
    raw: {
      label: 'Raw Data',
      color: 'blue',
      icon: CircleStackIcon,
      bgClass: 'bg-blue-100 dark:bg-blue-900/30 text-blue-700 dark:text-blue-400 border border-blue-200 dark:border-blue-800'
    },
    '1min': {
      label: '1min Aggregation',
      color: 'green',
      icon: ClockIcon,
      bgClass: 'bg-green-100 dark:bg-green-900/30 text-green-700 dark:text-green-400 border border-green-200 dark:border-green-800'
    },
    '5min': {
      label: '5min Aggregation',
      color: 'yellow',
      icon: ChartBarIcon,
      bgClass: 'bg-yellow-100 dark:bg-yellow-900/30 text-yellow-700 dark:text-yellow-400 border border-yellow-200 dark:border-yellow-800'
    },
    hourly: {
      label: 'Hourly Aggregation',
      color: 'orange',
      icon: CalendarIcon,
      bgClass: 'bg-orange-100 dark:bg-orange-900/30 text-orange-700 dark:text-orange-400 border border-orange-200 dark:border-orange-800'
    }
  }

  return configs[type] || configs.raw
})

const label = computed(() => badgeConfig.value?.label || 'Unknown')
const badgeColorClasses = computed(() => badgeConfig.value?.bgClass || '')
const iconComponent = computed(() => badgeConfig.value?.icon || CircleStackIcon)
</script>
