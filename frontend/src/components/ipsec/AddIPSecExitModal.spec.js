// @vitest-environment jsdom
/**
 * AddIPSecExitModal — unit tests
 *
 * "Add IPSec overlay exit" modal. onMounted always calls loadData(), so we
 * vi.mock the APP-LOCAL ipsecApi service to resolve deterministic lists and
 * assert the pure logic:
 *   - loadData: keeps only interface_role==='overlay_providers' and
 *     auto-selects the first interface + its matching provider
 *   - selectedInterface: lookup by selectedInterfaceId
 *   - sortedOverlayInterfaces / sortedProviders: case-insensitive A->Z sort
 *   - selectedProviderName: "name (agent_id)" label, '' when none picked
 *   - selectInterface / onSelectInterface: pick interface + provider on same agent
 *   - handleSubmit: forwards the form to createIPSecOverlayExit + emits created
 *
 * Headless UI + NumberInput/AppListbox children are mount-scoped stubs; no
 * SHARED lib is vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const getIPSecOverlayProviders = vi.fn()
const getIPSecInterfaces = vi.fn()
const createIPSecOverlayExit = vi.fn()

vi.mock('@/services/ipsecApi', () => ({
  getIPSecOverlayProviders: (...a) => getIPSecOverlayProviders(...a),
  getIPSecInterfaces: (...a) => getIPSecInterfaces(...a),
  createIPSecOverlayExit: (...a) => createIPSecOverlayExit(...a),
}))

import AddIPSecExitModal from './AddIPSecExitModal.vue'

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
  TransitionRoot: passthrough(),
  TransitionChild: passthrough(),
  NumberInput: inert,
  AppListbox: inert,
}

const PROVIDERS = [
  { id: 'p-A', name: 'Alpha', agent_id: 'agent-A' },
  { id: 'p-B', name: 'Bravo', agent_id: 'agent-B' },
]
const IFACES = [
  { id: 1, interface_name: 'ovl1', agent_id: 'agent-B', interface_role: 'overlay_providers' },
  { id: 2, interface_name: 'reg2', agent_id: 'agent-A', interface_role: 'overlay_clients' },
]

function mountModal(props = {}, { providers = PROVIDERS, ifaces = IFACES } = {}) {
  getIPSecOverlayProviders.mockResolvedValue({ providers })
  getIPSecInterfaces.mockResolvedValue({ interfaces: ifaces })
  createIPSecOverlayExit.mockResolvedValue({ id: 'exit-1' })
  return mount(AddIPSecExitModal, {
    props: { open: true, ...props },
    global: { stubs },
  })
}

describe('AddIPSecExitModal', () => {
  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loadData filters to overlay_providers interfaces only', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.overlayInterfaces.map(i => i.id)).toEqual([1])
  })

  it('auto-selects the first interface and the provider on its agent', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.selectedInterfaceId).toBe(1)
    expect(wrapper.vm.selectedProviderId).toBe('p-B')
  })

  it('selectedInterface resolves from selectedInterfaceId', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.selectedInterface.interface_name).toBe('ovl1')
  })

  it('selectedProviderName renders "name (agent_id)" for the picked provider', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.selectedProviderName).toBe('Bravo (agent-B)')
  })

  it('sortedProviders and sortedOverlayInterfaces sort case-insensitively', async () => {
    const wrapper = mountModal({}, {
      providers: [
        { id: 'p-z', name: 'zeta', agent_id: 'agent-Z' },
        { id: 'p-a', name: 'Alpha', agent_id: 'agent-A' },
      ],
      ifaces: [
        { id: 10, interface_name: 'Ovl10', agent_id: 'agent-Z', interface_role: 'overlay_providers' },
        { id: 11, interface_name: 'ovl2', agent_id: 'agent-A', interface_role: 'overlay_providers' },
      ],
    })
    await flushPromises()
    expect(wrapper.vm.sortedProviders.map(p => p.name)).toEqual(['Alpha', 'zeta'])
    expect(wrapper.vm.sortedOverlayInterfaces.map(i => i.interface_name)).toEqual(['ovl2', 'Ovl10'])
  })

  it('onSelectInterface picks the matching provider for that agent', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.onSelectInterface(1)
    expect(wrapper.vm.selectedInterfaceId).toBe(1)
    expect(wrapper.vm.selectedProviderId).toBe('p-B')
  })

  it('handleSubmit forwards the form to createIPSecOverlayExit and emits created', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.form.exit_name = 'munich'
    wrapper.vm.form.server_hostname = 'ipsec.example.com'
    await wrapper.vm.$nextTick()
    await wrapper.vm.handleSubmit()
    expect(createIPSecOverlayExit).toHaveBeenCalledTimes(1)
    const payload = createIPSecOverlayExit.mock.calls[0][0]
    expect(payload.exit_name).toBe('munich')
    expect(payload.server_hostname).toBe('ipsec.example.com')
    expect(payload.agent_id).toBe('agent-B')
    expect(wrapper.emitted('created')).toBeTruthy()
  })

  it('handleSubmit is a no-op when no provider is selected', async () => {
    const wrapper = mountModal({}, { providers: [], ifaces: [] })
    await flushPromises()
    await wrapper.vm.handleSubmit()
    expect(createIPSecOverlayExit).not.toHaveBeenCalled()
  })
})
