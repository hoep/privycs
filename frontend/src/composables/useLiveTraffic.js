/**
 * Live traffic data for the dashboard card and the Analytics "Live traffic"
 * tab: polls GET /api/v1/live/traffic-funnel every 5 s while the component
 * is mounted and feeds particles to the attached funnels.
 */
import { ref, reactive, computed, onMounted, onBeforeUnmount } from 'vue'
import { apiRequest } from '@/config/api'
import { weightedPick, formatMbps } from '@/composables/useLiveFunnel'

export const POLL_MS = 5000
const HISTORY = 180 // 15 min of 5 s polls
export const PROTO = { wireguard: 'WireGuard', amneziawg: 'AmneziaWG', ipsec: 'IPSec', openvpn: 'OpenVPN', site_to_site: 'Site-to-site' }
const NO_LINK = 'No exit link'
const OTHER = 'Other exits'
const S2S = 'Site-to-site'

export function useLiveTraffic() {
  const data = reactive({
    clients_mbps: 0, s2s_mbps: 0, exits_mbps: 0, client_count: 0, exit_count: 0, exit_busy: 0,
    clients: [], ingress: [], agents: [], exits: [], site_to_site: [], series: [], series_peak_mbps: 0,
  })
  const hist = reactive({ clients: [], busy: [] })
  const error = ref(false)
  const lastOk = ref(0)
  const now = ref(Date.now())
  const funnels = new Set()
  let pollTimer = 0, spawnTimer = 0, clockTimer = 0

  const fmt = formatMbps
  const protoLabel = (p) => PROTO[p] || p
  const peak = computed(() => Math.max(data.series_peak_mbps || 0, data.clients_mbps || 0, ...data.series.map((p) => p.clients_mbps || 0), 0.001))

  const statusText = computed(() => {
    if (error.value) return 'live data unavailable'
    if (!lastOk.value) return 'connecting…'
    const s = Math.max(0, Math.round((now.value - lastOk.value) / 1000))
    return s < 2 ? 'live' : `live · ${s} s ago`
  })

  const tiles = computed(() => [
    { label: 'Clients → exits', value: fmt(data.clients_mbps), unit: 'Mbit/s', color: 'teal',
      points: [...data.series.map((p) => p.clients_mbps), data.clients_mbps], sub: `peak 15 min ${fmt(peak.value)}` },
    { label: 'Site-to-site', value: fmt(data.s2s_mbps), unit: 'Mbit/s', color: 'info',
      points: [...data.series.map((p) => p.s2s_mbps), data.s2s_mbps], sub: `${data.site_to_site.length} peers` },
    { label: 'Clients with traffic', value: String(data.client_count), color: 'teal', points: hist.clients,
      sub: `${data.ingress.filter((i) => i.mbps > 0 && i.name !== 'site_to_site').length} protocols active` },
    { label: 'Exits carrying traffic', value: String(data.exit_busy), color: 'teal', points: hist.busy,
      sub: `of ${data.exit_count} reporting` },
  ])

  function rings() {
    const exits = data.exits.filter((e) => e.busy > 0).slice(0, 6).map((e) => e.country)
    return [
      { name: 'CLIENTS', nodes: data.clients.slice(0, 10).map((c) => c.name.slice(0, 18)) },
      { name: 'INGRESS', nodes: Object.values(PROTO) },
      { name: 'AGENT', nodes: data.agents.map((a) => a.name) },
      { name: 'EGRESS', nodes: [...exits, OTHER, S2S, NO_LINK] },
    ]
  }

  function egressOf(c, exitNodes) {
    if (!c.exit_linked) return NO_LINK
    return exitNodes.includes(c.exit_country) ? c.exit_country : OTHER
  }

  function spawnOne(f) {
    const pool = [
      ...data.clients.map((c) => ({ c, w: Math.max(c.mbps, 0.005) })),
      ...data.site_to_site.filter((s) => s.mbps > 0).map((s) => ({ s, w: Math.max(s.mbps, 0.005) })),
    ]
    if (!pool.length) return
    const it = weightedPick(pool, (x) => x.w)
    if (it.s) {
      f.add({ path: [null, S2S, it.s.agent, S2S], stop: 4, color: 'fg2', size: Math.min(6, 1.2 + Math.sqrt(it.s.mbps) * 1.6), flash: 0.3 })
      return
    }
    const c = it.c
    const shown = data.clients.slice(0, 10)
    const idx = shown.indexOf(c)
    const a0 = idx >= 0 ? -Math.PI / 2 + ((idx + 0.5) / shown.length) * Math.PI * 2 : undefined
    f.add({ a0, path: [null, PROTO[c.protocol], c.agent, egressOf(c, rings()[3].nodes)], stop: 4,
      color: c.exit_linked ? 'teal' : 'teal2', alpha: c.exit_linked ? 0.9 : 0.55,
      size: Math.min(6, 1.1 + Math.sqrt(c.mbps) * 2.2), flash: 0.3 })
  }

  // Particles per second follow the live throughput.
  function spawnTick() {
    const total = (data.clients_mbps || 0) + (data.s2s_mbps || 0)
    if (total <= 0) return
    const perSec = 3 + 30 * Math.min(1, total / Math.max(peak.value, 1))
    for (const f of funnels) {
      let n = (perSec / 10) * (f.compact ? 0.6 : 1)
      while (n > 0) {
        if (n >= 1 || Math.random() < n) spawnOne(f)
        n -= 1
      }
    }
  }

  function funnelCfg(compact, logo) {
    return {
      compact, rings, logo, labels: compact ? [2, 3] : [0, 1, 2, 3],
      dust: () => 60 + data.client_count * 8,
      nodeColor: (l, n) => (n === S2S && (l === 1 || l === 3) ? 'fg2' : l === 3 && n === NO_LINK ? 'fg3' : 'teal'),
      nodeDim: (l, n) => l === 1 && !(data.ingress.find((i) => PROTO[i.name] === n)?.mbps > 0),
      center: () => ({ value: fmt(data.clients_mbps), unit: 'Mbit/s', label: 'CLIENTS → EXITS', frac: data.clients_mbps / peak.value, color: 'teal' }),
    }
  }

  async function poll() {
    if (typeof document !== 'undefined' && document.hidden) return
    try {
      const r = await apiRequest('/api/v1/live/traffic-funnel')
      if (!r || typeof r !== 'object') throw new Error('empty response')
      Object.assign(data, { clients: [], ingress: [], agents: [], exits: [], site_to_site: [], series: [] }, r)
      hist.clients = [...hist.clients, data.client_count].slice(-HISTORY)
      hist.busy = [...hist.busy, data.exit_busy].slice(-HISTORY)
      error.value = false
      lastOk.value = Date.now()
    } catch {
      error.value = true
    }
  }

  /** Attach a funnel (marked compact or not) to receive particles. */
  function attach(f, compact) {
    if (!f) return
    f.compact = compact
    funnels.add(f)
  }

  onMounted(() => {
    poll()
    pollTimer = setInterval(poll, POLL_MS)
    spawnTimer = setInterval(spawnTick, 100)
    clockTimer = setInterval(() => { now.value = Date.now() }, 1000)
  })
  onBeforeUnmount(() => {
    clearInterval(pollTimer)
    clearInterval(spawnTimer)
    clearInterval(clockTimer)
    for (const f of funnels) f.destroy()
    funnels.clear()
  })

  return { data, hist, error, statusText, tiles, rings, funnelCfg, attach, poll, fmt, protoLabel }
}
