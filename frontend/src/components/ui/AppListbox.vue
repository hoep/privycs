<!--
  AppListbox — shared single-select wrapper around Headless UI Listbox.

  Designed to replace native <select> with minimal callsite ceremony.
  The raw Headless UI Listbox markup is ~30 lines of nested
  Listbox/Button/Options/Option/transition; this wrapper collapses that
  to a single tag with v-model, options, and placeholder.

  Theme-token styled (bg-surface, border-border, text-text) so dark
  mode and skin switches work without per-callsite tweaks.

  v0.9.0.16 Headless-UI sweep phase 2: introduced to migrate 53 native
  <select> elements across the codebase. See web/public/docs/changelog.md
  for the release notes.
-->
<template>
  <Listbox v-model="model" :disabled="disabled" :multiple="multiple">
    <div class="relative">
      <ListboxButton
        ref="btnRef"
        :class="[
          'relative w-full cursor-pointer rounded-lg bg-surface py-2 pl-3 pr-10 text-left text-sm text-text border border-border',
          'focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 transition',
          disabled && 'opacity-50 cursor-not-allowed',
          buttonClass,
        ]"
        @click="schedulePosition"
        @keydown="schedulePosition"
      >
        <span :class="['block truncate', !selectedLabel && 'text-text-tertiary']">
          {{ selectedLabel || placeholder }}
        </span>
        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
          <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" aria-hidden="true" />
        </span>
      </ListboxButton>
      <!-- Options teleported to <body> with fixed positioning so they are never
           clipped by a parent's overflow (scrollable modals, cards, etc.). -->
      <Teleport to="body">
        <transition
          leave-active-class="transition ease-in duration-100"
          leave-from-class="opacity-100"
          leave-to-class="opacity-0"
        >
          <ListboxOptions
            class="fixed z-[9999] max-h-60 overflow-auto rounded-lg bg-surface py-1 text-sm shadow-lg ring-1 ring-border focus:outline-none"
            :style="menuStyle"
          >
            <ListboxOption
              v-for="opt in normalisedOptions"
              :key="String(opt.value)"
              :value="opt.value"
              :disabled="opt.disabled"
              as="template"
              v-slot="{ active, selected }"
            >
              <li
                :class="[
                  active ? 'bg-surface-hover text-text' : 'text-text',
                  opt.disabled && 'opacity-50 cursor-not-allowed',
                  'relative cursor-pointer select-none py-2 pl-10 pr-4',
                ]"
              >
                <span :class="['block truncate', selected ? 'font-semibold' : 'font-normal']">
                  {{ opt.label }}
                </span>
                <span
                  v-if="selected"
                  class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600"
                >
                  <CheckIcon class="h-5 w-5" aria-hidden="true" />
                </span>
              </li>
            </ListboxOption>
            <li
              v-if="normalisedOptions.length === 0"
              class="cursor-default select-none py-2 pl-3 pr-4 text-text-tertiary italic"
            >
              No options
            </li>
          </ListboxOptions>
        </transition>
      </Teleport>
    </div>
  </Listbox>
</template>

<script setup>
import { tr } from '@/i18n'
import { computed, ref, reactive, onMounted, onBeforeUnmount, nextTick } from 'vue'
import {
  Listbox,
  ListboxButton,
  ListboxOption,
  ListboxOptions,
} from '@headlessui/vue'
import { ChevronUpDownIcon, CheckIcon } from '@heroicons/vue/20/solid'

// Teleported-dropdown positioning. The options render on <body> (fixed), so we
// anchor them under the button via getBoundingClientRect, flip up when there's
// no room below, and clamp horizontally to the viewport. Recomputed on open and
// on scroll/resize so the panel tracks the trigger.
const btnRef = ref(null)
const menuStyle = reactive({ position: 'fixed', top: '-9999px', left: '0px', width: '0px' })
const MAX_MENU_H = 240 // matches max-h-60

