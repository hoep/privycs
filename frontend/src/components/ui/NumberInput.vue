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
    <span v-if="suffix" class="absolute inset-y-0 flex items-center text-[var(--fg-4)] pointer-events-none" :class="suffixSizeClasses" :style="{ right: '2.25rem' }">{{ suffix }}</span>
    <div class="absolute inset-y-0 right-0 flex flex-col border-l border-[var(--line-2)]">
      <button
        type="button"
        @click="increment"
        :disabled="disabled || (max !== undefined && modelValue >= max)"
        class="group/inc flex-1 px-2 hover:bg-[rgba(0,205,171,0.1)] rounded-tr-[10px] transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
        tabindex="-1"
      >
        <ChevronUpIcon class="h-3 w-3 text-[var(--fg-4)] group-hover/inc:text-[var(--teal)]" />
      </button>
      <button
        type="button"
        @click="decrement"
        :disabled="disabled || (min !== undefined && modelValue <= min)"
        class="group/dec flex-1 px-2 hover:bg-[rgba(0,205,171,0.1)] border-t border-[var(--line-2)] rounded-br-[10px] transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
        tabindex="-1"
      >
        <ChevronDownIcon class="h-3 w-3 text-[var(--fg-4)] group-hover/dec:text-[var(--teal)]" />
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
  const base = 'block w-full rounded-[10px] border bg-[var(--surface-2)] text-text transition-colors focus:outline-none focus:ring-2'

  const sizes = {
    sm: 'py-1.5 px-2.5 text-xs',
    md: 'py-2.5 px-3.5 text-sm',
    lg: 'py-3 px-4 text-base'
  }

  const stateClasses = props.error
    ? 'border-error-500 focus:border-error-500 focus:ring-error-500/20'
    : props.disabled
      ? 'border-[var(--line-2)] bg-[var(--surface-3)] text-[var(--fg-4)] cursor-not-allowed'
      : 'border-[var(--line-2)] focus:border-[var(--teal)] focus:ring-[rgba(0,205,171,0.16)]'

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
