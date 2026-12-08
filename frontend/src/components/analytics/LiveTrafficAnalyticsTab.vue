<template>
  <LiveFunnelLayout
    title="Live traffic"
    subtitle="Clients through ingress and agent to their exit, from the VPN byte counters. Updated every 5 seconds."
    :status="statusText"
    :error="error"
    tone="teal"
  >
    <template #icon><ArrowsRightLeftIcon /></template>
    <template #tiles><LiveSparkTile v-for="t in tiles" :key="t.label" v-bind="t" /></template>
    <template #left>
      <div class="lf-box">
        <div class="lf-box-h">Top clients <span class="k">Mbit/s</span></div>
        <table v-if="topClients.length" class="lf-tbl">
          <tbody>
            <tr v-for="c in topClients" :key="c.protocol + c.agent + c.name">
              <td>{{ c.name }}<div class="sub">{{ protoLabel(c.protocol) }} · {{ c.agent }} → {{ c.exit_linked ? c.exit : 'no exit link' }}</div></td>
              <td>{{ fmt(c.mbps) }}</td>
            </tr>
          </tbody>
        </table>
        <div v-else class="lf-empty">No client traffic right now.</div>
      </div>
      <div class="lf-box">
        <div class="lf-box-h">Ingress <span class="k">Mbit/s</span></div>
        <table class="lf-tbl">
          <tbody>
            <tr v-for="i in data.ingress" :key="i.name">
              <td :class="{ dim: !i.mbps }">{{ protoLabel(i.name) }}<div class="sub">{{ i.count ? i.count + (i.name === 'site_to_site' ? ' peers' : ' clients') : 'no connection' }}</div></td>
              <td>{{ fmt(i.mbps) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
    <template #center>
      <canvas ref="fullCanvas" class="lf-canvas-full" aria-label="Live traffic funnel"></canvas>
      <div class="lf-legend">
        <span><span class="lf-dot" style="background: var(--teal)"></span>client with active exit link</span>
        <span><span class="lf-dot" style="background: var(--teal-2); opacity: .6"></span>client without exit link</span>
        <span><span class="lf-dot" style="background: var(--fg-2)"></span>site-to-site</span>
        <span>particle size = throughput</span>
      </div>
    </template>
    <template #right>
      <div class="lf-box">
        <div class="lf-box-h">Exits by country <span class="k">Mbit/s</span></div>
        <table v-if="data.exits.length" class="lf-tbl">
          <tbody>
            <tr v-for="e in data.exits.slice(0, 8)" :key="e.country">
              <td>{{ e.country }}<div class="sub">{{ e.busy }} of {{ e.exits }} carrying traffic</div></td>
              <td>{{ fmt(e.mbps) }}</td>
            </tr>
          </tbody>
        </table>
        <div v-else class="lf-empty">No exit reported counters.</div>
      </div>
      <div class="lf-box">
        <div class="lf-box-h">Site-to-site <span class="k">Mbit/s</span></div>
        <table v-if="data.site_to_site.length" class="lf-tbl">
          <tbody>
            <tr v-for="s in data.site_to_site.slice(0, 8)" :key="s.agent + s.name">
              <td>{{ s.name }}<div class="sub">{{ s.agent }}</div></td>
              <td>{{ fmt(s.mbps) }}</td>
            </tr>
          </tbody>
        </table>
        <div v-else class="lf-empty">No site-to-site peers.</div>
      </div>
    </template>
  </LiveFunnelLayout>
</template>

<script setup>
// Analytics tab "Live traffic": the large funnel with its side tables.
import { ref, computed, onMounted } from 'vue'
import { ArrowsRightLeftIcon } from '@heroicons/vue/24/outline'
import { createFunnel, funnelLogo } from '@/composables/useLiveFunnel'
import { useLiveTraffic } from '@/composables/useLiveTraffic'
import LiveSparkTile from '@/components/dashboard/LiveSparkTile.vue'
import LiveFunnelLayout from './LiveFunnelLayout.vue'

const live = useLiveTraffic()
const { data, error, statusText, tiles, fmt, protoLabel } = live
const topClients = computed(() => data.clients.slice(0, 8))
const fullCanvas = ref(null)

onMounted(() => {
  if (fullCanvas.value) live.attach(createFunnel(fullCanvas.value, live.funnelCfg(false, funnelLogo())), false)
})
</script>
