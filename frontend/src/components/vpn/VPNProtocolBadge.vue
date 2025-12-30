<template>
  <span
    :class="[
      'inline-flex items-center rounded-md px-2.5 py-1 text-xs font-medium ring-1 ring-inset',
      badgeClasses
    ]"
  >
    <component
      v-if="showIcon"
      :is="protocolIcon"
      :class="['mr-1.5 h-4 w-4', iconClasses]"
    />
    {{ displayText }}
  </span>
</template>

<script setup>
import { computed } from 'vue'
import { KeyIcon, LockClosedIcon } from '@heroicons/vue/24/outline'

const props = defineProps({
  protocol: {
    type: String,
    required: true,
    validator: (value) => ['wireguard', 'openvpn', 'ipsec', 'l2tp'].includes(value.toLowerCase())
  },
  variant: {
    type: String,
    default: 'default',
    validator: (value) => ['default', 'outline', 'solid'].includes(value)
  },
  size: {
    type: String,
    default: 'md',
    validator: (value) => ['sm', 'md', 'lg'].includes(value)
  },
  showIcon: {
    type: Boolean,
    default: true
  }
})

const protocolConfig = computed(() => {
  const configs = {
    wireguard: {
      label: 'WireGuard',
      icon: KeyIcon,
      colorClasses: {
        default: 'bg-primary-50 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300 ring-info-700/10',
        outline: 'bg-transparent text-primary-700 dark:text-primary-300 ring-info-700 dark:ring-info-300',
        solid: 'bg-primary-600 text-white ring-0'
      }
    },
    openvpn: {
      label: 'OpenVPN',
      icon: LockClosedIcon,
      colorClasses: {
        default: 'bg-primary-50 dark:bg-primary-900/30 text-secondary-700 dark:text-secondary-300 ring-secondary-700/10',
        outline: 'bg-transparent text-secondary-700 dark:text-secondary-300 ring-secondary-700 dark:ring-secondary-300',
        solid: 'bg-primary-600 text-white ring-0'
      }
    },
    ipsec: {
      label: 'IPsec',
      icon: LockClosedIcon,
      colorClasses: {
        default: 'bg-primary-50 dark:bg-primary-900/30 text-success-700 dark:text-success-300 ring-success-700/10',
        outline: 'bg-transparent text-success-700 dark:text-success-300 ring-success-700 dark:ring-success-300',
        solid: 'bg-primary-600 text-white ring-0'
      }
    },
    l2tp: {
      label: 'L2TP',
      icon: LockClosedIcon,
      colorClasses: {
        default: 'bg-warning-50 dark:bg-warning-900/30 text-warning-700 dark:text-warning-300 ring-warning-700/10',
        outline: 'bg-transparent text-warning-700 dark:text-warning-300 ring-warning-700 dark:ring-warning-300',
        solid: 'bg-primary-600 text-white ring-0'
      }
    }
  }

  return configs[props.protocol.toLowerCase()] || configs.wireguard
})

const badgeClasses = computed(() => {
  return protocolConfig.value.colorClasses[props.variant]
})

const iconClasses = computed(() => {
  if (props.variant === 'solid') {
    return 'text-white'
  }
  return ''
})

const protocolIcon = computed(() => {
  return protocolConfig.value.icon
})

const displayText = computed(() => {
  return protocolConfig.value.label
})
</script>
