// @vitest-environment jsdom
/**
 * Unit tests for DashboardView.vue: gauge computeds (CPU/Mem/VPN/SSL/metrics-flow),
 * stat-card aggregations, health-detail derivation, network byte formatting,
 * latency-provider parsing, server-list transform, and the security-badge formatter.
 *
 * Real memory router + real Pinia. App-local composables/services are mocked and
 * return STATIC stubbed refs. All dashboard chart/panel children are stubbed by name.
 * Fake timers cover the mount intervals (latency + security badge polling).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ref, shallowRef } from 'vue'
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
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args),
  API_ENDPOINTS: {},
  buildApiUrl: (p) => p,
  getAPIBaseURL: () => ''
}))

// Static controllable hybrid-metrics refs.
const currentMetrics = ref(null)
const summaryRef = ref(null)
const aggregatedVpnRef = ref(null)
// shallowRef so the nested summary/aggregatedVpn refs are NOT auto-unwrapped --
// the component reads `agentMetrics.value.summary.value`, mirroring the real composable.
const agentMetrics = shallowRef({ summary: summaryRef, aggregatedVpn: aggregatedVpnRef })
const vpnMetrics = ref({})
const performanceMetrics = ref({})
const systemHealth = ref(null)
const isConnecting = ref(false)
vi.mock('@/composables/useHybridMetrics', () => ({
  useHybridMetrics: () => ({
    metrics: currentMetrics,
    performanceMetrics,
    vpnMetrics,
    isConnected: ref(false),
    isConnecting,
    connect: vi.fn(),
    dataSourceInfo: ref({}),
    systemHealth,
    agentMetrics
  })
}))

vi.mock('@/composables/useTheme', () => ({
  useTheme: () => ({ isDark: ref(false) })
}))

const wsOn = vi.fn(() => () => {})
vi.mock('@/composables/useWebSocket', () => ({
  useWebSocket: () => ({ on: wsOn })
}))

const getCertificateStatus = vi.fn()
vi.mock('@/services/sslConfigApi', () => ({
  default: { getCertificateStatus: (...a) => getCertificateStatus(...a) }
}))

import DashboardView from './DashboardView.vue'

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'home', component: { template: '<div/>' } },
      { path: '/sites', name: 'sites', component: { template: '<div/>' } },
      { path: '/interfaces', name: 'interfaces', component: { template: '<div/>' } }
    ]
  })
}

const stubs = {
  ProtocolLogo: true,
  RealtimeMetricsPanel: true,
  RealtimeAlertsPanel: true,
  LiveActivityCard: true,
  LiveTrafficFunnelCard: true,
  LiveAttackFunnelCard: true,
  BandwidthTrendCard: true,
  SecurityEventsCard: true,
  CertExpiryCard: true,
  SystemHealthGauge: true,
  SitesLatencyMiniChart: true,
  MassDeleteIndicator: true,
  AppTooltip: true
}

async function mountView() {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(DashboardView, {
    global: { plugins: [router, createPinia()], stubs }
  })
  await flushPromises()
  return { wrapper, router }
}

describe('DashboardView.vue', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    apiRequest.mockReset()
    wsOn.mockClear()
    getCertificateStatus.mockReset()
    currentMetrics.value = null
    summaryRef.value = null
    aggregatedVpnRef.value = null
    vpnMetrics.value = {}
    performanceMetrics.value = {}
    systemHealth.value = null
    isConnecting.value = false
    getCertificateStatus.mockResolvedValue(null)
    apiRequest.mockImplementation((url) => {
      if (url === '/api/v1/latency') return Promise.resolve({ status: 'no_data', results: [] })
      if (url === '/api/dashboard/stats') return Promise.resolve({})
      if (url === '/api/agents') return Promise.resolve([])
      if (url === '/api/servers') return Promise.resolve([])
      if (url.startsWith('/api/v1/sites/health/ranking')) return Promise.resolve({ agents: [] })
      if (url.startsWith('/api/v1/sites/latency')) return Promise.resolve({ data_points: [] })
      return Promise.resolve({})
    })
  })

  afterEach(() => {
    vi.runOnlyPendingTimers()
    vi.useRealTimers()
    vi.clearAllMocks()
  })

  it('mounts and exposes gauge computeds from system metrics', async () => {
    currentMetrics.value = { system: { cpu_usage: 42, memory_usage: 63, connected_agents: 2 } }
    const { wrapper } = await mountView()
    expect(wrapper.vm.gaugeCpuUsage).toBe(42)
    expect(wrapper.vm.gaugeMemoryUsage).toBe(63)
  })

  it('formatSecurityCount abbreviates thousands and millions', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.formatSecurityCount(5)).toBe('5')
    expect(wrapper.vm.formatSecurityCount(1500)).toBe('1.5k')
    expect(wrapper.vm.formatSecurityCount(2500000)).toBe('2.5M')
  })

  it('gaugeVpnHealth combines agent connectivity and peer ratio', async () => {
    currentMetrics.value = { system: { connected_agents: 3 } }
    summaryRef.value = { total_interfaces: 4, connected_peers: 5, total_peers: 10 }
    const { wrapper } = await mountView()
    // 50 (agents connected) + (5/10)*50 = 75
    expect(wrapper.vm.gaugeVpnHealth).toBe(75)
  })

  it('gaugeVpnHealth returns 0 when there is no agent summary', async () => {
    summaryRef.value = null
    const { wrapper } = await mountView()
    expect(wrapper.vm.gaugeVpnHealth).toBe(0)
  })

  it('gaugeSslHealth maps the ssl status string to a score', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.sslHealth = 'valid'
    expect(wrapper.vm.gaugeSslHealth).toBe(100)
    wrapper.vm.sslHealth = 'expires_warning'
    expect(wrapper.vm.gaugeSslHealth).toBe(70)
    wrapper.vm.sslHealth = 'expires_soon'
    expect(wrapper.vm.gaugeSslHealth).toBe(40)
    wrapper.vm.sslHealth = 'invalid'
    expect(wrapper.vm.gaugeSslHealth).toBe(10)
    wrapper.vm.sslHealth = 'no_certificate'
    expect(wrapper.vm.gaugeSslHealth).toBe(0)
  })

  it('gaugeMetricsFlow degrades by elapsed seconds since last update', async () => {
    aggregatedVpnRef.value = { metrics_flow: { seconds_since_update: 3 } }
    const { wrapper } = await mountView()
    expect(wrapper.vm.gaugeMetricsFlow).toBe(100)
    aggregatedVpnRef.value = { metrics_flow: { seconds_since_update: 15 } }
    await flushPromises()
    expect(wrapper.vm.gaugeMetricsFlow).toBe(80)
    aggregatedVpnRef.value = { metrics_flow: { seconds_since_update: 45 } }
    await flushPromises()
    expect(wrapper.vm.gaugeMetricsFlow).toBe(50)
  })

  it('Sites stat card reflects healthy/total derived from /api/agents', async () => {
    apiRequest.mockImplementation((url) => {
      if (url === '/api/v1/latency') return Promise.resolve({ status: 'no_data', results: [] })
      if (url === '/api/dashboard/stats') return Promise.resolve({})
      if (url === '/api/agents') return Promise.resolve([
        { id: 'site-1', authenticated: true, location: 'A' },
        { id: 'site-2', authenticated: false, location: 'B' },
        { id: 'privycs-system', authenticated: true, is_system_agent: true, location: 'Host' }
      ])
      if (url === '/api/servers') return Promise.resolve([])
      if (url.startsWith('/api/v1/sites/health/ranking')) return Promise.resolve({ agents: [] })
      if (url.startsWith('/api/v1/sites/latency')) return Promise.resolve({ data_points: [] })
      return Promise.resolve({})
    })
    const { wrapper } = await mountView()
    // siteServers excludes the system agent => 2 sites; 1 online
    expect(wrapper.vm.siteServers).toHaveLength(2)
    expect(wrapper.vm.healthyServers).toBe(1)
    expect(wrapper.vm.degradedServers).toBe(1)
    // nested computeds are auto-unwrapped when read via wrapper.vm
    const sitesCard = wrapper.vm.stats[0]
    expect(sitesCard.value).toBe('1/2')
  })

  it('VPN Status stat card aggregates connected and total across protocols', async () => {
    summaryRef.value = {
      total_interfaces: 6,
      wireguard_endpoints: 3, openvpn_endpoints: 2, ipsec_endpoints: 1,
      connected_users: 4, openvpn_clients_connected: 2,
      vpn_provider_peers_connected: 1, openvpn_exits_connected: 1,
      ipsec_connections_connected: 3,
      total_users: 10, openvpn_clients_total: 5,
      vpn_provider_peers_total: 2, openvpn_exits_total: 2,
      ipsec_connections_total: 4
    }
    const { wrapper } = await mountView()
    const vpnCard = wrapper.vm.stats[1]
    expect(vpnCard.vpnEndpoints).toBe(6)
    expect(vpnCard.connectedUsers).toBe(11) // 4+2+1+1+3
    expect(vpnCard.totalUsers).toBe(23)     // 10+5+2+2+4
    expect(vpnCard.vpnBreakdown).toEqual({ total: 6, wireguard: 3, openvpn: 2, ipsec: 1 })
  })

  it('healthDetails derives CPU/Memory status thresholds and formats percentages', async () => {
    currentMetrics.value = { system: { cpu_usage: 92, memory_usage: 50, connected_agents: 1 } }
    summaryRef.value = { total_interfaces: 2 }
    const { wrapper } = await mountView()
    const details = wrapper.vm.stats[2].healthDetails
    const cpu = details.find(d => d.name === 'CPU Usage')
    const mem = details.find(d => d.name === 'Memory Usage')
    expect(cpu.value).toBe('92.0%')
    expect(cpu.status).toBe('error')   // > 90
    expect(mem.value).toBe('50.0%')
    expect(mem.status).toBe('good')    // <= 75
    const vpn = details.find(d => d.name === 'VPN Service')
    expect(vpn.value).toBe('Active')   // connected_agents>0 && interfaces>0
  })

  it('updateLatencyData parses provider results into the Network card', async () => {
    apiRequest.mockImplementation((url) => {
      if (url === '/api/v1/latency') return Promise.resolve({
        status: 'success',
        results: [
          { provider: 'google', success: true, latency_ms: 12.4 },
          { provider: 'cloudflare', success: false, error: 'timeout' }
        ]
      })
      if (url === '/api/dashboard/stats') return Promise.resolve({})
      if (url === '/api/agents') return Promise.resolve([])
      if (url === '/api/servers') return Promise.resolve([])
      if (url.startsWith('/api/v1/sites/health/ranking')) return Promise.resolve({ agents: [] })
      if (url.startsWith('/api/v1/sites/latency')) return Promise.resolve({ data_points: [] })
      return Promise.resolve({})
    })
    const { wrapper } = await mountView()
    await wrapper.vm.updateLatencyData()
    await flushPromises()
    const providers = wrapper.vm.stats[3].latencyProviders
    const google = providers.find(p => p.icon === 'google')
    const cf = providers.find(p => p.icon === 'cloudflare')
    expect(google.latency).toBe('12ms')
    expect(google.loading).toBe(false)
    expect(cf.latency).toBe('Timeout')
  })

  it('Network Stats splitData formats bytes into human units', async () => {
    currentMetrics.value = {
      system: {},
      network: { bytes_received: 1536, bytes_sent: 2 * 1024 * 1024 }
    }
    const { wrapper } = await mountView()
    const split = wrapper.vm.stats[3].splitData
    expect(split.rx).toBe('1.5 KB')
    expect(split.tx).toBe('2.0 MB')
  })

  it('shows running tunnels and own bans, reloads on refresh and stops its timers', async () => {
    summaryRef.value = { total_interfaces: 6, running_endpoints: 5 }
    const answers = (url) => {
      if (url === '/api/v1/admin/crowdsec/bans/summary') return Promise.resolve({ summary: { by_origin: { capi: 9000, suricata: 3, manual: 1 } } })
      if (url === '/api/agents' || url === '/api/servers') return Promise.resolve([])
      return Promise.resolve({})
    }
    apiRequest.mockImplementation(answers)
    const { wrapper } = await mountView()
    await flushPromises()
    expect(wrapper.vm.interfacesRunning).toBe(5)
    expect(wrapper.vm.securityBadgeCount).toBe(4)
    apiRequest.mockClear()
    const refresh = wrapper.vm.refreshAllData()
    await vi.advanceTimersByTimeAsync(600)
    await refresh
    expect(apiRequest.mock.calls.map(([url]) => url)).toContain('/api/v1/admin/crowdsec/bans/summary')
    wrapper.unmount()
    apiRequest.mockClear()
    await vi.advanceTimersByTimeAsync(120000)
    expect(apiRequest).not.toHaveBeenCalled()
  })
})
