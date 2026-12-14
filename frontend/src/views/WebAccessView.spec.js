// @vitest-environment jsdom
/**
 * WebAccessView — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - loadData() fans out to getResources/getDomains/getStats and populates
 *     the refs; loading is cleared in finally
 *   - filteredResources searches name/subdomain/target_host, applies the
 *     status filter, and sorts by the active field/direction
 *   - totalPages / paginatedResources derive from the filtered list + page size
 *   - toggleSort flips direction on the same field, resets ascending on a new
 *     one, and rewinds to page 1
 *   - handleDeleteResource removes the row via deleteResource and reloads
 *   - handleHealthCheck patches the matching row's health_status in place
 *   - healthDot maps status -> ok/bad/unknown; formatDate is locale-formatted
 *
 * @/services/webAccessApi is APP-LOCAL and mocked (allowed). @headlessui/vue
 * and @heroicons are SHARED libs, NOT mocked. The dialog + tooltip children are
 * stubbed mount-scoped.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import WebAccessView from './WebAccessView.vue'

const api = {
  getResources: vi.fn(),
  getDomains: vi.fn(),
  getStats: vi.fn(),
  triggerHealthCheck: vi.fn(),
  deleteResource: vi.fn(),
  createResource: vi.fn(),
  updateResource: vi.fn(),
  getResource: vi.fn(),
  getHealthHistory: vi.fn(),
}
vi.mock('@/services/webAccessApi', () => ({
  getResources: (...a) => api.getResources(...a),
  getDomains: (...a) => api.getDomains(...a),
  getStats: (...a) => api.getStats(...a),
  triggerHealthCheck: (...a) => api.triggerHealthCheck(...a),
  deleteResource: (...a) => api.deleteResource(...a),
  createResource: (...a) => api.createResource(...a),
  updateResource: (...a) => api.updateResource(...a),
  getResource: (...a) => api.getResource(...a),
  getHealthHistory: (...a) => api.getHealthHistory(...a),
}))

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

const stubs = {
  WebAccessResourceDialog: { template: '<div class="dialog-stub" />' },
  AppTooltip: { template: '<span><slot /></span>' },
}

const resources = [
  { id: 1, name: 'Alpha', subdomain: 'alpha', target_host: '10.0.0.1', is_active: true, health_status: 'healthy', created_at: '2026-01-03T00:00:00Z' },
  { id: 2, name: 'Bravo', subdomain: 'bravo', target_host: '10.0.0.2', is_active: false, health_status: 'unhealthy', created_at: '2026-01-01T00:00:00Z' },
  { id: 3, name: 'Charlie', subdomain: 'charlie', target_host: '10.0.0.3', is_active: true, health_status: 'unknown', created_at: '2026-01-02T00:00:00Z' },
]

async function mountView() {
  const wrapper = mount(WebAccessView, { global: { stubs } })
  await flushPromises()
  return wrapper
}

describe('WebAccessView', () => {
  beforeEach(() => {
    Object.values(api).forEach((fn) => fn.mockReset())
    api.getResources.mockResolvedValue(resources.map((r) => ({ ...r })))
    api.getDomains.mockResolvedValue([])
    api.getStats.mockResolvedValue({ total: 3, active: 2, healthy: 1, unhealthy: 1 })
    api.getHealthHistory.mockResolvedValue([])
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ users: [] })
  })

  // The dialog only shows "Allowed Users" when it gets users. The view never
  // passed any, so per-user access could not be set in the console.
  it('passes the users (without the system account) to the resource dialog', async () => {
    apiRequest.mockResolvedValue({ users: [
      { id: 'u-1', first_name: 'Anna', last_name: 'Berger', email: 'anna@example.com' },
      { id: 'u-2', email: 'nobody@example.com' },
      { id: 'system', first_name: 'System' },
    ] })
    const DialogStub = { name: 'WebAccessResourceDialog', props: ['users'], template: '<div class="dialog-stub" />' }
    const wrapper = mount(WebAccessView, { global: { stubs: { ...stubs, WebAccessResourceDialog: DialogStub } } })
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/users')
    expect(wrapper.findComponent(DialogStub).props('users')).toEqual([
      { id: 'u-1', name: 'Anna Berger' },
      { id: 'u-2', name: 'nobody@example.com' },
    ])
  })

  it('passes the active user groups to the resource dialog', async () => {
    apiRequest.mockImplementation(async (url) => url === '/api/v1/user-groups'
      ? { data: [
          { id: '6f1c1b2e-0000-4000-8000-000000000001', group_name: 'Engineering', is_active: true },
          { id: '6f1c1b2e-0000-4000-8000-000000000002', group_name: 'Old team', is_active: false },
        ] }
      : { users: [] })
    const DialogStub = { name: 'WebAccessResourceDialog', props: ['users', 'groups'], template: '<div class="dialog-stub" />' }
    const wrapper = mount(WebAccessView, { global: { stubs: { ...stubs, WebAccessResourceDialog: DialogStub } } })
    await flushPromises()
    expect(wrapper.findComponent(DialogStub).props('groups')).toEqual([
      { id: '6f1c1b2e-0000-4000-8000-000000000001', name: 'Engineering' },
    ])
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads resources, domains and stats on mount', async () => {
    const wrapper = await mountView()
    expect(api.getResources).toHaveBeenCalled()
    expect(api.getDomains).toHaveBeenCalled()
    expect(api.getStats).toHaveBeenCalled()
    expect(wrapper.vm.resources).toHaveLength(3)
    expect(wrapper.vm.stats.total).toBe(3)
    expect(wrapper.vm.loading).toBe(false)
  })

  it('filteredResources searches across name, subdomain and target host', async () => {
    const wrapper = await mountView()
    wrapper.vm.searchQuery = 'bravo'
    await flushPromises()
    expect(wrapper.vm.filteredResources.map((r) => r.id)).toEqual([2])
  })

  it('filteredResources honours the status filter', async () => {
    const wrapper = await mountView()
    wrapper.vm.statusFilter = 'active'
    await flushPromises()
    expect(wrapper.vm.filteredResources.every((r) => r.is_active)).toBe(true)
    wrapper.vm.statusFilter = 'unhealthy'
    await flushPromises()
    expect(wrapper.vm.filteredResources.map((r) => r.id)).toEqual([2])
  })

  it('toggleSort flips direction on repeat and resets to ascending on a new field', async () => {
    const wrapper = await mountView()
    wrapper.vm.toggleSort('name')
    expect(wrapper.vm.sortField).toBe('name')
    expect(wrapper.vm.sortAsc).toBe(true)
    expect(wrapper.vm.filteredResources.map((r) => r.name)).toEqual(['Alpha', 'Bravo', 'Charlie'])
    wrapper.vm.toggleSort('name')
    expect(wrapper.vm.sortAsc).toBe(false)
    expect(wrapper.vm.filteredResources.map((r) => r.name)).toEqual(['Charlie', 'Bravo', 'Alpha'])
  })

  it('paginatedResources and totalPages derive from the filtered list', async () => {
    const wrapper = await mountView()
    // 3 items, page size 20 -> one page, all rows shown
    expect(wrapper.vm.totalPages).toBe(1)
    expect(wrapper.vm.paginatedResources).toHaveLength(3)
  })

  it('handleDeleteResource removes the row and reloads', async () => {
    const wrapper = await mountView()
    api.deleteResource.mockResolvedValueOnce(undefined)
    api.getResources.mockResolvedValueOnce(resources.filter((r) => r.id !== 2).map((r) => ({ ...r })))
    wrapper.vm.confirmDelete(resources[1])
    expect(wrapper.vm.showDeleteConfirm).toBe(true)
    await wrapper.vm.handleDeleteResource()
    await flushPromises()
    expect(api.deleteResource).toHaveBeenCalledWith(2)
    expect(wrapper.vm.showDeleteConfirm).toBe(false)
    expect(wrapper.vm.resources.find((r) => r.id === 2)).toBeUndefined()
  })

  it('handleHealthCheck patches the matching row health_status in place', async () => {
    const wrapper = await mountView()
    api.triggerHealthCheck.mockResolvedValueOnce('unhealthy')
    await wrapper.vm.handleHealthCheck({ id: 1 })
    expect(api.triggerHealthCheck).toHaveBeenCalledWith(1)
    expect(wrapper.vm.resources.find((r) => r.id === 1).health_status).toBe('unhealthy')
  })

  it('handleHealthCheck also refreshes the healthy/unhealthy cards', async () => {
    const wrapper = await mountView()
    api.triggerHealthCheck.mockResolvedValueOnce('healthy')
    api.getStats.mockResolvedValueOnce({ total: 3, active: 2, healthy: 2, unhealthy: 0 })
    await wrapper.vm.handleHealthCheck({ id: 3 })
    expect(wrapper.vm.stats).toEqual({ total: 3, active: 2, healthy: 2, unhealthy: 0 })
  })

  it('KPI cards filter the table and toggle back off when re-clicked', async () => {
    const wrapper = await mountView()
    const cards = wrapper.findAll('.dx-kpi.is-clickable')
    expect(cards).toHaveLength(4)

    // Card 2 owns statusFilter 'active'.
    await cards[1].trigger('click')
    expect(wrapper.vm.statusFilter).toBe('active')
    expect(wrapper.vm.filteredResources.every((r) => r.is_active)).toBe(true)
    expect(cards[1].attributes('aria-pressed')).toBe('true')
    expect(cards[1].classes()).toContain('is-active')

    // Re-clicking the active card clears the filter.
    await cards[1].trigger('click')
    expect(wrapper.vm.statusFilter).toBe('')
    expect(wrapper.vm.filteredResources).toHaveLength(3)
    expect(cards[1].attributes('aria-pressed')).toBe('false')
  })

  it('KPI cards switch between each other and rewind pagination', async () => {
    const wrapper = await mountView()
    const cards = wrapper.findAll('.dx-kpi.is-clickable')

    wrapper.vm.currentPage = 2
    await cards[3].trigger('click')
    expect(wrapper.vm.statusFilter).toBe('unhealthy')
    expect(wrapper.vm.currentPage).toBe(1)

    // Switching to another card replaces the filter rather than clearing it.
    await cards[2].trigger('click')
    expect(wrapper.vm.statusFilter).toBe('healthy')
    expect(cards[3].classes()).not.toContain('is-active')

    // The total card is the all-sentinel: it resets back to every row.
    await cards[0].trigger('click')
    expect(wrapper.vm.statusFilter).toBe('')
    expect(wrapper.vm.filteredResources).toHaveLength(3)
    expect(cards[0].attributes('aria-pressed')).toBe('true')
  })

  it('healthDot maps status strings and formatDate produces a readable date', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.healthDot('healthy')).toBe('ok')
    expect(wrapper.vm.healthDot('unhealthy')).toBe('bad')
    expect(wrapper.vm.healthDot('pending')).toBe('unknown')
    expect(wrapper.vm.formatDate('2026-01-03T00:00:00Z')).toMatch(/2026/)
  })
})
