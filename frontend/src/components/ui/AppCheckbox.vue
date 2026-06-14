<template>
  <!--
    Console-styled checkbox. Renders as a `button[role=checkbox]` (no native
    <input>, so there is zero browser "system" chrome) with full ARIA + keyboard
    support. Supports v-model, an indeterminate (mixed) state for select-all
    headers, an optional label (prop or default slot), and disabled.

      <AppCheckbox v-model="form.rememberMe" label="Remember me" />
      <AppCheckbox :model-value="allSelected" :indeterminate="someSelected && !allSelected"
                   @update:model-value="toggleSelectAll" />
  -->
  <button
    type="button"
    role="checkbox"
    :aria-checked="indeterminate ? 'mixed' : (modelValue ? 'true' : 'false')"
    :aria-label="(!label && !$slots.default) ? (ariaLabel || 'Toggle') : undefined"
    :disabled="disabled"
    class="group inline-flex items-center gap-2 text-left focus:outline-none disabled:opacity-50 disabled:cursor-not-allowed"
    @click="toggle"
    @keydown.space.prevent="toggle"
  >
    <span
      class="flex items-center justify-center rounded-[5px] border transition-colors group-focus-visible:ring-2 group-focus-visible:ring-[rgba(0,205,171,0.35)]"
      :class="[
        size === 'sm' ? 'h-4 w-4' : 'h-[18px] w-[18px]',
        (modelValue || indeterminate)
          ? 'border-[var(--teal)] bg-[var(--teal)]'
          : 'border-[var(--line-2)] bg-[var(--surface-2)] group-hover:border-[var(--line-teal)]'
      ]"
    >
      <svg v-if="indeterminate" viewBox="0 0 16 16" class="h-3 w-3" fill="none">
        <path d="M3.5 8h9" stroke="#04231d" stroke-width="2.4" stroke-linecap="round" />
      </svg>
      <svg v-else-if="modelValue" viewBox="0 0 16 16" class="h-3 w-3" fill="none">
        <path d="M3 8.5l3.2 3.2L13 4.8" stroke="#04231d" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" />
      </svg>
    </span>
    <span v-if="label || $slots.default" class="text-sm text-text select-none">
      <slot>{{ label }}</slot>
    </span>
  </button>
</template>

<script setup>
const props = defineProps({
  modelValue: { type: Boolean, default: false },
  indeterminate: { type: Boolean, default: false },
  label: { type: String, default: '' },
  ariaLabel: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  // 'sm' = 16px box (table rows), 'md' = 18px (default)
  size: { type: String, default: 'md' },
})

const emit = defineEmits(['update:modelValue'])

// Flip on activation. Toggle-style consumers (`@update:model-value="handler"`)
// ignore the emitted value; v-model consumers get the negated boolean.
const toggle = () => emit('update:modelValue', !props.modelValue)
</script>
