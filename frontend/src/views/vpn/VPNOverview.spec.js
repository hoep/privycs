// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { ref } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import VPNOverview from './VPNOverview.vue'

// app-local service modules are mockable (not shared libs)
const getInterfaceStats = vi.fn()
const listInterfaces = vi.fn()
const listConnections = vi.fn()
const getTopTalkers = vi.fn()
vi.mock('@/services/unifiedVpnApi', () => ({
  getInterfaceStats: (...a) => getInterfaceStats(...a),
  listInterfaces: (...a) => listInterfaces(...a),
  listConnections: (...a) => listConnections(...a),
  getTopTalkers: (...a) => getTopTalkers(...a)
}))

const getIPSecInterfaces = vi.fn()
const getIPSecConnections = vi.fn()
vi.mock('@/services/ipsecApi', () => ({
  getIPSecInterfaces: (...a) => getIPSecInterfaces(...a),
  getIPSecConnections: (...a) => getIPSecConnections(...a)
}))

// app-local composable mocked: returns reactive refs the view reads
const agentMetrics = ref({ summary: { value: {} } })
const metrics = ref({})
vi.mock('@/composables/useHybridMetrics', () => ({
  useHybridMetrics: () => ({ agentMetrics, metrics })
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'home', component: { template: '<div/>' } }]
  })
}

const childStubs = {
  VPNProtocolBadge: { template: '<span class="stub-badge" />' },
  MassDeleteIndicator: { template: '<div class="stub-mdi" />' },
  ProtocolLogo: { props: ['protocol'], template: '<div class="stub-logo" />' }
}

async function mountView() {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(VPNOverview, {
    global: { plugins: [router], stubs: childStubs }
  })
  await flushPromises()
  return wrapper
}

describe('VPNOverview.vue', () => {
  beforeEach(() => {
    agentMetrics.value = { summary: { value: {} } }
    metrics.value = {}
    getInterfaceStats.mockReset()
    listInterfaces.mockReset()
    listConnections.mockReset()
    getTopTalkers.mockReset()
    getIPSecInterfaces.mockReset()
    getIPSecConnections.mockReset()

    getInterfaceStats.mockResolvedValue({ wireguard_count: 2, openvpn_count: 1 })
    listInterfaces.mockResolvedValue({
      interfaces: [
        { interface_name: 'wg0', protocol: 'wireguard', obfuscation_enabled: false, connection_count: 4 },
        { interface_name: 'wg1', protocol: 'wireguard', obfuscation_enabled: true, connection_count: 2 },
        { interface_name: 'ovpn0', protocol: 'openvpn', connection_count: 3 }
      ]
    })
    listConnections.mockResolvedValue({
      connections: [
        { interface_name: 'wg0', protocol: 'wireguard', is_connected: true, obfuscation_enabled: false },
        { interface_name: 'wg0', protocol: 'wireguard', is_connected: false, obfuscation_enabled: false },
        { interface_name: 'wg1', protocol: 'wireguard', is_connected: true, obfuscation_enabled: true },
        { interface_name: 'ovpn0', protocol: 'openvpn', is_connected: true },
        { interface_name: 'exit0', protocol: 'wireguard', is_connected: true, interface_role: 'overlay_providers' }
      ]
    })
    getTopTalkers.mockResolvedValue({
      clients: [{ name: 'alice', protocol: 'wireguard', rx_bytes: 2048, tx_bytes: 1024 }],
      interfaces: [{ interface: 'wg0', protocol: 'wireguard', rx_bytes: 4096, tx_bytes: 2048, clients: 4 }]
    })
    getIPSecInterfaces.mockResolvedValue({ interfaces: [{ id: 1 }] })
    getIPSecConnections.mockResolvedValue({ connections: [{ id: 1 }, { id: 2 }] })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads all VPN data sources on mount and tallies per-protocol stats', async () => {
    const wrapper = await mountView()
    expect(listInterfaces).toHaveBeenCalledTimes(1)
    expect(getIPSecInterfaces).toHaveBeenCalledTimes(1)
    expect(wrapper.vm.wireguardStats.interfaces).toBe(1)
    expect(wrapper.vm.wireguardStats.peers).toBe(4)
    expect(wrapper.vm.amneziawgStats.interfaces).toBe(1)
    expect(wrapper.vm.amneziawgStats.peers).toBe(2)
    expect(wrapper.vm.openvpnStats.clients).toBe(3)
    expect(wrapper.vm.ipsecStats.connections).toBe(2)
    expect(wrapper.vm.loading).toBe(false)
  })

  it('totalConnections and totalInterfaces sum across protocols', async () => {
    const wrapper = await mountView()
    // peers 4 + awg 2 + ovpn 3 + ipsec connections 2 = 11
    expect(wrapper.vm.totalConnections).toBe(11)
    // wg 1 + awg 1 + ovpn 1 + ipsec 1 = 4
    expect(wrapper.vm.totalInterfaces).toBe(4)
  })

  it('donutConnections excludes exit/overlay-provider connections', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.donutConnections).toHaveLength(4)
    expect(wrapper.vm.donutConnections.every(c => c.interface_name !== 'exit0')).toBe(true)
  })

  it('protocolBreakdown splits connected vs disconnected per protocol', async () => {
    const wrapper = await mountView()
    const b = wrapper.vm.protocolBreakdown
    expect(b.wireguard).toEqual({ c: 1, d: 1 })
    expect(b.amneziawg).toEqual({ c: 1, d: 0 })
    expect(b.openvpn).toEqual({ c: 1, d: 0 })
  })

  it('protocolMix filters zero-value protocols and donutSegments derives arcs', async () => {
    const wrapper = await mountView()
    const keys = wrapper.vm.protocolMix.map(m => m.key)
    expect(keys).toContain('wireguard')
    expect(keys).toContain('amneziawg')
    expect(keys).not.toContain('ipsec') // no ipsec client connections in the set
    expect(wrapper.vm.protocolMixTotal).toBe(4)
    // one solid + one shaded arc for wireguard (1 connected + 1 disconnected) plus others
    expect(wrapper.vm.donutSegments.length).toBeGreaterThanOrEqual(3)
  })

  it('formatBytes scales bytes into human units', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatBytes(0)).toBe('0 B')
    expect(wrapper.vm.formatBytes(512)).toBe('512 B')
    expect(wrapper.vm.formatBytes(2048)).toBe('2.0 KB')
    expect(wrapper.vm.formatBytes(5 * 1024 * 1024)).toBe('5.0 MB')
  })

  it('healthyExitPercentage derives from agent summary metrics', async () => {
    agentMetrics.value = {
      summary: {
        value: {
          vpn_provider_peers_healthy: 3,
          vpn_provider_peers_total: 4,
          openvpn_exits_healthy: 1,
          openvpn_exits_total: 0
        }
      }
    }
    const wrapper = await mountView()
    expect(wrapper.vm.healthyExitPoints).toBe(4)
    expect(wrapper.vm.totalExitPoints).toBe(4)
    expect(wrapper.vm.healthyExitPercentage).toBe(100)
  })

  it('mostActiveClients and totalTraffic map from top-talkers and network metrics', async () => {
    metrics.value = { network: { bytes_received: 1024, bytes_sent: 1024 } }
    const wrapper = await mountView()
    expect(wrapper.vm.mostActiveClients).toEqual([
      { name: 'alice', proto: 'wireguard', rx: 2048, tx: 1024 }
    ])
    expect(wrapper.vm.totalTraffic).toBe('2.0 KB')
  })
})
