// @vitest-environment jsdom
/**
 * ActiveShields — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - onMounted loads shields/interfaces/openvpn types and clears `loading`
 *   - avgLatency / uniqueExitPoints / geoRoutingPercent computeds
 *   - sortBy cycles asc -> desc -> cleared; sortedConnections honors it
 *   - handleShieldUpdate merges by peer_public_key (update existing, add new)
 *   - formatProtocol / formatRoutingPolicy map known + unknown keys
 *   - truncateEndpoint shortens long endpoints, passes short ones through
 *   - getRoutingInterface / getRoutingExitPoint parse "iface -> exit"
 *   - handleManageRouting resolves the overlay_providers interface id
 *
 * App-local modules ('@/services/*', '@/composables/useWebSocket') are mocked
 * (NOT shared libs). Heavy/chart children stubbed mount-scoped. Real router.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

vi.mock('@/services/shieldApi', () => ({
  getActiveShields: vi.fn(),
}))
vi.mock('@/services/interfacesApi', () => ({
  getInterfaces: vi.fn(),
}))
vi.mock('@/services/openvpnApi', () => ({
  getOpenVPNClients: vi.fn(),
}))

const wsOn = vi.fn(() => () => {})
const wsConnect = vi.fn()
vi.mock('@/composables/useWebSocket', () => ({
  useWebSocket: () => ({ on: wsOn, connect: wsConnect }),
}))

import { getActiveShields } from '@/services/shieldApi'
import { getInterfaces } from '@/services/interfacesApi'
import { getOpenVPNClients } from '@/services/openvpnApi'
import ActiveShields from './ActiveShields.vue'

function makeConn(over = {}) {
  return {
    peer_public_key: 'pk-1',
    peer_name: 'peer',
    peer_type: 'other',
    exit_peer_name: 'DE-FRA',
    latency_ms: 10,
    routing_policy: 'manual',
    interface_name: 'wgShield1',
    ...over,
  }
}

const stubChildren = {
  PeerAvatar: true,
  FlagIcon: true,
  ShieldMap: true,
  ShieldList: true,
  ChangeExitModal: true,
  PeerRoutingConfig: true,
  MassDeleteIndicator: true,
  StrongSwanIcon: true,
  AmneziaWGIcon: true,
  AppTooltip: { template: '<span><slot /></span>' },
}

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/', component: { template: '<div />' } },
    { path: '/vpn/shields', component: ActiveShields },
  ],
})

async function mountView(shields = []) {
  getActiveShields.mockResolvedValue({ shields })
  getInterfaces.mockResolvedValue([])
  getOpenVPNClients.mockResolvedValue({ clients: [] })
  router.push('/vpn/shields')
  await router.isReady()
  const wrapper = mount(ActiveShields, {
    global: { plugins: [router], stubs: stubChildren },
  })
  await flushPromises()
  return wrapper
}

describe('ActiveShields', () => {
  beforeEach(() => {
    getActiveShields.mockReset()
    getInterfaces.mockReset()
    getOpenVPNClients.mockReset()
    wsOn.mockClear()
    wsConnect.mockClear()
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('loads shields on mount and clears loading', async () => {
    const wrapper = await mountView([makeConn()])
    expect(getActiveShields).toHaveBeenCalledTimes(1)
    expect(wrapper.vm.loading).toBe(false)
    expect(wrapper.vm.connections).toHaveLength(1)
    expect(wsConnect).toHaveBeenCalled()
  })

  it('avgLatency / uniqueExitPoints reflect the connection list', async () => {
    const wrapper = await mountView([
      makeConn({ peer_public_key: 'a', latency_ms: 20, exit_peer_name: 'DE' }),
      makeConn({ peer_public_key: 'b', latency_ms: 40, exit_peer_name: 'US' }),
    ])
    expect(wrapper.vm.avgLatency).toBe(30)
    expect(wrapper.vm.uniqueExitPoints).toBe(2)
  })

  it('geoRoutingPercent counts geo and geo_nearest policies', async () => {
    const wrapper = await mountView([
      makeConn({ peer_public_key: 'a', routing_policy: 'geo' }),
      makeConn({ peer_public_key: 'b', routing_policy: 'geo_nearest' }),
      makeConn({ peer_public_key: 'c', routing_policy: 'manual' }),
      makeConn({ peer_public_key: 'd', routing_policy: 'manual' }),
    ])
    expect(wrapper.vm.geoRoutingPercent).toBe(50)
  })

  it('sortBy cycles asc -> desc -> cleared and sortedConnections honors it', async () => {
    const wrapper = await mountView([
      makeConn({ peer_public_key: 'a', peer_name: 'Zulu' }),
      makeConn({ peer_public_key: 'b', peer_name: 'alpha' }),
    ])
    wrapper.vm.sortBy('peer_name')
    expect([wrapper.vm.sortColumn, wrapper.vm.sortOrder]).toEqual(['peer_name', 'asc'])
    expect(wrapper.vm.sortedConnections.map((c) => c.peer_name)).toEqual(['alpha', 'Zulu'])
    wrapper.vm.sortBy('peer_name')
    expect(wrapper.vm.sortOrder).toBe('desc')
    wrapper.vm.sortBy('peer_name')
    expect([wrapper.vm.sortColumn, wrapper.vm.sortOrder]).toEqual([null, null])
  })

  it('handleShieldUpdate updates the row of that site and interface, and reloads for an unknown one', async () => {
    const wrapper = await mountView([
      makeConn({ peer_public_key: 'a', agent_id: 'site1', interface_name: 'wg0', latency_ms: 10 }),
      makeConn({ peer_public_key: 'a', agent_id: 'site2', interface_name: 'wg0', latency_ms: 20 }),
    ])
    const report = (peer_public_key) => wrapper.vm.handleShieldUpdate({
      type: 'overlay_shield_update',
      data: { agent_id: 'site2', connections: [{ peer_public_key, interface_name: 'wg0', latency_ms: 99 }] },
    })
    report('a')
    expect(wrapper.vm.connections.map(c => c.latency_ms)).toEqual([10, 99])
    expect(getActiveShields).toHaveBeenCalledTimes(1)
    report('new')
    await flushPromises()
    expect(getActiveShields).toHaveBeenCalledTimes(2)
    expect(wrapper.vm.connections.some(c => c.peer_public_key === 'new')).toBe(false)
  })

  it('offers a fixed exit for WireGuard clients only', async () => {
    const wrapper = await mountView([])
    expect(['wireguard', 'openvpn', 'ipsec'].map(p => wrapper.vm.canChangeExit({ client_protocol: p }))).toEqual([true, false, false])
  })

  it('formatProtocol / formatRoutingPolicy map known and unknown keys', async () => {
    const wrapper = await mountView([])
    expect(wrapper.vm.formatProtocol('wireguard')).toBe('WireGuard')
    expect(wrapper.vm.formatProtocol(undefined)).toBe('Unknown')
    expect(wrapper.vm.formatRoutingPolicy('geo_nearest')).toBe('Geographic')
    expect(wrapper.vm.formatRoutingPolicy('custom')).toBe('custom')
  })

  it('truncateEndpoint shortens long endpoints only', async () => {
    const wrapper = await mountView([])
    expect(wrapper.vm.truncateEndpoint('')).toBe('-')
    expect(wrapper.vm.truncateEndpoint('1.2.3.4')).toBe('1.2.3.4')
    const long = '2001:0db8:0000:0000:0000:0000:0000:0001'
    expect(wrapper.vm.truncateEndpoint(long)).toContain('...')
  })

  it('getRoutingInterface / getRoutingExitPoint parse the routing_via string', async () => {
    const wrapper = await mountView([])
    const conn = makeConn({ routing_via: 'wgShield1 -> DE-FRA-MV-403' })
    expect(wrapper.vm.getRoutingInterface(conn)).toBe('wgShield1')
    expect(wrapper.vm.getRoutingExitPoint(conn)).toBe('DE-FRA-MV-403')
  })

  it('handleManageRouting resolves the overlay_providers interface id', async () => {
    const wrapper = await mountView([makeConn()])
    wrapper.vm.interfaces = [
      { id: 6, interface_role: 'overlay_providers', agent_id: 'other' },
      { id: 7, interface_role: 'overlay_providers', agent_id: 'site1' },
      { id: 8, interface_role: 'server' },
    ]
    wrapper.vm.handleManageRouting(makeConn({ agent_id: 'site1' }))
    expect(wrapper.vm.overlayProviderInterfaceId).toBe(7)
    wrapper.vm.handleManageRouting(makeConn({ agent_id: 'site1', overlay_provider_interface_id: 9 }))
    expect(wrapper.vm.overlayProviderInterfaceId).toBe(9)
    expect(wrapper.vm.showRoutingModal).toBe(true)
  })

  it('stops refreshing when the page is left', async () => {
    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
    try {
      const off = vi.fn()
      wsOn.mockReturnValueOnce(off)
      const wrapper = await mountView([makeConn()])
      vi.advanceTimersByTime(60000)
      expect(getActiveShields).toHaveBeenCalledTimes(2)
      wrapper.unmount()
      vi.advanceTimersByTime(180000)
      expect(getActiveShields).toHaveBeenCalledTimes(2)
      expect(off).toHaveBeenCalled()
    } finally {
      vi.useRealTimers()
    }
  })
})
