import { describe, it, expect, vi, beforeEach } from 'vitest'

// apiRequest drives all three endpoints; we return per-endpoint stubs so the
// computed derivations (summary / aggregatedVpn / status / overallHealth) can
// be asserted. onMounted does not fire outside a component, so no fetch runs
// until we call refresh() explicitly.
const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({ apiRequest: (...args) => apiRequest(...args) }))

import { useAgentMetrics } from './useAgentMetrics'

const routeApi = (responses) => {
  apiRequest.mockImplementation((endpoint) => {
    if (endpoint.includes('vpn/aggregated')) return Promise.resolve(responses.vpn)
    if (endpoint.includes('status')) return Promise.resolve(responses.status)
    if (endpoint.includes('summary')) return Promise.resolve(responses.summary)
    return Promise.resolve(null)
  })
}

describe('useAgentMetrics', () => {
  beforeEach(() => {
    apiRequest.mockReset()
  })

  it('starts with no data and a no-data status before any fetch', () => {
    const m = useAgentMetrics({ autoRefresh: false })
    expect(m.hasData.value).toBe(false)
    expect(m.dataStatus.value).toBe('no-data')
    expect(m.summary.value).toBeNull()
  })

  it('summary computed maps raw API fields onto the normalised shape', async () => {
    routeApi({
      summary: {
        total_agents: 3,
        connected_peers: 7,
        total_peers: 10,
        vpn_endpoints: 4,
        wireguard_endpoints: 2,
        openvpn_endpoints: 1,
        timestamp: '2026-01-01T00:00:00Z',
      },
      vpn: {},
      status: { agents: [] },
    })
    const m = useAgentMetrics({ autoRefresh: false })
    await m.refresh()

    const s = m.summary.value
    expect(s.total_agents).toBe(3)
    expect(s.connected_peers).toBe(7)
    expect(s.total_peers).toBe(10)
    expect(s.total_interfaces).toBe(4) // vpn_endpoints -> total_interfaces
    expect(s.wireguard_endpoints).toBe(2)
    expect(s.health.peer_connectivity).toBeCloseTo(0.7)
    expect(m.hasData.value).toBe(true)
    expect(m.dataStatus.value).toBe('ready')
  })

  it('summary defaults all numeric fields to 0 when absent', async () => {
    routeApi({ summary: {}, vpn: {}, status: { agents: [] } })
    const m = useAgentMetrics({ autoRefresh: false })
    await m.refresh()
    const s = m.summary.value
    expect(s.total_agents).toBe(0)
    expect(s.connected_peers).toBe(0)
    expect(s.health.agent_connectivity).toBe(0)
  })

  it('aggregatedVpn formats throughput, latency, packet loss and availability', async () => {
    routeApi({
      summary: {},
      vpn: {
        total_bandwidth_mbps: 8, // -> 1 MB/s after Mbps->bytes/s conversion
        avg_latency_ms: 42.3,
        avg_packet_loss: 1.5,
        total_traffic_bytes: 123,
      },
      status: { agents: [] },
    })
    const m = useAgentMetrics({ autoRefresh: false })
    await m.refresh()

    const v = m.aggregatedVpn.value
    expect(v.average_latency).toBe(42.3)
    expect(v.formatted.average_latency).toBe('42.3ms')
    expect(v.formatted.packet_loss).toBe('1.5%')
    expect(v.formatted.availability).toBe('100.0%')
    // 8 Mbps -> 8 * 1024 * 1024 / 8 = 1048576 bytes/s -> 1 MB/s
    expect(v.formatted.total_throughput).toBe('1 MB/s')
  })

  it('status computed counts online vs offline agents', async () => {
    routeApi({
      summary: {},
      vpn: {},
      status: {
        agents: [
          { status: 'online' },
          { status: 'online' },
          { status: 'offline' },
        ],
      },
    })
    const m = useAgentMetrics({ autoRefresh: false })
    await m.refresh()

    const st = m.status.value
    expect(st.online_count).toBe(2)
    expect(st.offline_count).toBe(1)
    expect(st.status_breakdown.online).toBe(2)
  })

  it('overallHealth penalises low connectivity and absent interfaces', async () => {
    routeApi({
      summary: {
        total_agents: 10,
        connected_peers: 1,
        total_peers: 100,
        vpn_endpoints: 0, // no interfaces -> -15
      },
      vpn: {},
      status: { agents: [] },
    })
    const m = useAgentMetrics({ autoRefresh: false })
    await m.refresh()

    const h = m.overallHealth.value
    // With empty vpn data, aggregatedVpn still yields a value whose default
    // metrics_flow is unhealthy (-50). Plus total_interfaces===0 (-15).
    // No traffic is not an availability problem, and with no agents listed in
    // status there is no connectivity ratio to judge.
    // 100 - 15 - 50 = 35.
    expect(h.score).toBe(35)
    expect(h.issues).toContain('No VPN interfaces active')
    expect(h.issues).toContain('Metrics flow disconnected')
    expect(h.issues).not.toContain('Low VPN availability')
    expect(h.issues).not.toContain('Low agent connectivity')
    expect(h.status).toBe('critical')
  })

  it('overallHealth does not mark an idle, freshly installed system as degraded', async () => {
    // Shape of a new installation: one agent online, no VPN interfaces or
    // traffic yet, metrics flowing. Only the missing interfaces count.
    routeApi({
      summary: { total_agents: 0, vpn_endpoints: 0 },
      vpn: {
        total_bandwidth_mbps: 0,
        metrics_flow: { status: 'active', seconds_since_update: 0, healthy: true },
      },
      status: { agents: [{ agent_id: 'a1', status: 'online' }] },
    })
    const m = useAgentMetrics({ autoRefresh: false })
    await m.refresh()

    const h = m.overallHealth.value
    expect(h.score).toBe(85)
    expect(h.issues).toEqual(['No VPN interfaces active'])
    expect(h.status).toBe('excellent')
  })

  it('overallHealth penalises agents that are offline', async () => {
    routeApi({
      summary: { vpn_endpoints: 2 },
      vpn: { metrics_flow: { status: 'active', healthy: true } },
      status: {
        agents: [
          { agent_id: 'a1', status: 'online' },
          { agent_id: 'a2', status: 'offline' },
        ],
      },
    })
    const m = useAgentMetrics({ autoRefresh: false })
    await m.refresh()

    const h = m.overallHealth.value
    expect(h.score).toBe(80)
    expect(h.issues).toEqual(['Low agent connectivity'])
  })

  it('updateRefreshInterval mutates the exposed config', () => {
    const m = useAgentMetrics({ autoRefresh: false, refreshInterval: 5000 })
    m.updateRefreshInterval(9000)
    expect(m.config.value.refreshInterval).toBe(9000)
  })

  it('reset clears data back to the initial state', async () => {
    routeApi({ summary: { total_agents: 5 }, vpn: {}, status: { agents: [] } })
    const m = useAgentMetrics({ autoRefresh: false })
    await m.refresh()
    expect(m.hasData.value).toBe(true)
    m.reset()
    expect(m.hasData.value).toBe(false)
    expect(m.isInitialLoad.value).toBe(true)
  })
})
