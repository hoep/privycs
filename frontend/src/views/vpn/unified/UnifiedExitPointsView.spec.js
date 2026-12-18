// @vitest-environment jsdom
/**
 * UnifiedExitPointsView — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - onMounted -> fetchExitPoints (unifiedVpnApi.listExitPoints) + fetchStats
 *   - sortedExits sorts/filters by interface; sortBy 3-state toggle
 *   - paginatedExits / totalPages page the sorted list (pageSize 20)
 *   - healthyCount / countriesCount / protocol counts / healthPercent computeds
 *   - getProtocolDisplayName / getCountryName / getExitStatusIndicator helpers
 *   - formatEndpoint abbreviates IPv6 and splits host:port
 *   - exitKey / toggleExitSelection selection model
 *
 * Real memory router; app-local services/composables mocked, shared libs real.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

vi.mock('@/services/unifiedVpnApi', () => ({
  default: {
    listExitPoints: vi.fn(),
    getExitPointStats: vi.fn(),
    listInterfaces: vi.fn(),
  },
}))

vi.mock('@/config/api', () => ({ apiRequest: vi.fn().mockResolvedValue({ users: [] }) }))
vi.mock('@/services/interfacesApi', () => ({ getInterfaces: vi.fn().mockResolvedValue([]) }))
vi.mock('@/services/openvpnOverlayApi', () => ({}))
vi.mock('@/services/overlayApi', () => ({}))
vi.mock('@/services/ipsecApi', () => ({ deleteIPSecOverlayExit: vi.fn() }))

vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast: vi.fn() }),
}))

import unifiedVpnApi from '@/services/unifiedVpnApi'
import UnifiedExitPointsView from './UnifiedExitPointsView.vue'

const { listExitPoints, getExitPointStats, listInterfaces } = unifiedVpnApi

const routes = [
  { path: '/vpn/unified/exits', name: 'exits', component: UnifiedExitPointsView },
  { path: '/vpn/ipsec/:tab', name: 'IPSecClients', component: { template: '<div/>' } },
]

const childStubs = {
  FlagIcon: true,
  GeolocationTooltip: true,
  UnifiedGeoGraph: true,
  AddExitModal: true,
  StrongSwanIcon: true,
  ProtocolLogo: true,
  AddWireGuardExitModal: true,
  WireGuardPeerEditModal: true,
  AddIPSecExitModal: true,
  BulkImportExitsModal: true,
  AppTooltip: { template: '<span><slot /></span>' },
  AppCheckbox: true,
  ConfirmationModal: true,
}

function makeExit(over = {}) {
  return {
    id: '100',
    protocol: 'wireguard',
    exit_name: 'exit',
    interface_name: 'wg0',
    country_code: 'us',
    health_status: 'healthy',
    is_connected: false,
    ...over,
  }
}

async function mountView(exits = [], stats = {}) {
  listExitPoints.mockResolvedValue({ exits, total: exits.length, stats })
  getExitPointStats.mockResolvedValue({})
  listInterfaces.mockResolvedValue([])
  const router = createRouter({ history: createMemoryHistory(), routes })
  router.push('/vpn/unified/exits')
  await router.isReady()
  const wrapper = mount(UnifiedExitPointsView, {
    global: { plugins: [router], stubs: childStubs },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('UnifiedExitPointsView', () => {
  beforeEach(() => {
    listExitPoints.mockReset()
    getExitPointStats.mockReset()
    listInterfaces.mockReset()
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('fetches exit points on mount and clears loading', async () => {
    const { wrapper } = await mountView([makeExit()])
    expect(listExitPoints).toHaveBeenCalled()
    expect(wrapper.vm.loading).toBe(false)
    expect(wrapper.vm.exits).toHaveLength(1)
  })

  it('sortedExits sorts case-insensitively by exit_name asc by default', async () => {
    const { wrapper } = await mountView([
      makeExit({ id: '1', exit_name: 'Zulu' }),
      makeExit({ id: '2', exit_name: 'alpha' }),
      makeExit({ id: '3', exit_name: 'Mike' }),
    ])
    expect(wrapper.vm.sortedExits.map((e) => e.exit_name)).toEqual(['alpha', 'Mike', 'Zulu'])
  })

  it('sortBy toggles asc -> desc -> clear', async () => {
    const { wrapper } = await mountView([makeExit()])
    wrapper.vm.sortBy('exit_name') // already exit_name asc -> desc
    expect(wrapper.vm.sortOrder).toBe('desc')
    wrapper.vm.sortBy('exit_name') // -> clear
    expect(wrapper.vm.sortColumn).toBe(null)
    expect(wrapper.vm.sortOrder).toBe(null)
    wrapper.vm.sortBy('country_code') // new column -> asc
    expect(wrapper.vm.sortColumn).toBe('country_code')
    expect(wrapper.vm.sortOrder).toBe('asc')
  })

  it('paginatedExits / totalPages page the sorted list (size 20)', async () => {
    const many = Array.from({ length: 25 }, (_, i) =>
      makeExit({ id: String(i), exit_name: `e${String(i).padStart(2, '0')}` })
    )
    const { wrapper } = await mountView(many)
    expect(wrapper.vm.totalPages).toBe(2)
    expect(wrapper.vm.paginatedExits).toHaveLength(20)
    wrapper.vm.currentPage = 2
    await flushPromises()
    expect(wrapper.vm.paginatedExits).toHaveLength(5)
  })

  it('count computeds derive from the filtered set', async () => {
    const { wrapper } = await mountView([
      makeExit({ id: '1', protocol: 'wireguard', country_code: 'us', health_status: 'healthy' }),
      makeExit({ id: '2', protocol: 'openvpn', country_code: 'de', health_status: 'unhealthy' }),
      makeExit({ id: '3', protocol: 'ipsec', country_code: 'us', health_status: 'healthy' }),
    ])
    expect(wrapper.vm.wireguardCount).toBe(1)
    expect(wrapper.vm.openvpnCount).toBe(1)
    expect(wrapper.vm.ipsecCount).toBe(1)
    expect(wrapper.vm.healthyCount).toBe(2)
    expect(wrapper.vm.countriesCount).toBe(2)
    expect(wrapper.vm.healthPercent).toBeCloseTo(66.6, 0)
  })

  it('protocol KPI cards drive filters.protocol and refetch server-side', async () => {
    const { wrapper } = await mountView([makeExit({ id: '1' })])
    // Total / WireGuard / OpenVPN / IPSec. The health ring (a percentage) and
    // Countries (a cardinality) are inert.
    const cards = wrapper.findAll('.if-kpi.is-clickable')
    expect(cards).toHaveLength(4)

    listExitPoints.mockClear()
    await cards[2].trigger('click')
    await flushPromises()
    expect(wrapper.vm.filters.protocol).toBe('openvpn')
    expect(listExitPoints).toHaveBeenCalledWith(expect.objectContaining({ protocol: 'openvpn' }))
    expect(cards[2].attributes('aria-pressed')).toBe('true')
    expect(cards[2].classes()).toContain('is-active')

    // Re-clicking the active card clears back to the null sentinel, which the
    // fetch omits from the params entirely.
    listExitPoints.mockClear()
    await cards[2].trigger('click')
    await flushPromises()
    expect(wrapper.vm.filters.protocol).toBeNull()
    expect(listExitPoints).toHaveBeenCalledWith(expect.not.objectContaining({ protocol: expect.anything() }))
    expect(cards[2].attributes('aria-pressed')).toBe('false')
  })

  it('the Total card clears the protocol filter and rewinds pagination', async () => {
    const { wrapper } = await mountView([makeExit({ id: '1' })])
    const cards = wrapper.findAll('.if-kpi.is-clickable')

    await cards[1].trigger('click')
    await flushPromises()
    expect(wrapper.vm.filters.protocol).toBe('wireguard')

    // Switching replaces the filter rather than clearing it.
    await cards[3].trigger('click')
    await flushPromises()
    expect(wrapper.vm.filters.protocol).toBe('ipsec')
    expect(cards[1].classes()).not.toContain('is-active')

    wrapper.vm.currentPage = 2
    await cards[0].trigger('click')
    await flushPromises()
    expect(wrapper.vm.filters.protocol).toBeNull()
    expect(wrapper.vm.currentPage).toBe(1)
    expect(cards[0].attributes('aria-pressed')).toBe('true')
  })

  it('protocol + country + status helpers map known + unknown values', async () => {
    const { wrapper } = await mountView([makeExit()])
    expect(wrapper.vm.getProtocolDisplayName('wireguard')).toBe('WireGuard')
    expect(wrapper.vm.getProtocolDisplayName('mystery')).toBe('mystery')
    expect(wrapper.vm.getCountryName('us')).toBe('United States')
    expect(wrapper.vm.getExitStatusIndicator({ is_connected: true }).label).toBe('Online')
    expect(wrapper.vm.getExitStatusIndicator({ health_status: 'degraded' }).label).toBe('Degraded')
    expect(wrapper.vm.getExitStatusIndicator({}).label).toBe('Offline')
  })

  it('formatEndpoint abbreviates IPv6 and splits host:port', async () => {
    const { wrapper } = await mountView([makeExit()])
    expect(wrapper.vm.formatEndpoint(null)).toBe('-')
    expect(wrapper.vm.formatEndpoint('203.0.113.1:1194')).toBe('203.0.113.1:1194')
    const v6 = wrapper.vm.formatEndpoint('[2001:db8:1:2:3:4:5:6]:51820')
    expect(v6).toContain('::')
    expect(v6).toContain(':51820')
  })

  it('exitKey + toggleExitSelection track per-protocol selection', async () => {
    const { wrapper } = await mountView([makeExit()])
    const exit = makeExit({ id: '7', protocol: 'openvpn' })
    expect(wrapper.vm.exitKey(exit)).toBe('openvpn-7')
    expect(wrapper.vm.isExitSelected(exit)).toBe(false)
    wrapper.vm.toggleExitSelection(exit)
    expect(wrapper.vm.isExitSelected(exit)).toBe(true)
    wrapper.vm.toggleExitSelection(exit)
    expect(wrapper.vm.isExitSelected(exit)).toBe(false)
  })

  it('catalogBadge maps catalog results, provider notices and identity findings', async () => {
    const { wrapper } = await mountView([makeExit()])
    const key = (n) => `agent-1|${n}`
    wrapper.vm.catalogStatus = {
      [key('A')]: { catalog_status: 'ok', catalog_note: '' },
      [key('B')]: { catalog_status: 'ok', catalog_note: 'provider notice: maintenance' },
      [key('C')]: { catalog_status: 'server_gone', catalog_note: 'no active server in the same city; nearest: x' },
      [key('D')]: { catalog_status: 'identity_mismatch', catalog_note: 'exits via de-ber-wg-001' },
      [key('E')]: { catalog_status: 'exit_ip_listed', catalog_note: 'blocklisted' },
      [key('F')]: { catalog_status: 'excluded', catalog_note: '' },
    }
    const badge = (n, over = {}) => wrapper.vm.catalogBadge(makeExit({ agent_id: 'agent-1', exit_name: n, ...over }))
    expect(badge('A')).toBe(null)
    expect(badge('B')).toMatchObject({ label: 'Provider notice', cls: 'warn', note: 'provider notice: maintenance' })
    expect(badge('C')).toMatchObject({ label: 'Server removed', cls: 'off' })
    expect(badge('D')).toMatchObject({ label: 'Wrong exit server', cls: 'warn' })
    expect(badge('E')).toMatchObject({ label: 'Exit IP blocklisted', cls: 'warn' })
    expect(badge('F')).toBe(null)
    expect(badge('Z')).toBe(null)
    expect(badge('B', { protocol: 'openvpn' })).toBe(null)
  })

  it('marks exits whose geolocated country differs from the label', async () => {
    listExitPoints.mockResolvedValue({
      exits: [makeExit({ id: '1', exit_name: 'AT-VIE-MV-002', country_code: 'at', geo_country_code: 'RO' }), makeExit({ id: '2', exit_name: 'AT-VIE-MV-101', country_code: 'at' })],
      total: 2, stats: {}
    })
    getExitPointStats.mockResolvedValue({})
    listInterfaces.mockResolvedValue([])
    const router = createRouter({ history: createMemoryHistory(), routes })
    router.push('/vpn/unified/exits')
    await router.isReady()
    const wrapper = mount(UnifiedExitPointsView, {
      global: { plugins: [router], stubs: { ...childStubs, AppTooltip: { template: '<span><slot /></span>' } } },
    })
    await flushPromises()
    const marks = wrapper.findAll('[data-test="geo-mismatch"]')
    expect(marks.length).toBeGreaterThan(0)
    expect(marks[0].text()).toBe('Geo: RO')
  })
})
