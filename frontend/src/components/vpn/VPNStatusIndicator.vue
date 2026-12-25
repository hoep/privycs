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
        'ml-2 text-text-secondary',
        sizeClasses.secondary
      ]"
    >
      {{ secondaryText }}
    </span>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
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
    label: tr('Active'),
    bgColor: 'bg-success-500',
    textColor: 'text-success-700 dark:text-success-400'
  },
  inactive: {
    label: tr('Inactive'),
    bgColor: 'bg-text-tertiary',
    textColor: 'text-text-secondary'
  },
  starting: {
    label: tr('Starting'),
    bgColor: 'bg-warning-500',
    textColor: 'text-warning-700 dark:text-warning-400'
  },
  stopping: {
    label: tr('Stopping'),
    bgColor: 'bg-warning-500',
    textColor: 'text-warning-700 dark:text-warning-400'
  },
  error: {
    label: tr('Error'),
    bgColor: 'bg-error-500',
    textColor: 'text-error-700 dark:text-error-400'
  },
  connected: {
    label: tr('Connected'),
    bgColor: 'bg-success-500',
    textColor: 'text-success-700 dark:text-success-400'
  },
  disconnected: {
    label: tr('Disconnected'),
    bgColor: 'bg-text-tertiary',
    textColor: 'text-text-secondary'
  },
  connecting: {
    label: tr('Connecting'),
    bgColor: 'bg-info-500',
    textColor: 'text-info-700 dark:text-info-400'
  },
  valid: {
    label: tr('Valid'),
    bgColor: 'bg-success-500',
    textColor: 'text-success-700 dark:text-success-400'
  },
  revoked: {
    label: tr('Revoked'),
    bgColor: 'bg-error-500',
    textColor: 'text-error-700 dark:text-error-400'
  },
  expired: {
    label: tr('Expired'),
    bgColor: 'bg-warning-500',
    textColor: 'text-warning-700 dark:text-warning-400'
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
