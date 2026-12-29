<!--
  AppSwitch — shared Headless UI Switch wrapper.

  Designed to replace native <input type="checkbox"> + <label> pairs.
  Theme-token styled so dark mode and skin switches just work.

  Three ways to label:
  - <AppSwitch v-model="x" label="Enable feature" />       (string prop)
  - <AppSwitch v-model="x">Enable feature</AppSwitch>      (default slot)
  - Just the toggle, label rendered separately by caller    (no slot/prop)

  Optional description renders below the label in muted text.

  v0.9.0.18 Headless-UI sweep phase 3a: replaces 115 native checkboxes
  across 43 files. See web/public/docs/changelog.md for release notes.
-->
<template>
  <SwitchGroup as="div" :class="['flex items-start', $slots.default || label ? 'gap-3' : '']">
    <Switch
      v-model="model"
      :disabled="disabled"
      :class="[
        model ? 'bg-primary-600' : 'bg-[rgba(127,127,127,0.35)]',
        disabled && 'opacity-50 cursor-not-allowed',
        'relative inline-flex shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500/40',
        sizeClasses.track,
      ]"
    >
      <span
        :class="[
          model ? sizeClasses.translateOn : 'translate-x-0',
          'pointer-events-none inline-block transform rounded-full bg-white shadow ring-0 transition',
          sizeClasses.thumb,
        ]"
      />
    </Switch>
    <div v-if="$slots.default || label || description" class="flex-1 min-w-0">
      <SwitchLabel
        v-if="$slots.default || label"
        as="span"
        :class="[
          'block text-sm font-medium text-text cursor-pointer select-none',
          disabled && 'opacity-50 cursor-not-allowed',
        ]"
      >
        <slot>{{ label }}</slot>
      </SwitchLabel>
      <SwitchDescription
        v-if="description"
        as="span"
        class="block text-xs text-text-tertiary mt-0.5"
      >
        {{ description }}
      </SwitchDescription>
    </div>
  </SwitchGroup>
</template>

<script setup>
import { computed } from 'vue'
import { Switch, SwitchGroup, SwitchLabel, SwitchDescription } from '@headlessui/vue'

const props = defineProps({
  modelValue: { type: Boolean, default: false },
  label: { type: String, default: '' },
  description: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  // 'sm' (default, fits compact forms) or 'md' (for settings pages with
  // breathing room). Keeps callsites from doing tailwind gymnastics.
  size: {
    type: String,
    default: 'sm',
    validator: (v) => ['sm', 'md'].includes(v),
  },
})
const emit = defineEmits(['update:modelValue'])

const model = computed({
  get: () => props.modelValue,
  set: (v) => emit('update:modelValue', v),
})

// Headless UI Switch is just a styled <button>; the track/thumb sizing
// is up to us. Two scale presets cover ~all callsites in the codebase.
const sizeClasses = computed(() => {
  if (props.size === 'md') {
    return {
      track: 'h-6 w-11',
      thumb: 'h-5 w-5',
      translateOn: 'translate-x-5',
    }
  }
  return {
    track: 'h-5 w-9',
    thumb: 'h-4 w-4',
    translateOn: 'translate-x-4',
  }
})
</script>
