<template>
  <!--
    Console-styled colour picker. A swatch button opens a Headless-UI Popover
    with a hex field + a grid of preset swatches — no native <input type=color>,
    so the OS colour dialog never appears. Themed via design tokens (dark/light).

      <AppColorPicker v-model="group.color" />
  -->
  <Popover class="relative inline-block">
    <PopoverButton
      :disabled="disabled"
      class="inline-flex items-center gap-2 rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-2.5 py-2 focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)] disabled:opacity-50 disabled:cursor-not-allowed"
    >
      <span class="h-5 w-5 rounded-[6px] border border-[var(--line)]" :style="{ background: isValid(modelValue) ? modelValue : 'transparent' }"></span>
      <span class="text-xs font-mono text-text uppercase">{{ modelValue || '—' }}</span>
      <ChevronDownIcon class="h-4 w-4 text-[var(--fg-4)]" />
    </PopoverButton>

    <transition
      enter-active-class="transition ease-out duration-100"
      enter-from-class="transform opacity-0 scale-95"
      enter-to-class="transform opacity-100 scale-100"
      leave-active-class="transition ease-in duration-75"
      leave-from-class="transform opacity-100 scale-100"
      leave-to-class="transform opacity-0 scale-95"
    >
      <PopoverPanel class="absolute z-[9999] mt-2 w-56 origin-top-left rounded-[12px] border border-border bg-surface p-3 shadow-xl">
        <label class="block text-[11.5px] font-medium text-[var(--fg-3)] mb-1.5">Hex</label>
        <input
          :value="modelValue"
          type="text"
          spellcheck="false"
          placeholder="#1f9d8b"
          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3 py-2 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
          @input="onHex($event.target.value)"
        />
        <div class="mt-3 grid grid-cols-8 gap-1.5">
          <button
            v-for="c in swatchList"
            :key="c"
            type="button"
            class="h-5 w-5 rounded-[6px] border border-[var(--line)] transition-transform hover:scale-110 focus:outline-none focus:ring-2 focus:ring-[rgba(0,205,171,0.35)]"
            :class="{ 'ring-2 ring-[var(--teal)]': sameColor(c, modelValue) }"
            :style="{ background: c }"
            :title="c"
            @click="$emit('update:modelValue', c)"
          ></button>
        </div>
      </PopoverPanel>
    </transition>
  </Popover>
</template>

<script setup>
import { computed } from 'vue'
import { Popover, PopoverButton, PopoverPanel } from '@headlessui/vue'
import { ChevronDownIcon } from '@heroicons/vue/24/outline'

const props = defineProps({
  modelValue: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  // Optional preset palette; falls back to a sensible default set.
  swatches: { type: Array, default: () => [] },
})

const emit = defineEmits(['update:modelValue'])

const DEFAULT_SWATCHES = [
  '#00cdab', '#2563eb', '#6366f1', '#8b5cf6', '#ec4899', '#ef4444', '#f59e0b', '#10b981',
  '#88171a', '#ea7e20', '#14b8a6', '#0ea5e9', '#64748b', '#334155', '#e2e8f0', '#ffffff',
]

const swatchList = computed(() => (props.swatches.length ? props.swatches : DEFAULT_SWATCHES))

const isValid = (c) => typeof c === 'string' && /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.test(c)
const sameColor = (a, b) => typeof a === 'string' && typeof b === 'string' && a.toLowerCase() === b.toLowerCase()

const onHex = (v) => {
  let s = v.trim()
  if (s && !s.startsWith('#')) s = '#' + s
  emit('update:modelValue', s)
}
</script>
