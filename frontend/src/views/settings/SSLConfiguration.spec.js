// @vitest-environment jsdom
/**
 * SSLConfiguration — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted calls loadConfiguration() -> sslConfigAPI.getConfiguration()
 *   - certificateStatusClass / certificateStatusDot map status -> classes
 *   - toggleApiTokenVisibility flips the reveal flag
 *   - addActivity unshifts and caps the log at 10 entries
 *   - clearOutput empties the live output buffer
 *   - watch(dryRun) disables forceCreation when test mode is on
 *   - refreshStatus warns without a domain, sets status from the API otherwise
 *   - saveConfiguration forwards the form to sslConfigAPI.saveConfiguration
 *   - testConfiguration short-circuits when required fields are missing
 *
 * @/services/sslConfigApi, @/config/api, @/composables/useToast are APP-LOCAL
 * and mocked. AppSwitch / AppListbox are stubbed. Shared libs are NOT mocked.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import SSLConfiguration from './SSLConfiguration.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', component: SSLConfiguration }]
})

const getConfiguration = vi.fn()
const getDefaultConfiguration = vi.fn()
const saveConfiguration = vi.fn()
const getCertificateStatus = vi.fn()
vi.mock('@/services/sslConfigApi', () => ({
  default: {
    getConfiguration: (...a) => getConfiguration(...a),
    getDefaultConfiguration: (...a) => getDefaultConfiguration(...a),
    saveConfiguration: (...a) => saveConfiguration(...a),
    getCertificateStatus: (...a) => getCertificateStatus(...a)
  }
}))

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a),
  API_ENDPOINTS: {
    SSL_AUTO_RENEWAL_STATUS: (d) => `/api/v1/ssl/auto-renewal/${d}/status`,
    SSL_AUTO_RENEWAL_CONFIGURE: '/api/v1/ssl/auto-renewal/configure'
  }
}))

const addToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ addToast })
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
  AppListbox: { props: ['modelValue', 'options'], template: '<div class="lb-stub" />' }
}

async function mountView() {
  const wrapper = mount(SSLConfiguration, { global: { plugins: [router], stubs } })
  await flushPromises()
  return wrapper
}

describe('SSLConfiguration.vue', () => {
  beforeEach(() => {
    getConfiguration.mockReset().mockResolvedValue(null)
    getDefaultConfiguration.mockReset().mockResolvedValue(null)
    saveConfiguration.mockReset().mockResolvedValue({ ok: true })
    getCertificateStatus.mockReset().mockResolvedValue({ exists: true, isValid: true, daysLeft: 60, notAfter: '2026-12-01' })
    apiRequest.mockReset().mockResolvedValue({})
    addToast.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads configuration on mount', async () => {
    await mountView()
    expect(getConfiguration).toHaveBeenCalledOnce()
  })

  it('discovers the configured domain from the default endpoint, never a hardcoded one', async () => {
    // The installer seeds the row under the real FQDN; the client cannot guess it.
    // loadConfiguration must ask the default (domain-agnostic) endpoint first and
    // then load BY that discovered domain -- not a literal like "privycs.com".
    getDefaultConfiguration.mockResolvedValueOnce({ config: { domain: 'vpn.example.org' } })
    await mountView()
    expect(getDefaultConfiguration).toHaveBeenCalledOnce()
    expect(getConfiguration).toHaveBeenCalledWith('vpn.example.org')
    expect(getConfiguration).not.toHaveBeenCalledWith('privycs.com')
  })

  it('certificateStatusClass and dot react to the status value', async () => {
    const wrapper = await mountView()
    wrapper.vm.certificateStatus = 'Valid'
    await flushPromises()
    expect(wrapper.vm.certificateStatusClass).toContain('success')
    expect(wrapper.vm.certificateStatusDot).toContain('primary')
    wrapper.vm.certificateStatus = 'Not configured'
    await flushPromises()
    expect(wrapper.vm.certificateStatusDot).toContain('tertiary')
  })

  it('toggleApiTokenVisibility flips the reveal flag', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.showApiToken).toBe(false)
    wrapper.vm.toggleApiTokenVisibility()
    expect(wrapper.vm.showApiToken).toBe(true)
  })

  it('addActivity unshifts and caps the log at 10 entries', async () => {
    const wrapper = await mountView()
    for (let i = 0; i < 15; i++) wrapper.vm.addActivity('info', `msg-${i}`)
    expect(wrapper.vm.recentActivity).toHaveLength(10)
    expect(wrapper.vm.recentActivity[0].message).toBe('msg-14')
  })

  it('clearOutput empties the live output buffer', async () => {
    const wrapper = await mountView()
    wrapper.vm.liveOutput = ['a', 'b']
    wrapper.vm.clearOutput()
    expect(wrapper.vm.liveOutput).toEqual([])
  })

  it('watching dryRun disables forceCreation in test mode', async () => {
    const wrapper = await mountView()
    wrapper.vm.forceCreation = true
    wrapper.vm.dryRun = false
    await flushPromises()
    wrapper.vm.forceCreation = true
    wrapper.vm.dryRun = true
    await flushPromises()
    expect(wrapper.vm.forceCreation).toBe(false)
  })

  it('refreshStatus warns without a domain and sets status from the API', async () => {
    const wrapper = await mountView()
    await wrapper.vm.refreshStatus()
    expect(getCertificateStatus).not.toHaveBeenCalled()
    wrapper.vm.config.domain = 'example.com'
    await wrapper.vm.refreshStatus()
    expect(getCertificateStatus).toHaveBeenCalledWith('example.com')
    expect(wrapper.vm.certificateStatus).toBe('Valid')
    expect(wrapper.vm.isLoading).toBe(false)
  })

  it('saveConfiguration forwards the form fields to the API', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.domain = 'example.com'
    wrapper.vm.config.keySize = '4096'
    await wrapper.vm.saveConfiguration()
    expect(saveConfiguration).toHaveBeenCalledWith(expect.objectContaining({ domain: 'example.com', keySize: 4096 }))
    expect(wrapper.vm.isSaving).toBe(false)
  })

  it('testConfiguration short-circuits when required fields are missing', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.domain = ''
    await wrapper.vm.testConfiguration()
    expect(addToast).toHaveBeenCalledWith('Configuration incomplete', expect.any(String), 'warning')
    expect(wrapper.vm.isTesting).toBe(false)
  })
})
