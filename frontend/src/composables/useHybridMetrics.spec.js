import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ref, nextTick } from 'vue'

// useHybridMetrics composes two app-local sibling composables and merges their
// reactive output. We mock ONLY those two app-local modules so the combination
// logic (data-source selection, health weighting, VPN merge, fallbacks) can be
// driven deterministically without WebSockets, timers, or network. No shared
// lib (vue, pinia, axios, ...) is mocked.

// Mutable refs the fake composables expose; tests mutate these then read the
// hybrid computeds.
const gw = {
  isConnected: ref(false),
  isConnecting: ref(false),
  connectionError: ref(null),
  lastUpdate: ref(null),
  metrics: ref(null),
  systemHealth: ref(null),
  performanceMetrics: ref(null),
  currentMetrics: ref(null),
  rawMetrics: ref(null),
  vpnMetrics: ref(null),
  reconnectAttempts: ref(0),
  isPageVisible: ref(true),
  connectionStatus: ref('disconnected'),
  connect: vi.fn(),
  disconnect: vi.fn(),
  forceReconnect: vi.fn(),
  getMetricColorClass: vi.fn(() => 'text-warning-400')
}

const ag = {
  hasData: ref(false),
  isLoading: ref(false),
  error: ref(null),
  lastUpdate: ref(null),
  summary: ref(null),
  aggregatedVpn: ref(null),
  overallHealth: ref(null),
  agentSummary: ref(null),
  vpnAggregated: ref(null),
  agentStatus: ref(null),
  dataStatus: ref('idle'),
  refresh: vi.fn(() => Promise.resolve()),
  startAutoRefresh: vi.fn(),
  stopAutoRefresh: vi.fn()
}

vi.mock('./useRealtimeMetrics.js', () => ({ useRealtimeMetrics: () => gw }))
vi.mock('./useAgentMetrics.js', () => ({ useAgentMetrics: () => ag }))

import { useHybridMetrics } from './useHybridMetrics'

function reset () {
  gw.isConnected.value = false
  gw.isConnecting.value = false
  gw.connectionError.value = null
  gw.lastUpdate.value = null
  gw.metrics.value = null
  gw.systemHealth.value = null
  gw.performanceMetrics.value = null
  gw.currentMetrics.value = null
  gw.vpnMetrics.value = null
  ag.hasData.value = false
  ag.isLoading.value = false
  ag.error.value = null
  ag.lastUpdate.value = null
  ag.summary.value = null
  ag.aggregatedVpn.value = null
  ag.overallHealth.value = null
  Object.values(gw).forEach(v => typeof v?.mockClear === 'function' && v.mockClear())
  Object.values(ag).forEach(v => typeof v?.mockClear === 'function' && v.mockClear())
}

