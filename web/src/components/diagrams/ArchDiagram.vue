<template>
  <div class="arch-diagram-wrapper my-8 rounded-2xl border overflow-hidden"
    :class="isDark ? 'border-gray-700 bg-gray-800/50' : 'border-gray-200 bg-white'"
    :style="{ padding: '16px 8px' }">
    <svg :viewBox="`0 0 ${width} ${height}`" :width="width" class="w-full h-auto" xmlns="http://www.w3.org/2000/svg">
      <defs>
        <marker id="arrowhead" markerWidth="6" markerHeight="4" refX="5.5" refY="2" orient="auto">
          <polygon :points="'0 0, 6 2, 0 4'" :fill="isDark ? '#94a3b8' : '#475569'" />
        </marker>
        <marker id="arrowhead-primary" markerWidth="6" markerHeight="4" refX="5.5" refY="2" orient="auto">
          <polygon :points="'0 0, 6 2, 0 4'" :fill="isDark ? '#5eead4' : '#0d9488'" />
        </marker>
        <filter id="node-shadow" x="-5%" y="-5%" width="110%" height="115%">
          <feDropShadow :dx="0" :dy="1" stdDeviation="2" :flood-color="isDark ? 'rgba(0,0,0,0.3)' : 'rgba(0,0,0,0.06)'" />
        </filter>
      </defs>

      <!-- Groups (background containers) -->
      <g v-for="group in groups" :key="group.id">
        <rect :x="group.x" :y="group.y" :width="group.w" :height="group.h" :rx="16"
          :fill="isDark ? 'rgba(30,41,55,0.5)' : 'rgba(243,244,246,0.8)'"
          :stroke="isDark ? '#374151' : '#e5e7eb'" stroke-width="1.5" stroke-dasharray="6 3" />
        <text :x="group.x + 10" :y="group.y + 16" :fill="isDark ? '#9ca3af' : '#6b7280'"
          font-size="8" font-weight="600" font-family="Inter, system-ui, sans-serif" text-transform="uppercase"
          letter-spacing="0.05em">{{ group.label }}</text>
      </g>

      <!-- Edges (connections) -->
      <g v-for="(edge, i) in edges" :key="'e'+i">
        <path :d="edge.path" fill="none"
          :stroke="edge.primary ? (isDark ? '#5eead4' : '#0d9488') : (isDark ? '#4b5563' : '#d1d5db')"
          :stroke-width="edge.primary ? 1.5 : 1"
          :stroke-dasharray="edge.dashed ? '6 4' : 'none'"
          :marker-end="edge.primary ? 'url(#arrowhead-primary)' : 'url(#arrowhead)'" />
        <text v-if="edge.label" :x="edge.labelX" :y="edge.labelY"
          :fill="isDark ? '#9ca3af' : '#6b7280'"
          font-size="8" font-family="Inter, system-ui, sans-serif" text-anchor="middle"
          :style="{ paintOrder: 'stroke', stroke: isDark ? '#1f2937' : '#ffffff', strokeWidth: 2.5 }">
          {{ edge.label }}
        </text>
      </g>

      <!-- Nodes -->
      <g v-for="node in nodes" :key="node.id" filter="url(#node-shadow)">
        <!-- Database cylinder shape -->
        <g v-if="node.shape === 'database'">
          <path :d="dbPath(node)" :fill="nodeFill(node)" :stroke="nodeStroke(node)" stroke-width="1" />
          <ellipse :cx="node.x + node.w/2" :cy="node.y + 10" :rx="node.w/2" :ry="10"
            :fill="nodeFill(node)" :stroke="nodeStroke(node)" stroke-width="1" />
        </g>
        <!-- Diamond decision shape -->
        <g v-else-if="node.shape === 'diamond'">
          <polygon :points="diamondPoints(node)" :fill="nodeFill(node)" :stroke="nodeStroke(node)" stroke-width="1" />
        </g>
        <!-- Default rounded rectangle -->
        <rect v-else :x="node.x" :y="node.y" :width="node.w" :height="node.h" :rx="node.rx || 12"
          :fill="nodeFill(node)" :stroke="nodeStroke(node)" stroke-width="1" />

        <!-- Icon (optional SVG path) -->
        <g v-if="node.icon" :transform="`translate(${node.x + 12}, ${node.y + node.h/2 - 8})`">
          <path :d="node.icon" :fill="iconFill(node)" fill-rule="evenodd" clip-rule="evenodd"
            transform="scale(0.67)" />
        </g>

        <!-- Node text -->
        <text :x="node.x + node.w/2" :y="node.y + node.h/2 + (node.subtitle ? -3 : 1)"
          :fill="isDark ? '#f3f4f6' : '#111827'"
          :font-size="node.fontSize || 11" font-weight="600" font-family="Inter, system-ui, sans-serif"
          text-anchor="middle" dominant-baseline="middle">
          {{ node.label }}
        </text>
        <text v-if="node.subtitle" :x="node.x + node.w/2" :y="node.y + node.h/2 + 9"
          :fill="isDark ? '#9ca3af' : '#6b7280'"
          font-size="8" font-family="Inter, system-ui, sans-serif"
          text-anchor="middle" dominant-baseline="middle">
          {{ node.subtitle }}
        </text>
      </g>
    </svg>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'

