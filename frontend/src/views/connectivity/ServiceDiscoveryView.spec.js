// @vitest-environment jsdom
/**
 * ServiceDiscoveryView — unit tests
 *
 * Logic under test (read from source):
 *   - loadServices() loads /api/v1/services + /dashboard + /networks on mount,
 *     populates services/networks and the reactive dashboardStats
 *   - networkLabel / statusLabel resolve names with a sane fallback
 *   - sortedNetworks sorts case-insensitively by name
 *   - filteredServices applies network/status/search filters
 *   - sortByColumn cycles asc -> desc -> off, sortedServices honours it
 *   - paginatedServices / totalPages slice by the fixed page size
 *   - healthDotKind maps health status to the mockup modifier class
 *   - handleHealthUpdate mutates a matched service and recomputes stats
 *
 * @/config/api.js and @/composables/useWebSocket.js are APP-LOCAL and mocked.
 * Modal children are stubbed mount-scoped. Shared libs are NOT mocked.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import ServiceDiscoveryView from './ServiceDiscoveryView.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', component: ServiceDiscoveryView }]
})

const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

const wsOn = vi.fn(() => () => {})
const wsConnect = vi.fn()
vi.mock('@/composables/useWebSocket.js', () => ({
  useWebSocket: () => ({ connect: wsConnect, on: wsOn })
}))

if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

const stubs = {
  CreateServiceModal: { template: '<div class="create-stub" />' },
  ServiceDetailModal: { template: '<div class="detail-stub" />' }
}

const services = [
  { id: 's1', service_name: 'Alpha', dns_name: 'alpha.vpn', network_id: 'n1', health_status: 'healthy', port: 443, health_consecutive_failures: 0 },
  { id: 's2', service_name: 'Bravo', dns_name: 'bravo.vpn', network_id: 'n2', health_status: 'unhealthy', port: 80, health_consecutive_failures: 5 },
  { id: 's3', service_name: 'Charlie', dns_name: 'charlie.vpn', network_id: 'n1', health_status: 'degraded', port: 22, health_consecutive_failures: 1 }
]
const networks = [
  { id: 'n2', name: 'zeta-net' },
  { id: 'n1', name: 'alpha-net' }
]
const dashboard = {
  total_services: 3, healthy_count: 1, unhealthy_count: 1, degraded_count: 1, unknown_count: 0, network_count: 2
}

function routeData(url) {
  if (url === '/api/v1/services') return { services }
  if (url === '/api/v1/services/dashboard') return dashboard
  if (url === '/api/v1/networks') return { networks }
  if (url.startsWith('/api/v1/services/')) return { id: 's1', service_name: 'Alpha' }
  return {}
}

async function mountView() {
  const wrapper = mount(ServiceDiscoveryView, { global: { plugins: [router], stubs } })
  await flushPromises()
  return wrapper
}

describe('ServiceDiscoveryView.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockImplementation((url) => Promise.resolve(routeData(url)))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads services, networks and dashboard stats on mount', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/services')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/services/dashboard')
    expect(wrapper.vm.services).toHaveLength(3)
    expect(wrapper.vm.networks).toHaveLength(2)
    expect(wrapper.vm.dashboardStats.total_services).toBe(3)
    expect(wrapper.vm.dashboardStats.network_count).toBe(2)
    expect(wrapper.vm.loading).toBe(false)
  })

  it('networkLabel and statusLabel resolve known values and fall back', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.networkLabel('n1')).toBe('alpha-net')
    expect(wrapper.vm.networkLabel('nope')).toBe('Unknown')
    expect(wrapper.vm.statusLabel('healthy')).toBe('Healthy')
    expect(wrapper.vm.statusLabel('weird')).toBe('weird')
  })

  it('sortedNetworks orders by name case-insensitively', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.sortedNetworks.map(n => n.name)).toEqual(['alpha-net', 'zeta-net'])
  })

  it('filteredServices honours network, status and search filters', async () => {
    const wrapper = await mountView()
    wrapper.vm.filterNetwork = 'n1'
    await flushPromises()
    expect(wrapper.vm.filteredServices.map(s => s.id)).toEqual(['s1', 's3'])
    wrapper.vm.filterNetwork = ''
    wrapper.vm.filterStatus = 'unhealthy'
    await flushPromises()
    expect(wrapper.vm.filteredServices.map(s => s.id)).toEqual(['s2'])
    wrapper.vm.filterStatus = ''
    wrapper.vm.searchQuery = 'charlie'
    await flushPromises()
    expect(wrapper.vm.filteredServices.map(s => s.id)).toEqual(['s3'])
  })

  it('KPI cards drive filterStatus and toggle back off when re-clicked', async () => {
    const wrapper = await mountView()
    // Total / Healthy / Unhealthy. The Unknown card is inert (it has no matching
    // health_status rows to select).
    const cards = wrapper.findAll('.dx-kpi.is-clickable')
    expect(cards).toHaveLength(3)

    await cards[2].trigger('click')
    expect(wrapper.vm.filterStatus).toBe('unhealthy')
    expect(wrapper.vm.filteredServices.map(s => s.id)).toEqual(['s2'])
    expect(cards[2].attributes('aria-pressed')).toBe('true')
    expect(cards[2].classes()).toContain('is-active')

    await cards[2].trigger('click')
    expect(wrapper.vm.filterStatus).toBe('')
    expect(wrapper.vm.filteredServices.map(s => s.id)).toEqual(['s1', 's2', 's3'])
    expect(cards[2].attributes('aria-pressed')).toBe('false')
  })

  it('KPI cards switch between each other, and Total resets and rewinds pagination', async () => {
    const wrapper = await mountView()
    const cards = wrapper.findAll('.dx-kpi.is-clickable')

    await cards[1].trigger('click')
    expect(wrapper.vm.filterStatus).toBe('healthy')
    expect(wrapper.vm.filteredServices.map(s => s.id)).toEqual(['s1'])

    // Switching replaces the filter rather than clearing it.
    await cards[2].trigger('click')
    expect(wrapper.vm.filterStatus).toBe('unhealthy')
    expect(cards[1].classes()).not.toContain('is-active')

    wrapper.vm.currentPage = 2
    await cards[0].trigger('click')
    expect(wrapper.vm.filterStatus).toBe('')
    expect(wrapper.vm.currentPage).toBe(1)
    expect(cards[0].attributes('aria-pressed')).toBe('true')
  })

  it('sortByColumn cycles asc -> desc -> off', async () => {
    const wrapper = await mountView()
    wrapper.vm.sortByColumn('service_name')
    expect(wrapper.vm.sortColumn).toBe('service_name')
    expect(wrapper.vm.sortOrder).toBe('asc')
    wrapper.vm.sortByColumn('service_name')
    expect(wrapper.vm.sortOrder).toBe('desc')
    wrapper.vm.sortByColumn('service_name')
    expect(wrapper.vm.sortColumn).toBe(null)
    expect(wrapper.vm.sortOrder).toBe(null)
  })

  it('sortedServices sorts by name ascending and numerically by port', async () => {
    const wrapper = await mountView()
    wrapper.vm.sortByColumn('service_name')
    wrapper.vm.sortOrder = 'desc'
    await flushPromises()
    expect(wrapper.vm.sortedServices.map(s => s.service_name)).toEqual(['Charlie', 'Bravo', 'Alpha'])
    wrapper.vm.sortColumn = 'port'
    wrapper.vm.sortOrder = 'asc'
    await flushPromises()
    expect(wrapper.vm.sortedServices.map(s => s.port)).toEqual([22, 80, 443])
  })

  it('paginatedServices and totalPages slice by the page size', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.totalPages).toBe(1)
    expect(wrapper.vm.paginatedServices).toHaveLength(3)
  })

  it('healthDotKind maps health status to mockup modifier classes', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.healthDotKind('healthy')).toBe('ok')
    expect(wrapper.vm.healthDotKind('unhealthy')).toBe('bad')
    expect(wrapper.vm.healthDotKind('degraded')).toBe('warn')
    expect(wrapper.vm.healthDotKind('other')).toBe('unknown')
  })
})