describe('useHybridMetrics', () => {
  beforeEach(reset)
  afterEach(() => vi.clearAllMocks())

  it('reports disconnected with no data from either source', () => {
    const h = useHybridMetrics()
    expect(h.isConnected.value).toBe(false)
    expect(h.metrics.value).toBeNull()
    expect(h.connectionStatus.value).toBe('disconnected')
    expect(h.hasMetrics.value).toBe(false)
  })

  it('isConnected is true when EITHER source is up; isLoading reflects either', async () => {
    const h = useHybridMetrics()
    gw.isConnected.value = true
    await nextTick()
    expect(h.isConnected.value).toBe(true)
    gw.isConnected.value = false
    ag.hasData.value = true
    await nextTick()
    expect(h.isConnected.value).toBe(true)

    ag.isLoading.value = true
    await nextTick()
    expect(h.isConnecting.value).toBe(true)
    expect(h.connectionStatus.value).toBe('connected') // connected wins over loading
  })

  it('dataSourceInfo.current resolves the active source by precedence', async () => {
    const h = useHybridMetrics()
    // hybrid: both
    gw.isConnected.value = true
    ag.hasData.value = true
    await nextTick()
    expect(h.dataSourceInfo.value.current).toBe('hybrid')
    // gateway only
    ag.hasData.value = false
    await nextTick()
    expect(h.dataSourceInfo.value.current).toBe('gateway')
    // agent only
    gw.isConnected.value = false
    ag.hasData.value = true
    await nextTick()
    expect(h.dataSourceInfo.value.current).toBe('agent')
    // none
    ag.hasData.value = false
    await nextTick()
    expect(h.dataSourceInfo.value.current).toBe('none')
  })

  it('lastUpdate picks the most recent of the two source timestamps', async () => {
    const h = useHybridMetrics()
    const older = new Date('2026-01-01T00:00:00Z')
    const newer = new Date('2026-02-01T00:00:00Z')
    gw.isConnected.value = true
    gw.lastUpdate.value = older
    ag.hasData.value = true
    ag.lastUpdate.value = newer
    await nextTick()
    expect(h.lastUpdate.value).toBe(newer)
    // when only one exists, that one is used
    ag.lastUpdate.value = null
    ag.hasData.value = false
    await nextTick()
    expect(h.lastUpdate.value).toBe(older)
  })

  it('metrics merges gateway system data and prioritises agent VPN counts', () => {
    const h = useHybridMetrics()
    gw.isConnected.value = true
    gw.metrics.value = {
      agent: { id: 'g1', location: 'GW' },
      system: { cpu_usage: 12, memory_usage: 40, vpn: { active_connections: 1 } },
      network: { bytes_received: 5 }
    }
    ag.hasData.value = true
    ag.summary.value = { connected_peers: 9, total_peers: 12, active_agents: 3 }
    const m = h.metrics.value
    expect(m).not.toBeNull()
    expect(m.system.cpu_usage).toBe(12)
    // agent count prioritised over gateway
    expect(m.system.connected_agents).toBe(3)
    // VPN metrics prioritise agent's connected_peers
    expect(m.system.vpn.connected_peers).toBe(9)
    expect(m.system.vpn.total_peers).toBe(12)
    expect(m.network.bytes_received).toBe(5)
  })

  it('systemHealth blends both scores and de-duplicates issues', () => {
    const h = useHybridMetrics()
    gw.systemHealth.value = { score: 50, issues: ['High CPU usage', 'shared'] }
    ag.overallHealth.value = { score: 90, issues: ['shared', 'VPN degraded'] }
    const sh = h.systemHealth.value
    expect(sh).not.toBeNull()
    expect(typeof sh.score).toBe('number')
    expect(sh.sources).toEqual({ gateway: 50, agent: 90 })
    expect(sh.score).toBe(74)
    gw.systemHealth.value = { score: 0, issues: [] }
    expect(h.systemHealth.value.score).toBe(54)
    expect(h.systemHealth.value.status).toBe('warning')
    gw.systemHealth.value = { score: 50, issues: ['High CPU usage', 'shared'] }
    // issues are merged and de-duplicated
    expect(sh.issues).toContain('High CPU usage')
    expect(sh.issues).toContain('VPN degraded')
    expect(sh.issues.filter(i => i === 'shared')).toHaveLength(1)
    expect(['excellent', 'good', 'warning', 'critical']).toContain(sh.status)
  })

  it('performanceMetrics falls back to safe defaults when gateway perf is absent', () => {
    const h = useHybridMetrics()
    ag.summary.value = { connected_peers: 4, total_peers: 6 }
    ag.aggregatedVpn.value = { formatted: { total_throughput: '3 MB', average_latency: '12ms' } }
    const p = h.performanceMetrics.value
    expect(p).not.toBeNull()
    expect(p.cpu).toEqual({ current: 0, status: 'good', trend: 'stable' })
    // VPN perf prioritises agent summary + aggregated formatting
    expect(p.vpn.connections).toBe(4)
    expect(p.vpn.peers).toBe(6)
    expect(p.vpn.throughput).toBe('3 MB')
    expect(p.vpn.latency).toBe('12ms')
  })

  it('connect/disconnect/refresh fan out to both underlying composables', async () => {
    const h = useHybridMetrics()
    h.connect()
    expect(gw.connect).toHaveBeenCalled()
    expect(ag.startAutoRefresh).toHaveBeenCalled()

    h.disconnect()
    expect(gw.disconnect).toHaveBeenCalled()
    expect(ag.stopAutoRefresh).toHaveBeenCalled()

    await h.refresh()
    expect(gw.forceReconnect).toHaveBeenCalled()
    expect(ag.refresh).toHaveBeenCalled()
  })

  it('connectionError surfaces whichever source reported an error', () => {
    const h = useHybridMetrics()
    expect(h.connectionError.value).toBeNull()
    ag.error.value = 'agent boom'
    expect(h.connectionError.value).toBe('agent boom')
    gw.connectionError.value = 'gw boom'
    expect(h.connectionError.value).toBe('gw boom') // gateway checked first
  })

  it('respects disabled sources via config (null metrics, no crash)', () => {
    const h = useHybridMetrics({ enableGatewayMetrics: false, enableAgentMetrics: false })
    expect(h.metrics.value).toBeNull()
    expect(h.isConnected.value).toBe(false)
    expect(h.config.value.enableGatewayMetrics).toBe(false)
    // getMetricColorClass falls back to a no-op string when gateway is disabled
    expect(typeof h.getMetricColorClass).toBe('function')
    expect(h.getMetricColorClass('cpu', 50)).toBe('')
  })

  it('delegates getMetricColorClass to the gateway composable when enabled', () => {
    const h = useHybridMetrics()
    expect(h.getMetricColorClass('cpu', 99)).toBe('text-warning-400')
    expect(gw.getMetricColorClass).toHaveBeenCalledWith('cpu', 99)
  })
})
