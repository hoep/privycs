// @vitest-environment jsdom
/**
 * UnifiedInterfacesView — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - onMounted fans out to listInterfaces/getInterfaceStats/apiRequest and
 *     clears `loading`
 *   - filteredStats derives total/active/per-protocol counts from the list
 *   - sortBy cycles asc -> desc -> cleared; sortedInterfaces natural-sorts
 *   - pagination (pageSize 20) slices sortedInterfaces
 *   - getProtocolDisplayName / getInterfaceProtocolName (AmneziaWG surface)
 *   - getRoleDisplay / formatRole helpers
 *   - protocolLabel / statusLabel / roleLabel computed labels
 *   - fetchStats maps the stats endpoint into `stats`
 *
 * App-local modules ('@/services/unifiedVpnApi', '@/config/api',
 * '@/composables/useToast', twin composables) mocked (NOT shared libs).
 * Heavy children stubbed mount-scoped. Real memory router installed.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

const createSpies = vi.hoisted(() => ({
  createInterface: vi.fn(async () => ({ success: true })),
  createOpenVPNInterface: vi.fn(async () => ({})),
  createIPSecInterface: vi.fn(async () => ({})),
}))
vi.mock('@/services/interfacesApi.js', () => ({ createInterface: createSpies.createInterface }))
vi.mock('@/services/openvpnApi.js', () => ({ createOpenVPNInterface: createSpies.createOpenVPNInterface }))
vi.mock('@/services/ipsecApi.js', () => ({ createIPSecInterface: createSpies.createIPSecInterface }))

vi.mock('@/services/unifiedVpnApi', () => ({
  listInterfaces: vi.fn(),
  getInterfaceStats: vi.fn(),
  startInterface: vi.fn(),
  stopInterface: vi.fn(),
  restartInterface: vi.fn(),
  setInterfaceAutostart: vi.fn(),
  deleteInterface: vi.fn(),
}))
vi.mock('@/config/api', () => ({ apiRequest: vi.fn().mockResolvedValue({}) }))
const toast = { success: vi.fn(), error: vi.fn(), warning: vi.fn(), info: vi.fn(), showToast: vi.fn() }
vi.mock('@/composables/useToast', () => ({ useToast: () => toast }))
vi.mock('@/composables/useTwinLinks', () => ({
  useTwinLinks: () => ({ refresh: vi.fn(), twinFor: () => null }),
  groupTwinsAdjacent: (list) => list,
}))
// useClusterGrouping is real (pure, localStorage-backed) so the pagination /
// site-to-site grouping under test actually exercises the composable rather
// than a stub. jsdom (declared at top) provides localStorage.

import { listInterfaces, getInterfaceStats } from '@/services/unifiedVpnApi'
import UnifiedInterfacesView from './UnifiedInterfacesView.vue'

function makeIface(over = {}) {
  return {
    id: 'if-' + (over.interface_name || 'x'),
    interface_name: 'wg0',
    protocol: 'wireguard',
    status: 'active',
    interface_role: 'server',
    agent_id: 'agent-a',
    ...over,
  }
}

const stubChildren = {
  AppSwitch: true,
  StrongSwanIcon: true,
  AmneziaWGIcon: true,
  ProtocolLogo: true,
  InterfaceMigrationDialog: true,
  ConfirmationModal: true,
  UnifiedAddInterfaceModal: true,
  AddTwinModal: true,
  ExitPoolConfigModal: true,
  InterfaceRoleModeModal: true,
  OpenVPNEditModal: true,
  IPSecEditModal: true,
  TwinChipMenu: true,
  TwinClusterConnector: true,
  AppTooltip: { template: '<span><slot /></span>' },
}

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/', component: { template: '<div />' } },
    { path: '/vpn/unified/interfaces', component: UnifiedInterfacesView },
    { path: '/vpn/unified/connections/gap-analyzer', component: { template: '<div />' } },
  ],
})

async function mountView(interfaces = []) {
  listInterfaces.mockResolvedValue({ interfaces, total: interfaces.length, total_pages: 1 })
  getInterfaceStats.mockResolvedValue({
    wireguard_count: 0,
    openvpn_count: 0,
    ipsec_count: 0,
    active_interfaces: 0,
  })
  router.push('/vpn/unified/interfaces')
  await router.isReady()
  const wrapper = mount(UnifiedInterfacesView, {
    global: { plugins: [router], stubs: stubChildren },
  })
  await flushPromises()
  return wrapper
}

describe('UnifiedInterfacesView', () => {
  beforeEach(() => {
    listInterfaces.mockReset()
    getInterfaceStats.mockReset()
    Object.values(toast).forEach((fn) => fn.mockReset())
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('lists interface names used more than once, without regard to case', async () => {
    const wrapper = await mountView([
      makeIface({ id: 1, interface_name: 'wg_DC1_DC2', agent_id: 'a' }),
      makeIface({ id: 2, interface_name: 'WG_DC1_DC2', agent_id: 'b' }),
      makeIface({ id: 3, interface_name: 'wg0', agent_id: 'a' }),
    ])
    const banner = wrapper.find('[data-testid="duplicate-names"]')
    expect(banner.exists()).toBe(true)
    expect(banner.text()).toContain('wg_DC1_DC2')
    expect(banner.text()).not.toContain('wg0,')
  })

  it('shows no duplicate-names notice when every name is unique', async () => {
    const wrapper = await mountView([
      makeIface({ id: 1, interface_name: 'wg_HQ_to_Branch', agent_id: 'a' }),
      makeIface({ id: 2, interface_name: 'wg_Branch_to_HQ', agent_id: 'b' }),
    ])
    expect(wrapper.find('[data-testid="duplicate-names"]').exists()).toBe(false)
  })

  it('fans out fetches on mount and clears loading', async () => {
    const wrapper = await mountView([makeIface()])
    expect(listInterfaces).toHaveBeenCalled()
    expect(getInterfaceStats).toHaveBeenCalled()
    expect(wrapper.vm.loading).toBe(false)
    expect(wrapper.vm.interfaces).toHaveLength(1)
  })

  it('filteredStats derives total/active/per-protocol counts', async () => {
    const wrapper = await mountView([
      makeIface({ interface_name: 'a', protocol: 'wireguard', status: 'active' }),
      makeIface({ interface_name: 'b', protocol: 'openvpn', status: 'inactive' }),
      makeIface({ interface_name: 'c', protocol: 'ipsec', status: 'active' }),
    ])
    expect(wrapper.vm.filteredStats).toEqual({
      total: 3,
      active: 2,
      wireguard: 1,
      openvpn: 1,
      ipsec: 1,
    })
  })

  it('sortBy cycles asc -> desc -> cleared on the same column', async () => {
    const wrapper = await mountView([makeIface()])
    // Default state is interface_name / asc, so the first click flips to desc.
    expect([wrapper.vm.sortColumn, wrapper.vm.sortOrder]).toEqual(['interface_name', 'asc'])
    wrapper.vm.sortBy('interface_name')
    expect(wrapper.vm.sortOrder).toBe('desc')
    wrapper.vm.sortBy('interface_name')
    expect([wrapper.vm.sortColumn, wrapper.vm.sortOrder]).toEqual([null, null])
    // A fresh column starts ascending again.
    wrapper.vm.sortBy('status')
    expect([wrapper.vm.sortColumn, wrapper.vm.sortOrder]).toEqual(['status', 'asc'])
  })

  it('sortedInterfaces natural-sorts interface_name', async () => {
    const wrapper = await mountView([
      makeIface({ interface_name: 'wg10' }),
      makeIface({ interface_name: 'wg2' }),
      makeIface({ interface_name: 'wg1' }),
    ])
    // Default sort is interface_name ascending — no toggle needed.
    await flushPromises()
    expect(wrapper.vm.sortedInterfaces.map((i) => i.interface_name)).toEqual(['wg1', 'wg2', 'wg10'])
  })

  it('paginates the sorted list with pageSize 20', async () => {
    const many = Array.from({ length: 45 }, (_, i) =>
      makeIface({ interface_name: 'wg' + String(i).padStart(3, '0') })
    )
    const wrapper = await mountView(many)
    await flushPromises()
    expect(wrapper.vm.totalPages).toBe(3)
    expect(wrapper.vm.pagedClusters).toHaveLength(20)
    wrapper.vm.currentPage = 3
    await flushPromises()
    expect(wrapper.vm.pagedClusters).toHaveLength(5)
  })

  it('getProtocolDisplayName / getInterfaceProtocolName surface AmneziaWG', async () => {
    const wrapper = await mountView([])
    expect(wrapper.vm.getProtocolDisplayName('ipsec')).toBe('IPSec')
    expect(wrapper.vm.getProtocolDisplayName('mystery')).toBe('mystery')
    expect(
      wrapper.vm.getInterfaceProtocolName({ protocol: 'wireguard', obfuscation_enabled: true })
    ).toBe('AmneziaWG')
    expect(
      wrapper.vm.getInterfaceProtocolName({ protocol: 'wireguard', obfuscation_enabled: false })
    ).toBe('WireGuard')
  })

  it('getRoleDisplay / formatRole helpers', async () => {
    const wrapper = await mountView([])
    expect(wrapper.vm.formatRole('overlay_clients')).toBe('Overlay Clients')
    expect(wrapper.vm.getRoleDisplay({ interface_role: 'overlay_providers' })).toBe('Overlay\nProviders')
    expect(wrapper.vm.getRoleDisplay({ interface_role: 'server' })).toBe('Server')
  })

  it('protocolLabel / statusLabel / roleLabel reflect filters', async () => {
    const wrapper = await mountView([])
    expect(wrapper.vm.protocolLabel).toBe('All Protocols')
    expect(wrapper.vm.statusLabel).toBe('All Status')
    expect(wrapper.vm.roleLabel).toBe('All Roles')
    wrapper.vm.filters.protocol = 'openvpn'
    wrapper.vm.filters.status = 'active'
    wrapper.vm.filters.role = 'overlay_clients'
    await flushPromises()
    expect(wrapper.vm.protocolLabel).toBe('OpenVPN')
    expect(wrapper.vm.statusLabel).toBe('Active')
    expect(wrapper.vm.roleLabel).toBe('Overlay Clients')
  })

  it('KPI cards drive the status/protocol filters and refetch server-side', async () => {
    const wrapper = await mountView([])
    // Total / Active own filters.status; WireGuard / OpenVPN / IPSec own filters.protocol.
    const cards = wrapper.findAll('.if-kpi.is-clickable')
    expect(cards).toHaveLength(5)

    listInterfaces.mockClear()
    await cards[1].trigger('click')
    await flushPromises()
    expect(wrapper.vm.filters.status).toBe('active')
    // This view filters server-side: the deep watcher refetches with the new param.
    expect(listInterfaces).toHaveBeenCalledWith(expect.objectContaining({ status: 'active' }))
    expect(cards[1].attributes('aria-pressed')).toBe('true')
    expect(cards[1].classes()).toContain('is-active')

    await cards[2].trigger('click')
    await flushPromises()
    // Status and protocol are separate refs, so a protocol card does not clear the status.
    expect(wrapper.vm.filters.protocol).toBe('wireguard')
    expect(wrapper.vm.filters.status).toBe('active')
    expect(listInterfaces).toHaveBeenCalledWith(
      expect.objectContaining({ protocol: 'wireguard', status: 'active' })
    )
  })

  it('a protocol card toggles back off and the Total card clears the status', async () => {
    const wrapper = await mountView([])
    const cards = wrapper.findAll('.if-kpi.is-clickable')

    await cards[3].trigger('click')
    await flushPromises()
    expect(wrapper.vm.filters.protocol).toBe('openvpn')

    // Re-clicking the active card clears back to the '' sentinel.
    await cards[3].trigger('click')
    await flushPromises()
    expect(wrapper.vm.filters.protocol).toBe('')
    expect(cards[3].attributes('aria-pressed')).toBe('false')

    await cards[1].trigger('click')
    await flushPromises()
    wrapper.vm.currentPage = 2
    await cards[0].trigger('click')
    await flushPromises()
    expect(wrapper.vm.filters.status).toBe('')
    expect(wrapper.vm.currentPage).toBe(1)
    expect(cards[0].attributes('aria-pressed')).toBe('true')
  })

  it('fetchStats maps the stats endpoint into stats', async () => {
    const wrapper = await mountView([])
    getInterfaceStats.mockResolvedValue({
      wireguard_count: 2,
      openvpn_count: 1,
      ipsec_count: 3,
      active_interfaces: 4,
    })
    await wrapper.vm.fetchStats()
    expect(wrapper.vm.stats).toEqual({ total: 6, active: 4, wireguard: 2, openvpn: 1, ipsec: 3 })
  })
})

describe('UnifiedInterfacesView create completion', () => {
  beforeEach(() => {
    Object.values(createSpies).forEach((fn) => fn.mockClear())
    Object.values(toast).forEach((fn) => fn.mockReset())
  })

  it('creates a WireGuard interface from the form data', async () => {
    const wrapper = await mountView()
    await wrapper.vm.handleInterfaceCreated({ protocol: 'wireguard', data: { interface_name: 'wg-x' } })
    expect(createSpies.createInterface).toHaveBeenCalledTimes(1)
  })

  it('does not create OpenVPN or IPsec a second time: the dialog already did', async () => {
    const wrapper = await mountView()
    await wrapper.vm.handleInterfaceCreated({ protocol: 'openvpn', data: { id: 7, interface_name: 'ovpn-x' } })
    await wrapper.vm.handleInterfaceCreated({ protocol: 'ipsec', data: { id: 8, interface_name: 'ips-x' } })
    expect(createSpies.createOpenVPNInterface).not.toHaveBeenCalled()
    expect(createSpies.createIPSecInterface).not.toHaveBeenCalled()
  })
})

describe('UnifiedInterfacesView edit modals', () => {
  it('gives the edited interface only to the edit modal that is open', async () => {
    const wrapper = await mountView()
    const ipsecModal = () => wrapper.findComponent({ name: 'IPSecEditModal' })
    const openvpnModal = () => wrapper.findComponent({ name: 'OpenVPNEditModal' })

    // Editing a WireGuard interface: the IPsec and OpenVPN modals stay
    // mounted but must not receive it (the IPsec one would load the PPK
    // of an IPsec interface with the same ID).
    await wrapper.vm.handleEdit({ id: 9, protocol: 'wireguard', interface_name: 'wg9', agent_id: 'a' })
    await flushPromises()
    expect(ipsecModal().props('interfaceData')).toBeNull()
    expect(openvpnModal().props('interfaceData')).toBeNull()

    wrapper.vm.showWireGuardEditModal = false
    await wrapper.vm.handleEdit({ id: 9, protocol: 'ipsec', interface_name: 'ips9', agent_id: 'a' })
    await flushPromises()
    expect(ipsecModal().props('interfaceData')).toMatchObject({ id: 9, interface_name: 'ips9' })
    expect(openvpnModal().props('interfaceData')).toBeNull()
  })
})
