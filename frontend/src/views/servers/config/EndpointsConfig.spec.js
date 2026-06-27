// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import EndpointsConfig from './EndpointsConfig.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

const toast = { success: vi.fn(), error: vi.fn(), info: vi.fn(), warning: vi.fn() }
vi.mock('@/composables/useToast', () => ({
  useToast: () => toast
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'home', component: { template: '<div/>' } }]
  })
}

async function mountView(serverId = 'agent-1') {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(EndpointsConfig, {
    props: { serverId },
    global: {
      plugins: [router],
      stubs: { AppListbox: true }
    }
  })
  await flushPromises()
  return wrapper
}

describe('EndpointsConfig.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ agent: {} })
    toast.success.mockReset()
    toast.error.mockReset()
    toast.info.mockReset()
    toast.warning.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads configuration on mount and seeds endpoints from agent fields', async () => {
    apiRequest.mockResolvedValueOnce({
      agent: { public_ipv4: '203.0.113.7', public_fqdn: 'vpn.example.com', endpoint_preference: 'ipv4' }
    })
    const wrapper = await mountView('agent-42')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/admin/agent/agent-42/config')
    expect(wrapper.vm.endpoints.ipv4).toBe('203.0.113.7')
    expect(wrapper.vm.endpoints.fqdn).toBe('vpn.example.com')
    expect(wrapper.vm.endpoints.preference).toBe('ipv4')
  })

  it('validateIPv4 accepts a valid address and rejects a malformed one', async () => {
    const wrapper = await mountView()
    wrapper.vm.endpoints.ipv4 = '10.0.0.1'
    expect(wrapper.vm.validateIPv4()).toBe(true)
    expect(wrapper.vm.ipv4Error).toBe('')

    wrapper.vm.endpoints.ipv4 = '999.1.1.1'
    expect(wrapper.vm.validateIPv4()).toBe(false)
    expect(wrapper.vm.ipv4Error).toContain('Invalid IPv4')
  })

  it('validateFQDN flags bad hostnames and clears for valid ones', async () => {
    const wrapper = await mountView()
    wrapper.vm.endpoints.fqdn = 'not a host'
    expect(wrapper.vm.validateFQDN()).toBe(false)
    expect(wrapper.vm.fqdnError).toContain('Invalid FQDN')

    wrapper.vm.endpoints.fqdn = 'vpn.example.com'
    expect(wrapper.vm.validateFQDN()).toBe(true)
    expect(wrapper.vm.fqdnError).toBe('')
  })

  it('hasValidationErrors reflects presence of any field error', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.hasValidationErrors).toBe(false)
    wrapper.vm.endpoints.ipv6 = 'zzzz'
    wrapper.vm.validateIPv6()
    await flushPromises()
    expect(wrapper.vm.hasValidationErrors).toBe(true)
  })

  it('checkDNSMismatch detects a divergence between resolved and configured IPv4', async () => {
    const wrapper = await mountView()
    wrapper.vm.endpoints.ipv4 = '198.51.100.1'
    wrapper.vm.dnsLookupResult = { ipv4: '198.51.100.99' }
    expect(wrapper.vm.checkDNSMismatch()).toBe(true)
    wrapper.vm.dnsLookupResult = { ipv4: '198.51.100.1' }
    expect(wrapper.vm.checkDNSMismatch()).toBeFalsy()
    wrapper.vm.dnsLookupResult = null
    expect(wrapper.vm.checkDNSMismatch()).toBe(false)
  })

  it('getPreferenceLabel maps known keys and falls back to Auto', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.getPreferenceLabel('ipv4')).toBe('IPv4 Only')
    expect(wrapper.vm.getPreferenceLabel('fqdn')).toBe('FQDN Only')
    expect(wrapper.vm.getPreferenceLabel('nonsense')).toBe('Auto')
  })

  it('performDNSLookup stores first resolved addresses and toasts success', async () => {
    const wrapper = await mountView()
    apiRequest.mockResolvedValueOnce({ success: true, ipv4: ['1.2.3.4', '5.6.7.8'], ipv6: [] })
    const ok = await wrapper.vm.performDNSLookup('vpn.example.com')
    expect(ok).toBe(true)
    expect(wrapper.vm.dnsLookupResult.ipv4).toBe('1.2.3.4')
    expect(wrapper.vm.dnsLookupFailed).toBe(false)
    expect(toast.success).toHaveBeenCalled()
  })

  it('saveConfiguration refuses to save when a prior DNS lookup failed', async () => {
    const wrapper = await mountView()
    wrapper.vm.dnsLookupFailed = true
    await wrapper.vm.saveConfiguration()
    expect(toast.error).toHaveBeenCalledWith(expect.stringContaining('DNS lookup failed'))
  })
})
