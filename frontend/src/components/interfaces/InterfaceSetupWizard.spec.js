// @vitest-environment jsdom
/**
 * InterfaceSetupWizard — unit tests
 *
 * The wizard panel sits inside a `:show="open"` TransitionRoot, so mounting
 * with open=false keeps the heavy step UI unrendered and lets us drive the
 * pure wizard logic directly:
 *   - steps: base 4 steps, +2 (providers/policy) for the overlay-provider role
 *   - sortedAgents / selectedAgentAWGCapable (mirrors the role-mode modal)
 *   - selectUseCase / selectMode: role+mode wiring and listen-port reset
 *   - recommendedConfig: the role/mode -> NAT + copy decision table
 *   - canProceed: the per-step gate (use-case required, required fields, etc.)
 *   - nextStep / prevStep / goToStep navigation guards
 *   - railFillStyle progress geometry
 *
 * No app-local API is reached on this path (only the pure validation
 * composable). Shared libs + app children are stubbed via mount-scoped
 * global.stubs.
 */
import { describe, it, expect, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { nextTick } from 'vue'

import InterfaceSetupWizard from './InterfaceSetupWizard.vue'

const stub = (name) => ({ name, template: '<div><slot /></div>' })

const STUBS = {
  NumberInput: stub('NumberInput'),
  SubnetWarning: stub('SubnetWarning'),
  ObfuscationSection: stub('ObfuscationSection'),
  Dialog: stub('Dialog'),
  DialogPanel: stub('DialogPanel'),
  TransitionChild: stub('TransitionChild'),
  TransitionRoot: stub('TransitionRoot'),
  Menu: stub('Menu'),
  MenuButton: stub('MenuButton'),
  MenuItems: stub('MenuItems'),
  MenuItem: stub('MenuItem'),
}

function mountWizard(props = {}) {
  return mount(InterfaceSetupWizard, {
    props: { open: false, agents: [], ...props },
    global: { stubs: STUBS },
  })
}

describe('InterfaceSetupWizard', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('exposes 4 base steps and grows to 6 for the overlay-provider role', async () => {
    const wrapper = mountWizard()
    await flushPromises()
    expect(wrapper.vm.steps.map((s) => s.id)).toEqual(['use-case', 'config', 'network', 'review'])
    wrapper.vm.wizardData.role = 'overlay-provider'
    await nextTick()
    expect(wrapper.vm.steps.map((s) => s.id)).toEqual([
      'use-case', 'config', 'network', 'providers', 'policy', 'review',
    ])
  })

  it('sorts agents case/numeric-insensitively without mutating the prop', async () => {
    const agents = ['agent-10', 'Agent-2', 'alpha']
    const wrapper = mountWizard({ agents })
    await flushPromises()
    expect(wrapper.vm.sortedAgents).toEqual(['Agent-2', 'agent-10', 'alpha'])
    expect(agents).toEqual(['agent-10', 'Agent-2', 'alpha'])
  })

  it('selectedAgentAWGCapable resolves selection, fallback and miss cases', async () => {
    const wrapper = mountWizard({
      agents: ['a1'],
      agentDetails: [{ id: 'a1', awg_capable: true }],
    })
    await flushPromises()
    expect(wrapper.vm.selectedAgentAWGCapable).toBe(false) // no selection
    wrapper.vm.wizardData.agentId = 'a1'
    await nextTick()
    expect(wrapper.vm.selectedAgentAWGCapable).toBe(true)
    wrapper.vm.wizardData.agentId = 'nope'
    await nextTick()
    expect(wrapper.vm.selectedAgentAWGCapable).toBe(false)
  })

  it('selectUseCase applies the use-case role/mode and zeroes the client port', async () => {
    const wrapper = mountWizard()
    await flushPromises()
    wrapper.vm.selectUseCase('exit-node') // role overlay, mode client
    await nextTick()
    expect(wrapper.vm.wizardData.role).toBe('overlay')
    expect(wrapper.vm.wizardData.mode).toBe('client')
    expect(wrapper.vm.wizardData.listenPort).toBe(0)
  })

  it('selectMode toggles listen port between 0 (client) and a suggested port', async () => {
    const wrapper = mountWizard()
    await flushPromises()
    wrapper.vm.selectMode('client')
    await nextTick()
    expect(wrapper.vm.wizardData.listenPort).toBe(0)
    wrapper.vm.selectMode('server')
    await nextTick()
    expect(wrapper.vm.wizardData.listenPort).toBeGreaterThan(0)
  })

  it('recommendedConfig drives NAT status + copy from role/mode', async () => {
    const wrapper = mountWizard()
    await flushPromises()
    const fd = wrapper.vm.wizardData

    fd.role = 'server'; fd.mode = 'server'
    await nextTick()
    expect(wrapper.vm.recommendedConfig.natEnabled).toBe(true)
    expect(wrapper.vm.recommendedConfig.roleName).toBe('Server')

    fd.role = 'routing'; fd.mode = 'hybrid'
    await nextTick()
    expect(wrapper.vm.recommendedConfig.natEnabled).toBe(false)

    fd.role = 'overlay'; fd.mode = 'server'
    await nextTick()
    expect(wrapper.vm.recommendedConfig.natEnabled).toBe(false)

    fd.role = 'overlay'; fd.mode = 'client'
    await nextTick()
    expect(wrapper.vm.recommendedConfig.natEnabled).toBe(true)
  })

  it('canProceed gates step 0 on a chosen use case and step 2 on required fields', async () => {
    const wrapper = mountWizard()
    await flushPromises()
    // Step 0 (currentStep default 0): needs a use case.
    expect(wrapper.vm.canProceed).toBe(false)
    wrapper.vm.wizardData.useCase = 'vpn-server'
    await nextTick()
    expect(wrapper.vm.canProceed).toBe(true)

    // Step 2: required network fields.
    wrapper.vm.currentStep = 2
    wrapper.vm.wizardData.agentId = ''
    await nextTick()
    expect(wrapper.vm.canProceed).toBeFalsy()
    wrapper.vm.wizardData.agentId = 'a1'
    wrapper.vm.wizardData.interfaceName = 'wg0'
    wrapper.vm.wizardData.ipv4Address = '10.8.0.1/24'
    await nextTick()
    expect(wrapper.vm.canProceed).toBe(true)
  })

  it('nextStep/prevStep/goToStep respect the navigation guards', async () => {
    const wrapper = mountWizard()
    await flushPromises()
    // Cannot advance from step 0 without a use case.
    wrapper.vm.nextStep()
    await nextTick()
    expect(wrapper.vm.currentStep).toBe(0)

    wrapper.vm.wizardData.useCase = 'vpn-server'
    await nextTick()
    wrapper.vm.nextStep()
    await nextTick()
    expect(wrapper.vm.currentStep).toBe(1)

    wrapper.vm.prevStep()
    await nextTick()
    expect(wrapper.vm.currentStep).toBe(0)

    // goToStep cannot skip forward past the current step...
    wrapper.vm.goToStep(3)
    await nextTick()
    expect(wrapper.vm.currentStep).toBe(0)
    // ...but step 1 is reachable once a use case exists.
    wrapper.vm.goToStep(1)
    await nextTick()
    expect(wrapper.vm.currentStep).toBe(1)
  })
  it('enables IPv6 NAT for a NAT role when an IPv6 range is set', async () => {
    const wrapper = mountWizard()
    await flushPromises()
    wrapper.vm.wizardData.role = 'server'
    wrapper.vm.wizardData.mode = 'server'
    wrapper.vm.wizardData.ipv4Address = '10.8.0.1/24'
    wrapper.vm.wizardData.ipv6Address = 'fd42:8::1/64'
    await nextTick()
    wrapper.vm.completeWizard()
    const payload = wrapper.emitted('complete')[0][0]
    expect(payload.address).toEqual(['10.8.0.1/24', 'fd42:8::1/64'])
    expect(payload.nat_config).toEqual({ enable_ipv4_nat: true, enable_ipv6_nat: true })
  })

  it('keeps IPv6 NAT off without an IPv6 range and for routing roles', async () => {
    const wrapper = mountWizard()
    await flushPromises()
    wrapper.vm.wizardData.role = 'server'
    wrapper.vm.wizardData.mode = 'server'
    wrapper.vm.wizardData.ipv4Address = '10.8.0.1/24'
    await nextTick()
    wrapper.vm.completeWizard()
    expect(wrapper.emitted('complete')[0][0].nat_config.enable_ipv6_nat).toBe(false)

    wrapper.vm.wizardData.role = 'routing'
    wrapper.vm.wizardData.ipv6Address = 'fd42:8::1/64'
    await nextTick()
    wrapper.vm.completeWizard()
    expect(wrapper.emitted('complete')[1][0].nat_config).toEqual({ enable_ipv4_nat: false, enable_ipv6_nat: false })
  })
})
