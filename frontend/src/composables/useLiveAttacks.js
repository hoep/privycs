/**
 * Live attack data for the dashboard card and the Analytics "Attacks live"
 * tab: polls GET /api/v1/live/attack-funnel with cursors every 5 s while the
 * component is mounted and replays each batch over the next interval.
 *
 * Rings: source address -> detection -> site -> response.
 */
import { tr } from '@/i18n'
import { ref, reactive, computed, onMounted, onBeforeUnmount } from 'vue'
import { apiRequest } from '@/config/api'

const POLL_MS = 5000
const HISTORY = 180
const FEED = 14
const RESPONSES = ['alert', 'banned', 'whitelisted']
const MORE = 'more'
// nodes per ring in the card and in the full view; the rest is "n more"
const MAX_NODES = { card: [7, 5, 6], full: [9, 8, 10] }
const LISTS = ['per_minute', 'categories', 'agents', 'signatures', 'ports', 'top_sources']

export const shortSig = (s) => String(s || '').replace(/^Suricata IDS Alert \(severity:\w+\): /, '').replace(/^(ET|GPL|SURICATA) /, '')

export function useLiveAttacks() {
  const stats = reactive({ alerts: 0, sources: 0, bans: 0, critical: 0, whitelisted: 0, per_minute: [], categories: [], agents: [], signatures: [], ports: [], top_sources: [] })
  const hist = reactive({ sources: [], bans: [], critical: [] })
  const feed = ref([])
  const cursor = reactive({ alert: 0, ban: 0, decision: 0 })
  const error = ref(false)
  const lastOk = ref(0)
  const now = ref(Date.now())
  const queue = [] // events waiting for their moment in the current interval
  const funnels = new Set()
  let pollTimer = 0, spawnTimer = 0, clockTimer = 0

  const isHigh = (sev) => ['critical', 'high'].includes(String(sev).toLowerCase())
  const perMinute = computed(() => stats.per_minute.map((p) => p.count))
  const currentRate = computed(() => (perMinute.value.length ? perMinute.value[perMinute.value.length - 1] : 0))

  const statusText = computed(() => {
    if (error.value) return tr('live data unavailable')
    if (!lastOk.value) return 'connecting…'
    const s = Math.max(0, Math.round((now.value - lastOk.value) / 1000))
    return s < 2 ? 'live' : tr('live · {0} s ago', [s])
  })

  const tiles = computed(() => [
    { label: tr('Alerts · 1 h'), value: String(stats.alerts), color: 'warn', points: perMinute.value, sub: tr('{0} in the current minute', [currentRate.value]) },
    { label: tr('Sources · 1 h'), value: String(stats.sources), color: 'warn', points: hist.sources, sub: tr('distinct IP addresses') },
    { label: tr('Banned · 1 h'), value: String(stats.bans), color: 'danger', points: hist.bans, sub: tr('Suricata and CrowdSec') },
    { label: tr('High / critical · 1 h'), value: String(stats.critical), color: 'danger', points: hist.critical, sub: tr('{0} whitelisted', [stats.whitelisted]) },
  ])

  // A list of the hour as nodes. Whatever is not listed is "n more"; its events
  // use that node.
  function countNodes(list, max, total) {
    const known = total || list.length
    const keep = known > max ? max - 1 : max
    const nodes = list.slice(0, keep).map((x) => ({ id: x.name, label: x.name || tr('Unknown'), value: String(x.count), color: 'teal' }))
    const rest = known - nodes.length
    if (rest > 0) nodes.push({ id: MORE, label: tr('{0} more', [rest]), color: 'teal' })
    return nodes
  }

  function buildView(max) {
    return [
      { name: tr('SOURCES'), nodes: countNodes(stats.top_sources, max[0], stats.sources).map((n) => ({ ...n, color: 'warn' })) },
      { name: tr('DETECTION'), nodes: countNodes(stats.categories, max[1]) },
      { name: tr('SITES'), nodes: countNodes(stats.agents, max[2]) },
      { name: tr('RESPONSE'), nodes: [
        { id: RESPONSES[0], label: tr('Alert only'), color: 'warn' },
        { id: RESPONSES[1], label: tr('Banned'), value: String(stats.bans), color: 'danger' },
        { id: RESPONSES[2], label: tr('Whitelisted'), value: String(stats.whitelisted), color: 'teal', dim: !stats.whitelisted },
      ] },
    ]
  }
  const views = { card: computed(() => buildView(MAX_NODES.card)), full: computed(() => buildView(MAX_NODES.full)) }
  const rings = (compact) => views[compact ? 'card' : 'full'].value

  function particleFor(e, compact) {
    const response = e.whitelisted ? RESPONSES[2] : e.banned ? RESPONSES[1] : RESPONSES[0]
    const shown = rings(compact)
    const node = (l, id) => (shown[l].nodes.some((n) => n.id === id) ? id : MORE)
    return {
      path: [node(0, e.source), node(1, e.category), node(2, e.agent), response], stop: e.banned && !e.whitelisted ? 4 : 3,
      // colour = response only (red means banned); severity sets the size
      color: e.whitelisted ? 'teal' : e.banned ? 'danger' : 'warn',
      size: (e.banned ? 3.4 : isHigh(e.severity) ? 2.8 : 1.7) * (compact ? 0.9 : 1), flash: 1,
    }
  }

  function spawnTick() {
    const t = Date.now()
    while (queue.length && queue[0].due <= t) {
      const e = queue.shift()
      for (const f of funnels) f.add(particleFor(e, f.compact))
    }
  }

  // Spread a batch over the next poll interval in the order it happened.
  function enqueue(events) {
    if (!events.length) return
    const t0 = new Date(events[0].t).getTime()
    const span = Math.max(1, new Date(events[events.length - 1].t).getTime() - t0)
    const start = Date.now()
    for (const e of events) queue.push({ ...e, due: start + ((new Date(e.t).getTime() - t0) / span) * (POLL_MS - 300) })
    queue.sort((a, b) => a.due - b.due)
    if (queue.length > 1200) queue.splice(0, queue.length - 1200)
  }

  function funnelCfg(compact, logo) {
    return {
      compact, logo,
      rings: () => rings(compact),
      dust: () => stats.sources,
      center: () => {
        const max = Math.max(...perMinute.value, 1)
        return { value: String(stats.bans), unit: 'banned', label: tr('{0} ALERTS/MIN · 1 H', [currentRate.value]), frac: currentRate.value / max, color: 'danger' }
      },
    }
  }

  function applyResponse(r) {
    Object.assign(stats, Object.fromEntries(LISTS.map((k) => [k, []])), r.stats || {})
    // The gateway sends null for an empty list (no alerts in the hour); a null
    // here broke the dashboard with "Cannot read properties of null (reading 'map')".
    for (const k of LISTS) {
      if (!Array.isArray(stats[k])) stats[k] = []
    }
    Object.assign(cursor, r.cursor || {})
    enqueue(r.events || [])
    const bans = [...(r.bans || [])].sort((a, b) => new Date(b.t) - new Date(a.t))
    feed.value = [...bans, ...feed.value].slice(0, FEED)
    hist.sources = [...hist.sources, stats.sources].slice(-HISTORY)
    hist.bans = [...hist.bans, stats.bans].slice(-HISTORY)
    hist.critical = [...hist.critical, stats.critical].slice(-HISTORY)
  }

  async function poll() {
    if (typeof document !== 'undefined' && document.hidden) return
    try {
      const q = cursor.alert ? `?alert=${cursor.alert}&ban=${cursor.ban}&decision=${cursor.decision}` : ''
      const r = await apiRequest('/api/v1/live/attack-funnel' + q)
      if (!r || typeof r !== 'object') throw new Error(tr('empty response'))
      applyResponse(r)
      error.value = false
      lastOk.value = Date.now()
    } catch {
      error.value = true
    }
  }

  function attach(f, compact) {
    if (!f) return
    f.compact = compact
    funnels.add(f)
  }

  onMounted(() => {
    poll()
    pollTimer = setInterval(poll, POLL_MS)
    spawnTimer = setInterval(spawnTick, 50)
    clockTimer = setInterval(() => { now.value = Date.now() }, 1000)
  })
  onBeforeUnmount(() => {
    clearInterval(pollTimer)
    clearInterval(spawnTimer)
    clearInterval(clockTimer)
    for (const f of funnels) f.destroy()
    funnels.clear()
  })

  return { stats, feed, cursor, error, statusText, tiles, rings, particleFor, funnelCfg, attach, poll }
}
