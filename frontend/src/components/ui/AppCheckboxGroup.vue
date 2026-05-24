<!--
  AppCheckboxGroup — multi-select-from-list wrapper using Headless UI Switch.

  Use this for "pick N from a list" patterns where the model is an array
  and each option toggles inclusion in that array. NOT for boolean
  toggles (use AppSwitch instead) and NOT for table-row select-all
  patterns (those are best kept as plain styled inputs with custom
  click-handler logic since they need indeterminate + select-all UX).

  Example:
    <AppCheckboxGroup
      v-model="selectedScopes"
      :options="[
        { value: 'read', label: 'Read' },
        { value: 'write', label: 'Write' },
        { value: 'admin', label: 'Admin' },
      ]"
      label="Scopes"
    />

  Internally renders a SwitchGroup per option using AppSwitch — that
  keeps the visual language consistent across the codebase (all
  toggles look identical, just bound differently).

  v0.9.0.22 Headless-UI sweep phase 3-final: introduced for the 17
  remaining multi-select-from-list checkboxes.
-->
<template>
  <div :class="['space-y-2', containerClass]">
    <label v-if="label" class="block text-sm font-medium text-text mb-2">
      {{ label }}
    </label>
    <div :class="['gap-3', layout === 'inline' ? 'flex flex-wrap items-center' : 'grid']">
      <AppSwitch
        v-for="opt in normalisedOptions"
        :key="String(opt.value)"
        :model-value="modelValue.includes(opt.value)"
        :disabled="disabled || opt.disabled"
        :label="opt.label"
        :description="opt.description"
        @update:model-value="(v) => toggle(opt.value, v)"
      />
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import AppSwitch from './AppSwitch.vue'

const props = defineProps({
  // v-model: array of currently-selected values. Membership of opt.value
  // in this array decides the per-option Switch state.
  modelValue: { type: Array, default: () => [] },
  options: { type: Array, required: true },
  label: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  // 'grid' (default, stacked) or 'inline' (horizontal row).
  layout: {
    type: String,
    default: 'grid',
    validator: (v) => ['grid', 'inline'].includes(v),
  },
  containerClass: { type: String, default: '' },
})
const emit = defineEmits(['update:modelValue'])

const normalisedOptions = computed(() =>
  (props.options || []).map((o) => {
    if (o && typeof o === 'object' && 'value' in o) {
      return { disabled: false, description: '', ...o }
    }
    return { value: o, label: String(o), disabled: false, description: '' }
  }),
)

// Add or remove a value from the model array. Returns a NEW array
// (don't mutate the parent's ref directly -- v-model contract is
// emit, parent decides.)
function toggle(value, isOn) {
  const next = [...(props.modelValue || [])]
  const idx = next.indexOf(value)
  if (isOn && idx === -1) {
    next.push(value)
  } else if (!isOn && idx !== -1) {
    next.splice(idx, 1)
  }
  emit('update:modelValue', next)
}
</script>
