// @vitest-environment jsdom
/**
 * TemplateCreationModal — unit tests
 *
 * Two-step wizard (protocol -> mode). Logic under test (script-side):
 *   - currentStepDescription / canProceed computeds react to step + selection
 *   - selectProtocol / selectMode set the refs
 *   - proceed() advances protocol->mode, then on mode emits 'create' with
 *     { protocol, mode } and closes (reset + 'close')
 *   - goBack() returns to protocol and clears the mode
 *   - closeModal() resets all state and emits 'close'
 *
 * Self-contained component — no app-local module to mock. The @headlessui
 * Dialog/Transition pieces and the ProtocolLogo child are pass-through stubs
 * via global.stubs (no SHARED lib vi.mock'd).
 */
import { describe, it, expect } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import TemplateCreationModal from './TemplateCreationModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({}) : [])
  },
})

function mountModal(props = { isOpen: true }) {
  return mount(TemplateCreationModal, {
    props,
    global: {
      stubs: {
        TransitionRoot: passthrough('TransitionRoot'),
        TransitionChild: passthrough('TransitionChild'),
        Dialog: passthrough('Dialog'),
        DialogPanel: passthrough('DialogPanel'),
        DialogTitle: passthrough('DialogTitle'),
        ProtocolLogo: passthrough('ProtocolLogo'),
      },
    },
  })
}

describe('TemplateCreationModal', () => {
  it('starts on the protocol step with a disabled "Next" (canProceed=false)', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.currentStep).toBe('protocol')
    expect(wrapper.vm.canProceed).toBe(false)
    expect(wrapper.vm.currentStepDescription).toBe('Choose the VPN protocol for your template')
  })

  it('selecting a protocol enables canProceed', async () => {
    const wrapper = mountModal()
    wrapper.vm.selectProtocol('wireguard')
    await flushPromises()
    expect(wrapper.vm.selectedProtocol).toBe('wireguard')
    expect(wrapper.vm.canProceed).toBe(true)
  })

  it('proceed() advances from protocol to mode and updates the description', async () => {
    const wrapper = mountModal()
    wrapper.vm.selectProtocol('openvpn')
    await flushPromises()
    wrapper.vm.proceed()
    await flushPromises()
    expect(wrapper.vm.currentStep).toBe('mode')
    expect(wrapper.vm.currentStepDescription).toBe('Configure OpenVPN template settings')
    // Mode step needs a mode before it can proceed again
    expect(wrapper.vm.canProceed).toBe(false)
  })

  it('proceed() on the mode step emits create with protocol+mode then closes', async () => {
    const wrapper = mountModal()
    wrapper.vm.selectProtocol('ipsec')
    await flushPromises()
    wrapper.vm.proceed()
    await flushPromises()
    wrapper.vm.selectMode('extended')
    await flushPromises()
    wrapper.vm.proceed()
    await flushPromises()
    expect(wrapper.emitted('create')[0][0]).toEqual({ protocol: 'ipsec', mode: 'extended' })
    expect(wrapper.emitted('close')).toBeTruthy()
    // closeModal resets state
    expect(wrapper.vm.currentStep).toBe('protocol')
    expect(wrapper.vm.selectedProtocol).toBe(null)
    expect(wrapper.vm.selectedMode).toBe(null)
  })

  it('goBack() returns to protocol step and clears the chosen mode', async () => {
    const wrapper = mountModal()
    wrapper.vm.selectProtocol('wireguard')
    await flushPromises()
    wrapper.vm.proceed()
    await flushPromises()
    wrapper.vm.selectMode('simple')
    await flushPromises()
    wrapper.vm.goBack()
    await flushPromises()
    expect(wrapper.vm.currentStep).toBe('protocol')
    expect(wrapper.vm.selectedMode).toBe(null)
    // protocol selection survives going back
    expect(wrapper.vm.selectedProtocol).toBe('wireguard')
  })

  it('closeModal() resets everything and emits close', async () => {
    const wrapper = mountModal()
    wrapper.vm.selectProtocol('wireguard')
    wrapper.vm.proceed()
    wrapper.vm.selectMode('simple')
    await flushPromises()
    wrapper.vm.closeModal()
    await flushPromises()
    expect(wrapper.vm.currentStep).toBe('protocol')
    expect(wrapper.vm.selectedProtocol).toBe(null)
    expect(wrapper.vm.selectedMode).toBe(null)
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('currentStepDescription falls back to empty string for an unknown step', async () => {
    const wrapper = mountModal()
    wrapper.vm.currentStep = 'unknown'
    await flushPromises()
    expect(wrapper.vm.currentStepDescription).toBe('')
    expect(wrapper.vm.canProceed).toBe(false)
  })
})
