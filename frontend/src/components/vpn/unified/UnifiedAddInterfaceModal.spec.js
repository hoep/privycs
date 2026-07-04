// @vitest-environment jsdom
/**
 * UnifiedAddInterfaceModal — unit tests
 *
 * A 2-step picker (protocol -> mode) that launches a protocol/mode-specific
 * sub-modal. Pure logic under test:
 *   - wireguardAgentIds: normalizes the agents prop (object.id|name|string)
 *   - allInterfaces: merges the 3 protocol interface lists, tagging each
 *     entry with its protocol
 *   - currentStepDescription: per-step copy incl. the protocol display name
 *   - canProceed: gates Next/Continue on a selection existing for the step
 *   - proceed()/goBack(): step navigation; selecting a protocol then a mode
 *   - resetState on open; switching protocol mid-flow clears the mode
 *
 * No app-local services to mock. Headless UI (SHARED) and the heavy
 * protocol sub-modal children are stubbed via mount-scoped global.stubs —
 * never vi.mock'd.
 */
import { describe, it, expect, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import UnifiedAddInterfaceModal from './UnifiedAddInterfaceModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passthrough = (tag = 'div') => ({ template: `<${tag}><slot /></${tag}>` })
const inert = { template: '<div />' }

const stubs = {
  Dialog: passthrough(),
  DialogPanel: passthrough(),
  DialogTitle: { template: '<h3><slot /></h3>' },
  TransitionRoot: { props: ['show'], template: '<div v-if="show"><slot /></div>' },
  TransitionChild: passthrough(),
  ProtocolLogo: { props: ['protocol'], template: '<i class="proto-logo" />' },
  // Heavy protocol sub-modals — render nothing.
  InterfaceSetupWizard: inert,
  InterfaceRoleModeModal: inert,
  OpenVPNSetupWizardModal: inert,
  OpenVPNExpertModeModal: inert,
  IPSecSetupWizardModal: inert,
  IPSecExpertModeModal: inert,
}

function mountModal(props = {}) {
  return mount(UnifiedAddInterfaceModal, {
    props: { open: true, ...props },
    global: { stubs },
  })
}

describe('UnifiedAddInterfaceModal', () => {
  let wrapper
  beforeEach(() => {
    wrapper = mountModal()
  })

  it('starts on the protocol step with its description', () => {
    expect(wrapper.vm.currentStep).toBe('protocol')
    expect(wrapper.text()).toContain('Choose the VPN protocol for your new interface')
  })

  it('cannot proceed until a protocol is selected', async () => {
    expect(wrapper.vm.canProceed).toBe(false)
    wrapper.vm.selectProtocol('wireguard')
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.canProceed).toBe(true)
  })

  it('advances to the mode step and shows the protocol name in the description', async () => {
    wrapper.vm.selectProtocol('ipsec')
    wrapper.vm.proceed()
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.currentStep).toBe('mode')
    expect(wrapper.text()).toContain('Configure your IPSec/IKEv2 interface')
  })

  it('gates the mode step on a mode selection and opens the sub-modal on proceed', async () => {
    wrapper.vm.selectProtocol('wireguard')
    wrapper.vm.proceed()
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.canProceed).toBe(false) // no mode yet
    wrapper.vm.selectMode('wizard')
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.canProceed).toBe(true)
    wrapper.vm.proceed()
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.showSubModal).toBe(true)
  })

  it('goBack returns to the protocol step and clears the mode', async () => {
    wrapper.vm.selectProtocol('openvpn')
    wrapper.vm.proceed()
    wrapper.vm.selectMode('expert')
    await wrapper.vm.$nextTick()
    wrapper.vm.goBack()
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.currentStep).toBe('protocol')
    expect(wrapper.vm.selectedMode).toBe(null)
  })

  it('switching protocol mid-flow clears the previously chosen mode', async () => {
    wrapper.vm.selectProtocol('wireguard')
    wrapper.vm.selectMode('wizard')
    await wrapper.vm.$nextTick()
    wrapper.vm.selectProtocol('openvpn')
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.selectedMode).toBe(null)
    expect(wrapper.vm.showSubModal).toBe(false)
  })

  it('normalizes agents of mixed shapes into wireguardAgentIds', () => {
    const w = mountModal({ agents: [{ id: 'a-1' }, { name: 'a-2' }, 'a-3'] })
    expect(w.vm.wireguardAgentIds).toEqual(['a-1', 'a-2', 'a-3'])
  })

  it('merges interface lists across protocols, tagging each with its protocol', () => {
    const w = mountModal({
      wireguardInterfaces: [{ id: 1 }],
      openvpnInterfaces: [{ id: 2 }],
      ipsecInterfaces: [{ id: 3 }, { id: 4 }],
    })
    const merged = w.vm.allInterfaces
    expect(merged).toHaveLength(4)
    expect(merged.filter((i) => i.protocol === 'wireguard')).toHaveLength(1)
    expect(merged.filter((i) => i.protocol === 'openvpn')).toHaveLength(1)
    expect(merged.filter((i) => i.protocol === 'ipsec')).toHaveLength(2)
  })

  it('emits close and resets state when closeModal runs', async () => {
    wrapper.vm.selectProtocol('wireguard')
    wrapper.vm.proceed()
    await wrapper.vm.$nextTick()
    wrapper.vm.closeModal()
    await wrapper.vm.$nextTick()
    expect(wrapper.emitted('close')).toBeTruthy()
    expect(wrapper.vm.currentStep).toBe('protocol')
    expect(wrapper.vm.selectedProtocol).toBe(null)
  })
})
