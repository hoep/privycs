// @vitest-environment jsdom
/**
 * WebAccessSettings — unit tests
 *
 * Logic under test (read from source):
 *   - loadDomains() loads getDomains() + per-domain checkDNSStatus() on mount
 *   - sortedDomains / sortBy() cycle asc -> desc -> off and reset the page
 *   - totalPages / paginatedDomains slice by the fixed page size
 *   - toggleAutoRenew() flips the flag via updateDomain()
 *   - handleCreateDomain() posts then reloads and resets the form
 *   - handleSetupDNS() marks the dnsStatus entry active
 *   - handleDeleteDomain() deletes the staged domain and reloads
 *   - formatDate() renders a localized date string
 *
 * @/services/webAccessApi is APP-LOCAL and mocked. AppSwitch / AppTooltip are
 * stubbed mount-scoped. Shared libs are NOT mocked.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import WebAccessSettings from './WebAccessSettings.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', component: WebAccessSettings }]
})

const getDomains = vi.fn()
const createDomain = vi.fn()
const updateDomain = vi.fn()
const deleteDomain = vi.fn()
const generateCert = vi.fn()
const setupDNS = vi.fn()
const checkDNSStatus = vi.fn()
vi.mock('@/services/webAccessApi', () => ({
  getDomains: (...a) => getDomains(...a),
  createDomain: (...a) => createDomain(...a),
  updateDomain: (...a) => updateDomain(...a),
  deleteDomain: (...a) => deleteDomain(...a),
  generateCert: (...a) => generateCert(...a),
  setupDNS: (...a) => setupDNS(...a),
  checkDNSStatus: (...a) => checkDNSStatus(...a)
}))

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: (...a) => showToast(...a) }) }))
const showConfirm = vi.fn()
vi.mock('@/composables/useDialog', () => ({ useDialog: () => ({ showConfirm: (...a) => showConfirm(...a) }) }))

if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

const stubs = {
  AppSwitch: { props: ['modelValue'], template: '<button class="sw-stub" />' },
  AppTooltip: { template: '<span><slot /></span>' }
}

let domains
function freshDomains() {
  return [
    { id: 1, base_domain: 'zeta.example', auto_renew: true, created_at: '2026-01-02T00:00:00Z' },
    { id: 2, base_domain: 'alpha.example', auto_renew: false, created_at: '2026-01-01T00:00:00Z' }
  ]
}

async function mountView() {
  const wrapper = mount(WebAccessSettings, { global: { plugins: [router], stubs } })
  await flushPromises()
  return wrapper
}

describe('WebAccessSettings.vue', () => {
  beforeEach(() => {
    domains = freshDomains()
    showToast.mockReset()
    showConfirm.mockReset()
    getDomains.mockReset().mockResolvedValue(domains)
    createDomain.mockReset().mockResolvedValue({})
    updateDomain.mockReset().mockResolvedValue({})
    deleteDomain.mockReset().mockResolvedValue({})
    generateCert.mockReset().mockResolvedValue({})
    setupDNS.mockReset().mockResolvedValue({})
    checkDNSStatus.mockReset().mockResolvedValue({ dns_status: 'active' })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads domains and per-domain DNS status on mount', async () => {
    const wrapper = await mountView()
    expect(getDomains).toHaveBeenCalledOnce()
    expect(wrapper.vm.domains).toHaveLength(2)
    expect(checkDNSStatus).toHaveBeenCalledTimes(2)
    expect(wrapper.vm.dnsStatus[1]).toBe('active')
    expect(wrapper.vm.loading).toBe(false)
  })

  it('sortBy cycles asc -> desc -> off and resets the page', async () => {
    const wrapper = await mountView()
    wrapper.vm.currentPage = 3
    wrapper.vm.sortBy('base_domain')
    expect(wrapper.vm.sortColumn).toBe('base_domain')
    expect(wrapper.vm.sortOrder).toBe('asc')
    expect(wrapper.vm.currentPage).toBe(1)
    wrapper.vm.sortBy('base_domain')
    expect(wrapper.vm.sortOrder).toBe('desc')
    wrapper.vm.sortBy('base_domain')
    expect(wrapper.vm.sortColumn).toBe(null)
    expect(wrapper.vm.sortOrder).toBe(null)
  })

  it('sortedDomains orders ascending by the active column', async () => {
    const wrapper = await mountView()
    wrapper.vm.sortBy('base_domain')
    await flushPromises()
    expect(wrapper.vm.sortedDomains.map(d => d.base_domain)).toEqual(['alpha.example', 'zeta.example'])
  })

  it('paginatedDomains and totalPages slice by the page size', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.totalPages).toBe(1)
    expect(wrapper.vm.paginatedDomains).toHaveLength(2)
  })

  it('toggleAutoRenew flips the flag via updateDomain', async () => {
    const wrapper = await mountView()
    const target = wrapper.vm.domains[0]
    await wrapper.vm.toggleAutoRenew(target)
    expect(updateDomain).toHaveBeenCalledWith(1, expect.objectContaining({ auto_renew: false }))
    expect(target.auto_renew).toBe(false)
  })

  it('switching renewal off for an issued certificate asks first; cancel changes nothing', async () => {
    const wrapper = await mountView()
    const target = wrapper.vm.domains[0]
    target.wildcard_cert_path = '/etc/letsencrypt/live/zeta.example/fullchain.pem'
    showConfirm.mockResolvedValueOnce(false)
    await wrapper.vm.toggleAutoRenew(target)
    expect(showConfirm).toHaveBeenCalledTimes(1)
    expect(updateDomain).not.toHaveBeenCalled()
    expect(target.auto_renew).toBe(true)
  })

  it('takes the renewal state the server reports', async () => {
    const wrapper = await mountView()
    const target = wrapper.vm.domains[1] // off -> on, no confirmation
    updateDomain.mockResolvedValueOnce({ id: 2, auto_renew: true })
    await wrapper.vm.toggleAutoRenew(target)
    expect(showConfirm).not.toHaveBeenCalled()
    expect(target.auto_renew).toBe(true)
  })

  it('shows the error when a renewal change fails', async () => {
    const wrapper = await mountView()
    const target = wrapper.vm.domains[1]
    updateDomain.mockRejectedValueOnce(new Error('Failed to change certificate renewal: denied'))
    await wrapper.vm.toggleAutoRenew(target)
    expect(showToast).toHaveBeenCalledWith('Failed to change renewal', 'Failed to change certificate renewal: denied', 'error')
    expect(target.auto_renew).toBe(false)
  })

  it('shows create errors instead of hiding them', async () => {
    const wrapper = await mountView()
    createDomain.mockRejectedValueOnce(new Error('base_domain must be a lowercase DNS name such as example.com'))
    wrapper.vm.newDomain.base_domain = '../x'
    await wrapper.vm.handleCreateDomain()
    expect(showToast).toHaveBeenCalledWith('Failed to add domain', 'base_domain must be a lowercase DNS name such as example.com', 'error')
  })

  it('handleCreateDomain posts, reloads and resets the form', async () => {
    const wrapper = await mountView()
    wrapper.vm.newDomain.base_domain = 'new.example'
    wrapper.vm.showAddDomain = true
    await wrapper.vm.handleCreateDomain()
    expect(createDomain).toHaveBeenCalledWith('new.example', true)
    expect(getDomains).toHaveBeenCalledTimes(2)
    expect(wrapper.vm.showAddDomain).toBe(false)
    expect(wrapper.vm.newDomain.base_domain).toBe('')
    expect(wrapper.vm.saving).toBe(false)
  })

  it('handleSetupDNS marks the dnsStatus entry active', async () => {
    const wrapper = await mountView()
    await wrapper.vm.handleSetupDNS(wrapper.vm.domains[1])
    expect(setupDNS).toHaveBeenCalledWith(2)
    expect(wrapper.vm.dnsStatus[2]).toBe('active')
    expect(wrapper.vm.settingUpDNS).toBe(null)
  })

  it('handleDeleteDomain deletes the staged domain and reloads', async () => {
    const wrapper = await mountView()
    wrapper.vm.confirmDeleteDomain(wrapper.vm.domains[0])
    expect(wrapper.vm.showDeleteConfirm).toBe(true)
    await wrapper.vm.handleDeleteDomain()
    expect(deleteDomain).toHaveBeenCalledWith(1)
    expect(wrapper.vm.showDeleteConfirm).toBe(false)
    expect(getDomains).toHaveBeenCalledTimes(2)
  })

  it('formatDate renders a localized date string', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatDate('2026-01-15T00:00:00Z')).toMatch(/2026/)
  })
})
