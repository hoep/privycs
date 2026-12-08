<template>
  <div class="panel lf-card">
    <div class="ph">
      <span class="hl"><span class="gi"><ArrowsRightLeftIcon /></span> Live traffic</span>
      <span class="lf-right">
        <span class="lf-live" :class="{ bad: error }"><i></i>{{ statusText }}</span>
        <router-link to="/analytics/live-traffic" class="lf-btn">Full view</router-link>
      </span>
    </div>
    <canvas ref="cardCanvas" class="lf-canvas" aria-label="Live traffic funnel"></canvas>
    <div class="lf-tiles">
      <LiveSparkTile v-for="t in tiles" :key="t.label" v-bind="t" />
    </div>
  </div>
</template>

<script setup>
// Dashboard card: live traffic funnel (client interface -> agent -> provider
// interface -> exit country).
// The full view is the Analytics tab "Live traffic".
import { ref, onMounted } from 'vue'
import { ArrowsRightLeftIcon } from '@heroicons/vue/24/outline'
import { createFunnel, funnelLogo } from '@/composables/useLiveFunnel'
import { useLiveTraffic } from '@/composables/useLiveTraffic'
import LiveSparkTile from './LiveSparkTile.vue'

const live = useLiveTraffic()
const { data, hist, error, statusText, tiles, rings, flowPath, poll } = live
const cardCanvas = ref(null)

onMounted(() => {
  if (cardCanvas.value) live.attach(createFunnel(cardCanvas.value, live.funnelCfg(true, funnelLogo())), true)
})

defineExpose({ poll, data, hist, rings, flowPath, statusText })
</script>

<style scoped>
.lf-card { position: relative; min-width: 0; }
.lf-right { display: flex; align-items: center; gap: 10px; }
.lf-live { font-family: var(--mono); font-size: 11px; color: var(--teal); display: inline-flex; align-items: center; gap: 6px; white-space: nowrap; }
.lf-live i { width: 7px; height: 7px; border-radius: 50%; background: var(--teal); animation: lf-pulse 1.6s infinite; }
.lf-live.bad { color: var(--warn-fg); }
.lf-live.bad i { background: var(--warn-fg); animation: none; }
.lf-btn { font-size: 12px; font-weight: 500; border: 1px solid var(--line); color: var(--fg-2); border-radius: 6px; padding: 4px 10px; text-decoration: none; }
.lf-btn:hover { color: var(--teal); border-color: var(--teal); }
.lf-btn:focus-visible { outline: 2px solid var(--teal); outline-offset: 2px; }
.lf-canvas { display: block; width: 100%; height: 400px; }
.lf-tiles { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); border-top: 1px solid var(--line); }
@media (max-width: 640px) { .lf-tiles { grid-template-columns: repeat(2, minmax(0, 1fr)); } .lf-canvas { height: 320px; } }
@keyframes lf-pulse { 50% { opacity: .25; } }
@media (prefers-reduced-motion: reduce) { .lf-live i { animation: none; } }
</style>
