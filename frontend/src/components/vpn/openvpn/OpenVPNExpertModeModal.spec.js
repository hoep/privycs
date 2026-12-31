// @vitest-environment jsdom
/**
 * OpenVPNExpertModeModal — unit tests
 *
 * The expert (single-view, two-page) OpenVPN interface builder. Logic exercised:
 *   - sortedAgents alphabetises the agents prop via agentLabel()
 *   - usedPorts / usedNames scope collisions to the selected agent
 *   - suggestAvailablePort / suggestAvailableInterfaceName skip taken values
 *   - overlayProviderError + isFormValid gating (client vs server mode)
 *   - getRoleModeLabel / getRoleModeDescription lookups
 *   - prefixToMask, previewFileName, natEnabledForRole pure helpers
 *
 * App-local modules (@/services/openvpnApi, @/config/api, the dynamically
 * imported @/services/overlayApi.js) are vi.mock'd — they fire on the
 * open-watch. Headless primitives are pass-through stubs via global.stubs.
 * Shared libraries are never vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))
const createOpenVPNInterface = vi.fn()
const getOpenVPNCAs = vi.fn()
vi.mock('@/services/openvpnApi', () => ({
  createOpenVPNInterface: (...a) => createOpenVPNInterface(...a),
  getOpenVPNCAs: (...a) => getOpenVPNCAs(...a),
}))
vi.mock('@/services/overlayApi.js', () => ({
  getProviderInterfaces: vi.fn().mockResolvedValue({ interfaces: [] }),
}))

import OpenVPNExpertModeModal from './OpenVPNExpertModeModal.vue'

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
  DialogTitle: passthrough('DialogTitle'),
  Menu: passthrough('Menu'),
  MenuButton: passthrough('MenuButton'),
  MenuItems: passthrough('MenuItems'),
  MenuItem: passthrough('MenuItem'),
  ThemedSelect: true,
  NumberInput: true,
  AppListbox: true,
}

async function mountModal(props = {}) {
  apiRequest.mockResolvedValue({ interfaces: [] })
  getOpenVPNCAs.mockResolvedValue({ cas: [{ id: 7, name: 'Office CA' }] })
  const wrapper = mount(OpenVPNExpertModeModal, {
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

describe('OpenVPNExpertModeModal', () => {
  it('renders the expert title', async () => {
    const wrapper = await mountModal()
    expect(wrapper.text()).toContain('OpenVPN Expert Configuration')
  })

  it('offers the CAs of the selected site and sends the chosen one with the security settings', async () => {
    createOpenVPNInterface.mockResolvedValue({ id: 1 })
    const wrapper = await mountModal({ agents: [{ id: 'a1' }, { id: 'a2' }] })
    wrapper.vm.formData.agent_id = 'a1'
    await flushPromises()
    expect(getOpenVPNCAs).toHaveBeenLastCalledWith({ agent_id: 'a1' })
    expect(wrapper.vm.caOptions.map(o => o.value)).toEqual([0, 7])

    Object.assign(wrapper.vm.formData, { ca_id: 7, auth: 'SHA512', compression: 'lz4', verbosity: 5 })
    await wrapper.vm.handleSubmit()
    expect(createOpenVPNInterface).toHaveBeenLastCalledWith(
      expect.objectContaining({ ca_id: 7, auth_digest: 'SHA512', compress: 'lz4', log_verbosity: 5 })
    )

    // another site: its own CAs, the former choice is gone
    wrapper.vm.formData.agent_id = 'a2'
    await flushPromises()
    expect(wrapper.vm.formData.ca_id).toBe(0)
    await wrapper.vm.handleSubmit()
    expect(createOpenVPNInterface.mock.lastCall[0]).not.toHaveProperty('ca_id')
  })

  it('sortedAgents orders agents by their label', async () => {
    const wrapper = await mountModal({ agents: [{ id: 'zulu' }, { id: 'alpha' }, { id: 'mike' }] })
    expect(wrapper.vm.sortedAgents.map(a => a.id)).toEqual(['alpha', 'mike', 'zulu'])
  })

  it('usedPorts and usedNames scope collisions to the selected agent', async () => {
    const wrapper = await mountModal({
      existingInterfaces: [
        { agent_id: 'a1', listen_port: 1194, interface_name: 'ovpn0' },
        { agent_id: 'a2', listen_port: 1195, interface_name: 'ovpn9' },
      ],
    })
    // no agent selected → both interfaces counted
    expect(wrapper.vm.usedPorts).toEqual([1194, 1195])
    expect(wrapper.vm.usedNames).toEqual(['ovpn0', 'ovpn9'])
    wrapper.vm.formData.agent_id = 'a1'
    await flushPromises()
    expect(wrapper.vm.usedPorts).toEqual([1194])
    expect(wrapper.vm.usedNames).toEqual(['ovpn0'])
  })

  it('suggestAvailablePort and suggestAvailableInterfaceName skip taken values', async () => {
    const wrapper = await mountModal({
      existingInterfaces: [
        { listen_port: 1194, interface_name: 'ovpn0' },
        { listen_port: 1195, interface_name: 'ovpn1' },
      ],
    })
    expect(wrapper.vm.suggestAvailablePort()).toBe(1196)
    expect(wrapper.vm.suggestAvailableInterfaceName()).toBe('ovpn2')
  })

  it('overlayProviderError fires only for overlay_clients without a provider link', async () => {
    const wrapper = await mountModal()
    expect(wrapper.vm.overlayProviderError).toBe('')
    wrapper.vm.formData.interface_role = 'overlay_clients'
    await flushPromises()
    expect(wrapper.vm.overlayProviderError).toContain('must link to a provider')
    wrapper.vm.formData.overlay_provider_interface_id = 5
    await flushPromises()
    expect(wrapper.vm.overlayProviderError).toBe('')
  })

  it('isFormValid requires network fields in server mode but not in client mode', async () => {
    const wrapper = await mountModal()
    Object.assign(wrapper.vm.formData, {
      agent_id: 'a1',
      interface_name: 'ovpn0',
      interface_role: 'server',
      interface_mode: 'server',
      port: 0,
      server_network: '',
    })
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBeFalsy()
    // client mode drops the port/network requirement
    wrapper.vm.formData.interface_mode = 'client'
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBeTruthy()
  })

  it('getRoleModeLabel and getRoleModeDescription map role/mode pairs', async () => {
    const wrapper = await mountModal()
    wrapper.vm.formData.interface_role = 'routing'
    // OpenVPN interfaces offer server mode only.
    wrapper.vm.formData.interface_mode = 'server'
    await flushPromises()
    expect(wrapper.vm.getRoleModeLabel).toBe('Site-to-Site - Server Mode')
    expect(wrapper.vm.getRoleModeDescription).toContain('Site-to-site VPN listening for connections')
  })

  it('prefixToMask converts CIDR prefixes; natEnabledForRole / previewFileName reflect form data', async () => {
    const wrapper = await mountModal()
    expect(wrapper.vm.prefixToMask(24)).toBe('255.255.255.0')
    expect(wrapper.vm.prefixToMask(16)).toBe('255.255.0.0')
    expect(wrapper.vm.prefixToMask(99)).toBe('255.255.255.0') // out-of-range fallback
    wrapper.vm.formData.interface_role = 'server'
    wrapper.vm.formData.interface_name = 'tunX'
    await flushPromises()
    expect(wrapper.vm.natEnabledForRole).toBe(true)
    expect(wrapper.vm.previewFileName).toBe('tunX.conf')
    wrapper.vm.formData.interface_role = 'routing'
    await flushPromises()
    expect(wrapper.vm.natEnabledForRole).toBe(false)
  })
})
