// @vitest-environment jsdom
/**
 * AddSimpleClientTemplateModal — unit tests
 *
 * Simple OpenVPN client-template creation modal. Script-side logic under test:
 *   - selectedInterfaceName: resolves the chosen interface's name (or '')
 *   - sortedInterfaces: numeric/locale sort by interface_name
 *   - keepaliveDescription: disabled vs "Ping every Ns…" branch
 *   - isFormValid: requires a trimmed name AND an interface_id
 *   - loadInterfaces: unwraps array / {data} / {interfaces} shapes and filters
 *     out overlay_providers interfaces; toasts on failure
 *   - saveTemplate: parses comma lists, derives redirect_gateway from tunnel_type,
 *     only ships push_routes for split tunnel, emits 'created' on success
 *
 * '@/services/openvpnApi', '@/services/openvpnClientTemplatesApi' and
 * '@/composables/useToast' are APP-LOCAL → vi.mock'd and reset per-test.
 * @headlessui + @heroicons + NumberInput children are pass-through stubs via
 * global.stubs (no SHARED lib is vi.mock'd).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const getOpenVPNInterfaces = vi.fn()
const createClientTemplate = vi.fn()
const toastSuccess = vi.fn()
const toastError = vi.fn()

vi.mock('@/services/openvpnApi', () => ({
  getOpenVPNInterfaces: (...a) => getOpenVPNInterfaces(...a),
}))
vi.mock('@/services/openvpnClientTemplatesApi', () => ({
  createClientTemplate: (...a) => createClientTemplate(...a),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ success: (...a) => toastSuccess(...a), error: (...a) => toastError(...a) }),
}))

import AddSimpleClientTemplateModal from './AddSimpleClientTemplateModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passthrough = (name) => ({
  name,
  props: ['modelValue'],
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ active: false }) : [])
  },
})

function mountModal(props = {}) {
  return mount(AddSimpleClientTemplateModal, {
    props: { open: false, ...props },
    global: {
      stubs: {
        Dialog: passthrough('Dialog'),
        DialogPanel: passthrough('DialogPanel'),
        DialogTitle: passthrough('DialogTitle'),
        TransitionChild: passthrough('TransitionChild'),
        TransitionRoot: passthrough('TransitionRoot'),
        Menu: passthrough('Menu'),
        MenuButton: passthrough('MenuButton'),
        MenuItem: passthrough('MenuItem'),
        MenuItems: passthrough('MenuItems'),
        NumberInput: passthrough('NumberInput'),
        XMarkIcon: true,
        ChevronDownIcon: true,
        ExclamationCircleIcon: true,
        CheckIcon: true,
      },
    },
  })
}

describe('AddSimpleClientTemplateModal', () => {
  beforeEach(() => {
    getOpenVPNInterfaces.mockResolvedValue({ interfaces: [] })
    createClientTemplate.mockResolvedValue({ success: true })
  })
  afterEach(() => {
    vi.clearAllMocks()
  })

  it('selectedInterfaceName resolves the chosen interface name and "" when none', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.interfaces = [{ id: 5, interface_name: 'tun5' }, { id: 6, interface_name: 'tun6' }]
    expect(wrapper.vm.selectedInterfaceName).toBe('')
    wrapper.vm.formData.interface_id = 6
    await flushPromises()
    expect(wrapper.vm.selectedInterfaceName).toBe('tun6')
  })

  it('sortedInterfaces orders by interface_name numerically', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.interfaces = [
      { id: 1, interface_name: 'tun10' },
      { id: 2, interface_name: 'tun2' },
      { id: 3, interface_name: 'tun1' },
    ]
    await flushPromises()
    expect(wrapper.vm.sortedInterfaces.map(i => i.interface_name)).toEqual(['tun1', 'tun2', 'tun10'])
  })

  it('keepaliveDescription reports disabled when both values are 0', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.formData.keepalive_ping = 0
    wrapper.vm.formData.keepalive_timeout = 0
    await flushPromises()
    expect(wrapper.vm.keepaliveDescription).toBe('Keepalive disabled')
  })

  it('keepaliveDescription describes ping/timeout otherwise', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.formData.keepalive_ping = 15
    wrapper.vm.formData.keepalive_timeout = 90
    await flushPromises()
    expect(wrapper.vm.keepaliveDescription).toBe('Ping every 15s, timeout after 90s of inactivity')
  })

  it('isFormValid requires a non-blank name and an interface_id', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBeFalsy()
    wrapper.vm.formData.template_name = '   '
    wrapper.vm.formData.interface_id = 3
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBeFalsy()
    wrapper.vm.formData.template_name = 'remote'
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBeTruthy()
  })

  it('loadInterfaces filters out overlay_providers from a {data} payload', async () => {
    getOpenVPNInterfaces.mockResolvedValue({
      data: [
        { id: 1, interface_name: 'tun1', interface_role: 'server' },
        { id: 2, interface_name: 'tun2', interface_role: 'overlay_providers' },
      ],
    })
    const wrapper = mountModal({ open: true })
    await flushPromises()
    expect(wrapper.vm.interfaces.map(i => i.id)).toEqual([1])
  })

  it('loadInterfaces toasts an error when the API throws', async () => {
    getOpenVPNInterfaces.mockRejectedValue(new Error('boom'))
    const wrapper = mountModal({ open: true })
    await flushPromises()
    expect(toastError).toHaveBeenCalledWith('Failed to load OpenVPN interfaces')
    expect(wrapper.vm.interfaces).toEqual([])
  })

  it('saveTemplate ships split push_routes + redirect_gateway=false and emits created', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.formData.template_name = 'split-tmpl'
    wrapper.vm.formData.interface_id = 9
    wrapper.vm.formData.tunnel_type = 'split'
    wrapper.vm.formData.push_routes = '10.0.0.0/8, 192.168.0.0/16'
    wrapper.vm.formData.push_dns = '1.1.1.1'
    await flushPromises()
    await wrapper.vm.saveTemplate()
    const payload = createClientTemplate.mock.calls[0][0]
    expect(payload.redirect_gateway).toBe(false)
    expect(payload.push_routes).toEqual(['10.0.0.0/8', '192.168.0.0/16'])
    expect(payload.push_dns).toEqual(['1.1.1.1'])
    expect(wrapper.emitted('created')).toBeTruthy()
    expect(toastSuccess).toHaveBeenCalled()
  })

  it('saveTemplate full tunnel sets redirect_gateway=true and empty push_routes', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.formData.template_name = 'full-tmpl'
    wrapper.vm.formData.interface_id = 1
    wrapper.vm.formData.tunnel_type = 'full'
    wrapper.vm.formData.push_routes = '10.0.0.0/8'
    await flushPromises()
    await wrapper.vm.saveTemplate()
    const payload = createClientTemplate.mock.calls[0][0]
    expect(payload.redirect_gateway).toBe(true)
    expect(payload.push_routes).toEqual([])
  })
})
