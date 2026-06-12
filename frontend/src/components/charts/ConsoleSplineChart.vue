<template>
  <svg
    :viewBox="`0 0 ${width} ${height}`"
    preserveAspectRatio="none"
    class="console-spline"
    style="width:100%;height:100%;display:block;overflow:visible"
  >
    <defs>
      <linearGradient
        v-for="s in resolvedSeries"
        v-show="s.area"
        :id="s.gradId"
        :key="s.gradId"
        x1="0"
        y1="0"
        x2="0"
        y2="1"
      >
        <stop offset="0" :stop-color="s.areaTop" />
        <stop offset="1" :stop-color="s.areaBottom" />
      </linearGradient>
    </defs>

    <!-- horizontal grid lines -->
    <line
      v-for="(g, gi) in gridYs"
      :key="'g' + gi"
      :x1="0"
      :y1="g"
      :x2="width"
      :y2="g"
      stroke="var(--line)"
      stroke-width="1"
    />

    <!-- area fills first, then stroke on top -->
    <template v-for="s in resolvedSeries" :key="s.key">
      <path v-if="s.area" :d="s.areaPath" :fill="`url(#${s.gradId})`" />
      <path
        :d="s.linePath"
        fill="none"
        :stroke="s.stroke"
        :stroke-width="s.strokeWidth"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </template>
  </svg>
</template>

<script setup>
/*
 * ConsoleSplineChart — console-kit SVG line/area chart that draws SMOOTH
 * splines (Catmull-Rom -> cubic bezier) through the data points instead of
 * straight polyline segments. The curve passes through every supplied value
 * exactly; only the segments between points are smoothed, so no data is
 * distorted. Used by the dashboard bandwidth chart, the per-site mini charts,
 * and the site-health latency graph.
 */
import { computed } from 'vue'

const props = defineProps({
  // Each series: { values:number[], stroke:string, area?:bool, strokeWidth?:number, areaColor?:string }
  series: { type: Array, required: true },
  width: { type: Number, default: 800 },
  height: { type: Number, default: 220 },
  // y-domain; if omitted, derived from the data with a small headroom margin
  min: { type: Number, default: null },
  max: { type: Number, default: null },
  // pad the top so the peak does not touch the edge (fraction of range)
  headroom: { type: Number, default: 0.12 },
  // number of interior grid lines (0 = none)
  gridLines: { type: Number, default: 0 },
  // tension 0 = Catmull-Rom; higher = looser
  tension: { type: Number, default: 0 },
})

let uid = 0
function nextId() {
  uid += 1
  return `csg-${Math.round((props.width + props.height) * 1000) + uid}`
}

const domain = computed(() => {
  let lo = props.min
  let hi = props.max
  if (lo === null || hi === null) {
    const all = props.series.flatMap((s) => s.values || [])
    const dlo = all.length ? Math.min(...all) : 0
    const dhi = all.length ? Math.max(...all) : 1
    if (lo === null) lo = dlo
    if (hi === null) hi = dhi
  }
  if (hi === lo) hi = lo + 1
  const pad = (hi - lo) * props.headroom
  return { lo: lo - pad * 0.15, hi: hi + pad }
})

function toPoints(values) {
  const { lo, hi } = domain.value
  const n = values.length
  if (n === 0) return []
  return values.map((v, i) => {
    const x = n === 1 ? props.width / 2 : (i / (n - 1)) * props.width
    const y = props.height - ((v - lo) / (hi - lo)) * props.height
    return [x, y]
  })
}

// Catmull-Rom -> cubic bezier path string
function splinePath(pts) {
  if (pts.length === 0) return ''
  if (pts.length === 1) return `M${pts[0][0]},${pts[0][1]}`
  const t = (1 - props.tension) / 6
  let d = `M${pts[0][0].toFixed(2)},${pts[0][1].toFixed(2)}`
  for (let i = 0; i < pts.length - 1; i++) {
    const p0 = pts[i - 1] || pts[i]
    const p1 = pts[i]
    const p2 = pts[i + 1]
    const p3 = pts[i + 2] || pts[i + 1]
    const c1x = p1[0] + (p2[0] - p0[0]) * t
    const c1y = p1[1] + (p2[1] - p0[1]) * t
    const c2x = p2[0] - (p3[0] - p1[0]) * t
    const c2y = p2[1] - (p3[1] - p1[1]) * t
    d += `C${c1x.toFixed(2)},${c1y.toFixed(2)} ${c2x.toFixed(2)},${c2y.toFixed(2)} ${p2[0].toFixed(2)},${p2[1].toFixed(2)}`
  }
  return d
}

const resolvedSeries = computed(() =>
  props.series.map((s, idx) => {
    const pts = toPoints(s.values || [])
    const linePath = splinePath(pts)
    const last = pts[pts.length - 1] || [0, props.height]
    const first = pts[0] || [0, props.height]
    const areaPath = pts.length
      ? `${linePath}L${last[0].toFixed(2)},${props.height}L${first[0].toFixed(2)},${props.height}Z`
      : ''
    const base = s.areaColor || s.stroke
    return {
      key: `s${idx}`,
      gradId: nextId(),
      stroke: s.stroke,
      strokeWidth: s.strokeWidth || 2,
      area: !!s.area,
      areaTop: toRgba(base, 0.3),
      areaBottom: toRgba(base, 0),
      linePath,
      areaPath,
    }
  }),
)

const gridYs = computed(() => {
  const n = props.gridLines
  if (!n) return []
  const out = []
  for (let i = 1; i <= n; i++) out.push((props.height * i) / (n + 1))
  return out
})

// accept #hex / rgb()/ var(); for var() we cannot interpolate alpha, so fall
// back to a teal-ish translucent stop only when a raw color is given.
function toRgba(color, alpha) {
  if (!color) return `rgba(0,205,171,${alpha})`
  if (color.startsWith('#')) {
    const h = color.replace('#', '')
    const f = h.length === 3 ? h.split('').map((c) => c + c).join('') : h
    const r = parseInt(f.slice(0, 2), 16)
    const g = parseInt(f.slice(2, 4), 16)
    const b = parseInt(f.slice(4, 6), 16)
    return `rgba(${r},${g},${b},${alpha})`
  }
  if (color.startsWith('rgb(')) {
    return color.replace('rgb(', 'rgba(').replace(')', `,${alpha})`)
  }
  // var(...) or named — emit as-is for the top stop, transparent for bottom
  return alpha === 0 ? 'transparent' : color
}
</script>
