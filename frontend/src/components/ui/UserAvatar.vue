<template>
  <div 
    :class="[
      'flex items-center justify-center rounded-full overflow-hidden',
      sizeClasses,
      avatarUrl ? 'bg-transparent' : 'bg-primary-500'
    ]"
  >
    <img 
      v-if="avatarUrl" 
      :src="avatarUrl" 
      :alt="`${firstName} ${lastName}`"
      class="w-full h-full object-cover"
    />
    <span 
      v-else 
      :class="[
        'font-medium text-white',
        textSizeClasses
      ]"
    >
      {{ initials }}
    </span>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useAvatar } from '@/composables/useAvatar'

const props = defineProps({
  firstName: {
    type: String,
    default: ''
  },
  lastName: {
    type: String,
    default: ''
  },
  avatar: {
    type: String,
    default: null
  },
  size: {
    type: String,
    default: 'md',
    validator: (value) => ['xs', 'sm', 'md', 'lg', 'xl'].includes(value)
  }
})

const { generateInitials } = useAvatar()

const avatarUrl = computed(() => props.avatar || null)
const initials = computed(() => generateInitials(props.firstName, props.lastName))

const sizeClasses = computed(() => {
  const sizes = {
    xs: 'h-6 w-6',
    sm: 'h-8 w-8', 
    md: 'h-12 w-12',
    lg: 'h-16 w-16',
    xl: 'h-20 w-20'
  }
  return sizes[props.size]
})

const textSizeClasses = computed(() => {
  const textSizes = {
    xs: 'text-xs',
    sm: 'text-sm',
    md: 'text-lg',
    lg: 'text-xl',
    xl: 'text-2xl'
  }
  return textSizes[props.size]
})
</script>