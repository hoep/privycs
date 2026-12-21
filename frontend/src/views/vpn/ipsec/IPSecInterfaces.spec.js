// @vitest-environment jsdom
/**
 * IPSecInterfaces — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - onMounted calls getIPSecInterfaces() and clears `loading`
 *   - stats derive total/active/connections/clients from the filtered list
 *   - availableAgents is the sorted unique agent set
 *   - filteredInterfaces applies search/agent/status/type filters
 *   - sortBy toggles direction / switches column and resets page
 *   - sortedInterfaces natural-sorts interface_name
 *   - pagination (pageSize 20) slices sortedInterfaces
 *   - confirmDelete opens the modal; deleteInterface calls the API + refetches
 *   - label/badge helpers map known + unknown keys
 *
 * App-local modules ('@/services/ipsecApi', '@/config/api',
 * '@/composables/useToast', twin composables) are mocked (NOT shared libs).
 * Heavy children stubbed mount-scoped. Real memory router installed.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { ref } from 'vue'

vi.mock('@/services/ipsecApi', () => ({
  getIPSecInterfaces: vi.fn(),
  startIPSecInterface: vi.fn(),
  stopIPSecInterface: vi.fn(),
  deleteIPSecInterface: vi.fn(),
  updateIPSecInterface: vi.fn(),
  setIPSecInterfaceAutostart: vi.fn(),
}))
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn().mockResolvedValue({}),
}))
const toast = { success: vi.fn(), error: vi.fn(), warning: vi.fn(), info: vi.fn(), showToast: vi.fn() }
vi.mock('@/composables/useToast', () => ({ useToast: () => toast }))
vi.mock('@/composables/useTwinLinks', () => ({
  useTwinLinks: () => ({ refresh: vi.fn(), twinFor: () => null }),
  groupTwinsAdjacent: (list) => list,
}))
vi.mock('@/composables/useClusterGrouping', () => ({
  useClusterGrouping: () => ({ clusters: ref([]), isCollapsed: () => false, toggleCollapsed: vi.fn() }),
  shortAgentName: (id) => id,
}))

import {
  getIPSecInterfaces,
  startIPSecInterface,
  stopIPSecInterface,
  deleteIPSecInterface,
} from '@/services/ipsecApi'
import IPSecInterfaces from './IPSecInterfaces.vue'

function makeIface(over = {}) {
  return {
    id: 'if-' + (over.interface_name || 'x'),
    interface_name: 'ipsec1',
    agent_id: 'agent-a',
    status: 'active',
    interface_type: 'roadwarrior',
    child_sa_count: 0,
    connected_clients: 0,
    autostart: false,
    ...over,
  }
}

const stubChildren = {
  ProtocolLogo: true,
  IPSecEditModal: true,
  AddTwinModal: true,
  TwinChipMenu: true,
  TwinClusterConnector: true,
  ConfirmationModal: true,
  AppSwitch: true,
  AppTooltip: { template: '<span><slot /></span>' },
}

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/', component: { template: '<div />' } },
    { path: '/vpn/ipsec/interfaces', component: IPSecInterfaces },
    { path: '/vpn/unified/connections/gap-analyzer', component: { template: '<div />' } },
  ],
})

async function mountView(interfaces = []) {
  getIPSecInterfaces.mockResolvedValue({ interfaces })
  router.push('/vpn/ipsec/interfaces')
  await router.isReady()
  const wrapper = mount(IPSecInterfaces, {
    global: { plugins: [router], stubs: stubChildren },
  })
  await flushPromises()
  return wrapper
}

describe('IPSecInterfaces', () => {
  let savedResizeObserver
  beforeEach(() => {
    savedResizeObserver = global.ResizeObserver
    global.ResizeObserver = class {
      observe() {}
      unobserve() {}
      disconnect() {}
    }
    getIPSecInterfaces.mockReset()
    startIPSecInterface.mockReset()
    stopIPSecInterface.mockReset()
    deleteIPSecInterface.mockReset()
    Object.values(toast).forEach((fn) => fn.mockReset())
  })
  afterEach(() => {
    global.ResizeObserver = savedResizeObserver
    vi.restoreAllMocks()
  })

  it('fetches interfaces on mount and clears loading', async () => {
    const wrapper = await mountView([makeIface()])
    expect(getIPSecInterfaces).toHaveBeenCalled()
    expect(wrapper.vm.loading).toBe(false)
    expect(wrapper.vm.interfaces).toHaveLength(1)
  })

  it('stats derive total/active/connections/clients', async () => {
    const wrapper = await mountView([
      makeIface({ interface_name: 'a', status: 'active', child_sa_count: 2, connected_clients: 3 }),
      makeIface({ interface_name: 'b', status: 'inactive', child_sa_count: 1, connected_clients: 1 }),
    ])
    expect(wrapper.vm.stats).toEqual({ total: 2, active: 1, totalConnections: 3, connectedClients: 4 })
  })

  it('availableAgents is the sorted unique agent set', async () => {
    const wrapper = await mountView([
      makeIface({ interface_name: 'a', agent_id: 'zeta' }),
      makeIface({ interface_name: 'b', agent_id: 'alpha' }),
      makeIface({ interface_name: 'c', agent_id: 'alpha' }),
    ])
    expect(wrapper.vm.availableAgents).toEqual(['alpha', 'zeta'])
  })

  it('filteredInterfaces applies the search filter', async () => {
    const wrapper = await mountView([
      makeIface({ interface_name: 'roadwarrior-vpn' }),
      makeIface({ interface_name: 'site-link' }),
    ])
    wrapper.vm.filters.search = 'road'
    await flushPromises()
    expect(wrapper.vm.filteredInterfaces.map((i) => i.interface_name)).toEqual(['roadwarrior-vpn'])
  })

  it('KPI cards drive the status filter and toggle back off when re-clicked', async () => {
    const wrapper = await mountView([
      makeIface({ interface_name: 'ipsec1', status: 'active' }),
      makeIface({ interface_name: 'ipsec2', status: 'inactive' }),
    ])
    // Total / Active. The connection and client sums are aggregates and stay inert.
    const cards = wrapper.findAll('.if-kpi.is-clickable')
    expect(cards).toHaveLength(2)

    await cards[1].trigger('click')
    expect(wrapper.vm.filters.status).toBe('active')
    expect(wrapper.vm.filteredInterfaces.map((i) => i.interface_name)).toEqual(['ipsec1'])
    expect(cards[1].attributes('aria-pressed')).toBe('true')
    expect(cards[1].classes()).toContain('is-active')

    await cards[1].trigger('click')
    expect(wrapper.vm.filters.status).toBe('all')
    expect(wrapper.vm.filteredInterfaces).toHaveLength(2)
    expect(cards[1].attributes('aria-pressed')).toBe('false')
  })

  it('a card click rewinds pagination through the deep filters watcher', async () => {
    const wrapper = await mountView([
      makeIface({ interface_name: 'ipsec1', status: 'active' }),
      makeIface({ interface_name: 'ipsec2', status: 'inactive' }),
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

  it('sortBy toggles direction on same column and resets page', async () => {
    const wrapper = await mountView([makeIface()])
    wrapper.vm.currentPage = 3
    wrapper.vm.sortBy('interface_name') // already the default column -> flips to desc
    expect(wrapper.vm.sortOrder).toBe('desc')
    expect(wrapper.vm.currentPage).toBe(1)
  })

  it('sortedInterfaces natural-sorts interface_name', async () => {
    const wrapper = await mountView([
      makeIface({ interface_name: 'ipsec10' }),
      makeIface({ interface_name: 'ipsec2' }),
      makeIface({ interface_name: 'ipsec1' }),
    ])
    expect(wrapper.vm.sortedInterfaces.map((i) => i.interface_name)).toEqual([
      'ipsec1',
      'ipsec2',
      'ipsec10',
    ])
  })

  it('paginates the sorted list with pageSize 20', async () => {
    const many = Array.from({ length: 45 }, (_, i) =>
      makeIface({ interface_name: 'ipsec' + String(i).padStart(3, '0') })
    )
    const wrapper = await mountView(many)
    expect(wrapper.vm.totalPages).toBe(3)
    expect(wrapper.vm.paginatedInterfaces).toHaveLength(20)
    wrapper.vm.currentPage = 3
    await flushPromises()
    expect(wrapper.vm.paginatedInterfaces).toHaveLength(5)
  })

  it('confirmDelete opens modal; deleteInterface calls the API then refetches', async () => {
    deleteIPSecInterface.mockResolvedValue({})
    const target = makeIface({ interface_name: 'gone', id: 'if-gone' })
    const wrapper = await mountView([target])
    wrapper.vm.confirmDelete(target)
    expect(wrapper.vm.showDeleteModal).toBe(true)
    expect(wrapper.vm.interfaceToDelete.id).toBe('if-gone')
    await wrapper.vm.deleteInterface()
    expect(deleteIPSecInterface).toHaveBeenCalledWith('if-gone')
    expect(getIPSecInterfaces).toHaveBeenCalledTimes(2)
    expect(wrapper.vm.showDeleteModal).toBe(false)
  })

  it('label/badge helpers map known and unknown keys', async () => {
    const wrapper = await mountView([])
    expect(wrapper.vm.getTypeLabel('site_to_site')).toBe('Site-to-Site')
    expect(wrapper.vm.getTypeLabel('mystery')).toBe('mystery')
    expect(wrapper.vm.getAuthDisplayName('psk')).toBe('Pre-Shared Key')
    expect(wrapper.vm.statusPillClass('error')).toBe('pill err')
    expect(wrapper.vm.formatRemoteAddrs(['1.1.1.1', '2.2.2.2'])).toBe('1.1.1.1, 2.2.2.2')
    expect(wrapper.vm.formatRemoteAddrs([])).toBe('%any')
  })
})
