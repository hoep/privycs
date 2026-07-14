// @vitest-environment jsdom
/**
 * NetworksView — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted loads listNetworks() into the table
 *   - sortBy toggles asc/desc on repeat column, resets on new column
 *   - sortedNetworks orders by the active string column
 *   - ipv4Count / ipv6Count / uniqueCidrCount stat computeds
 *   - totalPages / paginatedNetworks slice by the fixed page size
 *   - getNetworkTypeLabel / getTypeClass resolve type with a fallback
 *   - validateCidrInput uses the real isValidCIDR util
 *   - handleSubmit validates CIDR + VLAN before createNetwork, then reloads
 *   - confirmDelete deletes only when the dialog confirms
 *
 * @/services/routingApi, @/composables/useDialog, @/composables/useToast are
 * APP-LOCAL and mocked. The cidrValidation util stays REAL. Shared libs are NOT mocked.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import NetworksView from './NetworksView.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', component: NetworksView }]
})

const listNetworks = vi.fn()
const createNetwork = vi.fn()
const updateNetwork = vi.fn()
const deleteNetwork = vi.fn()
vi.mock('@/services/routingApi', () => ({
  listNetworks: (...a) => listNetworks(...a),
  createNetwork: (...a) => createNetwork(...a),
  updateNetwork: (...a) => updateNetwork(...a),
  deleteNetwork: (...a) => deleteNetwork(...a)
}))

const showConfirm = vi.fn()
vi.mock('@/composables/useDialog', () => ({
  useDialog: () => ({ showConfirm })
}))

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast })
}))

if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

const stubs = {
  AppSwitch: { props: ['modelValue'], template: '<button class="sw-stub" />' },
  AppTooltip: { template: '<span><slot /></span>' },
  NumberInput: { props: ['modelValue'], template: '<input class="num-stub" />' }
}

function freshNetworks() {
  return [
    { id: 'n1', network_name: 'Zeta', network_cidr: '10.0.0.0/8', network_type: 'datacenter', location: 'DC1', description: '', vlan_id: 10, is_active: true },
    { id: 'n2', network_name: 'Alpha', network_cidr: '2a01:4f8::/32', network_type: 'office', location: '', description: '', vlan_id: null, is_active: true }
  ]
}

async function mountView() {
  const wrapper = mount(NetworksView, { global: { plugins: [router], stubs } })
  await flushPromises()
  return wrapper
}

describe('NetworksView.vue', () => {
  beforeEach(() => {
    listNetworks.mockReset().mockResolvedValue(freshNetworks())
    createNetwork.mockReset().mockResolvedValue({})
    updateNetwork.mockReset().mockResolvedValue({})
    deleteNetwork.mockReset().mockResolvedValue({})
    showConfirm.mockReset().mockResolvedValue(true)
    showToast.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads networks on mount', async () => {
    const wrapper = await mountView()
    expect(listNetworks).toHaveBeenCalledOnce()
    expect(wrapper.vm.networks).toHaveLength(2)
    expect(wrapper.vm.isLoading).toBe(false)
  })

  it('sortBy toggles order on the same column and resets on a new column', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.sortColumn).toBe('network_name')
    expect(wrapper.vm.sortOrder).toBe('asc')
    wrapper.vm.sortBy('network_name')
    expect(wrapper.vm.sortOrder).toBe('desc')
    wrapper.vm.sortBy('network_cidr')
    expect(wrapper.vm.sortColumn).toBe('network_cidr')
    expect(wrapper.vm.sortOrder).toBe('asc')
  })

  it('sortedNetworks orders by the active string column', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.sortedNetworks.map(n => n.network_name)).toEqual(['Alpha', 'Zeta'])
    wrapper.vm.sortBy('network_name')
    await flushPromises()
    expect(wrapper.vm.sortedNetworks.map(n => n.network_name)).toEqual(['Zeta', 'Alpha'])
  })

  it('ipv4Count / ipv6Count / uniqueCidrCount reflect the data', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.ipv4Count).toBe(1)
    expect(wrapper.vm.ipv6Count).toBe(1)
    expect(wrapper.vm.uniqueCidrCount).toBe(2)
  })

  it('paginatedNetworks and totalPages slice by the page size', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.totalPages).toBe(1)
    expect(wrapper.vm.paginatedNetworks).toHaveLength(2)
  })

  it('getNetworkTypeLabel and getTypeClass resolve type with a fallback', async () => {
    const wrapper = await mountView()
    wrapper.vm.formData.network_type = 'datacenter'
    await flushPromises()
    expect(wrapper.vm.getNetworkTypeLabel).toBe('Datacenter')
    wrapper.vm.formData.network_type = ''
    await flushPromises()
    expect(wrapper.vm.getNetworkTypeLabel).toBe('Select type...')
    expect(wrapper.vm.getTypeClass('datacenter')).toBe('dc')
    expect(wrapper.vm.getTypeClass('unknown')).toBe('remote')
  })

  it('validateCidrInput flags invalid CIDR and clears on valid', async () => {
    const wrapper = await mountView()
    wrapper.vm.formData.network_cidr = 'not-a-cidr'
    wrapper.vm.validateCidrInput()
    expect(wrapper.vm.cidrError).toBeTruthy()
    wrapper.vm.formData.network_cidr = '10.0.0.0/8'
    wrapper.vm.validateCidrInput()
    expect(wrapper.vm.cidrError).toBe(null)
  })

  it('handleSubmit blocks invalid CIDR, then creates a valid network and reloads', async () => {
    const wrapper = await mountView()
    wrapper.vm.openCreateModal()
    wrapper.vm.formData.network_name = 'New'
    wrapper.vm.formData.network_cidr = 'bad'
    await wrapper.vm.handleSubmit()
    expect(createNetwork).not.toHaveBeenCalled()
    wrapper.vm.formData.network_cidr = '192.168.0.0/24'
    await wrapper.vm.handleSubmit()
    expect(createNetwork).toHaveBeenCalledWith(expect.objectContaining({ network_cidr: '192.168.0.0/24' }))
    expect(listNetworks).toHaveBeenCalledTimes(2)
    expect(wrapper.vm.isModalOpen).toBe(false)
  })

  it('confirmDelete deletes only when the dialog confirms', async () => {
    const wrapper = await mountView()
    showConfirm.mockResolvedValueOnce(false)
    await wrapper.vm.confirmDelete(wrapper.vm.networks[0])
    expect(deleteNetwork).not.toHaveBeenCalled()
    showConfirm.mockResolvedValueOnce(true)
    await wrapper.vm.confirmDelete(wrapper.vm.networks[0])
    expect(deleteNetwork).toHaveBeenCalledWith('n1')
    expect(listNetworks).toHaveBeenCalledTimes(2)
  })
  describe('toolbar filters and stat cards', () => {
    // Own fixture set: the shared one has no inactive row and only one type each,
    // which cannot exercise the status/type filters.
    const FIXTURES = [
      { id: 'a', network_name: 'Homesite Main', network_cidr: '10.10.10.0/24', network_type: 'remote_office', location: 'AT', description: 'main lan', vlan_id: null, is_active: true },
      { id: 'b', network_name: 'Homesite IPv6', network_cidr: '2001:db8:f604:8b00::/56', network_type: 'remote_office', location: 'AT', description: '', vlan_id: null, is_active: true },
      { id: 'c', network_name: 'Hetzner Server1', network_cidr: '10.100.10.0/24', network_type: 'datacenter', location: 'DE', description: '', vlan_id: null, is_active: true },
      { id: 'd', network_name: 'Retired Net', network_cidr: '10.9.9.0/24', network_type: 'datacenter', location: '', description: '', vlan_id: null, is_active: false }
    ]

    beforeEach(() => {
      listNetworks.mockReset().mockResolvedValue(FIXTURES)
    })

    const cardsOf = (w) => w.findAll('.dx-kpi.is-clickable')

    it('exposes three clickable cards; the CIDR-ranges aggregate stays inert', async () => {
      const w = await mountView()
      // Total / IPv4 / IPv6 are row subsets. "CIDR Ranges" counts DISTINCT cidrs --
      // an aggregate with no row correspondence, so it must not be a button.
      expect(cardsOf(w)).toHaveLength(3)
      expect(w.findAll('.dx-kpi')).toHaveLength(4)
    })

    it('the IPv6 card filters to IPv6 rows and toggles back off', async () => {
      const w = await mountView()
      const cards = cardsOf(w)

      await cards[2].trigger('click')
      expect(w.vm.familyFilter).toBe('ipv6')
      expect(w.vm.filteredNetworks.map(n => n.id)).toEqual(['b'])
      expect(cards[2].attributes('aria-pressed')).toBe('true')

      await cards[2].trigger('click')
      expect(w.vm.familyFilter).toBe('')
      expect(w.vm.filteredNetworks).toHaveLength(4)
    })

    it('the IPv4 card excludes IPv6 rows', async () => {
      const w = await mountView()
      await cardsOf(w)[1].trigger('click')
      expect(w.vm.filteredNetworks.map(n => n.id)).toEqual(['a', 'c', 'd'])
    })

    it('search matches name, CIDR, description and location', async () => {
      const w = await mountView()

      w.vm.searchQuery = 'homesite'
      await flushPromises()
      expect(w.vm.filteredNetworks.map(n => n.id)).toEqual(['a', 'b'])

      w.vm.searchQuery = '10.100.10'
      await flushPromises()
      expect(w.vm.filteredNetworks.map(n => n.id)).toEqual(['c'])

      w.vm.searchQuery = 'MAIN LAN'   // case-insensitive, hits the description
      await flushPromises()
      expect(w.vm.filteredNetworks.map(n => n.id)).toEqual(['a'])
    })

    it('the type dropdown offers only types present in the data', async () => {
      const w = await mountView()
      expect(w.vm.availableTypes.map(t => t.value)).toEqual(['datacenter', 'remote_office'])

      w.vm.filterType = 'datacenter'
      await flushPromises()
      expect(w.vm.filteredNetworks.map(n => n.id)).toEqual(['c', 'd'])
    })

    it('the status dropdown filters active vs inactive', async () => {
      const w = await mountView()

      w.vm.filterStatus = 'inactive'
      await flushPromises()
      expect(w.vm.filteredNetworks.map(n => n.id)).toEqual(['d'])

      w.vm.filterStatus = 'active'
      await flushPromises()
      expect(w.vm.filteredNetworks.map(n => n.id)).toEqual(['a', 'b', 'c'])
    })

    it('filters AND together, including with the stat card', async () => {
      const w = await mountView()

      w.vm.filterType = 'datacenter'
      w.vm.filterStatus = 'active'
      await flushPromises()
      expect(w.vm.filteredNetworks.map(n => n.id)).toEqual(['c'])

      // The card narrows further rather than replacing: datacenter AND active AND
      // IPv6 is legitimately empty.
      await cardsOf(w)[2].trigger('click')
      expect(w.vm.filteredNetworks).toEqual([])
    })

    it('the table (sortedNetworks) follows the filters, and clearing restores all', async () => {
      const w = await mountView()
      w.vm.filterStatus = 'inactive'
      await flushPromises()
      expect(w.vm.sortedNetworks.map(n => n.id)).toEqual(['d'])
      expect(w.vm.filtersActive).toBe(true)

      w.vm.clearFilters()
      await flushPromises()
      expect(w.vm.filtersActive).toBe(false)
      expect(w.vm.sortedNetworks).toHaveLength(4)
    })

    it('a filter change rewinds pagination to page 1', async () => {
      const w = await mountView()
      w.vm.currentPage = 3
      w.vm.filterType = 'datacenter'
      await flushPromises()
      expect(w.vm.currentPage).toBe(1)
    })
  })
})
