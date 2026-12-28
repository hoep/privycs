// @vitest-environment jsdom
/**
 * UnifiedInterfaceDetail — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted calls getInterface(protocol, id) + getInterfaceConnections(...)
 *   - the response `.data` envelope is unwrapped (and a bare response works too)
 *   - protocolIcon / roleIcon / statusBadgeClass computeds dispatch on data
 *   - activeConnections / totalTransferRx / totalTransferTx aggregate connections
 *   - handleStart / handleStop / handleRestart call the API then re-fetch
 *   - a getInterface rejection sets `error` and clears `loading`
 *   - formatDate returns 'Never' for empty, a string otherwise
 *
 * Real memory router (params pushed before mount). Only the app-local
 * unifiedVpnApi service is mocked; shared libs stay real.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

vi.mock('@/services/unifiedVpnApi', () => ({
  getInterface: vi.fn(),
  getInterfaceConnections: vi.fn(),
  startInterface: vi.fn(),
  stopInterface: vi.fn(),
  restartInterface: vi.fn(),
  getProtocolDisplayName: (p) => ({ wireguard: 'WireGuard', openvpn: 'OpenVPN' }[p] || p),
  formatTransferBytes: (b) => `${b}B`,
}))

import {
  getInterface,
  getInterfaceConnections,
  startInterface,
  stopInterface,
  restartInterface,
} from '@/services/unifiedVpnApi'
import UnifiedInterfaceDetail from './UnifiedInterfaceDetail.vue'

const routes = [
  { path: '/vpn/unified/interfaces', name: 'list', component: { template: '<div/>' } },
  { path: '/vpn/unified/interfaces/:protocol/:id', name: 'detail', component: UnifiedInterfaceDetail },
  { path: '/vpn/unified/connections/:protocol/:id', name: 'conn', component: { template: '<div/>' } },
]

function makeInterface(over = {}) {
  return {
    id: 7,
    protocol: 'wireguard',
    interface_name: 'wg0',
    interface_role: 'server',
    status: 'active',
    listen_port: 51820,
    interface_mode: 'tunnel',
    autostart: true,
    created_at: '2026-01-01T00:00:00Z',
    network_address: '10.8.0.1/24',
    ...over,
  }
}

function makeConn(over = {}) {
  return { id: 1, protocol: 'wireguard', connection_name: 'c1', is_connected: true, transfer_rx: 100, transfer_tx: 50, ...over }
}

async function mountView(opts = {}) {
  const iface = opts.iface ?? makeInterface()
  getInterface.mockResolvedValue(opts.raw ? iface : { data: iface })
  // the shape HandleGetInterfaceConnections answers with
  const connections = opts.connections ?? []
  getInterfaceConnections.mockResolvedValue({ connections, total: connections.length })
  const router = createRouter({ history: createMemoryHistory(), routes })
  router.push({ name: 'detail', params: { protocol: iface?.protocol || 'wireguard', id: String(iface?.id ?? 7) } })
  await router.isReady()
  const wrapper = mount(UnifiedInterfaceDetail, {
    global: {
      plugins: [router],
      stubs: { AppTooltip: { template: '<span><slot /></span>' } },
    },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('UnifiedInterfaceDetail', () => {
  beforeEach(() => {
    getInterface.mockReset()
    getInterfaceConnections.mockReset()
    startInterface.mockReset()
    stopInterface.mockReset()
    restartInterface.mockReset()
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('fetches interface + connections on mount and clears loading', async () => {
    const { wrapper } = await mountView({ connections: [makeConn()] })
    expect(getInterface).toHaveBeenCalledWith('wireguard', '7')
    expect(getInterfaceConnections).toHaveBeenCalledWith('wireguard', '7')
    expect(wrapper.vm.loading).toBe(false)
    expect(wrapper.vm.interfaceData.interface_name).toBe('wg0')
    expect(wrapper.vm.connections).toHaveLength(1)
    expect(wrapper.text()).toContain('10.8.0.1/24')
  })

  it('shows the server network of an OpenVPN interface and invents no cipher', async () => {
    const { wrapper } = await mountView({
      iface: makeInterface({ protocol: 'openvpn', network_address: undefined, server_network: '10.9.0.0/24' }),
    })
    expect(wrapper.text()).toContain('10.9.0.0/24')
    expect(wrapper.text()).not.toContain('AES-256-GCM')
  })

  it('unwraps a bare interface response (no .data envelope)', async () => {
    const { wrapper } = await mountView({ iface: makeInterface({ interface_name: 'bare0' }), raw: true })
    expect(wrapper.vm.interfaceData.interface_name).toBe('bare0')
  })

  it('aggregates connection counts and transfer totals', async () => {
    const conns = [
      makeConn({ id: 1, is_connected: true, transfer_rx: 100, transfer_tx: 50 }),
      makeConn({ id: 2, is_connected: false, transfer_rx: 200, transfer_tx: 25 }),
    ]
    const { wrapper } = await mountView({ connections: conns })
    expect(wrapper.vm.activeConnections).toBe(1)
    expect(wrapper.vm.totalTransferRx).toBe('300B')
    expect(wrapper.vm.totalTransferTx).toBe('75B')
  })

  it('View opens the exit page for OpenVPN exits, their ids are not client ids', async () => {
    const { wrapper, router } = await mountView({
      iface: makeInterface({ protocol: 'openvpn', interface_role: 'overlay_providers' }),
      connections: [makeConn({ protocol: 'openvpn', interface_role: 'overlay_providers' })],
    })
    const push = vi.spyOn(router, 'push').mockResolvedValue()
    await wrapper.findAll('button').find((b) => b.text() === 'View').trigger('click')
    expect(push).toHaveBeenLastCalledWith('/vpn/openvpn/clients/exit-points')
    wrapper.vm.viewConnection(makeConn({ interface_role: 'overlay_providers' }))
    expect(push).toHaveBeenLastCalledWith('/vpn/unified/connections/wireguard/1')
  })

  it('statusBadgeClass reflects the active status; protocolIcon/roleIcon dispatch', async () => {
    const { wrapper } = await mountView({ iface: makeInterface({ status: 'active', protocol: 'openvpn', interface_role: 'client' }) })
    expect(wrapper.vm.statusBadgeClass).toContain('success')
    expect(wrapper.vm.protocolIcon).toBeTruthy()
    expect(wrapper.vm.roleIcon).toBeTruthy()
  })

  it('handleStart calls startInterface then re-fetches the interface', async () => {
    const { wrapper } = await mountView({ iface: makeInterface({ status: 'inactive' }) })
    startInterface.mockResolvedValue({})
    getInterface.mockResolvedValue({ data: makeInterface({ status: 'active' }) })
    getInterface.mockClear()
    await wrapper.vm.handleStart()
    await flushPromises()
    expect(startInterface).toHaveBeenCalledWith('wireguard', '7')
    expect(getInterface).toHaveBeenCalled()
    expect(wrapper.vm.actionLoading).toBe(false)
  })

  it('handleStop and handleRestart call their respective APIs', async () => {
    const { wrapper } = await mountView()
    stopInterface.mockResolvedValue({})
    restartInterface.mockResolvedValue({})
    getInterface.mockResolvedValue({ data: makeInterface() })
    await wrapper.vm.handleStop()
    await wrapper.vm.handleRestart()
    await flushPromises()
    expect(stopInterface).toHaveBeenCalledWith('wireguard', '7')
    expect(restartInterface).toHaveBeenCalledWith('wireguard', '7')
  })

  it('sets error and clears loading when getInterface rejects', async () => {
    getInterface.mockRejectedValue({ response: { data: { error: 'boom' } } })
    getInterfaceConnections.mockResolvedValue({ connections: [], total: 0 })
    const router = createRouter({ history: createMemoryHistory(), routes })
    router.push({ name: 'detail', params: { protocol: 'wireguard', id: '9' } })
    await router.isReady()
    const wrapper = mount(UnifiedInterfaceDetail, {
      global: { plugins: [router], stubs: { AppTooltip: { template: '<span><slot /></span>' } } },
    })
    await flushPromises()
    expect(wrapper.vm.error).toBe('boom')
    expect(wrapper.vm.loading).toBe(false)
  })

  it('formatDate handles empty + populated input', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.formatDate(null)).toBe('Never')
    expect(typeof wrapper.vm.formatDate('2026-01-01T00:00:00Z')).toBe('string')
  })
})
