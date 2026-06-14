<template>
  <!--
    Console-styled range slider. Keeps the native <input type=range> for full
    keyboard / drag / a11y, but fully re-skins the track + thumb so there is no
    browser "system" chrome. The filled portion is driven by the value via a CSS
    custom property, so it themes (dark/light) through the design tokens.

      <AppSlider v-model.number="hours" :min="1" :max="72" :step="1" @change="..." />
  -->
  <input
    type="range"
    class="cs-slider"
    :style="{ '--pct': pct + '%' }"
    :min="min"
    :max="max"
    :step="step"
    :value="modelValue"
    :disabled="disabled"
    @input="$emit('update:modelValue', toNum($event.target.value))"
    @change="$emit('change', toNum($event.target.value))"
  />
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  modelValue: { type: [Number, String], default: 0 },
  min: { type: [Number, String], default: 0 },
  max: { type: [Number, String], default: 100 },
  step: { type: [Number, String], default: 1 },
  disabled: { type: Boolean, default: false },
})

defineEmits(['update:modelValue', 'change'])

const toNum = (v) => (v === '' || v === null ? 0 : Number(v))

const pct = computed(() => {
  const min = Number(props.min), max = Number(props.max)
  const val = Number(props.modelValue)
  if (max <= min) return 0
  return Math.min(100, Math.max(0, ((val - min) / (max - min)) * 100))
})
</script>

<style scoped>
.cs-slider {
  -webkit-appearance: none;
  appearance: none;
  width: 100%;
  height: 6px;
  border-radius: 999px;
  background: linear-gradient(to right, var(--teal) var(--pct), var(--line-2) var(--pct));
  outline: none;
  cursor: pointer;
}
.cs-slider:disabled { opacity: 0.5; cursor: not-allowed; }

/* WebKit thumb */
.cs-slider::-webkit-slider-thumb {
  -webkit-appearance: none;
  appearance: none;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: var(--teal);
  border: 2px solid var(--card);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.25);
  transition: transform .12s ease;
}
.cs-slider::-webkit-slider-thumb:hover { transform: scale(1.12); }
.cs-slider:focus-visible::-webkit-slider-thumb { box-shadow: 0 0 0 4px rgba(0, 205, 171, 0.25); }

/* Firefox */
.cs-slider::-moz-range-track {
  height: 6px;
  border-radius: 999px;
  background: var(--line-2);
}
.cs-slider::-moz-range-progress {
  height: 6px;
  border-radius: 999px;
  background: var(--teal);
}
.cs-slider::-moz-range-thumb {
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: var(--teal);
  border: 2px solid var(--card);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.25);
}
</style>
