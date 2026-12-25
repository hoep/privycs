<template>
  <div class="stab-root">
    <div v-if="!hasData" class="empty-state">
      <svg fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 17v-2m3 2v-4m3 4v-6m2 10H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
      </svg>
      <p class="empty-title">No Connection History</p>
      <p class="empty-subtitle">Peer uptime heatmap will appear here</p>
    </div>

    <template v-else>
      <div class="heat-wrap">
        <div class="heat-grid">
          <div v-for="(row, pi) in matrix.rows" :key="pi" class="heat-row">
            <div class="ru" :title="row.peer">{{ row.peer }}</div>
            <div
              v-for="(cell, ci) in row.cells"
              :key="ci"
              class="heat-cell"
              :class="cell.cls"
              :title="cell.title"
            ></div>
          </div>

          <div class="heat-xrow">
            <span class="xpad"></span>
            <div class="heat-xlabels">
              <span v-for="(t, ti) in matrix.xLabels" :key="ti" class="heat-xl">{{ t }}</span>
            </div>
          </div>
        </div>
      </div>

      <div class="heat-legend">
        <i class="up">Connected</i>
        <i class="down">Disconnected</i>
        <i class="none">No data</i>
      </div>
      <div v-if="isTruncated" class="trunc">Showing top {{ maxPeers }} of {{ totalPeers }} peers (by activity)</div>
    </template>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { showTime } from '@/utils/dateTime'
import { computed } from 'vue'

const props = defineProps({
  data: {
    type: Array,
    required: true
  },
  timeRange: {
    type: String,
    default: '1h'
  }
})

const maxPeers = 15

const hasData = computed(() => props.data && props.data.length > 0)

const totalPeers = computed(() => {
  if (!props.data || props.data.length === 0) return 0
  return new Set(props.data.map(p => p.peer_id)).size
})

const isTruncated = computed(() => totalPeers.value > maxPeers)

const fmtTime = (t) =>
  showTime(t, { seconds: false })

// Build the peers x time matrix as CSS-grid rows (analogous to the Access Matrix
// heatmap on the Access Control page). Each cell is connected / disconnected /
// no-data, coloured via the .heat-cell classes. LOGIC UNCHANGED vs the prior
// ECharts version: same timestamp/peer extraction, same is_connected lookup,
// same top-N truncation by peer_id.
const matrix = computed(() => {
  if (!props.data || props.data.length === 0) return { rows: [], xLabels: [] }

  const tsSet = new Set()
  const peerMap = new Map() // peer_id -> peer_name
  props.data.forEach(p => {
    tsSet.add(new Date(p.timestamp).getTime())
    if (!peerMap.has(p.peer_id)) peerMap.set(p.peer_id, p.peer_name)
  })

  const timestamps = Array.from(tsSet).sort((a, b) => a - b)
  const peerIds = Array.from(peerMap.keys()).sort((a, b) => a - b).slice(0, maxPeers)

  const lookup = new Map()
  props.data.forEach(p => {
    lookup.set(`${new Date(p.timestamp).getTime()}_${p.peer_id}`, p.is_connected ? 1 : 0)
  })

  // Thin the x-axis labels (keep one cell per timestamp for alignment, but only
  // render text every Nth column so long ranges stay readable).
  const n = timestamps.length
  let step = 1
  if (n > 48) step = Math.ceil(n / 12)
  else if (n > 24) step = 3
  else if (n > 12) step = 2
  const xLabels = timestamps.map((t, i) => (i % step === 0 ? fmtTime(t) : ''))

  const rows = peerIds.map(id => ({
    peer: peerMap.get(id),
    cells: timestamps.map(t => {
      const v = lookup.get(`${t}_${id}`)
      const cls = v === 1 ? 'up' : v === 0 ? 'down' : ''
      const state = v === 1 ? tr('Connected') : v === 0 ? tr('Disconnected') : tr('No data')
      return { cls, title: `${peerMap.get(id)} — ${fmtTime(t)}: ${state}` }
    })
  }))

  return { rows, xLabels }
})
</script>

<style scoped>
.stab-root {
  height: 100%;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.heat-wrap {
  overflow: auto;
  flex: 1;
  min-height: 0;
  border: 1px solid var(--line);
  border-radius: 14px;
  background: var(--surface-2);
  padding: 14px;
}
:global(body.light) .heat-wrap { background: #f6faf9; }

.heat-grid {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: max-content;
}
.heat-row { display: flex; align-items: center; gap: 3px; }
.heat-row .ru {
  width: 150px;
  flex: none;
  font-family: var(--mono);
  font-size: 10.5px;
  color: var(--fg-3);
  text-align: right;
  padding-right: 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.heat-cell {
  width: 14px;
  height: 14px;
  border-radius: 3px;
  flex: none;
  background: var(--surface-3);
}
.heat-cell.up { background: #16c79a; }
.heat-cell.down { background: #e0524d; }

.heat-xrow { display: flex; align-items: flex-start; gap: 3px; margin-top: 8px; }
.heat-xrow .xpad { width: 150px; flex: none; }
.heat-xlabels { display: flex; gap: 3px; }
.heat-xl {
  width: 14px;
  flex: none;
  writing-mode: vertical-rl;
  transform: rotate(180deg);
  font-family: var(--mono);
  font-size: 9px;
  color: var(--fg-3);
  white-space: nowrap;
  height: 64px;
  overflow: hidden;
  line-height: 14px;
}

.heat-legend {
  display: flex;
  gap: 16px;
  margin-top: 12px;
  justify-content: center;
  font-family: var(--mono);
  font-size: 11px;
  color: var(--fg-3);
  flex-wrap: wrap;
}
.heat-legend i { display: inline-flex; align-items: center; gap: 6px; }
.heat-legend i::before {
  content: "";
  width: 11px;
  height: 11px;
  border-radius: 3px;
  background: var(--surface-3);
}
.heat-legend .up::before { background: #16c79a; }
.heat-legend .down::before { background: #e0524d; }

.trunc {
  font-family: var(--mono);
  font-size: 10px;
  color: var(--fg-4);
  text-align: center;
  margin-top: 8px;
}

.empty-state {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: var(--fg-4);
}
.empty-state svg { width: 34px; height: 34px; opacity: .5; }
.empty-title { font-size: 13px; font-weight: 600; color: var(--fg-3); }
.empty-subtitle { font-size: 11.5px; color: var(--fg-4); }
</style>
