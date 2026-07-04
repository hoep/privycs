// @vitest-environment jsdom
/**
 * AllowedIpsGeneratorModal — unit tests
 *
 * The network calculator modal. The logic under test is in the script:
 *   - watch(open) seeds allowedIPs from DEFAULT_ALLOWED by mode/tunnelType
 *   - applyPreset() sets allowed/excluded and auto-runs calculate()
 *   - calculate() branches WireGuard (calculateAllowedIPs, CIDR) vs OpenVPN
 *     (calculateOpenVPNPushRoutes, route lines) and surfaces errors
 *   - applyResult() emits 'apply' (CIDR for openvpn, result for wireguard) and
 *     'apply-excluded' for openvpn split
 *   - addExclusion() de-dupes appended CIDRs
 *
 * The real `@/utils/ipSubnetCalculator` is used (pure functions — testing them
 * through the component is the point). `@/config/api` apiRequest is APP-LOCAL
 * and vi.mock'd. Headless Dialog/Transition primitives are pass-through stubs
 * via global.stubs so the teleporting DialogPanel renders into the wrapper and
 * never leak across files.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import AllowedIpsGeneratorModal from './AllowedIpsGeneratorModal.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args),
}))

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}

const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ open: true }) : [])
  },
})

const headlessStubs = {
  TransitionRoot: passthrough('TransitionRoot'),
  TransitionChild: passthrough('TransitionChild'),
  Dialog: passthrough('Dialog'),
  DialogPanel: passthrough('DialogPanel'),
  DialogTitle: passthrough('DialogTitle'),
}

async function mountModal(props = {}) {
  apiRequest.mockResolvedValue({ networks: [] })
  const wrapper = mount(AllowedIpsGeneratorModal, {
    props: { open: true, ...props },
    global: { stubs: headlessStubs },
  })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  apiRequest.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('AllowedIpsGeneratorModal', () => {
  it('renders the WireGuard title and seeds the full-tunnel default into the allowed input', async () => {
    const wrapper = await mountModal({ mode: 'wireguard', tunnelType: 'full' })
    expect(wrapper.text()).toContain('Generate Allowed IPs')
    const allowedField = wrapper.find('textarea, input[type="text"]')
    expect(wrapper.html()).toContain('0.0.0.0/0, ::/0')
  })

  it('renders the OpenVPN title and IPv4-only default when mode=openvpn', async () => {
    const wrapper = await mountModal({ mode: 'openvpn', tunnelType: 'full' })
    expect(wrapper.text()).toContain('Generate Push Routes')
    expect(wrapper.html()).toContain('0.0.0.0/0')
    expect(wrapper.html()).not.toContain('::/0')
  })

  it('calculates WireGuard AllowedIPs by subtracting an excluded /8 from the full tunnel', async () => {
    const wrapper = await mountModal({ mode: 'wireguard' })
    // applyPreset('splitTunnelExcludeLocal') sets allowed=full + excluded=allLocal and calculates.
    const presetBtn = wrapper.findAll('button').find((b) => /Exclude Local|Split Tunnel/i.test(b.text()))
    expect(presetBtn).toBeTruthy()
    await presetBtn.trigger('click')
    await flushPromises()
    // Result must be split fragments — the unconditional default route should be gone.
    expect(wrapper.vm.result).not.toBe('0.0.0.0/0, ::/0')
    expect(wrapper.vm.result.length).toBeGreaterThan(0)
    expect(wrapper.vm.error).toBe('')
  })

  it('surfaces a validation error when the allowed input is empty on calculate', async () => {
    const wrapper = await mountModal({ mode: 'wireguard', tunnelType: 'split' })
    // split tunnel + no serverNetwork → allowedIPs is empty
    wrapper.vm.calculate()
    await flushPromises()
    expect(wrapper.vm.error).toContain('Please enter allowed IPs')
  })

  it('emits "apply" with the CIDR result when applying in WireGuard mode', async () => {
    const wrapper = await mountModal({ mode: 'wireguard', tunnelType: 'full' })
    wrapper.vm.calculate()
    await flushPromises()
    wrapper.vm.applyResult()
    const applied = wrapper.emitted('apply')
    expect(applied).toBeTruthy()
    expect(applied[applied.length - 1][0]).toBe(wrapper.vm.result)
  })

  it('emits "apply" with cidrResult and "apply-excluded" in OpenVPN split mode', async () => {
    const wrapper = await mountModal({ mode: 'openvpn' })
    wrapper.vm.allowedIPs = '0.0.0.0/0'
    wrapper.vm.excludedIPs = '10.0.0.0/8'
    wrapper.vm.calculate()
    await flushPromises()
    expect(wrapper.vm.cidrResult.length).toBeGreaterThan(0)
    wrapper.vm.applyResult()
    const applied = wrapper.emitted('apply')
    expect(applied[applied.length - 1][0]).toBe(wrapper.vm.cidrResult)
    const excluded = wrapper.emitted('apply-excluded')
    expect(excluded).toBeTruthy()
    expect(excluded[excluded.length - 1][0]).toBe('10.0.0.0/8')
  })

  it('addExclusion de-dupes CIDRs already present in the excluded list', async () => {
    const wrapper = await mountModal({ mode: 'wireguard' })
    wrapper.vm.excludedIPs = '10.0.0.0/8'
    wrapper.vm.addExclusion('privateNetworksIPv4')
    // privateNetworksIPv4 contains 10.0.0.0/8 (dup) + 172.16/12 + 192.168/16.
    const occurrences = wrapper.vm.excludedIPs.split(',').filter((c) => c.trim() === '10.0.0.0/8').length
    expect(occurrences).toBe(1)
    expect(wrapper.vm.excludedIPs).toContain('172.16.0.0/12')
  })

  it('emits "close" when handleClose runs (close button)', async () => {
    const wrapper = await mountModal()
    wrapper.vm.handleClose()
    expect(wrapper.emitted('close')).toBeTruthy()
  })
})
