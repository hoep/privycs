<template>
  <div class="relative">
    <input
      ref="inputRef"
      type="number"
      :value="modelValue"
      @input="handleInput"
      @change="handleChange"
      :min="min"
      :max="max"
      :step="step"
      :disabled="disabled"
      :placeholder="placeholder"
      :class="[
        inputClasses,
        suffix ? 'pr-16' : 'pr-10',
        '[appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none'
      ]"
    />
    <span v-if="suffix" class="absolute inset-y-0 flex items-center text-text-tertiary pointer-events-none" :class="suffixSizeClasses" :style="{ right: '2.25rem' }">{{ suffix }}</span>
    <div class="absolute inset-y-0 right-0 flex flex-col border-l border-border">
      <button
        type="button"
        @click="increment"
        :disabled="disabled || (max !== undefined && modelValue >= max)"
        class="flex-1 px-2 hover:bg-surface-hover rounded-tr-md transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
        tabindex="-1"
      >
        <ChevronUpIcon class="h-3 w-3 text-text-tertiary" />
      </button>
      <button
        type="button"
        @click="decrement"
        :disabled="disabled || (min !== undefined && modelValue <= min)"
        class="flex-1 px-2 hover:bg-surface-hover border-t border-border rounded-br-md transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
        tabindex="-1"
      >
        <ChevronDownIcon class="h-3 w-3 text-text-tertiary" />
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { ChevronUpIcon, ChevronDownIcon } from '@heroicons/vue/20/solid'

const props = defineProps({
  modelValue: {
    type: Number,
    default: 0
  },
  min: {
    type: Number,
    default: undefined
  },
  max: {
    type: Number,
    default: undefined
  },
  step: {
    type: Number,
    default: 1
  },
  disabled: {
    type: Boolean,
    default: false
  },
  placeholder: {
    type: String,
    default: ''
  },
  size: {
    type: String,
    default: 'md',
    validator: (v) => ['sm', 'md', 'lg'].includes(v)
  },
  error: {
    type: Boolean,
    default: false
  },
  inputClass: {
    type: String,
    default: ''
  },
  suffix: {
    type: String,
    default: ''
  }
})

const suffixSizeClasses = computed(() => {
  const sizes = { sm: 'text-xs', md: 'text-sm', lg: 'text-base' }
  return sizes[props.size]
})

const emit = defineEmits(['update:modelValue', 'change'])

const inputRef = ref(null)

const inputClasses = computed(() => {
  const base = 'block w-full rounded-md border bg-surface text-text shadow-sm focus:ring-2 focus:ring-inset transition-colors'

  const sizes = {
    sm: 'py-1 px-2 text-xs',
    md: 'py-1.5 px-3 text-sm',
    lg: 'py-2 px-4 text-base'
  }

  const stateClasses = props.error
    ? 'border-error-500 focus:border-error-500 focus:ring-error-500/20'
    : props.disabled
      ? 'border-border bg-surface-secondary text-text-tertiary cursor-not-allowed'
      : 'border-border focus:border-primary-500 focus:ring-primary-500/20'

  return [base, sizes[props.size], stateClasses, props.inputClass].join(' ')
})

const handleInput = (event) => {
  const value = event.target.value === '' ? undefined : Number(event.target.value)
  emit('update:modelValue', value)
}

const handleChange = (event) => {
  const value = event.target.value === '' ? undefined : Number(event.target.value)
  emit('change', value)
}

const increment = () => {
  if (props.disabled) return

  let newValue = (props.modelValue || 0) + props.step

  // Handle floating point precision
  if (props.step < 1) {
    const decimals = props.step.toString().split('.')[1]?.length || 0
    newValue = Number(newValue.toFixed(decimals))
  }

  if (props.max !== undefined && newValue > props.max) {
    newValue = props.max
  }

  emit('update:modelValue', newValue)
  emit('change', newValue)
}

const decrement = () => {
  if (props.disabled) return

  let newValue = (props.modelValue || 0) - props.step

  // Handle floating point precision
  if (props.step < 1) {
    const decimals = props.step.toString().split('.')[1]?.length || 0
    newValue = Number(newValue.toFixed(decimals))
  }

  if (props.min !== undefined && newValue < props.min) {
    newValue = props.min
  }

  emit('update:modelValue', newValue)
  emit('change', newValue)
}

// Expose focus method
defineExpose({
  focus: () => inputRef.value?.focus()
})
</script>
