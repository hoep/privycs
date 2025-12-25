<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 overflow-hidden">
    <div class="p-6 h-[150px] flex flex-col justify-between">
      <div class="flex items-center justify-between">
        <div class="flex items-center space-x-3">
          <div :class="iconBgClass" class="p-2 rounded-lg">
            <component :is="iconComponent" :class="iconColorClass" class="h-6 w-6" />
          </div>
          <div>
            <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wide">
              {{ title }}
            </p>
          </div>
        </div>
        <div v-if="trend !== null" class="flex items-center space-x-1 text-xs">
          <component :is="trendIcon" :class="trendColorClass" class="h-4 w-4" />
          <span :class="trendColorClass" class="font-medium">{{ Math.abs(trend) }}%</span>
        </div>
      </div>
      <div>
        <p class="text-4xl font-bold text-gray-900 dark:text-white">
          {{ formattedValue }}
        </p>
        <p v-if="subtitle" class="text-sm text-gray-500 dark:text-gray-400 mt-1">
          {{ subtitle }}
        </p>
      </div>
    </div>
    <div :class="gradientClass" class="h-1"></div>
  </div>
</template>

<script>
import { computed } from 'vue'
import {
  BoltIcon,
  ExclamationTriangleIcon,
  CpuChipIcon,
  ServerIcon,
  ShieldCheckIcon,
  ChartBarIcon,
  ArrowTrendingUpIcon,
  ArrowTrendingDownIcon
} from '@heroicons/vue/24/outline'

export default {
  name: 'SuricataMetricCard',
  components: {
    BoltIcon,
    ExclamationTriangleIcon,
    CpuChipIcon,
    ServerIcon,
    ShieldCheckIcon,
    ChartBarIcon,
    ArrowTrendingUpIcon,
    ArrowTrendingDownIcon
  },
  props: {
    title: {
      type: String,
      required: true
    },
    value: {
      type: [Number, String],
      required: true
    },
    subtitle: {
      type: String,
      default: null
    },
    icon: {
      type: String,
      default: 'ChartBarIcon'
    },
    color: {
      type: String,
      default: 'blue',
      validator: (value) => ['blue', 'green', 'purple', 'orange', 'red', 'yellow'].includes(value)
    },
    trend: {
      type: Number,
      default: null
    }
  },
  setup(props) {
    const iconComponent = computed(() => {
      const iconMap = {
        BoltIcon,
        ExclamationTriangleIcon,
        CpuChipIcon,
        ServerIcon,
        ShieldCheckIcon,
        ChartBarIcon
      }
      return iconMap[props.icon] || ChartBarIcon
    })

    const colorClasses = computed(() => {
      const colors = {
        blue: {
          bg: 'bg-info-100 dark:bg-info-900/20',
          icon: 'text-info-600 dark:text-info-400',
          gradient: 'bg-gradient-to-r from-info-500 to-info-600'
        },
        green: {
          bg: 'bg-success-100 dark:bg-success-900/20',
          icon: 'text-success-600 dark:text-success-400',
          gradient: 'bg-gradient-to-r from-success-500 to-success-600'
        },
        purple: {
          bg: 'bg-secondary-100 dark:bg-secondary-900/20',
          icon: 'text-secondary-600 dark:text-secondary-400',
          gradient: 'bg-gradient-to-r from-secondary-500 to-secondary-600'
        },
        orange: {
          bg: 'bg-warning-100 dark:bg-warning-900/20',
          icon: 'text-warning-600 dark:text-warning-400',
          gradient: 'bg-gradient-to-r from-warning-500 to-warning-600'
        },
        red: {
          bg: 'bg-error-100 dark:bg-error-900/20',
          icon: 'text-error-600 dark:text-error-400',
          gradient: 'bg-gradient-to-r from-error-500 to-error-600'
        },
        yellow: {
          bg: 'bg-warning-100 dark:bg-warning-900/20',
          icon: 'text-warning-600 dark:text-warning-400',
          gradient: 'bg-gradient-to-r from-warning-500 to-warning-600'
        }
      }
      return colors[props.color] || colors.blue
    })

    const iconBgClass = computed(() => colorClasses.value.bg)
    const iconColorClass = computed(() => colorClasses.value.icon)
    const gradientClass = computed(() => colorClasses.value.gradient)

    const trendIcon = computed(() => {
      if (props.trend === null) return null
      return props.trend > 0 ? ArrowTrendingUpIcon : ArrowTrendingDownIcon
    })

    const trendColorClass = computed(() => {
      if (props.trend === null) return ''
      return props.trend > 0 ? 'text-success-600 dark:text-success-400' : 'text-error-600 dark:text-error-400'
    })

    const formattedValue = computed(() => {
      if (typeof props.value === 'number') {
        return props.value.toLocaleString()
      }
      return props.value
    })

    return {
      iconComponent,
      iconBgClass,
      iconColorClass,
      gradientClass,
      trendIcon,
      trendColorClass,
      formattedValue
    }
  }
}
</script>
