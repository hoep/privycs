// @vitest-environment jsdom
/**
 * SubnetCalculatorContent — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted loads /api/v1/networks (filtered to entries WITH network_cidr)
 *   - toggleDefinedNetwork() / clearSelectedDefinedNetworks() mutate excludedIPs + selection
 *   - parsedExcludedCidrs + the *Count computeds split v4/v6 CIDRs
 *   - prefixToMask() converts a prefix length to a dotted mask
 *   - setAllowedPreset / addExcludedPreset write the textarea models
 *   - calculate() runs the REAL ipSubnetCalculator util and fills networks/result
 *   - selectedProvider / selectedServiceLabel computeds resolve from the static list
 *   - the Windows/Linux bypass-script computeds emit per-CIDR route lines
 *
 * @/config/api is APP-LOCAL and mocked (allowed). The ipSubnetCalculator util is
 * NOT mocked — calculate() is asserted against real CIDR math. Shared libs
 * (@headlessui/vue, @heroicons, vue) are NOT mocked.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import SubnetCalculatorContent from './SubnetCalculatorContent.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

async function mountView() {
  const wrapper = mount(SubnetCalculatorContent)
  await flushPromises()
  return wrapper
}

describe('SubnetCalculatorContent.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({
      networks: [
        { id: '1', network_name: 'LAN', network_cidr: '10.0.0.0/24' },
        { id: '2', network_name: 'NoCidr' }
      ]
    })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads networks on mount and keeps only entries with a CIDR', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/networks', { method: 'GET' })
    expect(wrapper.vm.definedNetworks).toHaveLength(1)
    expect(wrapper.vm.definedNetworks[0].network_cidr).toBe('10.0.0.0/24')
  })

  it('tolerates a failed networks fetch without throwing', async () => {
    apiRequest.mockReset()
    apiRequest.mockRejectedValueOnce(new Error('nope'))
    const wrapper = await mountView()
    expect(wrapper.vm.definedNetworks).toEqual([])
  })

  it('toggleDefinedNetwork adds then removes a CIDR from excludedIPs', async () => {
    const wrapper = await mountView()
    const net = wrapper.vm.definedNetworks[0]
    wrapper.vm.toggleDefinedNetwork(net)
    expect(wrapper.vm.excludedIPs).toContain('10.0.0.0/24')
    expect(wrapper.vm.selectedDefinedNetworks).toContain('10.0.0.0/24')
    wrapper.vm.toggleDefinedNetwork(net)
    expect(wrapper.vm.excludedIPs).not.toContain('10.0.0.0/24')
    expect(wrapper.vm.selectedDefinedNetworks).not.toContain('10.0.0.0/24')
  })

  it('clearSelectedDefinedNetworks drops only the selected CIDRs', async () => {
    const wrapper = await mountView()
    wrapper.vm.excludedIPs = '10.0.0.0/24, 192.168.1.0/24'
    wrapper.vm.selectedDefinedNetworks = ['10.0.0.0/24']
    wrapper.vm.clearSelectedDefinedNetworks()
    expect(wrapper.vm.excludedIPs).toContain('192.168.1.0/24')
    expect(wrapper.vm.excludedIPs).not.toContain('10.0.0.0/24')
    expect(wrapper.vm.selectedDefinedNetworks).toEqual([])
  })

  it('parsedExcludedCidrs splits IPv4 and IPv6 entries and counts them', async () => {
    const wrapper = await mountView()
    wrapper.vm.excludedIPs = '10.0.0.0/8, 192.168.0.0/16, fc00::/7'
    await flushPromises()
    expect(wrapper.vm.excludedCidrCount).toBe(3)
    expect(wrapper.vm.excludedIpv4Count).toBe(2)
    expect(wrapper.vm.excludedIpv6Count).toBe(1)
  })

  it('prefixToMask converts prefix lengths to dotted masks', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.prefixToMask(24)).toBe('255.255.255.0')
    expect(wrapper.vm.prefixToMask(8)).toBe('255.0.0.0')
    expect(wrapper.vm.prefixToMask(99)).toBe('255.255.255.255')
  })

  it('addExcludedPreset appends with a comma when content already exists', async () => {
    const wrapper = await mountView()
    wrapper.vm.excludedIPs = ''
    wrapper.vm.addExcludedPreset('10.0.0.0/8')
    expect(wrapper.vm.excludedIPs).toBe('10.0.0.0/8')
    wrapper.vm.addExcludedPreset('192.168.0.0/16')
    expect(wrapper.vm.excludedIPs).toBe('10.0.0.0/8, 192.168.0.0/16')
  })

  it('calculate runs the real subnet math and produces networks for a full-tunnel minus exclusion', async () => {
    const wrapper = await mountView()
    wrapper.vm.setAllowedPreset('0.0.0.0/0')
    wrapper.vm.excludedIPs = '10.0.0.0/8'
    wrapper.vm.calculate()
    await flushPromises()
    expect(wrapper.vm.error).toBe('')
    expect(wrapper.vm.networks.length).toBeGreaterThan(0)
    expect(wrapper.vm.networks.join(' ')).not.toContain('10.0.0.0/8')
  })

  it('selectedProvider / selectedServiceLabel resolve from the static provider list', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.selectedProvider.id).toBe('microsoft')
    expect(wrapper.vm.selectedServiceLabel).toBe('All Services')
    wrapper.vm.selectedCloudProvider = 'cloudflare'
    await flushPromises()
    expect(wrapper.vm.selectedProvider.id).toBe('cloudflare')
    expect(wrapper.vm.selectedServiceLabel).toBe('')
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
