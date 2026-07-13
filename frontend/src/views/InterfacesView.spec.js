// @vitest-environment jsdom
/**
 * Unit tests for InterfacesView.vue: the pure list logic that drives the table --
 * filteredInterfaces (role/agent/status/search), sortedInterfaces (natural-numeric),
 * pagination, the stats KPI aggregation, availableAgents, sortBy toggling, and the
 * truncateIP formatter.
 *
 * Real memory router + real Pinia. Only app-local modules are mocked (@/config/api,
 * @/composables/useWebSocket). useTwinLinks / useClusterGrouping are real but pure
 * (their only network call hits the mocked apiRequest). All heavy/chart/modal
 * children are stubbed by name via mount-scoped global.stubs.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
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
  apiRequest: (...args) => apiRequest(...args)
}))

const wsOn = vi.fn(() => () => {})
vi.mock('@/composables/useWebSocket.js', () => ({
  useWebSocket: () => ({ connected: { value: false }, connect: vi.fn(), disconnect: vi.fn(), on: wsOn })
}))
vi.mock('@/composables/useWebSocket', () => ({
  useWebSocket: () => ({ connected: { value: false }, connect: vi.fn(), disconnect: vi.fn(), on: wsOn })
}))

const addToast = vi.fn()
vi.mock('@/composables/useToast.js', () => ({ useToast: () => ({ addToast }) }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ addToast }) }))

import InterfacesView from './InterfacesView.vue'

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'home', component: { template: '<div/>' } },
      { path: '/interfaces', name: 'interfaces', component: { template: '<div/>' } }
    ]
  })
}

// Stub every heavy / chart / modal child by name -- keeps the mount deterministic.
const stubs = {
  AppSwitch: true,
  InterfaceSetupWizard: true,
  ConfirmationModal: true,
  AppTooltip: true,
  InterfaceRoleModeModal: true,
  MassDeleteIndicator: true,
  ExitPoolConfigModal: true,
  TwinChipMenu: true,
  TwinClusterConnector: true,
  ProtocolLogo: true,
  Menu: true,
  MenuButton: true,
  MenuItem: true,
  MenuItems: true,
  Dialog: true,
  DialogPanel: true,
  DialogTitle: true,
  TransitionChild: true,
  TransitionRoot: true
}

function iface(over = {}) {
  return {
    id: 1,
    interface_name: 'wg0',
    agent_id: 'agent-a',
    interface_role: 'server',
    interface_type: 'wireguard',
    status: 'active',
    address: ['10.0.0.1/24'],
    peer_count: 2,
    connected_peers: 1,
    ...over
  }
}

async function mountView(initialInterfaces = []) {
  apiRequest.mockImplementation((url) => {
    if (url === '/api/v1/interfaces') return Promise.resolve(initialInterfaces)
    if (url === '/api/v1/interfaces/twins') return Promise.resolve({ twins: [] })
    if (url === '/api/v1/agents') return Promise.resolve([])
    return Promise.resolve({})
  })
  const router = makeRouter()
  router.push('/interfaces')
  await router.isReady()
  const wrapper = mount(InterfacesView, {
    global: { plugins: [router, createPinia()], stubs }
  })
  await flushPromises()
  return { wrapper, router }
}

describe('InterfacesView.vue', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    apiRequest.mockReset()
    wsOn.mockClear()
    addToast.mockReset()
  })

  afterEach(() => {
    vi.runOnlyPendingTimers()
    vi.useRealTimers()
    vi.clearAllMocks()
  })

  it('loads interfaces on mount and excludes overlay peer interfaces from the list', async () => {
    const { wrapper } = await mountView([
      iface({ id: 1, interface_name: 'wg0' }),
      iface({ id: 2, interface_name: 'wgOverlayPeer', interface_role: 'overlay' })
    ])
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/interfaces')
    expect(wrapper.vm.interfaces).toHaveLength(2)
    // overlay role is filtered out of the visible list
    expect(wrapper.vm.filteredInterfaces.map(i => i.interface_name)).toEqual(['wg0'])
  })

  it('filters by agent, role, status and free-text search', async () => {
    const { wrapper } = await mountView([
      iface({ id: 1, interface_name: 'wg0', agent_id: 'agent-a', status: 'active' }),
      iface({ id: 2, interface_name: 'wg1', agent_id: 'agent-b', status: 'inactive' }),
      iface({ id: 3, interface_name: 'tun0', agent_id: 'agent-a', interface_role: 'client', status: 'active' })
    ])
    wrapper.vm.filters.agent = 'agent-a'
    await flushPromises()
    expect(wrapper.vm.filteredInterfaces.map(i => i.id).sort()).toEqual([1, 3])

    wrapper.vm.filters.agent = 'all'
    wrapper.vm.filters.status = 'inactive'
    await flushPromises()
    expect(wrapper.vm.filteredInterfaces.map(i => i.id)).toEqual([2])

    wrapper.vm.filters.status = 'all'
    wrapper.vm.filters.role = 'client'
    await flushPromises()
    expect(wrapper.vm.filteredInterfaces.map(i => i.id)).toEqual([3])

    wrapper.vm.filters.role = 'all'
    wrapper.vm.filters.search = 'tun'
    await flushPromises()
    expect(wrapper.vm.filteredInterfaces.map(i => i.id)).toEqual([3])
  })

  it('search also matches agent id and address fields', async () => {
    const { wrapper } = await mountView([
      iface({ id: 1, interface_name: 'wg0', agent_id: 'paris', address: ['10.9.9.1/24'] }),
      iface({ id: 2, interface_name: 'wg1', agent_id: 'london', address: ['172.16.0.1/24'] })
    ])
    wrapper.vm.filters.search = 'paris'
    await flushPromises()
    expect(wrapper.vm.filteredInterfaces.map(i => i.id)).toEqual([1])
    wrapper.vm.filters.search = '172.16'
    await flushPromises()
    expect(wrapper.vm.filteredInterfaces.map(i => i.id)).toEqual([2])
  })

  it('sorts interface_name with natural-numeric ordering', async () => {
    const { wrapper } = await mountView([
      iface({ id: 1, interface_name: 'wg10' }),
      iface({ id: 2, interface_name: 'wg2' }),
      iface({ id: 3, interface_name: 'wg1' })
    ])
    expect(wrapper.vm.sortedInterfaces.map(i => i.interface_name)).toEqual(['wg1', 'wg2', 'wg10'])
    wrapper.vm.sortBy('interface_name') // toggles to desc
    await flushPromises()
    expect(wrapper.vm.sortOrder).toBe('desc')
    expect(wrapper.vm.sortedInterfaces.map(i => i.interface_name)).toEqual(['wg10', 'wg2', 'wg1'])
  })

  it('aggregates the stats KPIs from the filtered set', async () => {
    const { wrapper } = await mountView([
      iface({ id: 1, status: 'active', peer_count: 3, connected_peers: 2 }),
      iface({ id: 2, status: 'inactive', peer_count: 1, connected_peers: 0 }),
      iface({ id: 3, interface_role: 'overlay', status: 'active', peer_count: 5, connected_peers: 5 })
    ])
    // overlay (id 3) excluded from filteredInterfaces and therefore from stats
    expect(wrapper.vm.stats).toEqual({ total: 2, active: 1, totalPeers: 4, connectedPeers: 2 })
  })

  it('KPI cards drive the status filter and toggle back off when re-clicked', async () => {
    const { wrapper } = await mountView([
      iface({ id: 1, interface_name: 'wg0', status: 'active' }),
      iface({ id: 2, interface_name: 'wg1', status: 'inactive' })
    ])
    // Total Interfaces (status 'all') and Active (status 'active'). The peer-count
    // sums are aggregates and stay inert.
    const cards = wrapper.findAll('.if-kpi.is-clickable')
    expect(cards).toHaveLength(2)

    await cards[1].trigger('click')
    expect(wrapper.vm.filters.status).toBe('active')
    expect(wrapper.vm.filteredInterfaces.map(i => i.id)).toEqual([1])
    expect(cards[1].attributes('aria-pressed')).toBe('true')
    expect(cards[1].classes()).toContain('is-active')

    // Re-clicking the active card falls back to the 'all' sentinel.
    await cards[1].trigger('click')
    expect(wrapper.vm.filters.status).toBe('all')
    expect(wrapper.vm.filteredInterfaces.map(i => i.id)).toEqual([1, 2])
    expect(cards[1].attributes('aria-pressed')).toBe('false')
  })

  it('the Total card resets the status filter and rewinds pagination', async () => {
    const { wrapper } = await mountView([
      iface({ id: 1, status: 'active' }),
      iface({ id: 2, status: 'inactive' })
    ])
    const cards = wrapper.findAll('.if-kpi.is-clickable')

    await cards[1].trigger('click')
    wrapper.vm.currentPage = 2
    await cards[0].trigger('click')
    expect(wrapper.vm.filters.status).toBe('all')
    expect(wrapper.vm.currentPage).toBe(1)
    expect(cards[0].attributes('aria-pressed')).toBe('true')
    expect(cards[1].classes()).not.toContain('is-active')
  })

  it('paginates sortedInterfaces by pageSize', async () => {
    const many = Array.from({ length: 25 }, (_, n) =>
      iface({ id: n + 1, interface_name: `wg${n + 1}` }))
    const { wrapper } = await mountView(many)
    expect(wrapper.vm.totalPages).toBe(2) // 25 / 20
    expect(wrapper.vm.tableClusters).toHaveLength(20)
    wrapper.vm.currentPage = 2
    await flushPromises()
    expect(wrapper.vm.tableClusters).toHaveLength(5)
  })

  it('availableAgents merges interface agents with fetched agents, sorted', async () => {
    apiRequest.mockReset()
    apiRequest.mockImplementation((url) => {
      if (url === '/api/v1/interfaces') return Promise.resolve([
        iface({ id: 1, agent_id: 'agent-b' }),
        iface({ id: 2, agent_id: 'agent-overlay', interface_role: 'overlay' })
      ])
      if (url === '/api/v1/interfaces/twins') return Promise.resolve({ twins: [] })
      if (url === '/api/v1/agents') return Promise.resolve([{ id: 'agent-a' }, { id: 'agent-c' }])
      return Promise.resolve({})
    })
    const router = makeRouter()
    router.push('/interfaces')
    await router.isReady()
    const wrapper = mount(InterfacesView, { global: { plugins: [router, createPinia()], stubs } })
    await flushPromises()
    // overlay interface's agent is excluded; remaining merged + natural sort
    expect(wrapper.vm.availableAgents).toEqual(['agent-a', 'agent-b', 'agent-c'])
  })

  it('truncateIP shortens long IPv6 but leaves IPv4 and short values intact', async () => {
    const { wrapper } = await mountView([iface()])
    expect(wrapper.vm.truncateIP('')).toBe('')
    expect(wrapper.vm.truncateIP('10.0.0.1')).toBe('10.0.0.1')
    expect(wrapper.vm.truncateIP('fe80::1')).toBe('fe80::1') // short v6 untouched
    const long = '2001:0db8:85a3:0000:0000:8a2e:0370:7334/64'
    const out = wrapper.vm.truncateIP(long)
    expect(out).toContain('...')
    expect(out.endsWith('/64')).toBe(true)
  })
})
