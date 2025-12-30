<template>
  <div class="card p-6">
    <div class="flex items-center justify-between mb-4">
      <div class="flex items-center gap-3">
        <div :class="[
          'p-3 rounded-lg',
          iconBgClass
        ]">
          <component :is="icon" :class="['h-6 w-6', iconColorClass]" />
        </div>
        <div>
          <p class="text-sm font-medium text-text-secondary">{{ title }}</p>
          <p v-if="subtitle" class="text-xs text-text-secondary">{{ subtitle }}</p>
        </div>
      </div>
      <slot name="actions"></slot>
    </div>

    <div class="space-y-2">
      <div class="flex items-baseline gap-2">
        <p :class="['text-3xl font-bold', valueColorClass]">{{ formattedValue }}</p>
        <p v-if="unit" class="text-sm text-text-secondary">{{ unit }}</p>
      </div>

      <div v-if="change !== undefined" class="flex items-center gap-1">
        <component
          :is="changeIcon"
          :class="['h-4 w-4', changeColorClass]"
        />
        <span :class="['text-sm font-medium', changeColorClass]">
          {{ Math.abs(change).toFixed(1) }}%
        </span>
        <span class="text-xs text-text-secondary">vs previous period</span>
      </div>

      <div v-if="metadata" class="pt-3 border-t border-border">
        <div class="flex items-center justify-between text-xs text-text-secondary">
          <span v-if="metadata.table_used">Table: {{ metadata.table_used }}</span>
          <span v-if="metadata.query_time_ms !== undefined">{{ metadata.query_time_ms }}ms</span>
        </div>
      </div>

      <slot name="footer"></slot>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { ArrowTrendingUpIcon, ArrowTrendingDownIcon } from '@heroicons/vue/24/outline'

const props = defineProps({
  title: {
    type: String,
    required: true
  },
  subtitle: {
    type: String,
    default: null
  },
  value: {
    type: [Number, String],
    required: true
  },
  unit: {
    type: String,
    default: null
  },
  format: {
    type: String,
    default: 'number', // number, bytes, percent, duration
    validator: (value) => ['number', 'bytes', 'percent', 'duration', 'custom'].includes(value)
  },
  icon: {
    type: Object,
    required: true
  },
  color: {
    type: String,
    default: 'blue', // blue, green, cyan, purple, amber, orange
    validator: (value) => ['blue', 'green', 'cyan', 'purple', 'amber', 'orange', 'red'].includes(value)
  },
  change: {
    type: Number,
    default: undefined
  },
  metadata: {
    type: Object,
    default: null
  }
})

const colorClasses = {
  blue: {
    bg: 'bg-primary-100 dark:bg-primary-900/30',
    icon: 'text-primary-600 dark:text-primary-400',
    value: 'text-text'
  },
  green: {
    bg: 'bg-primary-100 dark:bg-primary-900/30',
    icon: 'text-primary-600 dark:text-primary-400',
    value: 'text-text'
  },
  cyan: {
    bg: 'bg-primary-100 dark:bg-primary-900/30',
    icon: 'text-primary-600 dark:text-primary-400',
    value: 'text-text'
  },
  purple: {
    bg: 'bg-primary-100 dark:bg-primary-900/30',
    icon: 'text-primary-600 dark:text-primary-400',
    value: 'text-text'
  },
  amber: {
    bg: 'bg-primary-100 dark:bg-primary-900/30',
    icon: 'text-primary-600 dark:text-primary-400',
    value: 'text-text'
  },
  orange: {
    bg: 'bg-primary-100 dark:bg-primary-900/30',
    icon: 'text-primary-600 dark:text-primary-400',
    value: 'text-text'
  },
  red: {
    bg: 'bg-primary-100 dark:bg-primary-900/30',
    icon: 'text-primary-600 dark:text-primary-400',
    value: 'text-text'
  }
}

const iconBgClass = computed(() => colorClasses[props.color]?.bg || colorClasses.blue.bg)
const iconColorClass = computed(() => colorClasses[props.color]?.icon || colorClasses.blue.icon)
const valueColorClass = computed(() => colorClasses[props.color]?.value || colorClasses.blue.value)

const changeIcon = computed(() => {
  if (props.change === undefined) return null
  return props.change >= 0 ? ArrowTrendingUpIcon : ArrowTrendingDownIcon
})

const changeColorClass = computed(() => {
  if (props.change === undefined) return ''
  return props.change >= 0
    ? 'text-primary-600 dark:text-primary-400'
    : 'text-primary-600 dark:text-primary-400'
})

const formattedValue = computed(() => {
  if (typeof props.value === 'string') return props.value

  const num = Number(props.value)
  if (isNaN(num)) return props.value

  switch (props.format) {
    case 'bytes':
      return formatBytes(num)
    case 'percent':
      return num.toFixed(2) + '%'
    case 'duration':
      return formatDuration(num)
    case 'number':
      return formatNumber(num)
    case 'custom':
      return props.value
    default:
      return num.toLocaleString()
  }
})

function formatBytes(bytes) {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return (bytes / Math.pow(k, i)).toFixed(2) + ' ' + sizes[i]
}

function formatDuration(ms) {
  if (ms < 1000) return ms.toFixed(1) + 'ms'
  if (ms < 60000) return (ms / 1000).toFixed(1) + 's'
  if (ms < 3600000) return (ms / 60000).toFixed(1) + 'm'
  return (ms / 3600000).toFixed(1) + 'h'
}

function formatNumber(num) {
  if (num >= 1e9) return (num / 1e9).toFixed(2) + 'B'
  if (num >= 1e6) return (num / 1e6).toFixed(2) + 'M'
  if (num >= 1e3) return (num / 1e3).toFixed(2) + 'K'
  return num.toFixed(2)
}
</script>
