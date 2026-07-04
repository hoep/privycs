// @vitest-environment jsdom
/**
 * LinkProviderModal — unit tests
 *
 * Links a routing provider to a chosen interface. Pure logic under test:
 * sortedInterfaces (natural, case-insensitive sort of a defensively-copied
 * list) and handleLink (guards on no-selection, forwards the provider id +
 * strategy to linkRoutingInterfaces, emits 'linked' on success, surfaces the
 * error message on failure without throwing).
 *
 * We mock ONLY the app-local modules: @/config/api (apiRequest used in
 * onMounted) and @/services/overlayRoutingApi (linkRoutingInterfaces). The
 * shared @headlessui/* / @heroicons/* + AppListbox are stubbed via mount-scoped
 * global.stubs.
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('@/config/api', () => ({
  apiRequest: vi.fn(() => Promise.resolve({ interfaces: [] })),
}))

const linkRoutingInterfaces = vi.fn(() => Promise.resolve({}))
vi.mock('@/services/overlayRoutingApi', () => ({
  linkRoutingInterfaces: (...a) => linkRoutingInterfaces(...a),
}))

import LinkProviderModal from './LinkProviderModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const headless = ['Dialog', 'DialogPanel', 'DialogTitle', 'TransitionRoot', 'TransitionChild']
const stubs = { AppListbox: { template: '<div><slot /></div>' } }
for (const h of headless) stubs[h] = { template: '<div><slot /></div>' }

async function mountModal(props = {}) {
  const wrapper = mount(LinkProviderModal, {
    props: { show: true, provider: { id: 99, name: 'prov' }, ...props },
    global: { stubs },
  })
  await flushPromises()
  return wrapper
}

describe('LinkProviderModal', () => {
  afterEach(() => {
    linkRoutingInterfaces.mockReset()
    linkRoutingInterfaces.mockResolvedValue({})
    vi.restoreAllMocks()
  })

  it('sortedInterfaces orders names naturally and case-insensitively', async () => {
    const wrapper = await mountModal()
    wrapper.vm.interfaces = [
      { id: 1, interface_name: 'wg10' },
      { id: 2, interface_name: 'WG2' },
      { id: 3, interface_name: 'wg1' },
    ]
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.sortedInterfaces.map(i => i.interface_name)).toEqual(['wg1', 'WG2', 'wg10'])
  })

  it('sortedInterfaces does not mutate the source list', async () => {
    const wrapper = await mountModal()
    const source = [
      { id: 1, interface_name: 'b' },
      { id: 2, interface_name: 'a' },
    ]
    wrapper.vm.interfaces = source
    await wrapper.vm.$nextTick()
    void wrapper.vm.sortedInterfaces
    expect(source.map(i => i.interface_name)).toEqual(['b', 'a'])
  })

  it('handleLink is a no-op when no interface is selected', async () => {
    const wrapper = await mountModal()
    wrapper.vm.selectedInterface = null
    await wrapper.vm.handleLink()
    expect(linkRoutingInterfaces).not.toHaveBeenCalled()
    expect(wrapper.vm.linking).toBe(false)
  })

  it('handleLink forwards the selected interface id, provider id and strategy', async () => {
    const wrapper = await mountModal()
    wrapper.vm.selectedInterface = { id: 5 }
    wrapper.vm.routingStrategy = 'failover'
    await wrapper.vm.handleLink()
    await flushPromises()
    expect(linkRoutingInterfaces).toHaveBeenCalledWith(5, {
      routing_interface_ids: [99],
      routing_strategy: 'failover',
      current_provider_id: 99,
    })
  })

  it('handleLink emits "linked" and clears the linking flag on success', async () => {
    const wrapper = await mountModal()
    wrapper.vm.selectedInterface = { id: 5 }
    await wrapper.vm.handleLink()
    await flushPromises()
    expect(wrapper.emitted('linked')).toBeTruthy()
    expect(wrapper.vm.linking).toBe(false)
  })

  it('handleLink surfaces the error message and resets linking on failure', async () => {
    linkRoutingInterfaces.mockRejectedValueOnce(new Error('boom'))
    const wrapper = await mountModal()
    wrapper.vm.selectedInterface = { id: 5 }
    await wrapper.vm.handleLink()
    await flushPromises()
    expect(wrapper.vm.error).toBe('boom')
    expect(wrapper.vm.linking).toBe(false)
    expect(wrapper.emitted('linked')).toBeFalsy()
  })

  it('exposes the four routing strategies with matching labels', async () => {
    const wrapper = await mountModal()
    expect(wrapper.vm.strategies.map(s => s.value)).toEqual(
      ['round-robin', 'failover', 'geo-based', 'manual'],
    )
    expect(wrapper.vm.strategyLabels['geo-based']).toBe('Geo-Based')
  })
})
