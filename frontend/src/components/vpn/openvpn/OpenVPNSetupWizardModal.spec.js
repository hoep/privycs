// @vitest-environment jsdom
/**
 * OpenVPNSetupWizardModal — unit tests
 *
 * The guided four-step OpenVPN wizard (Role&Mode → Config → Routing → Review).
 * Logic exercised:
 *   - step navigation nextStep/previousStep/goToStep gated by canProceed
 *   - canProceed at step 0 (role+mode, overlay_clients provider gate) and
 *     step 1 (server-mode network requirements vs client mode)
 *   - tlsModeOptions hides tls-crypt-v2 when the agent is too old
 *   - sortedAgents / overlayProviderInterfaceOptions / overlayRoutingPolicyOptions
 *   - prefixToMask, previewFileName, natEnabledForRole, getRoleModeLabel
 *
 * App-local modules (@/services/openvpnApi, @/config/api, the dynamically
 * imported @/services/overlayApi.js) are vi.mock'd — they fire on the open-watch
 * and the agent-id watch. supportsTLSCryptV2 is a real pure util (not mocked).
 * Headless primitives are pass-through stubs via global.stubs. Shared libraries
 * are never vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))
vi.mock('@/services/openvpnApi', () => ({ createOpenVPNInterface: vi.fn() }))
vi.mock('@/services/overlayApi.js', () => ({
  getProviderInterfaces: vi.fn().mockResolvedValue({ interfaces: [] }),
}))

import OpenVPNSetupWizardModal from './OpenVPNSetupWizardModal.vue'

const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ open: true }) : [])
  },
})

const stubs = {
  TransitionRoot: passthrough('TransitionRoot'),
  TransitionChild: passthrough('TransitionChild'),
  Dialog: passthrough('Dialog'),
  DialogPanel: passthrough('DialogPanel'),
  Menu: passthrough('Menu'),
  MenuButton: passthrough('MenuButton'),
  MenuItems: passthrough('MenuItems'),
  MenuItem: passthrough('MenuItem'),
  ThemedSelect: true,
  NumberInput: true,
}

async function mountModal(props = {}) {
  apiRequest.mockResolvedValue({ interfaces: [] })
  const wrapper = mount(OpenVPNSetupWizardModal, {
    props: { open: true, agents: [], existingInterfaces: [], ...props },
    global: { stubs },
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

describe('OpenVPNSetupWizardModal', () => {
  it('renders the wizard title and starts on the role/mode step', async () => {
    const wrapper = await mountModal()
    expect(wrapper.text()).toContain('Create OpenVPN Interface')
    expect(wrapper.vm.currentStep).toBe(0)
  })

  it('step 0 cannot proceed without role and mode; nextStep advances once valid', async () => {
    const wrapper = await mountModal()
    expect(wrapper.vm.canProceed).toBe(false)
    wrapper.vm.nextStep()
    expect(wrapper.vm.currentStep).toBe(0)
    wrapper.vm.formData.interface_role = 'server'
    wrapper.vm.formData.interface_mode = 'server'
    await flushPromises()
    expect(wrapper.vm.canProceed).toBe(true)
    wrapper.vm.nextStep()
    expect(wrapper.vm.currentStep).toBe(1)
    wrapper.vm.previousStep()
    expect(wrapper.vm.currentStep).toBe(0)
  })

  it('overlay_clients role blocks step 0 until a provider is linked', async () => {
    const wrapper = await mountModal()
    wrapper.vm.formData.interface_role = 'overlay_clients'
    wrapper.vm.formData.interface_mode = 'server'
    await flushPromises()
    expect(wrapper.vm.overlayProviderError).toContain('must link to a provider')
    expect(wrapper.vm.canProceed).toBe(false)
    wrapper.vm.formData.overlay_provider_interface_id = 3
    await flushPromises()
    expect(wrapper.vm.canProceed).toBe(true)
  })

  it('step 1 requires server network in server mode but not in client mode', async () => {
    const wrapper = await mountModal()
    wrapper.vm.currentStep = 1
    Object.assign(wrapper.vm.formData, {
      agent_id: 'a1',
      interface_name: 'ovpn0',
      interface_mode: 'server',
      port: 1194,
      server_network: '',
    })
    await flushPromises()
    expect(wrapper.vm.canProceed).toBeFalsy()
    wrapper.vm.formData.interface_mode = 'client'
    await flushPromises()
    expect(wrapper.vm.canProceed).toBeTruthy()
  })

  it('tlsModeOptions drops tls-crypt-v2 when the agent does not support it', async () => {
    const wrapper = await mountModal()
    expect(wrapper.vm.tlsModeOptions.map(o => o.value)).toContain('tls-crypt-v2')
    wrapper.vm.agentSupportsV2 = false
    await flushPromises()
    expect(wrapper.vm.tlsModeOptions.map(o => o.value)).not.toContain('tls-crypt-v2')
  })

  it('sortedAgents, overlayProviderInterfaceOptions and policy options are built correctly', async () => {
    const wrapper = await mountModal({ agents: [{ id: 'zz' }, { id: 'aa' }] })
    expect(wrapper.vm.sortedAgents.map(a => a.id)).toEqual(['aa', 'zz'])
    wrapper.vm.overlayProviderInterfaces = [
      { id: 2, display_name: 'beta' },
      { id: 1, display_name: 'alpha' },
    ]
    await flushPromises()
    expect(wrapper.vm.overlayProviderInterfaceOptions).toEqual([
      { value: 1, label: 'alpha' },
      { value: 2, label: 'beta' },
    ])
    expect(wrapper.vm.overlayRoutingPolicyOptions[0]).toEqual({ value: 'lowest_latency', label: 'Lowest Latency' })
  })

  it('prefixToMask converts CIDR prefixes including the out-of-range fallback', async () => {
    const wrapper = await mountModal()
    expect(wrapper.vm.prefixToMask(24)).toBe('255.255.255.0')
    expect(wrapper.vm.prefixToMask(8)).toBe('255.0.0.0')
    expect(wrapper.vm.prefixToMask(-1)).toBe('255.255.255.0')
  })

  it('natEnabledForRole, previewFileName and getRoleModeLabel reflect the selected role/mode', async () => {
    const wrapper = await mountModal()
    wrapper.vm.formData.interface_role = 'server'
    wrapper.vm.formData.interface_mode = 'server'
    wrapper.vm.formData.interface_name = 'tunZ'
    await flushPromises()
    expect(wrapper.vm.natEnabledForRole).toBe(true)
    expect(wrapper.vm.previewFileName).toBe('tunZ.conf')
    expect(wrapper.vm.getRoleModeLabel).toBe('VPN Server - Server Mode')
    wrapper.vm.formData.interface_role = 'routing'
    await flushPromises()
    expect(wrapper.vm.natEnabledForRole).toBe(false)
  })
})
