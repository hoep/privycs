// @vitest-environment jsdom
/**
 * OpenVPNInterfaces — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - onMounted -> loadInterfaces normalizes connected_client_count ->
 *     connected_clients and aggregates the stats ref
 *   - availableAgents derives the sorted unique agent set from interfaces
 *   - filteredInterfaces applies search/agent/role/status/protocol filters
 *   - sortedInterfaces natural-sorts interface_name; sortBy toggles + resets page
 *   - paginatedInterfaces / totalPages page the sorted list (size 20)
 *   - kpiTotal / kpiActive / kpiConnectedClients computeds
 *
 * Real memory router; app-local services + composables mocked (NOT shared libs).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { ref } from 'vue'

vi.mock('@/services/openvpnApi', () => ({
  getOpenVPNInterfaces: vi.fn(),
  createOpenVPNInterface: vi.fn(),
  updateOpenVPNInterface: vi.fn(),
  deleteOpenVPNInterface: vi.fn(),
  startOpenVPNInterface: vi.fn(),
  stopOpenVPNInterface: vi.fn(),
  restartOpenVPNInterface: vi.fn(),
  setOpenVPNAutostart: vi.fn(),
}))

vi.mock('@/config/api', () => ({ apiRequest: vi.fn().mockResolvedValue([]) }))

vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast: vi.fn() }),
}))
vi.mock('@/composables/useDialog', () => ({
  useDialog: () => ({ showConfirm: vi.fn(), showAlert: vi.fn() }),
}))
vi.mock('@/composables/useOpenVPNWebSocket', () => ({
  useOpenVPNWebSocket: () => ({ connected: ref(false), totalConnectedClients: ref(0) }),
}))
vi.mock('@/composables/useTwinLinks', () => ({
  useTwinLinks: () => ({ refresh: vi.fn(), twinFor: () => null }),
  groupTwinsAdjacent: (list) => list,
}))
vi.mock('@/composables/useClusterGrouping', () => ({
  useClusterGrouping: () => ({ clusters: ref([]), isCollapsed: () => false, toggleCollapsed: vi.fn() }),
  shortAgentName: (a) => a,
}))

import { getOpenVPNInterfaces } from '@/services/openvpnApi'
import OpenVPNInterfaces from './OpenVPNInterfaces.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const routes = [
  { path: '/vpn/openvpn/interfaces', name: 'list', component: OpenVPNInterfaces },
]

const childStubs = {
  AppListbox: true,
  AppSwitch: true,
  MassDeleteIndicator: true,
  AddTwinModal: true,
  TwinChipMenu: true,
  TwinClusterConnector: true,
  ProtocolLogo: true,
  AllowedIpsGeneratorModal: true,
  ExitPoolConfigModal: true,
  OpenVPNEditModal: true,
  ConfirmationModal: true,
  AppTooltip: { template: '<span><slot /></span>' },
}

function makeIface(over = {}) {
  return {
    id: 1,
    interface_name: 'ovpn0',
    agent_id: 'agent-1',
    interface_role: 'server',
    status: 'active',
    protocol: 'udp',
    server_network: '10.8.0.0/24',
    client_count: 5,
    connected_client_count: 2,
    ...over,
  }
}

async function mountView(interfaces = [], total) {
  getOpenVPNInterfaces.mockResolvedValue({ interfaces, total: total ?? interfaces.length })
  const router = createRouter({ history: createMemoryHistory(), routes })
  router.push('/vpn/openvpn/interfaces')
  await router.isReady()
  const wrapper = mount(OpenVPNInterfaces, {
    global: { plugins: [router], stubs: childStubs },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('OpenVPNInterfaces', () => {
  beforeEach(() => {
    getOpenVPNInterfaces.mockReset()
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('loads interfaces on mount and normalizes connected_client_count', async () => {
    const { wrapper } = await mountView([makeIface({ connected_client_count: 3 })])
    expect(getOpenVPNInterfaces).toHaveBeenCalled()
    expect(wrapper.vm.loading).toBe(false)
    expect(wrapper.vm.interfaces[0].connected_clients).toBe(3)
  })

  it('aggregates the stats ref from loaded interfaces', async () => {
    const { wrapper } = await mountView(
      [
        makeIface({ id: 1, status: 'active', client_count: 5, connected_client_count: 2 }),
        makeIface({ id: 2, status: 'inactive', client_count: 1, connected_client_count: 0 }),
      ],
      9
    )
    expect(wrapper.vm.stats.total).toBe(9)
    expect(wrapper.vm.stats.active).toBe(1)
    expect(wrapper.vm.stats.totalClients).toBe(6)
    expect(wrapper.vm.stats.connectedClients).toBe(2)
  })

  it('availableAgents is the sorted unique agent set', async () => {
    const { wrapper } = await mountView([
      makeIface({ id: 1, agent_id: 'zeta' }),
      makeIface({ id: 2, agent_id: 'alpha' }),
      makeIface({ id: 3, agent_id: 'alpha' }),
    ])
    expect(wrapper.vm.availableAgents).toEqual(['alpha', 'zeta'])
  })

  it('filteredInterfaces applies the role + status + search filters', async () => {
    const { wrapper } = await mountView([
      makeIface({ id: 1, interface_name: 'ovpn0', interface_role: 'server', status: 'active' }),
      makeIface({ id: 2, interface_name: 'ovpn1', interface_role: 'routing', status: 'inactive' }),
    ])
    wrapper.vm.filters.role = 'routing'
    await flushPromises()
    expect(wrapper.vm.filteredInterfaces.map((i) => i.id)).toEqual([2])

    wrapper.vm.filters.role = 'all'
    wrapper.vm.filters.status = 'active'
    await flushPromises()
    expect(wrapper.vm.filteredInterfaces.map((i) => i.id)).toEqual([1])

    wrapper.vm.filters.status = 'all'
    wrapper.vm.filters.search = 'ovpn1'
    await flushPromises()
    expect(wrapper.vm.filteredInterfaces.map((i) => i.id)).toEqual([2])
  })

  it('sortedInterfaces natural-sorts interface_name and sortBy toggles', async () => {
    const { wrapper } = await mountView([
      makeIface({ id: 1, interface_name: 'ovpn10' }),
      makeIface({ id: 2, interface_name: 'ovpn2' }),
    ])
    // default interface_name asc -> ovpn2 before ovpn10 (numeric)
    expect(wrapper.vm.sortedInterfaces.map((i) => i.interface_name)).toEqual(['ovpn2', 'ovpn10'])
    wrapper.vm.sortBy('interface_name') // -> desc
    await flushPromises()
    expect(wrapper.vm.sortOrder).toBe('desc')
    expect(wrapper.vm.sortedInterfaces.map((i) => i.interface_name)).toEqual(['ovpn10', 'ovpn2'])
  })

  it('sortBy on a new column sets asc and resets the page', async () => {
    const { wrapper } = await mountView([makeIface()])
    wrapper.vm.currentPage = 4
    wrapper.vm.sortBy('agent_id')
    expect(wrapper.vm.sortColumn).toBe('agent_id')
    expect(wrapper.vm.sortOrder).toBe('asc')
    expect(wrapper.vm.currentPage).toBe(1)
  })

  it('paginatedInterfaces / totalPages page the sorted list (size 20)', async () => {
    const many = Array.from({ length: 25 }, (_, i) =>
      makeIface({ id: i, interface_name: `ovpn${String(i).padStart(2, '0')}` })
    )
    const { wrapper } = await mountView(many)
    expect(wrapper.vm.totalPages).toBe(2)
    expect(wrapper.vm.paginatedInterfaces).toHaveLength(20)
    wrapper.vm.currentPage = 2
    await flushPromises()
    expect(wrapper.vm.paginatedInterfaces).toHaveLength(5)
  })

  it('kpi computeds track the filtered list', async () => {
    const { wrapper } = await mountView([
      makeIface({ id: 1, status: 'active', client_count: 4, connected_clients: 2, connected_client_count: 2 }),
      makeIface({ id: 2, status: 'inactive', client_count: 3, connected_clients: 0, connected_client_count: 0 }),
    ])
    expect(wrapper.vm.kpiTotal).toBe(2)
    expect(wrapper.vm.kpiActive).toBe(1)
    expect(wrapper.vm.kpiTotalClients).toBe(7)
    expect(wrapper.vm.kpiConnectedClients).toBe(2)
  })

  it('KPI cards drive the status filter and toggle back off when re-clicked', async () => {
    const { wrapper } = await mountView([
      makeIface({ id: 1, status: 'active' }),
      makeIface({ id: 2, status: 'inactive' }),
    ])
    // Total / Active. The client sums are aggregates and stay inert.
    const cards = wrapper.findAll('.if-kpi.is-clickable')
    expect(cards).toHaveLength(2)

    await cards[1].trigger('click')
    expect(wrapper.vm.filters.status).toBe('active')
    expect(wrapper.vm.filteredInterfaces.map((i) => i.id)).toEqual([1])
    expect(cards[1].attributes('aria-pressed')).toBe('true')
    expect(cards[1].classes()).toContain('is-active')

    await cards[1].trigger('click')
    expect(wrapper.vm.filters.status).toBe('all')
    expect(wrapper.vm.filteredInterfaces.map((i) => i.id)).toEqual([1, 2])
    expect(cards[1].attributes('aria-pressed')).toBe('false')
  })

  it('a card click rewinds pagination through the deep filters watcher', async () => {
    const { wrapper } = await mountView([
      makeIface({ id: 1, status: 'active' }),
      makeIface({ id: 2, status: 'inactive' }),
    ])
    const cards = wrapper.findAll('.if-kpi.is-clickable')

    // This view passes no onChange -- the deep watcher on `filters` owns the rewind.
    wrapper.vm.currentPage = 3
    await cards[1].trigger('click')
    await flushPromises()
    expect(wrapper.vm.currentPage).toBe(1)

    // The Total card holds the 'all' sentinel.
    await cards[0].trigger('click')
    expect(wrapper.vm.filters.status).toBe('all')
    expect(cards[0].attributes('aria-pressed')).toBe('true')
  })
})
