// @vitest-environment jsdom
/**
 * NatTraversalConfig — unit tests
 *
 * Logic under test (read from source, src/views/servers/config/NatTraversalConfig.vue):
 *   - onMounted loadData() pulls tunnels + interfaces, filters to WireGuard non-provider ifaces
 *     and pre-fills default ports for interfaces without a tunnel
 *   - activeTunnelCount computed counts enabled tunnels
 *   - availableInterfaces computed excludes interfaces that already have a tunnel
 *   - sortedAvailableInterfaces computed sorts the available list naturally by name
 *   - addTunnel() validates the port range, creates the tunnel and appends it
 *   - toggleTunnel() updates and flips the enabled flag locally
 *   - savePort() validates and persists an edited TCP port, then clears the edit buffer
 *   - removeTunnel() deletes and drops the tunnel from local state
 *
 * Only the app-local @/services/* modules are mocked (never a shared lib). A REAL memory
 * vue-router is installed. The real useToast composable is harmless. AppTooltip / AppSwitch
 * children are shallow-stubbed.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

const getTCPTunnels = vi.fn()
const createTCPTunnel = vi.fn()
const updateTCPTunnel = vi.fn()
const deleteTCPTunnel = vi.fn()
const getInterfaces = vi.fn()

vi.mock('@/services/natTraversalApi', () => ({
  getTCPTunnels: (...a) => getTCPTunnels(...a),
  createTCPTunnel: (...a) => createTCPTunnel(...a),
  updateTCPTunnel: (...a) => updateTCPTunnel(...a),
  deleteTCPTunnel: (...a) => deleteTCPTunnel(...a)
}))
vi.mock('@/services/interfacesApi', () => ({
  getInterfaces: (...a) => getInterfaces(...a)
}))

import NatTraversalConfig from './NatTraversalConfig.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', name: 'home', component: { template: '<div />' } }]
})

const stubs = { AppTooltip: true, AppSwitch: true }

const IFACES = [
  { id: 'if-b', interface_name: 'wg1', type: 'wireguard', listen_port: 51821 },
  { id: 'if-a', interface_name: 'wg0', type: 'wireguard', listen_port: 51820 },
  { id: 'if-prov', interface_name: 'wg9', type: 'wireguard', interface_role: 'overlay_providers' },
  { id: 'if-ovpn', interface_name: 'tun0', type: 'openvpn' }
]

const TUNNELS = [
  { id: 't1', interface_id: 'if-a', interface_name: 'wg0', wg_port: 51820, tcp_port: 8443, enabled: true }
]

async function mountView() {
  getTCPTunnels.mockResolvedValue(TUNNELS.map(t => ({ ...t })))
  getInterfaces.mockResolvedValue(IFACES)
  const wrapper = mount(NatTraversalConfig, {
    props: { serverId: 'agent-2' },
    global: { plugins: [router], stubs }
  })
  await flushPromises()
  return wrapper
}

describe('NatTraversalConfig.vue', () => {
  beforeEach(() => {
    getTCPTunnels.mockReset()
    createTCPTunnel.mockReset()
    updateTCPTunnel.mockReset()
    deleteTCPTunnel.mockReset()
    getInterfaces.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads tunnels and filters interfaces to WireGuard non-provider ifaces', async () => {
    const wrapper = await mountView()
    expect(getTCPTunnels).toHaveBeenCalledWith('agent-2')
    expect(getInterfaces).toHaveBeenCalledWith({ agent_id: 'agent-2' })
    expect(wrapper.vm.tunnels).toHaveLength(1)
    // tun0 (openvpn) and wg9 (overlay_providers) excluded
    expect(wrapper.vm.interfaces.map(i => i.id).sort()).toEqual(['if-a', 'if-b'])
    expect(wrapper.vm.isLoading).toBe(false)
  })

  it('activeTunnelCount counts only enabled tunnels', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.activeTunnelCount).toBe(1)
    wrapper.vm.tunnels[0].enabled = false
    await flushPromises()
    expect(wrapper.vm.activeTunnelCount).toBe(0)
  })

  it('availableInterfaces excludes interfaces that already have a tunnel', async () => {
    const wrapper = await mountView()
    // if-a already has tunnel t1 -> only if-b is available
    expect(wrapper.vm.availableInterfaces.map(i => i.id)).toEqual(['if-b'])
  })

  it('sortedAvailableInterfaces sorts naturally by interface_name', async () => {
    const wrapper = await mountView()
    // remove the existing tunnel so both if-a/if-b become available
    wrapper.vm.tunnels = []
    await flushPromises()
    expect(wrapper.vm.sortedAvailableInterfaces.map(i => i.interface_name)).toEqual(['wg0', 'wg1'])
  })

  it('addTunnel rejects an out-of-range port without an API call', async () => {
    const wrapper = await mountView()
    wrapper.vm.newTunnelPorts['if-b'] = 70000
    await wrapper.vm.addTunnel({ id: 'if-b', interface_name: 'wg1' })
    await flushPromises()
    expect(createTCPTunnel).not.toHaveBeenCalled()
  })

  it('addTunnel creates and appends a valid tunnel', async () => {
    const wrapper = await mountView()
    createTCPTunnel.mockResolvedValue({ id: 't2', interface_id: 'if-b', interface_name: 'wg1', tcp_port: 8444, enabled: true })
    wrapper.vm.newTunnelPorts['if-b'] = 8444
    await wrapper.vm.addTunnel({ id: 'if-b', interface_name: 'wg1' })
    await flushPromises()
    expect(createTCPTunnel).toHaveBeenCalledWith('agent-2', { interface_id: 'if-b', tcp_port: 8444 })
    expect(wrapper.vm.tunnels.map(t => t.id)).toContain('t2')
  })

  it('toggleTunnel persists and flips the enabled flag', async () => {
    const wrapper = await mountView()
    updateTCPTunnel.mockResolvedValue({})
    const tunnel = wrapper.vm.tunnels[0]
    await wrapper.vm.toggleTunnel(tunnel, false)
    await flushPromises()
    expect(updateTCPTunnel).toHaveBeenCalledWith('t1', { enabled: false })
    expect(tunnel.enabled).toBe(false)
  })

  it('savePort validates, persists and clears the edit buffer; removeTunnel drops the tunnel', async () => {
    const wrapper = await mountView()
    updateTCPTunnel.mockResolvedValue({})
    const tunnel = wrapper.vm.tunnels[0]
    wrapper.vm.editPorts[tunnel.id] = 9000
    await wrapper.vm.savePort(tunnel)
    await flushPromises()
    expect(updateTCPTunnel).toHaveBeenCalledWith('t1', { tcp_port: 9000 })
    expect(tunnel.tcp_port).toBe(9000)
    expect(tunnel.id in wrapper.vm.editPorts).toBe(false)

    deleteTCPTunnel.mockResolvedValue({})
    await wrapper.vm.removeTunnel(tunnel)
    await flushPromises()
    expect(deleteTCPTunnel).toHaveBeenCalledWith('t1')
    expect(wrapper.vm.tunnels).toHaveLength(0)
  })
})