function updatePosition() {
  const el = btnRef.value?.$el || btnRef.value
  if (!el || typeof el.getBoundingClientRect !== 'function') return
  const r = el.getBoundingClientRect()
  const gap = 4
  const w = r.width
  let left = r.left
  if (left + w > window.innerWidth - 8) left = window.innerWidth - 8 - w
  if (left < 8) left = 8
  const spaceBelow = window.innerHeight - r.bottom
  const openUp = spaceBelow < MAX_MENU_H + gap && r.top > spaceBelow
  menuStyle.position = 'fixed'
  menuStyle.left = `${left}px`
  menuStyle.width = `${w}px`
  if (openUp) {
    menuStyle.top = 'auto'
    menuStyle.bottom = `${window.innerHeight - r.top + gap}px`
  } else {
    menuStyle.bottom = 'auto'
    menuStyle.top = `${r.bottom + gap}px`
  }
}

// Position on the next frame after the button is toggled (Headless opens the
// panel synchronously; nextTick ensures the rect is current).
function schedulePosition() {
  nextTick(updatePosition)
  // a second pass next frame catches layout settling (e.g. inside a just-opened modal)
  requestAnimationFrame(updatePosition)
}

onMounted(() => {
  window.addEventListener('scroll', updatePosition, true)
  window.addEventListener('resize', updatePosition)
})
onBeforeUnmount(() => {
  window.removeEventListener('scroll', updatePosition, true)
  window.removeEventListener('resize', updatePosition)
})

const props = defineProps({
  // Accept any primitive or object as the model -- native <select> values
  // are always strings, but Vue's v-model on a wrapped component lets us
  // pass numbers / objects too if the migrated callsite was using string
  // coercion.
  modelValue: {
    type: [String, Number, Boolean, Object, null],
    default: null,
  },
  // Accept either an array of {value, label, disabled?} objects OR an
  // array of raw values (in which case the value is used as the label
  // too, mirroring `<option v-for="x in arr">{{ x }}</option>`).
  options: {
    type: Array,
    required: true,
  },
  placeholder: { type: String, default: tr('Select…') },
  disabled: { type: Boolean, default: false },
  buttonClass: { type: String, default: '' },
  // multiple=true lets the user toggle multiple options. modelValue must
  // be an array in that mode. Headless UI's Listbox handles the toggle
  // semantics natively when its :multiple prop is set.
  multiple: { type: Boolean, default: false },
})
const emit = defineEmits(['update:modelValue'])

const model = computed({
  get: () => props.modelValue,
  set: (v) => emit('update:modelValue', v),
})

// Normalise: turn raw values into {value, label} objects. We accept '' as
// a legitimate option value (= "no selection" sentinel) so we explicitly
// check the shape rather than truthiness.
const normalisedOptions = computed(() =>
  (props.options || []).map((o) => {
    if (o && typeof o === 'object' && 'value' in o) {
      return { disabled: false, ...o }
    }
    return { value: o, label: String(o), disabled: false }
  }),
)

// Find the label for the currently-selected value. Uses loose equality
// because native <select> emits strings even when the bound v-model is a
// number (e.g. `<option :value="1">` and v-model.number).
//
// In multiple mode, modelValue is an array. Show count if >1 (keeps the
// button compact); otherwise show the single selected label.
const selectedLabel = computed(() => {
  const v = props.modelValue
  if (props.multiple) {
    const arr = Array.isArray(v) ? v : []
    if (arr.length === 0) return ''
    if (arr.length === 1) {
      const found = normalisedOptions.value.find((o) => o.value == arr[0]) // eslint-disable-line eqeqeq
      return found?.label ?? ''
    }
    return tr('{0} selected', [arr.length])
  }
  const found = normalisedOptions.value.find((o) => o.value == v) // eslint-disable-line eqeqeq
  return found?.label ?? ''
})
</script>
