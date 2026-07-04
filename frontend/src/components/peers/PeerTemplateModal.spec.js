// @vitest-environment jsdom
/**
 * PeerTemplateModal — unit tests
 *
 * Create/Edit modal for reusable WireGuard peer templates. Logic under test
 * (all in <script setup>), asserted through the rendered DOM and emitted events:
 *   - watch(isOpen)        loads interfaces on open; resetForm vs loadTemplateData
 *   - sortedInterfaces     A->Z case-insensitive dropdown ordering
 *   - keepaliveDescription disabled / mobile-recommended / custom branches
 *   - isFormValid          name + interface required; split tunnel needs a network
 *   - handleSubmit         create vs update dispatch + array-ifies network strings,
 *                          strips overlay-only fields for non-overlay interfaces
 *   - closeModal           emits close (and resets) when not submitting
 *
 * APP-LOCAL services are vi.mock'd and reset per-test:
 *   - @/services/interfacesApi  (getInterfaces wrapper -> ../../services/interfacesApi)
 *   - @/services/peerTemplatesApi (create/update)
 *   - @/composables/useToast (warning/error/success spies)
 * Heavy child components and shared headlessui primitives are stubbed
 * mount-scoped — never vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const getInterfaces = vi.fn()
const createPeerTemplate = vi.fn()
const updatePeerTemplate = vi.fn()
const toast = { warning: vi.fn(), error: vi.fn(), success: vi.fn() }

vi.mock('../../services/interfacesApi', () => ({
  getInterfaces: (...a) => getInterfaces(...a),
}))
vi.mock('../../services/peerTemplatesApi', () => ({
  createPeerTemplate: (...a) => createPeerTemplate(...a),
  updatePeerTemplate: (...a) => updatePeerTemplate(...a),
}))
vi.mock('../../composables/useToast', () => ({
  useToast: () => toast,
}))

import PeerTemplateModal from './PeerTemplateModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passThroughStub = (name) => ({
  name,
  render() {
    const slot = this.$slots.default
    return h('div', slot ? slot({ active: false, open: true }) : [])
  },
})

const stubNames = [
  'TransitionRoot', 'TransitionChild', 'Dialog', 'DialogPanel', 'DialogTitle',
  'Menu', 'MenuButton', 'MenuItems', 'MenuItem',
  'AppRadioGroup', 'AppSlider', 'NumberInput', 'ThemedSelect', 'AppTooltip',
  'NetworkSelector', 'BypassNetworkSelector', 'ExcludedNetworkSelector',
]
const stubs = Object.fromEntries(stubNames.map((n) => [n, passThroughStub(n)]))

const ROUTING_IFACE = { id: 1, interface_name: 'wg-route', interface_role: 'routing' }
const OVERLAY_IFACE = { id: 2, interface_name: 'wg-exit', interface_role: 'overlay_clients' }
const SERVER_IFACE = { id: 3, interface_name: 'wg-srv', interface_role: 'server' }

function mountModal(props = {}) {
  return mount(PeerTemplateModal, {
    props: { isOpen: true, template: null, ...props },
    global: { stubs },
  })
}

beforeEach(() => {
  getInterfaces.mockReset()
  createPeerTemplate.mockReset()
  updatePeerTemplate.mockReset()
  toast.warning.mockReset()
  toast.error.mockReset()
  toast.success.mockReset()
  getInterfaces.mockResolvedValue([ROUTING_IFACE, SERVER_IFACE, OVERLAY_IFACE])
  createPeerTemplate.mockResolvedValue({ id: 99 })
  updatePeerTemplate.mockResolvedValue({})
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('PeerTemplateModal', () => {
  it('loads interfaces when opened and lists them sorted A->Z', async () => {
    getInterfaces.mockResolvedValueOnce([
      { id: 1, interface_name: 'zebra', interface_role: 'server' },
      { id: 2, interface_name: 'alpha', interface_role: 'server' },
    ])
    const wrapper = mountModal()
    await flushPromises()
    expect(getInterfaces).toHaveBeenCalled()
    const items = wrapper.findAll('button').map((b) => b.text())
    const alphaIdx = items.findIndex((t) => t.includes('alpha'))
    const zebraIdx = items.findIndex((t) => t.includes('zebra'))
    expect(alphaIdx).toBeGreaterThanOrEqual(0)
    expect(alphaIdx).toBeLessThan(zebraIdx)
  })

  it('warns via toast when no interfaces are available', async () => {
    getInterfaces.mockResolvedValueOnce([])
    mountModal()
    await flushPromises()
    expect(toast.warning).toHaveBeenCalled()
  })

  it('shows the create title for a new template', async () => {
    const wrapper = mountModal({ template: null })
    await flushPromises()
    expect(wrapper.text()).toContain('Create Peer Template')
  })

  it('shows the edit title and prefills name from an existing template', async () => {
    const wrapper = mountModal({
      template: { id: 5, template_name: 'Mobile', interface_id: 1, tunnel_type: 'full' },
    })
    await flushPromises()
    expect(wrapper.text()).toContain('Edit Peer Template')
    expect(wrapper.find('#template-name').element.value).toBe('Mobile')
  })

  it('disables submit until name and interface are present', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const submit = wrapper.find('button[type="submit"]')
    expect(submit.attributes('disabled')).toBeDefined()

    await wrapper.find('#template-name').setValue('My Template')
    // Pick the routing interface via its menu button.
    const ifaceBtn = wrapper.findAll('button').find((b) => b.text().includes('wg-route'))
    await ifaceBtn.trigger('click')
    await flushPromises()
    expect(wrapper.find('button[type="submit"]').attributes('disabled')).toBeUndefined()
  })

  it('renders the keepalive description for the disabled (0) default', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.text()).toContain('Disabled (no keepalive packets)')
  })

  it('submits a create call with comma strings array-ified and overlay fields stripped', async () => {
    const wrapper = mountModal()
    await flushPromises()
    await wrapper.find('#template-name').setValue('Srv Template')
    const ifaceBtn = wrapper.findAll('button').find((b) => b.text().includes('wg-srv'))
    await ifaceBtn.trigger('click')
    await flushPromises()
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(createPeerTemplate).toHaveBeenCalledTimes(1)
    const payload = createPeerTemplate.mock.calls[0][0]
    expect(payload.template_name).toBe('Srv Template')
    expect(Array.isArray(payload.server_networks)).toBe(true)
    // server interface is not overlay -> overlay-only fields removed.
    expect(payload.bypass_networks).toBeUndefined()
    expect(payload.routing_policy).toBeUndefined()
    expect(toast.success).toHaveBeenCalled()
    expect(wrapper.emitted('saved')).toBeTruthy()
  })

  it('dispatches update (not create) when editing an existing template', async () => {
    const wrapper = mountModal({
      template: {
        id: 12, template_name: 'Edit Me', interface_id: 3, tunnel_type: 'full',
      },
    })
    await flushPromises()
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()
    expect(updatePeerTemplate).toHaveBeenCalledWith(12, expect.any(Object))
    expect(createPeerTemplate).not.toHaveBeenCalled()
  })
})
