<template>
  <Menu as="div" class="relative inline-block w-full" :class="containerClass">
    <MenuButton
      :disabled="disabled"
      :class="[
        buttonClasses,
        disabled ? 'opacity-50 cursor-not-allowed' : ''
      ]"
    >
      <span class="flex items-center">
        <component
          v-if="selectedOption?.icon"
          :is="selectedOption.icon"
          class="mr-2 h-4 w-4 flex-shrink-0"
          :class="iconClass"
        />
        <span class="truncate">{{ displayValue }}</span>
      </span>
      <ChevronDownIcon class="-mr-1 ml-2 h-4 w-4 flex-shrink-0 text-text-tertiary" aria-hidden="true" />
    </MenuButton>

    <transition
      enter-active-class="transition ease-out duration-100"
      enter-from-class="transform opacity-0 scale-95"
      enter-to-class="transform opacity-100 scale-100"
      leave-active-class="transition ease-in duration-75"
      leave-from-class="transform opacity-100 scale-100"
      leave-to-class="transform opacity-0 scale-95"
    >
      <MenuItems
        :class="[
          'absolute z-50 mt-2 w-full origin-top-right rounded-md bg-surface border border-border shadow-lg focus:outline-none',
          menuPosition === 'left' ? 'left-0' : 'right-0',
          maxHeight ? `max-h-${maxHeight} overflow-y-auto` : ''
        ]"
        :style="maxHeight ? { maxHeight: `${maxHeight}px` } : {}"
      >
        <div class="py-1">
          <MenuItem
            v-for="option in options"
            :key="option.value"
            v-slot="{ active }"
            :disabled="option.disabled"
          >
            <button
              type="button"
              @click="selectOption(option)"
              :class="[
                active ? 'bg-surface-tertiary text-text' : 'text-text',
                option.disabled ? 'opacity-50 cursor-not-allowed' : '',
                'flex items-center w-full px-4 py-2 text-sm text-left'
              ]"
            >
              <component
                v-if="option.icon"
                :is="option.icon"
                :class="[
                  active ? 'text-text' : 'text-text-secondary',
                  'mr-3 h-5 w-5 flex-shrink-0'
                ]"
                aria-hidden="true"
              />
              <span class="flex-1 truncate">{{ option.label }}</span>
              <CheckIcon
                v-if="isSelected(option)"
                class="ml-2 h-4 w-4 text-primary-500 flex-shrink-0"
              />
            </button>
          </MenuItem>
        </div>
      </MenuItems>
    </transition>
  </Menu>
</template>

<script setup>
import { tr } from '@/i18n'
import { computed } from 'vue'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { ChevronDownIcon, CheckIcon } from '@heroicons/vue/20/solid'

const props = defineProps({
  modelValue: {
    type: [String, Number, Boolean, null],
    default: null
  },
  options: {
    type: Array,
    required: true,
    // Each option: { value: any, label: string, icon?: Component, disabled?: boolean }
  },
  placeholder: {
    type: String,
    default: tr('Select option')
  },
  disabled: {
    type: Boolean,
    default: false
  },
  size: {
    type: String,
    default: 'md',
    validator: (v) => ['sm', 'md', 'lg'].includes(v)
  },
  variant: {
    type: String,
    default: 'default',
    validator: (v) => ['default', 'ghost', 'outline'].includes(v)
  },
  error: {
    type: Boolean,
    default: false
  },
  menuPosition: {
    type: String,
    default: 'right',
    validator: (v) => ['left', 'right'].includes(v)
  },
  maxHeight: {
    type: Number,
    default: 256
  },
  containerClass: {
    type: String,
    default: ''
  },
  iconClass: {
    type: String,
    default: 'text-text-secondary'
  }
})

const emit = defineEmits(['update:modelValue', 'change'])

const selectedOption = computed(() => {
  return props.options.find(opt => opt.value === props.modelValue)
})

const displayValue = computed(() => {
  return selectedOption.value?.label || props.placeholder
})

const buttonClasses = computed(() => {
  const base = 'inline-flex w-full items-center justify-between rounded-md text-left transition-colors focus:outline-none focus:ring-2 focus:ring-offset-0'

  const sizes = {
    sm: 'px-2.5 py-1.5 text-xs',
    md: 'px-3 py-2 text-sm',
    lg: 'px-4 py-2.5 text-base'
  }

  const variants = {
    default: props.error
      ? 'bg-surface border border-error-500 text-text hover:bg-surface-hover focus:ring-error-500/20'
      : 'bg-surface border border-border text-text hover:bg-surface-hover focus:ring-primary-500/20 focus:border-primary-500',
    ghost: 'bg-white/10 text-white ring-1 ring-inset ring-white/5 hover:bg-white/20 focus:ring-white/20',
    outline: props.error
      ? 'bg-transparent border border-error-500 text-text hover:bg-surface-hover focus:ring-error-500/20'
      : 'bg-transparent border border-border text-text hover:bg-surface-hover focus:ring-primary-500/20'
  }

  return [base, sizes[props.size], variants[props.variant]].join(' ')
})

const selectOption = (option) => {
  if (option.disabled) return
  emit('update:modelValue', option.value)
  emit('change', option.value)
}

const isSelected = (option) => {
  return option.value === props.modelValue
}
</script>
