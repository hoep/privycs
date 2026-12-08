<template>
  <LiveFunnelLayout
    title="Attacks live"
    subtitle="Suricata alerts by category and target, and the bans that followed (Suricata auto-ban and CrowdSec). Updated every 5 seconds."
    :status="statusText"
    :error="error"
    tone="danger"
  >
    <template #icon><ShieldExclamationIcon /></template>
    <template #tiles><LiveSparkTile v-for="t in tiles" :key="t.label" v-bind="t" /></template>
    <template #left>
      <div class="lf-box">
        <div class="lf-box-h">Top signatures <span class="k">1 h</span></div>
        <table v-if="stats.signatures.length" class="lf-tbl">
          <tbody>
            <tr v-for="s in stats.signatures.slice(0, 7)" :key="s.name"><td>{{ shortSig(s.name) }}</td><td>{{ s.count }}</td></tr>
          </tbody>
        </table>
        <div v-else class="lf-empty">No alerts in the last hour.</div>
      </div>
      <div class="lf-box">
        <div class="lf-box-h">Targeted services <span class="k">1 h</span></div>
        <table v-if="stats.ports.length" class="lf-tbl">
          <tbody>
            <tr v-for="p in stats.ports" :key="p.name"><td>{{ p.name }}</td><td>{{ p.count }}</td></tr>
          </tbody>
        </table>
        <div v-else class="lf-empty">No alerts in the last hour.</div>
      </div>
    </template>
    <template #center>
      <canvas ref="fullCanvas" class="lf-canvas-full" aria-label="Live attack funnel"></canvas>
      <div class="lf-legend">
        <span><span class="lf-dot" style="background: var(--warn-fg)"></span>alert only (larger = high or critical)</span>
        <span><span class="lf-dot" style="background: var(--danger-fg)"></span>banned</span>
        <span><span class="lf-dot" style="background: var(--teal)"></span>whitelisted</span>
        <span>alert-only particles stop at RESPONSE; banned sources fall into the centre</span>
      </div>
    </template>
    <template #right>
      <div class="lf-box">
        <div class="lf-box-h">Latest bans <span class="k">live</span></div>
        <div v-if="feed.length" class="lf-feed">
          <div v-for="b in feed" :key="b.origin + b.id" class="lf-feed-row">
            <time>{{ hhmm(b.t) }}</time>
            <span><b>{{ b.ip }}</b> → {{ b.agent }} · {{ b.origin === 'crowdsec' ? 'CrowdSec' : 'Suricata' }}<template v-if="b.duration"> · {{ b.duration }}</template>
              <div class="sub">{{ shortSig(b.reason) }}</div></span>
          </div>
        </div>
        <div v-else class="lf-empty">No bans in the last hour.</div>
      </div>
      <div class="lf-box">
        <div class="lf-box-h">Alerts by agent <span class="k">1 h</span></div>
        <table class="lf-tbl">
          <tbody>
            <tr v-for="a in stats.agents" :key="a.name"><td>{{ a.name }}</td><td>{{ a.count }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>
  </LiveFunnelLayout>
</template>

<script setup>
// Analytics tab "Attacks live": the large funnel with signatures, services,
// the ban feed and alerts by agent.
import { ref, onMounted } from 'vue'
import { ShieldExclamationIcon } from '@heroicons/vue/24/outline'
import { createFunnel, funnelLogo } from '@/composables/useLiveFunnel'
import { useLiveAttacks, shortSig } from '@/composables/useLiveAttacks'
import LiveSparkTile from '@/components/dashboard/LiveSparkTile.vue'
import LiveFunnelLayout from './LiveFunnelLayout.vue'

const live = useLiveAttacks()
const { stats, feed, error, statusText, tiles } = live
const hhmm = (t) => new Date(t).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' })
const fullCanvas = ref(null)

onMounted(() => {
  if (fullCanvas.value) live.attach(createFunnel(fullCanvas.value, live.funnelCfg(false, funnelLogo())), false)
})
</script>
