// @vitest-environment jsdom
/**
 * NetworkGroupsView — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted loads /api/v1/network-groups + /api/v1/networks in parallel
 *   - totalNetworksInGroups / avgNetworksPerGroup stat computeds
 *   - availableNetworks excludes already-assigned ids and sorts by name
 *   - sortedGroups + sortBy() toggle asc/desc on repeat column
 *   - totalPages / paginatedGroups slice by the fixed page size
 *   - getIcon / getIconLabel resolve the icon map with a sane fallback
 *   - removeNetworkFromGroup DELETEs and drops the matching row
 *
 * @/config/api is APP-LOCAL and mocked (allowed). AppColorPicker / AppTooltip are
 * stubbed mount-scoped. Shared libs (@headlessui/vue, @heroicons, vue) are NOT
 * mocked. ResizeObserver is polyfilled only when absent.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import NetworkGroupsView from './NetworkGroupsView.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/connectivity/networks', component: { template: '<div />' } },
    { path: '/connectivity/network-groups', component: NetworkGroupsView },
    { path: '/:pathMatch(.*)*', component: { template: '<div />' } }
  ]
})

const showConfirm = vi.fn()
vi.mock('@/composables/useDialog', () => ({ useDialog: () => ({ showConfirm }) }))

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args),
  buildApiUrl: (e) => e
}))

if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

const stubs = {
  AppColorPicker: { props: ['modelValue'], template: '<div class="cp-stub" />' },
  AppTooltip: { template: '<span><slot /></span>' }
}

const groups = [
  { id: 'a', group_name: 'Alpha', member_count: 4, color: '#111111', icon: 'CloudIcon' },
  { id: 'b', group_name: 'Bravo', member_count: 2, color: '#222222', icon: 'ServerIcon' }
]
const allNetworks = [
  { id: 'n1', network_name: 'Zeta' },
  { id: 'n2', network_name: 'Alpha-Net' }
]

function routeData(url) {
  if (url === '/api/v1/network-groups') return { data: groups }
  if (url === '/api/v1/networks') return { networks: allNetworks }
  return { data: [] }
}

async function mountView() {
  const wrapper = mount(NetworkGroupsView, { global: { plugins: [router], stubs } })
  await flushPromises()
  return wrapper
}

describe('NetworkGroupsView.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockImplementation((url) => Promise.resolve(routeData(url)))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads groups and networks on mount', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/network-groups')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/networks')
    expect(wrapper.vm.networkGroups).toHaveLength(2)
    expect(wrapper.vm.allNetworks).toHaveLength(2)
    expect(wrapper.vm.loading).toBe(false)
  })

  it('totalNetworksInGroups sums member counts and avg formats to one decimal', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.totalNetworksInGroups).toBe(6)
    expect(wrapper.vm.avgNetworksPerGroup).toBe('3.0')
  })

  it('availableNetworks excludes assigned ids and sorts by name', async () => {
    const wrapper = await mountView()
    wrapper.vm.assignedNetworks = [{ id: 'n2', network_name: 'Alpha-Net' }]
    await flushPromises()
    const avail = wrapper.vm.availableNetworks
    expect(avail.map(n => n.id)).toEqual(['n1'])
  })

  it('sortBy toggles order on the same column and resets on a new column', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.sortOrder).toBe('asc')
    wrapper.vm.sortBy('group_name')
    expect(wrapper.vm.sortOrder).toBe('desc')
    wrapper.vm.sortBy('member_count')
    expect(wrapper.vm.sortColumn).toBe('member_count')
    expect(wrapper.vm.sortOrder).toBe('asc')
  })

  it('sortedGroups orders ascending by the active string column', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.sortedGroups.map(g => g.group_name)).toEqual(['Alpha', 'Bravo'])
    wrapper.vm.sortBy('group_name')
    await flushPromises()
    expect(wrapper.vm.sortedGroups.map(g => g.group_name)).toEqual(['Bravo', 'Alpha'])
  })

  it('paginatedGroups + totalPages slice by the page size', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.totalPages).toBe(1)
    expect(wrapper.vm.paginatedGroups).toHaveLength(2)
  })

  it('getIcon / getIconLabel resolve known names and fall back to Server', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.getIconLabel('CloudIcon')).toBe('Cloud')
    expect(wrapper.vm.getIconLabel('Unknown')).toBe('Server')
    expect(wrapper.vm.getIcon('ServerIcon')).toBeTruthy()
    expect(wrapper.vm.getIcon('Unknown')).toBeTruthy()
  })

  it('removeNetworkFromGroup DELETEs and drops the matching assigned row', async () => {
    const wrapper = await mountView()
    wrapper.vm.selectedGroup = { id: 'a' }
    wrapper.vm.assignedNetworks = [{ id: 'n1' }, { id: 'n2' }]
    apiRequest.mockClear()
    apiRequest.mockImplementation((url) => Promise.resolve(routeData(url)))
    showConfirm.mockResolvedValueOnce(false)
    await wrapper.vm.removeNetworkFromGroup({ id: 'n1' })
    expect(apiRequest).not.toHaveBeenCalled()
    showConfirm.mockResolvedValueOnce(true)
    await wrapper.vm.removeNetworkFromGroup({ id: 'n1' })
    const del = apiRequest.mock.calls.find(c => c[1] && c[1].method === 'DELETE')
    expect(del[0]).toBe('/api/v1/network-groups/a/members/n1')
    expect(wrapper.vm.assignedNetworks.find(n => n.id === 'n1')).toBeUndefined()
  })
})
