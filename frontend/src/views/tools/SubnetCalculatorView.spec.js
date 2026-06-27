// @vitest-environment jsdom
/**
 * SubnetCalculatorView — unit tests
 *
 * Logic under test (read from source):
 *   - selectedProvider / selectedServiceLabel computeds resolve from the static
 *     cloudProviders list (provider with services vs. provider without)
 *   - parsedExcludedCidrs splits IPv4 vs IPv6 entries from the textarea model
 *   - excludedCidrCount / excludedIpv4Count / excludedIpv6Count derive from it
 *   - prefixToMask() converts a prefix length to a dotted mask
 *   - setAllowedPreset / addExcludedPreset mutate the textarea models
 *   - calculate() runs the REAL ipSubnetCalculator util and fills networks/result
 *   - linuxPolicyConfig / windowsAddRoutesScript emit per-CIDR route lines
 *
 * @/config/api is APP-LOCAL and mocked (allowed). The ipSubnetCalculator util is
 * NOT mocked — calculate() is asserted against real CIDR math. Shared libs
 * (@headlessui/vue, @heroicons, vue) are NOT mocked. This view has no on-mount
 * fetch, so no service stubbing is required for render.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import SubnetCalculatorView from './SubnetCalculatorView.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

async function mountView() {
  const wrapper = mount(SubnetCalculatorView)
  await flushPromises()
  return wrapper
}

describe('SubnetCalculatorView.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ prefixes: [] })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('mounts without an on-mount fetch', async () => {
    await mountView()
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('selectedProvider / selectedServiceLabel resolve from the static provider list', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.selectedProvider.id).toBe('microsoft')
    expect(wrapper.vm.selectedServiceLabel).toBe('All Services')
    wrapper.vm.selectedCloudProvider = 'cloudflare'
    await flushPromises()
    expect(wrapper.vm.selectedProvider.id).toBe('cloudflare')
    // cloudflare has an empty services list -> empty label
    expect(wrapper.vm.selectedServiceLabel).toBe('')
  })

  it('parsedExcludedCidrs splits IPv4 and IPv6 entries and counts them', async () => {
    const wrapper = await mountView()
    wrapper.vm.excludedIPs = '10.0.0.0/8, 192.168.0.0/16, fc00::/7'
    await flushPromises()
    expect(wrapper.vm.excludedCidrCount).toBe(3)
    expect(wrapper.vm.excludedIpv4Count).toBe(2)
    expect(wrapper.vm.excludedIpv6Count).toBe(1)
  })

  it('parsedExcludedCidrs returns empty buckets for blank input', async () => {
    const wrapper = await mountView()
    wrapper.vm.excludedIPs = '   '
    await flushPromises()
    expect(wrapper.vm.excludedCidrCount).toBe(0)
    expect(wrapper.vm.excludedIpv4Count).toBe(0)
    expect(wrapper.vm.excludedIpv6Count).toBe(0)
  })

  it('prefixToMask converts prefix lengths to dotted masks', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.prefixToMask(24)).toBe('255.255.255.0')
    expect(wrapper.vm.prefixToMask(8)).toBe('255.0.0.0')
    expect(wrapper.vm.prefixToMask(99)).toBe('255.255.255.255')
  })

  it('setAllowedPreset / addExcludedPreset write the textarea models', async () => {
    const wrapper = await mountView()
    wrapper.vm.setAllowedPreset('0.0.0.0/0')
    expect(wrapper.vm.allowedIPs).toBe('0.0.0.0/0')
    wrapper.vm.excludedIPs = ''
    wrapper.vm.addExcludedPreset('10.0.0.0/8')
    expect(wrapper.vm.excludedIPs).toBe('10.0.0.0/8')
    wrapper.vm.addExcludedPreset('192.168.0.0/16')
    expect(wrapper.vm.excludedIPs).toBe('10.0.0.0/8, 192.168.0.0/16')
  })

  it('calculate runs the real subnet math for a full-tunnel minus exclusion', async () => {
    const wrapper = await mountView()
    wrapper.vm.setAllowedPreset('0.0.0.0/0')
    wrapper.vm.excludedIPs = '10.0.0.0/8'
    wrapper.vm.calculate()
    await flushPromises()
    expect(wrapper.vm.error).toBe('')
    expect(wrapper.vm.networks.length).toBeGreaterThan(0)
    expect(wrapper.vm.networks.join(' ')).not.toContain('10.0.0.0/8')
  })

  it('linuxPolicyConfig emits PostUp/PostDown lines per excluded CIDR', async () => {
    const wrapper = await mountView()
    wrapper.vm.excludedIPs = '10.0.0.0/8'
    await flushPromises()
    const cfg = wrapper.vm.linuxPolicyConfig
    expect(cfg).toContain('PostUp = ip route add 10.0.0.0/8')
    expect(cfg).toContain('PostDown = ip route del 10.0.0.0/8')
  })
})
