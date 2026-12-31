/**
 * Live traffic data for the dashboard card and the Analytics "Live traffic"
 * tab: polls GET /api/v1/live/traffic-funnel every 5 s while the component
 * is mounted and feeds particles to the attached funnels.
 *
 * Rings: client -> interface -> site -> exit. Every client, interface, site
 * and country is one node; the tunnels between sites are one node per ring,
 * because each of them has an interface on both ends.
 */
import { tr, language } from '@/i18n'
import { ref, reactive, computed, onMounted, onBeforeUnmount } from 'vue'
import { apiRequest } from '@/config/api'
import { weightedPick, formatMbps } from '@/composables/useLiveFunnel'

export const POLL_MS = 5000
const HISTORY = 180 // 15 min of 5 s polls
const IDLE_MBPS = 0.01
// nodes per ring in the card and in the full view; the rest is "n more"
const MAX_NODES = { card: [8, 6, 5, 6], full: [14, 10, 8, 10] }
export const PROTO = { wireguard: 'WireGuard', amneziawg: 'AmneziaWG', ipsec: 'IPSec', openvpn: 'OpenVPN', site_to_site: 'Site-to-site' }
const S2S = 's2s'
const DIRECT = 'direct'
const MORE = 'more'

/** "AT" -> "Austria" in the language of the console. */
export function countryName(code) {
  if (!/^[A-Z]{2}$/.test(code || '')) return tr('Unknown')
  try {
    return new Intl.DisplayNames([language()], { type: 'region' }).of(code) || code
  } catch {
    return code
  }
}

