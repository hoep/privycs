// @vitest-environment jsdom
/**
 * MTUDiscoveryView — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted loadAgents() populates agents via apiRequest('/api/servers')
 *   - sortedAgents computed sorts case-insensitively / numerically by id
 *   - filteredInterfaces computed narrows peers by the search box
 *   - makePeerTarget() builds the per-peer target descriptor (ip / source_if / role)
 *   - toggleTarget()/isTargetSelected()/selectAll()/selectConnected() manage selection
 *   - calcOptimalMTU() applies the overlay-provider -80 rule, floored at 1280
 *   - sparkPoints() is a pure deterministic generator (10 "x,y" pairs)
 *   - completedResults / completedCount computeds filter the live results
 *
 * Only the app-local @/config/api + @/composables/useWebSocket modules are mocked
 * (never a shared lib). A REAL memory vue-router is installed. The WS `on` returns
 * an unsubscribe fn so onUnmounted stays clean. Headless Listbox children are
 * shallow-stubbed so the Dialog/Listbox internals never touch unimplemented APIs.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

const wsOn = vi.fn(() => () => {})
vi.mock('@/composables/useWebSocket', () => ({
  useWebSocket: () => ({ connected: { value: false }, connect: vi.fn(), disconnect: vi.fn(), on: wsOn })
}))

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast }) }))

import MTUDiscoveryView from './MTUDiscoveryView.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', name: 'home', component: { template: '<div />' } }]
})

const stubs = {
  Listbox: true, ListboxButton: true, ListboxOptions: true, ListboxOption: true,
  Menu: true, MenuButton: true, MenuItem: true, MenuItems: true,
  AppCheckbox: true, ConfirmationModal: true
}

const IFACES = [
  {
    id: 'if1', name: 'wg0', protocol: 'wireguard', role: 'server', mtu: 1420, client_mtu: 1420,
    peers: [
      { id: 'p1', name: 'laptop', allowed_ips: '10.0.0.2/32', is_connected: true },
      { id: 'p2', name: 'phone', allowed_ips: '10.0.0.3/32', is_connected: false }
    ]
  },
  {
    id: 'if2', name: 'ovn0', protocol: 'openvpn', role: 'overlay_providers', mtu: 1500, client_mtu: 1400,
    peers: [{ id: 'p3', name: 'tablet', allowed_ips: '10.0.1.2/32', is_connected: true }]
  }
]

async function mountView() {
  const wrapper = mount(MTUDiscoveryView, { global: { plugins: [router], stubs } })
  await flushPromises()
  return wrapper
}

describe('MTUDiscoveryView.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue([{ id: 'zebra' }, { id: 'alpha' }, { id: 'mike' }])
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads agents on mount via apiRequest', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/servers')
    expect(wrapper.vm.agents).toHaveLength(3)
  })

  it('sortedAgents orders ids case-insensitively', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.sortedAgents.map(a => a.id)).toEqual(['alpha', 'mike', 'zebra'])
  })

  it('filteredInterfaces narrows peers by the search query', async () => {
    const wrapper = await mountView()
    wrapper.vm.interfaces = IFACES
    wrapper.vm.search = 'phone'
    await flushPromises()
    const out = wrapper.vm.filteredInterfaces
    expect(out).toHaveLength(1)
    expect(out[0].peers.map(p => p.name)).toEqual(['phone'])
  })

  it('makePeerTarget derives ip, source_if and role for a WireGuard peer', async () => {
    const wrapper = await mountView()
    const t = wrapper.vm.makePeerTarget(IFACES[0], IFACES[0].peers[0])
    expect(t.id).toBe('wireguard-p1')
    expect(t.target_ip).toBe('10.0.0.2')
    expect(t.source_if).toBe('wg0')
    expect(t.interface_role).toBe('server')
    expect(t.ipv6).toBe(false)
  })

  it('toggleTarget adds then removes a target; isTargetSelected tracks it', async () => {
    const wrapper = await mountView()
    const t = wrapper.vm.makePeerTarget(IFACES[0], IFACES[0].peers[0])
    wrapper.vm.toggleTarget(t)
    expect(wrapper.vm.isTargetSelected(t)).toBe(true)
    wrapper.vm.toggleTarget(t)
    expect(wrapper.vm.isTargetSelected(t)).toBe(false)
  })

  it('selectAll/selectConnected populate the selection from interfaces', async () => {
    const wrapper = await mountView()
    wrapper.vm.interfaces = IFACES
    await flushPromises()
    wrapper.vm.selectAll()
    expect(wrapper.vm.selectedTargets).toHaveLength(3)
    wrapper.vm.selectConnected()
    expect(wrapper.vm.selectedTargets.map(t => t.name).sort()).toEqual(['laptop', 'tablet'])
  })

  it('calcOptimalMTU applies the overlay-provider penalty floored at 1280', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.calcOptimalMTU({ discovered_mtu: 0 })).toBe('-')
    // server role: discovered IS the client MTU
    expect(wrapper.vm.calcOptimalMTU({ discovered_mtu: 1400, interface_role: 'server' })).toBe(1400)
    // overlay_providers: discovered - 80
    expect(wrapper.vm.calcOptimalMTU({ discovered_mtu: 1400, interface_role: 'overlay_providers' })).toBe(1320)
    // overlay_providers floored at 1280
    expect(wrapper.vm.calcOptimalMTU({ discovered_mtu: 1300, interface_role: 'overlay_providers' })).toBe(1280)
  })

  it('sparkPoints is a deterministic generator of 10 x,y pairs', async () => {
    const wrapper = await mountView()
    const a = wrapper.vm.sparkPoints('wg0', 1420)
    const b = wrapper.vm.sparkPoints('wg0', 1420)
    expect(a).toBe(b)
    expect(a.split(' ')).toHaveLength(10)
    expect(a.split(' ')[0]).toMatch(/^\d+(\.\d+)?,\d+(\.\d+)?$/)
  })

  it('completedResults / completedCount filter the live results', async () => {
    const wrapper = await mountView()
    wrapper.vm.results = [
      { target_id: 'a', discovered_mtu: 1400 },
      { target_id: 'b', status: 'unreachable' },
      { target_id: 'c', message: 'Queued...' }
    ]
    await flushPromises()
    expect(wrapper.vm.completedCount).toBe(2)
    expect(wrapper.vm.completedResults.map(r => r.target_id).sort()).toEqual(['a', 'b'])
  })

  it('never measures the Internet in place of a client without an address', async () => {
    const wrapper = await mountView()
    const t = wrapper.vm.makePeerTarget(IFACES[0], { id: 'p9', name: 'new', allowed_ips: '' })
    expect(t.target_ip).toBe('')
    wrapper.vm.selectedAgent = 'mike'
    wrapper.vm.selectedTargets = [t]
    apiRequest.mockClear()
    await wrapper.vm.startDiscovery()
    expect(apiRequest).not.toHaveBeenCalled()
    expect(wrapper.vm.completedResults[0].status).toBe('no address')
    expect(wrapper.vm.running).toBe(false)
  })

  it('reports a start error and ends a run the site no longer answers', async () => {
    const wrapper = await mountView()
    wrapper.vm.selectedAgent = 'mike'
    wrapper.vm.selectedTargets = [wrapper.vm.makePeerTarget(IFACES[0], IFACES[0].peers[0])]
    apiRequest.mockRejectedValueOnce(new Error('HTTP 409: The site is offline'))
    await wrapper.vm.startDiscovery()
    expect(showToast).toHaveBeenCalledWith('The site is offline', 'error')
    expect(wrapper.vm.results).toEqual([])

    vi.useFakeTimers()
    apiRequest.mockResolvedValueOnce({ request_id: 'r1' })
    await wrapper.vm.startDiscovery()
    expect(wrapper.vm.running).toBe(true)
    vi.advanceTimersByTime(91000)
    vi.useRealTimers()
    expect(wrapper.vm.running).toBe(false)
    expect(wrapper.vm.completedResults[0].status).toBe('no answer')
  })

  it('applies a measured value to the interface and shows a refusal', async () => {
    const wrapper = await mountView()
    wrapper.vm.selectedAgent = 'mike'
    const r = { interface_name: 'wg0', protocol: 'wireguard', interface_role: 'server', discovered_mtu: 1380, delta: -40 }
    expect(wrapper.vm.canApply(r)).toBe(true)
    expect(wrapper.vm.canApply({ ...r, interface_role: 'overlay_providers' })).toBe(false)
    expect(wrapper.vm.canApply({ ...r, protocol: 'openvpn' })).toBe(false)
    wrapper.vm.askFixMTU(r)
    apiRequest.mockRejectedValueOnce(new Error('HTTP 502: The MTU was not changed: read-only file system'))
    await wrapper.vm.confirmFixMTU()
    expect(apiRequest).toHaveBeenLastCalledWith('/api/v1/tools/mtu-discovery/mike/fix-mtu',
      { method: 'PUT', data: { interface_name: 'wg0', new_mtu: 1380 } })
    expect(showToast).toHaveBeenCalledWith('The MTU was not changed: read-only file system', 'error')
  })
})
