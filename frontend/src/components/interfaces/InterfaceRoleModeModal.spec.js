// @vitest-environment jsdom
/**
 * InterfaceRoleModeModal — unit tests
 *
 * The modal body is gated behind two `:show="open"` TransitionRoots, so with
 * open=false almost nothing renders — letting us exercise the rich derived
 * logic without driving the dialog UI:
 *   - sortedAgents: case/numeric-insensitive copy-sort that never mutates props
 *   - selectedAgentAWGCapable: agentDetails lookup + optimistic-true fallback
 *   - natEnabled / natConfigDescription: the role+mode NAT decision matrix
 *   - the role/mode watch auto-toggling natConfig + listenPort
 *   - previewFileName / previewObfEnabled / configPreview: live preview render
 *   - handleSubmit early-return guard when no agent is selected
 *
 * App-local mocks: `@/services/overlayApi.js` + `@/config/api` (both reached
 * only via dynamic import in fetchOverlayProviderInterfaces). Shared libs +
 * app children are stubbed via mount-scoped global.stubs.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { nextTick } from 'vue'

vi.mock('@/services/overlayApi.js', () => ({
  getProviderInterfaces: vi.fn().mockResolvedValue({ interfaces: [] }),
}))
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn().mockResolvedValue({ interfaces: [] }),
}))

import InterfaceRoleModeModal from './InterfaceRoleModeModal.vue'

const stub = (name) => ({ name, template: '<div><slot /></div>' })

const STUBS = {
  AppRadioGroup: stub('AppRadioGroup'),
  ThemedSelect: stub('ThemedSelect'),
  NumberInput: stub('NumberInput'),
  ObfuscationSection: stub('ObfuscationSection'),
  Dialog: stub('Dialog'),
  DialogPanel: stub('DialogPanel'),
  DialogTitle: stub('DialogTitle'),
  TransitionChild: stub('TransitionChild'),
  TransitionRoot: stub('TransitionRoot'),
  Menu: stub('Menu'),
  MenuButton: stub('MenuButton'),
  MenuItems: stub('MenuItems'),
  MenuItem: stub('MenuItem'),
  Cog6ToothIcon: stub('Cog6ToothIcon'),
  XCircleIcon: stub('XCircleIcon'),
  AdjustmentsHorizontalIcon: stub('AdjustmentsHorizontalIcon'),
  ChevronDownIcon: stub('ChevronDownIcon'),
  CheckIcon: stub('CheckIcon'),
  ExclamationTriangleIcon: stub('ExclamationTriangleIcon'),
}

function mountModal(props = {}) {
  return mount(InterfaceRoleModeModal, {
    props: { open: false, agents: [], ...props },
    global: { stubs: STUBS },
  })
}

describe('InterfaceRoleModeModal', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('sorts agents case/numeric-insensitively without mutating the prop', async () => {
    const agents = ['agent-10', 'Agent-2', 'alpha']
    const wrapper = mountModal({ agents })
    await flushPromises()
    expect(wrapper.vm.sortedAgents).toEqual(['Agent-2', 'agent-10', 'alpha'])
    // Original prop array order preserved.
    expect(agents).toEqual(['agent-10', 'Agent-2', 'alpha'])
  })

  it('selectedAgentAWGCapable is false with no selection, optimistic-true with no details', async () => {
    const wrapper = mountModal({ agents: ['a1'] })
    await flushPromises()
    expect(wrapper.vm.selectedAgentAWGCapable).toBe(false)
    wrapper.vm.formData.agentId = 'a1'
    await nextTick()
    // No agentDetails passed -> optimistic true.
    expect(wrapper.vm.selectedAgentAWGCapable).toBe(true)
  })

  it('selectedAgentAWGCapable reflects the matched agentDetails flag', async () => {
    const wrapper = mountModal({
      agents: ['a1', 'a2'],
      agentDetails: [
        { id: 'a1', awg_capable: true },
        { id: 'a2', awg_capable: false },
      ],
    })
    await flushPromises()
    wrapper.vm.formData.agentId = 'a2'
    await nextTick()
    expect(wrapper.vm.selectedAgentAWGCapable).toBe(false)
    wrapper.vm.formData.agentId = 'a1'
    await nextTick()
    expect(wrapper.vm.selectedAgentAWGCapable).toBe(true)
    wrapper.vm.formData.agentId = 'unknown'
    await nextTick()
    expect(wrapper.vm.selectedAgentAWGCapable).toBe(false)
  })

  it('natEnabled follows the role+mode decision matrix', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const fd = wrapper.vm.formData

    fd.role = 'server'; fd.mode = 'server'
    await nextTick()
    expect(wrapper.vm.natEnabled).toBe(true)

    fd.role = 'routing'; fd.mode = 'server'
    await nextTick()
    expect(wrapper.vm.natEnabled).toBe(false)

    fd.role = 'overlay'; fd.mode = 'client'
    await nextTick()
    expect(wrapper.vm.natEnabled).toBe(true)

    fd.role = 'overlay'; fd.mode = 'server'
    await nextTick()
    expect(wrapper.vm.natEnabled).toBe(false)
  })

  it('natConfigDescription explains each role/mode combination', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const fd = wrapper.vm.formData

    fd.role = 'server'
    await nextTick()
    expect(wrapper.vm.natConfigDescription).toMatch(/Server role/i)

    fd.role = 'overlay_clients'
    await nextTick()
    expect(wrapper.vm.natConfigDescription).toMatch(/Overlay clients/i)

    fd.role = 'overlay'; fd.mode = 'client'
    await nextTick()
    expect(wrapper.vm.natConfigDescription).toMatch(/exit node/i)
  })

  it('the role/mode watch disables NAT flags and resets the listen port', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const fd = wrapper.vm.formData

    // Switch to routing (no NAT) -> both NAT flags off.
    fd.role = 'routing'
    await nextTick()
    expect(fd.natConfig.enableIPv4NAT).toBe(false)
    expect(fd.natConfig.enableIPv6NAT).toBe(false)

    // Switch mode to client -> listen port zeroed.
    fd.mode = 'client'
    await nextTick()
    expect(fd.listenPort).toBe(0)
  })

  it('previewFileName + previewObfEnabled + configPreview derive from formData', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const fd = wrapper.vm.formData
    fd.interfaceName = 'wg7'
    fd.role = 'server'
    fd.mode = 'server'
    await nextTick()
    expect(wrapper.vm.previewFileName).toBe('wg7.conf')
    expect(wrapper.vm.previewObfEnabled).toBe(false)
    const preview = wrapper.vm.configPreview
    expect(preview).toContain('[Interface]')
    expect(preview).toContain('# Role: server')

    fd.obfuscation = { obfuscation_enabled: true }
    await nextTick()
    expect(wrapper.vm.previewObfEnabled).toBe(true)
  })

  it('handleSubmit is a no-op (no submit emit) when no agent is selected', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.formData.agentId = ''
    wrapper.vm.handleSubmit()
    expect(wrapper.emitted('submit')).toBeFalsy()
  })
})
