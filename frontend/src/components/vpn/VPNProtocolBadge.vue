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
        default: 'bg-blue-50 dark:bg-blue-900/30 text-blue-700 dark:text-blue-300 ring-blue-700/10',
        outline: 'bg-transparent text-blue-700 dark:text-blue-300 ring-blue-700 dark:ring-blue-300',
        solid: 'bg-blue-600 text-white ring-0'
      }
    },
    openvpn: {
      label: 'OpenVPN',
      icon: LockClosedIcon,
      colorClasses: {
        default: 'bg-purple-50 dark:bg-purple-900/30 text-purple-700 dark:text-purple-300 ring-purple-700/10',
        outline: 'bg-transparent text-purple-700 dark:text-purple-300 ring-purple-700 dark:ring-purple-300',
        solid: 'bg-purple-600 text-white ring-0'
      }
    },
    ipsec: {
      label: 'IPsec',
      icon: LockClosedIcon,
      colorClasses: {
        default: 'bg-green-50 dark:bg-green-900/30 text-green-700 dark:text-green-300 ring-green-700/10',
        outline: 'bg-transparent text-green-700 dark:text-green-300 ring-green-700 dark:ring-green-300',
        solid: 'bg-green-600 text-white ring-0'
      }
    },
    l2tp: {
      label: 'L2TP',
      icon: LockClosedIcon,
      colorClasses: {
        default: 'bg-orange-50 dark:bg-orange-900/30 text-orange-700 dark:text-orange-300 ring-orange-700/10',
        outline: 'bg-transparent text-orange-700 dark:text-orange-300 ring-orange-700 dark:ring-orange-300',
        solid: 'bg-orange-600 text-white ring-0'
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
