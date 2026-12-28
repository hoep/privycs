// @vitest-environment jsdom
/**
 * Unit tests for ServersView.vue (Site Management): KPI aggregations,
 * health/VPN computeds, bandwidth formatting/validation, server-data transform,
 * binary-update status parsing, and tab routing.
 *
 * Real memory router + real Pinia. App-local composables/services are mocked and
 * return STATIC stubbed refs (no live ticking). All chart children are stubbed
 * by name via mount-scoped global.stubs. fake timers cover the mount intervals.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ref } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { createPinia } from 'pinia'

if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

// Static stubbed refs -- no ticking, fully controllable per test.
const agentSummary = ref(null)
const hasAgentData = ref(true)
vi.mock('@/composables/useAgentMetrics', () => ({
  useAgentMetrics: () => ({
    summary: agentSummary,
    aggregatedVpn: ref(null),
    isLoading: ref(false),
    error: ref(null),
    hasData: hasAgentData
  })
}))

const rawMetrics = ref(null)
vi.mock('@/composables/useRealtimeMetrics', () => ({
  useRealtimeMetrics: () => ({
    performanceMetrics: ref({}),
    rawMetrics,
    isConnected: ref(false),
    connect: vi.fn()
  })
}))

const wsOn = vi.fn(() => () => {})
vi.mock('@/composables/useWebSocket.js', () => ({
  useWebSocket: () => ({ on: wsOn })
}))
vi.mock('@/composables/useWebSocket', () => ({
  useWebSocket: () => ({ on: wsOn })
}))

vi.mock('@/composables/useChartTheme', () => ({
  useChartTheme: () => ({ themeColors: ref({}) })
}))

vi.mock('@/composables/usePersistedRef', () => ({
  usePersistedRef: (_key, def) => ref(def)
}))

import ServersView from './ServersView.vue'

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'home', component: { template: '<div/>' } },
      { path: '/sites/:tab?', name: 'sites', component: { template: '<div/>' } }
    ]
  })
}

const stubs = {
  ConnectedClientsChart: true,
  BandwidthEChart: true,
  SiteHealth: true,
  AgentEnrollment: true,
  SitesLatencyMiniChart: true,
  MassDeleteIndicator: true,
  ProtocolLogo: true,
  AgentClientsStackedMiniChart: true,
  AgentSystemMiniChart: true
}

async function mountView(path = '/sites/overview') {
  const router = makeRouter()
  router.push(path)
  await router.isReady()
  const wrapper = mount(ServersView, {
    global: { plugins: [router, createPinia()], stubs }
  })
  await flushPromises()
  return { wrapper, router }
}

describe('ServersView.vue', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    apiRequest.mockReset()
    wsOn.mockClear()
    agentSummary.value = null
    hasAgentData.value = true
    rawMetrics.value = null
    // Default: empty-ish but resolved responses for every mount call.
    apiRequest.mockImplementation((url) => {
      if (url === '/api/servers') return Promise.resolve([])
      if (url === '/api/v1/agents/status') return Promise.resolve({ agents: [] })
      if (url.startsWith('/api/v1/sites/health/ranking')) return Promise.resolve({ agents: [] })
      if (url.startsWith('/api/v1/sites/latency')) return Promise.resolve({ data_points: [] })
      if (url.startsWith('/api/v1/admin/agents/binary-update')) return Promise.resolve({ agents: [] })
      if (url.startsWith('/api/v1/agents/bandwidth/history')) return Promise.resolve({ data: [] })
      return Promise.resolve({})
    })
  })

  afterEach(() => {
    vi.runOnlyPendingTimers()
    vi.useRealTimers()
    vi.clearAllMocks()
  })

  it('derives the active tab from the route path segment', async () => {
    const { wrapper } = await mountView('/sites/site-health')
    expect(wrapper.vm.activeTab).toBe('health')
  })

  it('navigates the router when activeTab changes', async () => {
    const { wrapper, router } = await mountView('/sites/overview')
    wrapper.vm.activeTab = 'enrollment'
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/sites/enrollment')
  })

  it('aggregates VPN breakdown and connected clients from agent summary', async () => {
    agentSummary.value = {
      wireguard_endpoints: 3,
      openvpn_endpoints: 2,
      ipsec_endpoints: 1,
      connected_users: 4,
      openvpn_clients_connected: 2,
      vpn_provider_peers_connected: 1,
      openvpn_exits_connected: 1,
      ipsec_connections_connected: 3,
      total_interfaces: 6,
      running_endpoints: 5
    }
    const { wrapper } = await mountView()
    expect(wrapper.vm.vpnBreakdown).toEqual({ total: 6, wireguard: 3, openvpn: 2, ipsec: 1 })
    // 4 + 2 + 1 + 1 + 3
    expect(wrapper.vm.connectedClients).toBe(11)
    expect(wrapper.vm.vpnEndpoints).toBe(6)
    expect(wrapper.vm.interfacesRunning).toBe(5)
  })

  it('returns zeroed VPN data when no agent metrics are available', async () => {
    agentSummary.value = null
    hasAgentData.value = false
    const { wrapper } = await mountView()
    expect(wrapper.vm.vpnBreakdown).toEqual({ total: 0, wireguard: 0, openvpn: 0, ipsec: 0 })
    expect(wrapper.vm.connectedClients).toBe(0)
    expect(wrapper.vm.vpnEndpoints).toBe(0)
  })

  it('computes healthy / degraded / connected server counts from /api/servers', async () => {
    apiRequest.mockImplementation((url) => {
      if (url === '/api/servers') return Promise.resolve([
        { id: 'a', location: 'X', authenticated: true, health: { health_percentage: 100 } },
        { id: 'b', location: 'Y', authenticated: true, health: { health_percentage: 80 } },
        { id: 'c', location: 'Z', authenticated: false, health: { health_percentage: 100 } }
      ])
      if (url === '/api/v1/agents/status') return Promise.resolve({ agents: [] })
      if (url.startsWith('/api/v1/sites/health/ranking')) return Promise.resolve({ agents: [] })
      if (url.startsWith('/api/v1/sites/latency')) return Promise.resolve({ data_points: [] })
      if (url.startsWith('/api/v1/admin/agents/binary-update')) return Promise.resolve({ agents: [] })
      if (url.startsWith('/api/v1/agents/bandwidth/history')) return Promise.resolve({ data: [] })
      return Promise.resolve({})
    })
    const { wrapper } = await mountView()
    expect(wrapper.vm.servers).toHaveLength(3)
    // c is offline: its stored 100% is stale and does not count as healthy.
    expect(wrapper.vm.healthyServers).toBe(1)   // a (online, 100)
    expect(wrapper.vm.degradedServers).toBe(1)  // b: 80 < 100
    expect(wrapper.vm.connectedServers).toBe(2) // a + b authenticated => online
    // The heading counts the online sites, not all of them.
    expect(wrapper.text()).toContain('2 of 3 agents online')
  })

  it('averages latency / cpu / memory from health-ranking data, ignoring nulls', async () => {
    apiRequest.mockImplementation((url) => {
      if (url === '/api/servers') return Promise.resolve([])
      if (url === '/api/v1/agents/status') return Promise.resolve({ agents: [] })
      if (url.startsWith('/api/v1/sites/health/ranking')) return Promise.resolve({
        agents: [
          { agent_id: 'a', latency_ms: 10, cpu_usage_percent: 20, memory_usage_percent: 30, disk_usage_percent: 50 },
          { agent_id: 'b', latency_ms: 30, cpu_usage_percent: null, memory_usage_percent: 70, disk_usage_percent: 95 }
        ]
      })
      if (url.startsWith('/api/v1/sites/latency')) return Promise.resolve({ data_points: [] })
      if (url.startsWith('/api/v1/admin/agents/binary-update')) return Promise.resolve({ agents: [] })
      if (url.startsWith('/api/v1/agents/bandwidth/history')) return Promise.resolve({ data: [] })
      return Promise.resolve({})
    })
    const { wrapper } = await mountView()
    expect(wrapper.vm.healthMetricsAvg.latency).toBe(20) // (10+30)/2
    expect(wrapper.vm.healthMetricsAvg.cpu).toBe(20)     // null skipped
    expect(wrapper.vm.healthMetricsAvg.memory).toBe(50)  // (30+70)/2
    // disk usage helper rounds to int from ranking
    expect(wrapper.vm.getDiskUsagePercent({ id: 'b' })).toBe(95)
    expect(wrapper.vm.getDiskUsagePercent({ id: 'missing' })).toBe('--')
  })

  it('formatBandwidth scales bytes/s into human units and clamps negatives to 0', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.formatBandwidth(0)).toBe('0 B/s')
    expect(wrapper.vm.formatBandwidth(-50)).toBe('0 B/s')
    expect(wrapper.vm.formatBandwidth(512)).toBe('512 B/s')
    expect(wrapper.vm.formatBandwidth(1536)).toBe('1.5 KB/s')
    expect(wrapper.vm.formatBandwidth(5 * 1024 * 1024)).toBe('5.0 MB/s')
  })

  it('validateBandwidthRate rejects invalid values and clamps unrealistic rates', async () => {
    const { wrapper } = await mountView()
    const max = 1 * 1024 * 1024 * 1024 / 8
    expect(wrapper.vm.validateBandwidthRate(0)).toBe(0)
    expect(wrapper.vm.validateBandwidthRate(-1)).toBe(0)
    expect(wrapper.vm.validateBandwidthRate(Infinity)).toBe(0)
    expect(wrapper.vm.validateBandwidthRate(1000)).toBe(1000)
    expect(wrapper.vm.validateBandwidthRate(max * 2)).toBe(max)
  })

  it('parses binary-update status into outdated set and updating-state map', async () => {
    apiRequest.mockImplementation((url) => {
      if (url === '/api/servers') return Promise.resolve([{ id: 'a', location: 'X', authenticated: true }])
      if (url === '/api/v1/agents/status') return Promise.resolve({ agents: [] })
      if (url.startsWith('/api/v1/sites/health/ranking')) return Promise.resolve({ agents: [] })
      if (url.startsWith('/api/v1/sites/latency')) return Promise.resolve({ data_points: [] })
      if (url === '/api/v1/admin/agents/binary-update/status') return Promise.resolve({
        gateway_version: '0.9.4',
        gateway_build: '1000',
        agents: [
          { agent_id: 'a', update_available: true, update_state: 'downloading', agent_version: '0.9.3', agent_build: '900' },
          { agent_id: 'b', update_available: false, update_state: 'complete' }
        ]
      })
      if (url.startsWith('/api/v1/agents/bandwidth/history')) return Promise.resolve({ data: [] })
      return Promise.resolve({})
    })
    const { wrapper } = await mountView()
    expect(wrapper.vm.outdatedAgentIds.has('a')).toBe(true)
    expect(wrapper.vm.outdatedAgentIds.has('b')).toBe(false)
    expect(wrapper.vm.updatingAgents.a).toBe('downloading')
    expect(wrapper.vm.updatingAgents.b).toBeUndefined()
    expect(wrapper.vm.isAgentOutdated({ id: 'a', status: 'online' })).toBe(true)
    expect(wrapper.vm.isAgentOutdated({ id: 'a', status: 'offline' })).toBe(false)
  })
})
