<template>
  <div
    :class="[
      avatarClasses,
      'transition-colors duration-200'
    ]"
    :title="tooltip"
  >
    <component
      :is="iconComponent"
      :class="iconClasses"
    />
  </div>
</template>

<script setup>
import { computed } from 'vue'
import {
  getPeerTypeIcon,
  getPeerTypeAvatarClasses,
  getPeerTypeIconClasses,
  getPeerType
} from '@/utils/peerTypeIcons.js'

const props = defineProps({
  peerType: {
    type: String,
    default: 'other'
  },
  size: {
    type: String,
    default: 'md',
    validator: (value) => ['sm', 'md', 'lg', 'xl'].includes(value)
  },
  showTooltip: {
    type: Boolean,
    default: true
  }
})

const iconComponent = computed(() => {
  return getPeerTypeIcon(props.peerType)
})

const avatarClasses = computed(() => {
  return getPeerTypeAvatarClasses(props.peerType, props.size)
})

const iconClasses = computed(() => {
  return getPeerTypeIconClasses(props.size)
})

const tooltip = computed(() => {
  if (!props.showTooltip) return ''
  const peerType = getPeerType(props.peerType)
  return `${peerType.label} - ${peerType.description}`
})
</script>
