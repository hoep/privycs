<template>
  <div class="seq-diagram-wrapper my-8 rounded-2xl border overflow-hidden"
    :class="isDark ? 'border-gray-700 bg-gray-800/50' : 'border-gray-200 bg-white'"
    :style="{ padding: '16px 8px' }">
    <svg :viewBox="`0 0 ${width} ${height}`" :width="width" class="w-full h-auto" xmlns="http://www.w3.org/2000/svg">
      <defs>
        <marker id="seq-arrow" markerWidth="5" markerHeight="4" refX="4.5" refY="2" orient="auto">
          <polygon points="0 0, 5 2, 0 4" :fill="isDark ? '#94a3b8' : '#475569'" />
        </marker>
        <marker id="seq-arrow-dashed" markerWidth="5" markerHeight="4" refX="4.5" refY="2" orient="auto">
          <polygon points="0 0, 5 2, 0 4" :fill="isDark ? '#6b7280' : '#9ca3af'" />
        </marker>
      </defs>

      <!-- Actor boxes (top) -->
      <g v-for="(actor, i) in actors" :key="'a'+i">
        <rect :x="actorX(i) - actorW/2" :y="8" :width="actorW" :height="28" rx="6"
          :fill="actor.primary ? (isDark ? 'rgba(13,148,136,0.15)' : '#f0fdfa') : (isDark ? 'rgba(31,41,55,0.9)' : '#fff')"
          :stroke="actor.primary ? '#0d9488' : (isDark ? '#4b5563' : '#d1d5db')" stroke-width="1" />
        <text :x="actorX(i)" :y="25" :fill="isDark ? '#f3f4f6' : '#111827'"
          font-size="10" font-weight="600" font-family="Inter, system-ui, sans-serif"
          text-anchor="middle" dominant-baseline="middle">{{ actor.label }}</text>
      </g>

      <!-- Timelines -->
      <g v-for="(actor, i) in actors" :key="'tl'+i">
        <line :x1="actorX(i)" :y1="36" :x2="actorX(i)" :y2="height - 8"
          :stroke="isDark ? '#374151' : '#e5e7eb'" stroke-width="1" stroke-dasharray="3 2" />
      </g>

      <!-- Loop blocks -->
      <g v-for="(loop, i) in loops" :key="'loop'+i">
        <rect :x="loop.x" :y="loop.y" :width="loop.w" :height="loop.h" rx="5"
          fill="none" :stroke="isDark ? '#4b5563' : '#d1d5db'" stroke-width="0.75" stroke-dasharray="4 2" />
        <rect :x="loop.x" :y="loop.y" :width="loopLabelWidth(loop.label)" height="14" rx="3"
          :fill="isDark ? '#374151' : '#f3f4f6'" :stroke="isDark ? '#4b5563' : '#d1d5db'" stroke-width="0.75" />
        <text :x="loop.x + 6" :y="loop.y + 10" :fill="isDark ? '#9ca3af' : '#6b7280'"
          font-size="8" font-weight="600" font-family="Inter, system-ui, sans-serif">{{ loop.label }}</text>
      </g>

      <!-- Notes -->
      <g v-for="(note, i) in notes" :key="'note'+i">
        <rect :x="note.x" :y="note.y" :width="note.w" :height="note.h || 20" rx="4"
          :fill="isDark ? 'rgba(37,99,235,0.08)' : '#eff6ff'"
          :stroke="isDark ? '#3b82f6' : '#bfdbfe'" stroke-width="0.75" />
        <text :x="note.x + note.w/2" :y="note.y + (note.h || 20)/2 + 1"
          :fill="isDark ? '#93c5fd' : '#2563eb'"
          font-size="8" font-family="Inter, system-ui, sans-serif" font-style="italic"
          text-anchor="middle" dominant-baseline="middle">{{ note.text }}</text>
      </g>

      <!-- Messages -->
      <g v-for="(msg, i) in messages" :key="'m'+i">
        <line :x1="msgX1(msg)" :y1="msg.y" :x2="msgX2(msg)" :y2="msg.y"
          :stroke="msg.dashed ? (isDark ? '#6b7280' : '#9ca3af') : (isDark ? '#94a3b8' : '#475569')"
          :stroke-width="msg.dashed ? 0.75 : 1"
          :stroke-dasharray="msg.dashed ? '4 2' : 'none'"
          :marker-end="msg.dashed ? 'url(#seq-arrow-dashed)' : 'url(#seq-arrow)'" />
        <text :x="(msgX1(msg) + msgX2(msg))/2" :y="msg.y - 4"
          :fill="isDark ? '#d1d5db' : '#374151'"
          font-size="9" font-family="'Fira Code', monospace" font-weight="400"
          text-anchor="middle">{{ msg.label }}</text>
      </g>
    </svg>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

const props = defineProps({
  actors: { type: Array, required: true },
  messages: { type: Array, default: () => [] },
  notes: { type: Array, default: () => [] },
  loops: { type: Array, default: () => [] },
  width: { type: Number, default: 800 },
  height: { type: Number, default: 500 },
  actorW: { type: Number, default: 100 }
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

function actorX(i) {
  const spacing = props.width / (props.actors.length + 1)
  return spacing * (i + 1)
}

function msgX1(msg) { return actorX(msg.from) }
function msgX2(msg) { return actorX(msg.to) - (msg.from < msg.to ? 4 : -4) }

function loopLabelWidth(label) {
  return Math.max(50, label.length * 5.5 + 12)
}
</script>
