<template>
  <LiveFunnelLayout
    title="Live traffic"
    subtitle="Client interfaces through agent and provider interface to the exit country, from the VPN byte counters. Updated every 5 seconds."
    :status="statusText"
    :error="error"
    tone="teal"
  >
    <template #icon><ArrowsRightLeftIcon /></template>
    <template #tiles><LiveSparkTile v-for="t in tiles" :key="t.label" v-bind="t" /></template>
    <template #left>
      <div class="lf-box">
        <div class="lf-box-h">Client interfaces <span class="k">Mbit/s</span></div>
        <table v-if="data.client_interfaces.length" class="lf-tbl">
          <tbody>
            <tr v-for="i in data.client_interfaces.slice(0, 12)" :key="i.agent + i.name">
              <td :class="{ dim: i.mbps < 0.01 }">{{ i.name }}<div class="sub">{{ protoLabel(i.protocol) }} · {{ i.agent }} · {{ i.active_peers }} active</div></td>
              <td>{{ fmt(i.mbps) }}</td>
            </tr>
          </tbody>
        </table>
        <div v-else class="lf-empty">No interface reported counters.</div>
      </div>
      <div class="lf-box">
        <div class="lf-box-h">Top clients <span class="k">Mbit/s</span></div>
        <table v-if="topClients.length" class="lf-tbl">
          <tbody>
            <tr v-for="c in topClients" :key="c.protocol + c.agent + c.name">
              <td>{{ c.name }}<div class="sub">{{ protoLabel(c.protocol) }} · {{ c.agent }} → {{ c.exit }}</div></td>
              <td>{{ fmt(c.mbps) }}</td>
            </tr>
          </tbody>
        </table>
        <div v-else class="lf-empty">No client routed through an exit right now.</div>
      </div>
    </template>
    <template #center>
      <canvas ref="fullCanvas" class="lf-canvas-full" aria-label="Live traffic funnel"></canvas>
      <div class="lf-legend">
        <span><span class="lf-dot" style="background: var(--teal)"></span>through an exit</span>
        <span><span class="lf-dot" style="background: var(--fg-3)"></span>direct (no exit)</span>
        <span><span class="lf-dot" style="background: rgb(var(--color-info-500))"></span>site-to-site</span>
        <span>particle size = throughput · split of an interface across providers follows its clients' exits</span>
      </div>
    </template>
    <template #right>
      <div class="lf-box">
        <div class="lf-box-h">Provider interfaces <span class="k">Mbit/s</span></div>
        <table v-if="data.provider_interfaces.length" class="lf-tbl">
          <tbody>
            <tr v-for="p in data.provider_interfaces" :key="p.agent + p.name">
              <td :class="{ dim: !p.busy }">{{ p.name }}<div class="sub">{{ p.agent }} · {{ p.busy }} of {{ p.exits }} exits carrying traffic</div></td>
              <td>{{ fmt(p.mbps) }}</td>
            </tr>
          </tbody>
        </table>
        <div v-else class="lf-empty">No provider interface reported counters.</div>
      </div>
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
            <tr v-for="x in data.site_to_site.slice(0, 8)" :key="x.agent + x.name">
              <td>{{ x.name }}<div class="sub">{{ x.agent }}</div></td>
              <td>{{ fmt(x.mbps) }}</td>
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
