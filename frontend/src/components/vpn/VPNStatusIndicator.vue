<template>
  <div :class="['inline-flex items-center', sizeClasses.container]">
    <!-- Animated pulse dot for active/connected states -->
    <span
      v-if="showAnimation && (status === 'active' || status === 'connected')"
      class="relative flex"
    >
      <span
        :class="[
          'animate-ping absolute inline-flex h-full w-full rounded-full opacity-75',
          statusConfig.bgColor
        ]"
      ></span>
      <span
        :class="[
          'relative inline-flex rounded-full',
          statusConfig.bgColor,
          sizeClasses.dot
        ]"
      ></span>
    </span>

    <!-- Static dot for other states -->
    <span
      v-else
      :class="[
        'inline-flex rounded-full',
        statusConfig.bgColor,
        sizeClasses.dot
      ]"
    ></span>

    <!-- Status text -->
    <span
      v-if="showLabel"
      :class="[
        'ml-2 font-medium',
        statusConfig.textColor,
        sizeClasses.text
      ]"
    >
      {{ statusConfig.label }}
    </span>

    <!-- Optional secondary text (e.g., uptime, connection time) -->
    <span
      v-if="secondaryText"
      :class="[
        'ml-2 text-gray-500 dark:text-gray-400',
        sizeClasses.secondary
      ]"
    >
      {{ secondaryText }}
    </span>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  status: {
    type: String,
    required: true,
    validator: (value) => [
      'active',
      'inactive',
      'starting',
      'stopping',
      'error',
      'connected',
      'disconnected',
      'connecting',
      'valid',
      'revoked',
      'expired'
    ].includes(value.toLowerCase())
  },
  showLabel: {
    type: Boolean,
    default: true
  },
  showAnimation: {
    type: Boolean,
    default: true
  },
  size: {
    type: String,
    default: 'md',
    validator: (value) => ['sm', 'md', 'lg'].includes(value)
  },
  secondaryText: {
    type: String,
    default: null
  }
})

const statusConfigs = {
  active: {
    label: 'Active',
    bgColor: 'bg-green-500',
    textColor: 'text-green-700 dark:text-green-400'
  },
  inactive: {
    label: 'Inactive',
    bgColor: 'bg-gray-500',
    textColor: 'text-gray-700 dark:text-gray-400'
  },
  starting: {
    label: 'Starting',
    bgColor: 'bg-yellow-500',
    textColor: 'text-yellow-700 dark:text-yellow-400'
  },
  stopping: {
    label: 'Stopping',
    bgColor: 'bg-orange-500',
    textColor: 'text-orange-700 dark:text-orange-400'
  },
  error: {
    label: 'Error',
    bgColor: 'bg-red-500',
    textColor: 'text-red-700 dark:text-red-400'
  },
  connected: {
    label: 'Connected',
    bgColor: 'bg-green-500',
    textColor: 'text-green-700 dark:text-green-400'
  },
  disconnected: {
    label: 'Disconnected',
    bgColor: 'bg-gray-500',
    textColor: 'text-gray-700 dark:text-gray-400'
  },
  connecting: {
    label: 'Connecting',
    bgColor: 'bg-blue-500',
    textColor: 'text-blue-700 dark:text-blue-400'
  },
  valid: {
    label: 'Valid',
    bgColor: 'bg-green-500',
    textColor: 'text-green-700 dark:text-green-400'
  },
  revoked: {
    label: 'Revoked',
    bgColor: 'bg-red-500',
    textColor: 'text-red-700 dark:text-red-400'
  },
  expired: {
    label: 'Expired',
    bgColor: 'bg-orange-500',
    textColor: 'text-orange-700 dark:text-orange-400'
  }
}

const statusConfig = computed(() => {
  return statusConfigs[props.status.toLowerCase()] || statusConfigs.inactive
})

const sizeClasses = computed(() => {
  const sizes = {
    sm: {
      container: 'gap-x-1',
      dot: 'h-1.5 w-1.5',
      text: 'text-xs',
      secondary: 'text-xs'
    },
    md: {
      container: 'gap-x-1.5',
      dot: 'h-2 w-2',
      text: 'text-sm',
      secondary: 'text-sm'
    },
    lg: {
      container: 'gap-x-2',
      dot: 'h-2.5 w-2.5',
      text: 'text-base',
      secondary: 'text-base'
    }
  }

  return sizes[props.size] || sizes.md
})
</script>