const props = defineProps({
  nodes: { type: Array, required: true },
  edges: { type: Array, default: () => [] },
  groups: { type: Array, default: () => [] },
  width: { type: Number, default: 800 },
  height: { type: Number, default: 500 }
})

const isDark = ref(document.documentElement.classList.contains('dark'))
let observer = null

onMounted(() => {
  observer = new MutationObserver(() => {
    isDark.value = document.documentElement.classList.contains('dark')
  })
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] })
})
onUnmounted(() => { if (observer) observer.disconnect() })

function nodeFill(node) {
  if (node.variant === 'primary') return isDark.value ? 'rgba(13,148,136,0.15)' : 'rgba(240,253,250,1)'
  if (node.variant === 'secondary') return isDark.value ? 'rgba(37,99,235,0.12)' : 'rgba(239,246,255,1)'
  if (node.variant === 'warning') return isDark.value ? 'rgba(245,158,11,0.12)' : 'rgba(255,251,235,1)'
  if (node.variant === 'danger') return isDark.value ? 'rgba(220,38,38,0.12)' : 'rgba(254,242,242,1)'
  if (node.variant === 'accent') return isDark.value ? 'rgba(139,92,246,0.12)' : 'rgba(245,243,255,1)'
  return isDark.value ? 'rgba(31,41,55,0.9)' : 'rgba(255,255,255,1)'
}

function nodeStroke(node) {
  if (node.variant === 'primary') return isDark.value ? '#0d9488' : '#0d9488'
  if (node.variant === 'secondary') return isDark.value ? '#3b82f6' : '#3b82f6'
  if (node.variant === 'warning') return isDark.value ? '#f59e0b' : '#f59e0b'
  if (node.variant === 'danger') return isDark.value ? '#ef4444' : '#ef4444'
  if (node.variant === 'accent') return isDark.value ? '#8b5cf6' : '#8b5cf6'
  return isDark.value ? '#4b5563' : '#d1d5db'
}

function iconFill(node) {
  if (node.variant === 'primary') return isDark.value ? '#5eead4' : '#0d9488'
  if (node.variant === 'secondary') return isDark.value ? '#93c5fd' : '#3b82f6'
  if (node.variant === 'warning') return isDark.value ? '#fcd34d' : '#f59e0b'
  if (node.variant === 'danger') return isDark.value ? '#fca5a5' : '#ef4444'
  if (node.variant === 'accent') return isDark.value ? '#c4b5fd' : '#8b5cf6'
  return isDark.value ? '#9ca3af' : '#6b7280'
}

function dbPath(node) {
  const { x, y, w, h } = node
  const rx = w / 2, ry = 10
  return `M${x},${y+ry} L${x},${y+h-ry} Q${x},${y+h} ${x+rx},${y+h} Q${x+w},${y+h} ${x+w},${y+h-ry} L${x+w},${y+ry}`
}

function diamondPoints(node) {
  const cx = node.x + node.w/2, cy = node.y + node.h/2
  const hw = node.w/2, hh = node.h/2
  return `${cx},${cy-hh} ${cx+hw},${cy} ${cx},${cy+hh} ${cx-hw},${cy}`
}
</script>