export function useLiveTraffic() {
  const data = reactive({
    clients_mbps: 0, s2s_mbps: 0, exits_mbps: 0, client_count: 0, exit_count: 0, exit_busy: 0,
    clients: [], ingress: [], agents: [], exits: [], site_to_site: [], series: [], series_peak_mbps: 0,
    client_interfaces: [], provider_interfaces: [], flows: [], client_flows: [],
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
  // The tunnels between sites have their own table and node.
  const clientIfaces = computed(() => data.client_interfaces.filter((i) => i.protocol !== 'site_to_site'))
  const busyCount = (key) => new Set(data.client_flows.filter((f) => f.mbps >= IDLE_MBPS).map(key)).size
  const activeClients = computed(() => busyCount((f) => f.device))
  const activeIfaces = computed(() => busyCount((f) => f.agent + '/' + f.interface))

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
    { label: tr('Active clients'), value: String(activeClients.value), color: 'teal', points: hist.clients,
      sub: tr('on {0} of {1} interfaces', [activeIfaces.value, clientIfaces.value.length]) },
    { label: tr('Exits carrying traffic'), value: String(data.exit_busy), color: 'teal', points: hist.busy,
      sub: tr('of {0} reporting', [data.exit_count]) },
  ])

  // A name that several nodes of a ring share gets an addition.
  function distinct(entries) {
    const ids = {}
    for (const e of entries) (ids[e.name] ??= new Set()).add(e.id)
    return (e) => (ids[e.name].size > 1 ? `${e.name} · ${e.extra}` : e.name)
  }

  // Every measured flow with its node ids: [client, interface, site, exit].
  const flows = computed(() => [
    ...data.client_flows.map((f) => ({
      ids: ['c:' + f.device, `i:${f.agent}/${f.interface}`, 'a:' + f.agent, f.direct ? DIRECT : 'e:' + f.country],
      names: [f.name, f.interface, f.agent, f.direct ? tr('Direct, no exit') : countryName(f.country)],
      extras: [f.interface, f.agent, '', f.country],
      color: f.direct ? 'fg3' : 'teal', mbps: f.mbps,
    })),
    ...data.flows.filter((f) => f.provider === 'site_to_site' && f.mbps > 0).map((f) => ({
      ids: [S2S, S2S, 'a:' + f.agent, S2S],
      names: [tr('Connected sites'), tr('Site-to-site tunnels'), f.agent, tr('Site-to-site')],
      extras: ['', '', '', ''],
      color: 'fg', mbps: f.mbps,
    })),
  ])

  // One ring: its nodes by throughput, the smallest folded into "n more".
  function ringNodes(l, max) {
    const nodes = new Map()
    for (const f of flows.value) {
      const n = nodes.get(f.ids[l]) || { id: f.ids[l], name: f.names[l], extra: f.extras[l], color: f.color, mbps: 0 }
      n.mbps += f.mbps
      if (f.color === 'teal') n.color = 'teal' // a site or interface with both kinds
      nodes.set(n.id, n)
    }
    const label = distinct([...nodes.values()])
    // site-to-site and direct stay at the end of the list and are never folded
    const last = (n) => (n.id === S2S ? 2 : n.id === DIRECT ? 1 : 0)
    const sorted = [...nodes.values()].sort((a, b) => last(a) - last(b) || b.mbps - a.mbps)
    const normal = sorted.filter((n) => !last(n))
    const keep = normal.length > max ? max - 1 : normal.length
    const rest = normal.slice(keep)
    const shown = [...normal.slice(0, keep)]
    if (rest.length) shown.push({ id: MORE, more: rest.length, color: 'teal', mbps: rest.reduce((s, n) => s + n.mbps, 0) })
    return [...shown, ...sorted.filter(last)].map((n) => ({
      id: n.id, label: n.more ? tr('{0} more', [n.more]) : label(n), value: fmt(n.mbps), color: n.color, dim: n.mbps < IDLE_MBPS,
    }))
  }

  function buildView(max) {
    const names = [tr('CLIENTS'), tr('INTERFACES'), tr('SITES'), tr('EXITS')]
    const rings = names.map((name, l) => ({ name, nodes: ringNodes(l, max[l]) }))
    const known = rings.map((ring) => new Set(ring.nodes.map((n) => n.id)))
    const top = Math.max(...flows.value.map((f) => f.mbps), 0.001)
    const links = new Map()
    for (const f of flows.value) {
      const path = f.ids.map((id, l) => (known[l].has(id) ? id : MORE))
      const link = links.get(path.join('|')) || { path, color: f.color, mbps: 0 }
      link.mbps += f.mbps
      links.set(path.join('|'), link)
    }
    return { rings, links: [...links.values()].map((l) => ({ ...l, frac: Math.sqrt(Math.min(1, l.mbps / top)) })) }
  }
  const views = { card: computed(() => buildView(MAX_NODES.card)), full: computed(() => buildView(MAX_NODES.full)) }
  const view = (compact) => views[compact ? 'card' : 'full'].value

  function spawnOne(f) {
    const { links } = view(f.compact)
    if (!links.length) return
    const link = weightedPick(links, (x) => Math.max(x.mbps, 0.003))
    f.add({ path: link.path, stop: 4, color: link.color, alpha: link.color === 'fg3' ? 0.6 : 0.9,
      size: Math.min(6, 1.1 + Math.sqrt(link.mbps) * 2), flash: 0.3 })
  }

  // Particles per second follow the live throughput.
  function spawnTick() {
    const total = flows.value.reduce((s, f) => s + f.mbps, 0)
    if (total <= 0) return
    const perSec = 3 + 30 * Math.min(1, total / Math.max(peak.value + (data.s2s_mbps || 0), 1))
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
      compact, logo,
      rings: () => view(compact).rings,
      links: () => view(compact).links,
      dust: () => 60 + data.client_flows.length * 12,
      center: () => ({ value: fmt(data.clients_mbps), unit: 'Mbit/s', label: tr('CLIENTS → EXITS'), frac: data.clients_mbps / peak.value, color: 'teal' }),
    }
  }

  async function poll() {
    if (typeof document !== 'undefined' && document.hidden) return
    try {
      const r = await apiRequest('/api/v1/live/traffic-funnel')
      if (!r || typeof r !== 'object') throw new Error(tr('empty response'))
      Object.assign(data, { clients: [], ingress: [], agents: [], exits: [], site_to_site: [], series: [],
        client_interfaces: [], provider_interfaces: [], flows: [], client_flows: [] }, r)
      hist.clients = [...hist.clients, activeClients.value].slice(-HISTORY)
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

  return { data, hist, error, statusText, tiles, view, clientIfaces, funnelCfg, attach, poll, fmt, protoLabel }
}
