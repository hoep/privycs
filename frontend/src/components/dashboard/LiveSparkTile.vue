<template>
  <div class="lst">
    <div class="lst-k">{{ label }}</div>
    <div class="lst-v" :class="'c-' + color">
      {{ value }}<span v-if="unit" class="lst-u">{{ unit }}</span>
    </div>
    <svg v-if="path" class="lst-s" :viewBox="`0 0 ${W} ${H}`" preserveAspectRatio="none" aria-hidden="true">
      <path :d="area" class="lst-a" :class="'f-' + color" />
      <path :d="path" class="lst-l" :class="'s-' + color" />
      <circle :cx="endX" :cy="endY" r="2.4" :class="'f-' + color + ' lst-e'" />
    </svg>
    <div v-else class="lst-s lst-empty">collecting…</div>
    <div v-if="sub" class="lst-sub">{{ sub }}</div>
  </div>
</template>

<script setup>
// One live counter with a sparkline of its recent values (oldest first).
import { computed } from 'vue'

const props = defineProps({
  label: { type: String, required: true },
  value: { type: [String, Number], required: true },
  unit: { type: String, default: '' },
  sub: { type: String, default: '' },
  points: { type: Array, default: () => [] },
  color: { type: String, default: 'teal' }, // teal | danger | warn | info
})

const W = 120
const H = 30

const coords = computed(() => {
  const pts = props.points.map((v) => Number(v) || 0)
  if (pts.length < 2) return []
  const max = Math.max(...pts, 0.000001)
  return pts.map((v, i) => [(i / (pts.length - 1)) * (W - 4) + 2, H - 3 - (v / max) * (H - 7)])
})
const path = computed(() => coords.value.map((c, i) => `${i ? 'L' : 'M'}${c[0].toFixed(1)},${c[1].toFixed(1)}`).join(' '))
const area = computed(() => {
  const c = coords.value
  return c.length ? `${path.value} L${c[c.length - 1][0].toFixed(1)},${H} L${c[0][0].toFixed(1)},${H} Z` : ''
})
const endX = computed(() => (coords.value.length ? coords.value[coords.value.length - 1][0] : 0))
const endY = computed(() => (coords.value.length ? coords.value[coords.value.length - 1][1] : 0))
</script>

<style scoped>
.lst { padding: 10px 14px 8px; min-width: 0; border-right: 1px solid var(--line); }
.lst:last-child { border-right: 0; }
.lst-k { font-size: 10.5px; letter-spacing: .08em; text-transform: uppercase; color: var(--fg-3); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.lst-v { font-family: var(--mono); font-weight: 500; font-size: 17px; font-variant-numeric: tabular-nums; margin-top: 2px; white-space: nowrap; }
.lst-u { font-size: 11px; color: var(--fg-2); margin-left: 4px; }
.lst-s { display: block; width: 100%; height: 30px; margin-top: 4px; }
.lst-empty { font-size: 11px; color: var(--fg-3); line-height: 30px; }
.lst-sub { font-size: 11px; color: var(--fg-3); margin-top: 2px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.lst-l { fill: none; stroke-width: 1.5; vector-effect: non-scaling-stroke; }
.lst-a { opacity: .16; stroke: none; }
.c-teal { color: var(--teal); } .s-teal { stroke: var(--teal); } .f-teal { fill: var(--teal); }
.c-danger { color: var(--danger-fg); } .s-danger { stroke: var(--danger-fg); } .f-danger { fill: var(--danger-fg); }
.c-warn { color: var(--warn-fg); } .s-warn { stroke: var(--warn-fg); } .f-warn { fill: var(--warn-fg); }
.c-info { color: var(--fg); } .s-info { stroke: var(--fg-2); } .f-info { fill: var(--fg-2); }
</style>
