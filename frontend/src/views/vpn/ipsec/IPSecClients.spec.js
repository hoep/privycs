// @vitest-environment jsdom
/**
 * IPSecClients — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - getTabFromPath maps the route segment to the active tab
 *   - onMounted fetches connections + interfaces and clears `loading`
 *   - clientConnections / exitPointConnections split via isExitPoint
 *   - clientStats / exitStats derive counts and byte sums
 *   - filteredClientConnections applies search/interface/status filters
 *   - sortByColumn toggles direction / switches column and resets page
 *   - pagination (itemsPerPage 10) slices sortedClientConnections
 *   - extractIP / formatEndpoint parse udp/ipv6 endpoints
 *   - formatBytes / formatDate format helpers
 *   - bulk selection toggles + select-all
 *
 * App-local modules ('@/services/ipsecApi', '@/services/unifiedVpnApi',
 * '@/composables/useToast', '@/composables/useGeolocation') mocked (NOT
 * shared libs). Heavy children stubbed mount-scoped. Real memory router.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { ref } from 'vue'

vi.mock('@/services/ipsecApi', () => ({
  getIPSecConnections: vi.fn(),
  getIPSecInterfaces: vi.fn(),
  terminateIPSecConnection: vi.fn(),
  IPSEC_CONNECTIONS_MAX: 1000,
}))
vi.mock('@/services/unifiedVpnApi', () => ({ default: {} }))
const toast = { success: vi.fn(), error: vi.fn(), warning: vi.fn(), info: vi.fn(), showToast: vi.fn() }
vi.mock('@/composables/useToast', () => ({ useToast: () => toast }))
vi.mock('@/composables/useGeolocation', () => ({
  useGeolocation: () => ({ batchLookupIPs: vi.fn().mockResolvedValue(new Map()), geolocationAvailable: ref(false) }),
}))

const { apiRequest } = vi.hoisted(() => ({ apiRequest: vi.fn() }))
vi.mock('@/config/api', async (original) => ({ ...(await original()), apiRequest }))
vi.mock('@/components/ipsec/IPSecProfileDownloadModal.vue', () => ({ default: { template: '<div />' } }))

import { getIPSecConnections, getIPSecInterfaces } from '@/services/ipsecApi'
import IPSecClients from './IPSecClients.vue'

function makeConn(over = {}) {
  return {
    id: 1,
    connection_name: 'conn',
    interface_name: 'ipsec1',
    interface_role: 'roadwarrior',
    is_connected: true,
    is_exit_point: false,
    bytes_in: 0,
    bytes_out: 0,
    remote_address: '1.2.3.4',
    ...over,
  }
}

const stubChildren = {
  IPSecClientsGeoGraph: true,
  IPSecTemplatesTab: true,
  ProtocolLogo: true,
  AppCheckbox: true,
  PeerAvatar: true,
  FlagIcon: true,
  PeerRoutingConfig: true,
  GeolocationTooltip: true,
  ActivityStateBadge: true,
  AddSimpleIPSecConnectionModal: true,
  AddExtendedIPSecConnectionModal: true,
  ConfirmationModal: true,
  AppTooltip: { template: '<span><slot /></span>' },
}

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/', component: { template: '<div />' } },
    { path: '/vpn/ipsec/clients/:tab?', component: IPSecClients },
  ],
})

async function mountView(connections = [], path = '/vpn/ipsec/clients/overview') {
  getIPSecConnections.mockResolvedValue({ connections })
  getIPSecInterfaces.mockResolvedValue({ interfaces: [] })
  router.push(path)
  await router.isReady()
  const wrapper = mount(IPSecClients, {
    global: { plugins: [router], stubs: stubChildren },
  })
  await flushPromises()
  return wrapper
}

describe('IPSecClients', () => {
  let savedResizeObserver
  beforeEach(() => {
    savedResizeObserver = global.ResizeObserver
    global.ResizeObserver = class {
      observe() {}
      unobserve() {}
      disconnect() {}
    }
    getIPSecConnections.mockReset()
    getIPSecInterfaces.mockReset()
    Object.values(toast).forEach((fn) => fn.mockReset())
  })
  afterEach(() => {
    global.ResizeObserver = savedResizeObserver
    vi.restoreAllMocks()
  })

  it('maps the route segment to the active tab and fetches on mount', async () => {
    const wrapper = await mountView([makeConn()], '/vpn/ipsec/clients/exitpoints')
    expect(wrapper.vm.activeTab).toBe('exitpoints')
    expect(getIPSecConnections).toHaveBeenCalled()
    expect(wrapper.vm.loading).toBe(false)
  })

  it('splits client vs exit-point connections', async () => {
    const wrapper = await mountView([
      makeConn({ id: 1, interface_role: 'roadwarrior' }),
      makeConn({ id: 2, interface_role: 'overlay_exit' }),
      makeConn({ id: 3, is_exit_point: true }),
    ])
    expect(wrapper.vm.clientConnections.map((c) => c.id)).toEqual([1])
    expect(wrapper.vm.exitPointConnections.map((c) => c.id)).toEqual([2, 3])
  })

  it('clientStats counts total/connected/disconnected/interfaces', async () => {
    const wrapper = await mountView([
      makeConn({ id: 1, is_connected: true, interface_name: 'a' }),
      makeConn({ id: 2, is_connected: false, interface_name: 'a' }),
      makeConn({ id: 3, is_connected: true, interface_name: 'b' }),
    ])
    wrapper.vm.interfaces = [{ id: 1, status: 'active' }, { id: 2, status: 'active' }, { id: 3, status: 'inactive' }]
    expect(wrapper.vm.clientStats).toEqual({
      total: 3,
      connected: 2,
      disconnected: 1,
      activeInterfaces: 2,
    })
  })

  it('exitStats sums bytes in/out', async () => {
    const wrapper = await mountView([
      makeConn({ id: 1, is_exit_point: true, is_connected: true, bytes_in: 100, bytes_out: 50 }),
      makeConn({ id: 2, is_exit_point: true, is_connected: false, bytes_in: 200, bytes_out: 25 }),
    ])
    expect(wrapper.vm.exitStats).toEqual({ total: 2, online: 1, bytesIn: 300, bytesOut: 75 })
  })

  it('filteredClientConnections applies the search filter', async () => {
    const wrapper = await mountView([
      makeConn({ id: 1, connection_name: 'roadwarrior-pc' }),
      makeConn({ id: 2, connection_name: 'office-laptop' }),
    ])
    wrapper.vm.filters.search = 'road'
    await flushPromises()
    expect(wrapper.vm.filteredClientConnections.map((c) => c.id)).toEqual([1])
  })

  it('KPI cards drive the status filter and toggle back off when re-clicked', async () => {
    const wrapper = await mountView([
      makeConn({ id: 1, is_connected: true }),
      makeConn({ id: 2, is_connected: false }),
    ])
    // Total / Connected / Disconnected. Active Interfaces is a cardinality and stays inert.
    const cards = wrapper.findAll('.if-kpi.is-clickable')
    expect(cards).toHaveLength(3)

    await cards[1].trigger('click')
    expect(wrapper.vm.filters.status).toBe('connected')
    expect(wrapper.vm.filteredClientConnections.map((c) => c.id)).toEqual([1])
    expect(cards[1].attributes('aria-pressed')).toBe('true')
    expect(cards[1].classes()).toContain('is-active')

    await cards[1].trigger('click')
    expect(wrapper.vm.filters.status).toBe('all')
    expect(wrapper.vm.filteredClientConnections.map((c) => c.id)).toEqual([1, 2])
    expect(cards[1].attributes('aria-pressed')).toBe('false')
  })

  it('the Disconnected card selects offline clients and Total resets + rewinds the page', async () => {
    const wrapper = await mountView([
      makeConn({ id: 1, is_connected: true }),
      makeConn({ id: 2, is_connected: false }),
    ])
    const cards = wrapper.findAll('.if-kpi.is-clickable')

    await cards[2].trigger('click')
    expect(wrapper.vm.filters.status).toBe('disconnected')
    expect(wrapper.vm.filteredClientConnections.map((c) => c.id)).toEqual([2])

    wrapper.vm.currentPage = 2
    await cards[0].trigger('click')
    expect(wrapper.vm.filters.status).toBe('all')
    expect(wrapper.vm.currentPage).toBe(1)
    expect(cards[2].classes()).not.toContain('is-active')
  })

  it('sortByColumn toggles direction and resets page', async () => {
    const wrapper = await mountView([makeConn()])
    wrapper.vm.currentPage = 2
    wrapper.vm.sortByColumn('connection_name') // default column -> desc
    expect(wrapper.vm.sortOrder).toBe('desc')
    expect(wrapper.vm.currentPage).toBe(1)
    wrapper.vm.sortByColumn('interface_name') // new column -> asc
    expect([wrapper.vm.sortColumn, wrapper.vm.sortOrder]).toEqual(['interface_name', 'asc'])
  })

  it('paginates client connections with itemsPerPage 10', async () => {
    const many = Array.from({ length: 23 }, (_, i) =>
      makeConn({ id: i, connection_name: 'c' + String(i).padStart(2, '0') })
    )
    const wrapper = await mountView(many)
    expect(wrapper.vm.totalPages).toBe(3)
    expect(wrapper.vm.paginatedClients).toHaveLength(10)
    wrapper.vm.currentPage = 3
    await flushPromises()
    expect(wrapper.vm.paginatedClients).toHaveLength(3)
  })

  it('extractIP / formatEndpoint parse udp + ipv6 endpoints', async () => {
    const wrapper = await mountView([])
    expect(wrapper.vm.extractIP('udp:1.2.3.4:500')).toBe('1.2.3.4')
    expect(wrapper.vm.formatEndpoint('udp:1.2.3.4:4500')).toBe('1.2.3.4:4500')
    expect(wrapper.vm.formatEndpoint('udp6:[2001:db8::1]:500')).toBe('2001:db8::1:500')
    expect(wrapper.vm.formatEndpoint('')).toBe('-')
  })

  it('formatBytes / formatDate format helpers', async () => {
    const wrapper = await mountView([])
    expect(wrapper.vm.formatBytes(0)).toBe('0 B')
    expect(wrapper.vm.formatBytes(1024)).toBe('1.0 KB')
    expect(wrapper.vm.formatDate('')).toBe('-')
    expect(wrapper.vm.formatDate(new Date().toISOString())).toBe('Just now')
  })

  it('names the clients a bulk delete left over and keeps them selected', async () => {
    const wrapper = await mountView([makeConn({ id: 1 }), makeConn({ id: 2, connection_name: 'stuck' })])
    apiRequest.mockResolvedValue({ results: [{ id: 1, success: true }, { id: 2, success: false, error: 'site offline' }] })
    getIPSecConnections.mockClear()
    wrapper.vm.toggleSelectAllClients()
    await wrapper.vm.confirmBulkDelete()
    await flushPromises()
    expect(toast.error).toHaveBeenCalledWith('1 client(s) not deleted: stuck (site offline)')
    expect(wrapper.vm.selectedClients).toEqual([2])
    expect(getIPSecConnections).toHaveBeenCalledWith({ limit: 1000 })
  })

  it('bulk selection toggles a row and select-all', async () => {
    const wrapper = await mountView([makeConn({ id: 1 }), makeConn({ id: 2 })])
    wrapper.vm.toggleClientSelection(makeConn({ id: 1 }))
    expect(wrapper.vm.isClientSelected(makeConn({ id: 1 }))).toBe(true)
    wrapper.vm.toggleSelectAllClients() // all already? no -> select all
    expect(wrapper.vm.selectedClients).toEqual([1, 2])
    wrapper.vm.toggleSelectAllClients() // all selected -> clear
    expect(wrapper.vm.selectedClients).toEqual([])
  })
})
