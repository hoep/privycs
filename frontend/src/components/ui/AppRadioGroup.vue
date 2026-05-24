<!--
  AppRadioGroup — shared Headless UI RadioGroup wrapper.

  Replaces native <input type="radio"> rows (typically wrapped in a
  styled <label> card) with the Headless UI RadioGroup pattern.

  Two rendering modes:
  - 'card' (default): each option renders as a clickable card with a
    title + optional description. Selected card gets primary-bg accent.
    Matches the common "click-a-tile-to-pick-one" UX seen across the
    Privycs settings + wizards.
  - 'inline': options render as a horizontal row of small radio dots
    with labels. For tighter form rows where cards would be overkill.

  Options can be either {value, label, description?, icon?} objects or
  raw values (auto-labelled). Loose-equality comparison so number
  v-model binds round-trip correctly.

  v0.9.0.20 Headless-UI sweep phase 3b: replaces 28 native radios
  across 14 files. See web/public/docs/changelog.md for release notes.
-->
<template>
  <RadioGroup v-model="model" :disabled="disabled">
    <RadioGroupLabel v-if="label" class="block text-sm font-medium text-text mb-2">
      {{ label }}
    </RadioGroupLabel>
    <div
      :class="[
        layout === 'inline'
          ? 'flex flex-wrap items-center gap-4'
          : 'grid gap-2',
        layout === 'card' && columns > 1 && `sm:grid-cols-${columns}`,
        containerClass,
      ]"
    >
      <RadioGroupOption
        v-for="opt in normalisedOptions"
        :key="String(opt.value)"
        :value="opt.value"
        :disabled="opt.disabled"
        v-slot="{ active, checked }"
        as="template"
      >
        <!-- Inline pill -->
        <label
          v-if="layout === 'inline'"
          :class="[
            'inline-flex items-center gap-2 cursor-pointer text-sm select-none',
            opt.disabled && 'opacity-50 cursor-not-allowed',
          ]"
        >
          <span
            :class="[
              'h-4 w-4 rounded-full border-2 flex items-center justify-center transition',
              checked ? 'border-primary-600' : 'border-border',
              active && 'ring-2 ring-primary-500/30',
            ]"
          >
            <span
              v-if="checked"
              class="h-2 w-2 rounded-full bg-primary-600"
            />
          </span>
          <span class="text-text">{{ opt.label }}</span>
        </label>

        <!-- Card -->
        <div
          v-else
          :class="[
            'relative flex items-start gap-3 cursor-pointer rounded-lg border p-3 transition',
            checked
              ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
              : 'border-border bg-surface hover:bg-surface-hover',
            active && 'ring-2 ring-primary-500/30',
            opt.disabled && 'opacity-50 cursor-not-allowed',
          ]"
        >
          <span class="flex-shrink-0 mt-0.5">
            <span
              :class="[
                'h-5 w-5 rounded-full border-2 flex items-center justify-center transition',
                checked ? 'border-primary-600' : 'border-border',
              ]"
            >
              <span
                v-if="checked"
                class="h-2.5 w-2.5 rounded-full bg-primary-600"
              />
            </span>
          </span>
          <span class="flex-1 min-w-0">
            <!-- Per-option slot lets the caller render rich content
                 (badges, extra status, etc.) while keeping the radio
                 dot + selection styling consistent. Falls back to
                 label + description from the options array. -->
            <slot name="option" :option="opt" :checked="checked" :active="active">
              <RadioGroupLabel
                as="span"
                class="block text-sm font-medium text-text"
              >
                {{ opt.label }}
              </RadioGroupLabel>
              <RadioGroupDescription
                v-if="opt.description"
                as="span"
                class="block text-xs text-text-tertiary mt-0.5"
              >
                {{ opt.description }}
              </RadioGroupDescription>
            </slot>
          </span>
        </div>
      </RadioGroupOption>
    </div>
  </RadioGroup>
</template>

<script setup>
import { computed } from 'vue'
import {
  RadioGroup,
  RadioGroupLabel,
  RadioGroupOption,
  RadioGroupDescription,
} from '@headlessui/vue'

const props = defineProps({
  modelValue: {
    type: [String, Number, Boolean, Object, null],
    default: null,
  },
  options: { type: Array, required: true },
  label: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  // 'card' (default) renders each option as a clickable card with title
  // + optional description. 'inline' renders as a horizontal row of
  // radio dots + labels for tighter forms.
  layout: {
    type: String,
    default: 'card',
    validator: (v) => ['card', 'inline'].includes(v),
  },
  // For layout='card': how many columns on sm+ breakpoints. 1 = stack.
  columns: { type: Number, default: 1 },
  containerClass: { type: String, default: '' },
})
const emit = defineEmits(['update:modelValue'])

const model = computed({
  get: () => props.modelValue,
  set: (v) => emit('update:modelValue', v),
})

const normalisedOptions = computed(() =>
  (props.options || []).map((o) => {
    if (o && typeof o === 'object' && 'value' in o) {
      return { disabled: false, description: '', ...o }
    }
    return { value: o, label: String(o), disabled: false, description: '' }
  }),
)
</script>
