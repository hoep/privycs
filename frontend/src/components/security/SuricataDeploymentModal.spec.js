// @vitest-environment jsdom
/**
 * SuricataDeploymentModal — unit tests
 *
 * IDS install wizard. Logic under test (Options-API setup return):
 *   - selectInterface sets config.interface (clears for 'custom');
 *     selectedInterfaceName get/set bridges AppListbox to selectInterface
 *   - showCustomInterface true only for the 'custom' option
 *   - validateCIDR sets/clears cidrValidationError via validateMultipleCIDRs
 *   - addRFC1918Networks fills home_net with the RFC1918 list
 *   - isConfigValid requires interface + home_net + mode + no CIDR error
 *   - startInstallation validates, calls installSuricata, opens progress WS
 *   - getStepIcon / handleComplete (emit deployed on success)
 *
 * `@/services/suricataApi`, `@/composables/useToast` and
 * `@/composables/useDialog` are APP-LOCAL → vi.mock'd, reset per-test. The
 * real `@/utils/cidrValidation` is used unmocked (pure helper). No SHARED lib
 * is vi.mock'd; @headlessui children are pass-through stubs.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const installSuricata = vi.fn()
const connectToInstallProgress = vi.fn()
const showToast = vi.fn()
const showConfirm = vi.fn()

vi.mock('@/services/suricataApi', () => ({
  installSuricata: (...a) => installSuricata(...a),
  connectToInstallProgress: (...a) => connectToInstallProgress(...a),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast: (...a) => showToast(...a) }),
}))
vi.mock('@/composables/useDialog', () => ({
  useDialog: () => ({ showConfirm: (...a) => showConfirm(...a) }),
}))

import SuricataDeploymentModal from './SuricataDeploymentModal.vue'

const leaf = (name) => ({ name, render() { return h('span') } })
const passthrough = (name) => ({
  name,
  render() { return h('div', this.$slots.default ? this.$slots.default({}) : []) },
})

const STUBS = {}
for (const n of ['Dialog', 'DialogPanel', 'DialogTitle', 'TransitionChild', 'TransitionRoot']) STUBS[n] = passthrough(n)
for (const n of ['AppRadioGroup', 'AppListbox']) STUBS[n] = leaf(n)

function mountCmp(props = { serverId: 'agent-1' }) {
  return mount(SuricataDeploymentModal, { props, global: { stubs: STUBS } })
}

beforeEach(() => {
  installSuricata.mockReset().mockResolvedValue({ status: 'success', data: { session_id: 's1' } })
  connectToInstallProgress.mockReset().mockReturnValue({ onmessage: null, onerror: null, close: vi.fn() })
  showToast.mockReset()
  showConfirm.mockReset().mockResolvedValue(true)
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('SuricataDeploymentModal', () => {
  it('selectInterface sets the interface name for a concrete option', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.selectInterface({ name: 'eth0' })
    expect(wrapper.vm.config.interface).toBe('eth0')
    expect(wrapper.vm.showCustomInterface).toBe(false)
  })

  it('selecting the custom option clears interface and shows the custom field', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.selectInterface({ name: 'custom' })
    expect(wrapper.vm.config.interface).toBe('')
    expect(wrapper.vm.showCustomInterface).toBe(true)
  })

  it('selectedInterfaceName setter routes through selectInterface', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.selectedInterfaceName = 'wg0'
    await flushPromises()
    expect(wrapper.vm.config.interface).toBe('wg0')
    expect(wrapper.vm.selectedInterfaceName).toBe('wg0')
  })

  it('validateCIDR flags empty + invalid input and clears on valid', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.validateCIDR()).toBe(false)
    expect(wrapper.vm.cidrValidationError).toBeTruthy()
    wrapper.vm.config.home_net = 'not-a-cidr'
    expect(wrapper.vm.validateCIDR()).toBe(false)
    wrapper.vm.config.home_net = '10.0.0.0/8'
    expect(wrapper.vm.validateCIDR()).toBe(true)
    expect(wrapper.vm.cidrValidationError).toBe('')
  })

  it('addRFC1918Networks fills the home network with private ranges', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.addRFC1918Networks()
    expect(wrapper.vm.config.home_net).toContain('10.0.0.0/8')
    expect(wrapper.vm.config.home_net).toContain('192.168.0.0/16')
    expect(wrapper.vm.cidrValidationError).toBe('')
  })

  it('isConfigValid requires interface, home_net, mode and no CIDR error', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.isConfigValid).toBeFalsy()
    wrapper.vm.selectInterface({ name: 'eth0' })
    wrapper.vm.config.home_net = '10.0.0.0/8'
    wrapper.vm.validateCIDR()
    await flushPromises()
    expect(wrapper.vm.isConfigValid).toBeTruthy()
  })

  it('startInstallation validates then calls installSuricata and opens progress', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.selectInterface({ name: 'eth0' })
    wrapper.vm.config.home_net = '10.0.0.0/8'
    await wrapper.vm.startInstallation()
    await flushPromises()
    expect(installSuricata).toHaveBeenCalledWith('agent-1', expect.objectContaining({ interface: 'eth0' }))
    expect(connectToInstallProgress).toHaveBeenCalledWith('s1')
    expect(wrapper.vm.isInstalling).toBe(true)
  })

  it('startInstallation blocks on missing interface without calling the API', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.config.home_net = '10.0.0.0/8'
    await wrapper.vm.startInstallation()
    await flushPromises()
    expect(installSuricata).not.toHaveBeenCalled()
    expect(wrapper.vm.validationError).toBe('Please select or enter a network interface')
  })

  it('handleComplete emits deployed on success, close otherwise', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.installStatus = 'success'
    wrapper.vm.handleComplete()
    expect(wrapper.emitted('deployed')).toBeTruthy()
    wrapper.vm.installStatus = 'error'
    wrapper.vm.handleComplete()
    expect(wrapper.emitted('close')).toBeTruthy()
  })
})
