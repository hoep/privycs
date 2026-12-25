/**
 * Live traffic data for the dashboard card and the Analytics "Live traffic"
 * tab: polls GET /api/v1/live/traffic-funnel every 5 s while the component
 * is mounted and feeds particles to the attached funnels.
 *
 * Rings: client interface -> agent -> provider interface -> exit country.
 * Particles follow the measured flows between them (the gateway splits an
 * interface across providers by its clients' exit links).
 */
import { tr } from '@/i18n'
import { ref, reactive, computed, onMounted, onBeforeUnmount } from 'vue'
import { apiRequest } from '@/config/api'
import { weightedPick, formatMbps } from '@/composables/useLiveFunnel'

export const POLL_MS = 5000
const HISTORY = 180 // 15 min of 5 s polls
const IDLE_MBPS = 0.01
const MAX_IFACES = 12
const MAX_COUNTRIES = 6
export const PROTO = { wireguard: 'WireGuard', amneziawg: 'AmneziaWG', ipsec: 'IPSec', openvpn: 'OpenVPN', site_to_site: 'Site-to-site' }
const DIRECT = 'Direct'
const S2S = 'Site-to-site'
const OTHER = 'Other'

export function useLiveTraffic() {
  const data = reactive({
    clients_mbps: 0, s2s_mbps: 0, exits_mbps: 0, client_count: 0, exit_count: 0, exit_busy: 0,
    clients: [], ingress: [], agents: [], exits: [], site_to_site: [], series: [], series_peak_mbps: 0,
    client_interfaces: [], provider_interfaces: [], flows: [],
  })
  const hist = reactive({ ifaces: [], busy: [] })
  const error = ref(false)
  const lastOk = ref(0)
  const now = ref(Date.now())
  const funnels = new Set()
  let pollTimer = 0, spawnTimer = 0, clockTimer = 0

  const fmt = formatMbps
  const protoLabel = (p) => PROTO[p] || p
  const peak = computed(() => Math.max(data.series_peak_mbps || 0, data.clients_mbps || 0, ...data.series.map((p) => p.clients_mbps || 0), 0.001))
  const activeIfaces = computed(() => data.client_interfaces.filter((i) => i.mbps >= IDLE_MBPS).length)
  const flowTotal = computed(() => data.flows.reduce((s, f) => s + f.mbps, 0))

  // An interface or provider name is shown alone unless it exists on more
  // than one agent.
  function labeller(list) {
    const count = {}
    for (const x of list) count[x.name] = (count[x.name] || 0) + 1
    return (name, agent) => (count[name] > 1 ? `${name}@${agent}` : name)
  }
  const ifaceLabel = computed(() => labeller(data.client_interfaces))
  const providerLabel = computed(() => labeller(data.provider_interfaces))

  const statusText = computed(() => {
    if (error.value) return tr('live data unavailable')
    if (!lastOk.value) return 'connecting…'
    const s = Math.max(0, Math.round((now.value - lastOk.value) / 1000))
    return s < 2 ? 'live' : tr('live · {0} s ago', [s])
  })

  const tiles = computed(() => [
    { label: tr('Clients → exits'), value: fmt(data.clients_mbps), unit: 'Mbit/s', color: 'teal',
      points: [...data.series.map((p) => p.clients_mbps), data.clients_mbps], sub: tr('peak 15 min {0}', [fmt(peak.value)]) },
    { label: tr('Site-to-site'), value: fmt(data.s2s_mbps), unit: 'Mbit/s', color: 'info',
      points: [...data.series.map((p) => p.s2s_mbps), data.s2s_mbps], sub: tr('{0} peers', [data.site_to_site.length]) },
    { label: tr('Active interfaces'), value: String(activeIfaces.value), color: 'teal', points: hist.ifaces,
      sub: tr('of {0} client interfaces', [data.client_interfaces.length]) },
    { label: tr('Exits carrying traffic'), value: String(data.exit_busy), color: 'teal', points: hist.busy,
      sub: tr('of {0} reporting', [data.exit_count]) },
  ])

  function countries() {
    return data.exits.filter((e) => e.busy > 0).slice(0, MAX_COUNTRIES).map((e) => e.country)
  }

  function rings() {
    const il = ifaceLabel.value, pl = providerLabel.value
    return [
      { name: tr('INTERFACES'), nodes: data.client_interfaces.slice(0, MAX_IFACES).map((i) => il(i.name, i.agent)) },
      { name: tr('AGENT'), nodes: data.agents.map((a) => a.name) },
      { name: tr('PROVIDER'), nodes: [...data.provider_interfaces.filter((p) => p.busy > 0).map((p) => pl(p.name, p.agent)), DIRECT, S2S] },
      { name: tr('COUNTRY'), nodes: [...countries(), OTHER] },
    ]
  }

  /** Funnel path of one flow: [interface, agent, provider, country]. */
  function flowPath(f, nodes) {
    const provider = f.provider === 'direct' ? DIRECT : f.provider === 'site_to_site' ? S2S
      : f.provider === 'other' ? null : providerLabel.value(f.provider, f.agent)
    const throughExit = provider !== DIRECT && provider !== S2S
    const country = !throughExit ? null : nodes.includes(f.country) ? f.country : OTHER
    return [ifaceLabel.value(f.interface, f.agent), f.agent, provider, country]
  }

  function spawnOne(f, ring) {
    const pool = data.flows.filter((x) => x.mbps > 0)
    if (!pool.length) return
    const flow = weightedPick(pool, (x) => Math.max(x.mbps, 0.003))
    const r = ring || rings()
    const path = flowPath(flow, r[3].nodes)
    const idx = r[0].nodes.indexOf(path[0])
    const a0 = idx >= 0 ? -Math.PI / 2 + ((idx + 0.5) / r[0].nodes.length) * Math.PI * 2 : undefined
    const color = path[2] === S2S ? 'info' : path[2] === DIRECT ? 'fg3' : 'teal'
    f.add({ a0, path: [null, ...path.slice(1)], stop: 4, color, alpha: color === 'fg3' ? 0.6 : 0.9,
      size: Math.min(6, 1.1 + Math.sqrt(flow.mbps) * 2), flash: 0.3 })
  }

  // Particles per second follow the live throughput.
  function spawnTick() {
    const total = flowTotal.value
    if (total <= 0) return
    const perSec = 3 + 30 * Math.min(1, total / Math.max(peak.value + (data.s2s_mbps || 0), 1))
    const r = rings()
    for (const f of funnels) {
      let n = (perSec / 10) * (f.compact ? 0.6 : 1)
      while (n > 0) {
        if (n >= 1 || Math.random() < n) spawnOne(f, r)
        n -= 1
      }
    }
  }

  function nodeColor(l, n) {
    if (l === 2 && n === S2S) return 'info'
    if (l === 2 && n === DIRECT) return 'fg3'
    return 'teal'
  }

  function nodeDim(l, n) {
    if (l !== 0) return false
    const il = ifaceLabel.value
    const i = data.client_interfaces.find((x) => il(x.name, x.agent) === n)
    return !i || i.mbps < IDLE_MBPS
  }

  function funnelCfg(compact, logo) {
    return {
      compact, rings, logo, labels: compact ? [1, 2] : [0, 1, 2, 3],
      dust: () => 60 + data.client_interfaces.length * 12,
      nodeColor, nodeDim,
      center: () => ({ value: fmt(data.clients_mbps), unit: 'Mbit/s', label: tr('CLIENTS → EXITS'), frac: data.clients_mbps / peak.value, color: 'teal' }),
    }
  }

  async function poll() {
    if (typeof document !== 'undefined' && document.hidden) return
    try {
      const r = await apiRequest('/api/v1/live/traffic-funnel')
      if (!r || typeof r !== 'object') throw new Error(tr('empty response'))
      Object.assign(data, { clients: [], ingress: [], agents: [], exits: [], site_to_site: [], series: [],
        client_interfaces: [], provider_interfaces: [], flows: [] }, r)
      hist.ifaces = [...hist.ifaces, activeIfaces.value].slice(-HISTORY)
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

  return { data, hist, error, statusText, tiles, rings, flowPath, funnelCfg, attach, poll, fmt, protoLabel, ifaceLabel, providerLabel }
}
