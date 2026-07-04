// @vitest-environment jsdom
/**
 * AddSimpleClientModal — unit tests
 *
 * Simple OpenVPN client-creation modal. Script-side logic under test:
 *   - getClientTypeLabel: maps a known client_type to its label, else fallback
 *   - selectedInterface / selectedInterfaceNetwork / selectedInterfaceHasIPv6:
 *     resolve from the chosen interface
 *   - availableTemplates: all when no interface, else filtered to interface_id
 *   - sortedInterfaces / sortedAvailableTemplates: numeric/locale ordering
 *   - applyTemplate / clearTemplate: copy tunnel_type + interface, then clear
 *   - loadData: filters interfaces to interface_type==='server', unwraps templates
 *   - submitCreate: validates required fields, derives expires_at, emits 'created'
 *
 * '@/services/openvpnApi', '@/services/openvpnClientTemplatesApi',
 * '@/composables/useToast' and '@/config/api.js' are APP-LOCAL → vi.mock'd and
 * reset per-test. @headlessui/@heroicons + PeerAvatar/AppListbox/AppRadioGroup
 * children are pass-through stubs via global.stubs (no SHARED lib vi.mock'd).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const getOpenVPNInterfaces = vi.fn()
const createOpenVPNClient = vi.fn()
const listClientTemplates = vi.fn()
const apiRequest = vi.fn()
const showToast = vi.fn()

vi.mock('@/services/openvpnApi', () => ({
  getOpenVPNInterfaces: (...a) => getOpenVPNInterfaces(...a),
  createOpenVPNClient: (...a) => createOpenVPNClient(...a),
}))
vi.mock('@/services/openvpnClientTemplatesApi', () => ({
  listClientTemplates: (...a) => listClientTemplates(...a),
}))
vi.mock('@/config/api.js', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast: (...a) => showToast(...a) }),
}))

import AddSimpleClientModal from './AddSimpleClientModal.vue'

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
  return mount(AddSimpleClientModal, {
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
        PeerAvatar: passthrough('PeerAvatar'),
        AppListbox: passthrough('AppListbox'),
        AppRadioGroup: passthrough('AppRadioGroup'),
        XMarkIcon: true,
        ChevronDownIcon: true,
      },
    },
  })
}

describe('AddSimpleClientModal', () => {
  beforeEach(() => {
    getOpenVPNInterfaces.mockResolvedValue({ interfaces: [] })
    listClientTemplates.mockResolvedValue({ data: [] })
    createOpenVPNClient.mockResolvedValue({})
    apiRequest.mockResolvedValue([])
  })
  afterEach(() => {
    vi.clearAllMocks()
  })

  it('getClientTypeLabel maps known type and falls back to Standard Client', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.getClientTypeLabel('router')).toBe('Router')
    expect(wrapper.vm.getClientTypeLabel('nope')).toBe('Standard Client')
  })

  it('selectedInterface / network / hasIPv6 resolve from the chosen interface', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.interfaces = [
      { id: 1, interface_name: 'tun1', server_network: '10.8.0.0/24', server_network_ipv6: 'fd00::/64' },
      { id: 2, interface_name: 'tun2', server_network: '10.9.0.0/24' },
    ]
    wrapper.vm.formData.interface_id = 1
    await flushPromises()
    expect(wrapper.vm.selectedInterface.interface_name).toBe('tun1')
    expect(wrapper.vm.selectedInterfaceNetwork).toBe('10.8.0.0/24')
    expect(wrapper.vm.selectedInterfaceHasIPv6).toBe(true)
    wrapper.vm.formData.interface_id = 2
    await flushPromises()
    expect(wrapper.vm.selectedInterfaceHasIPv6).toBe(false)
  })

  it('availableTemplates returns all when no interface, else filters by interface_id', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.templates = [
      { id: 't1', template_name: 'a', interface_id: 1 },
      { id: 't2', template_name: 'b', interface_id: 2 },
    ]
    await flushPromises()
    expect(wrapper.vm.availableTemplates).toHaveLength(2)
    wrapper.vm.formData.interface_id = 2
    await flushPromises()
    expect(wrapper.vm.availableTemplates.map(t => t.id)).toEqual(['t2'])
  })

  it('sortedInterfaces and sortedAvailableTemplates sort numerically by name', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.interfaces = [
      { id: 1, interface_name: 'tun10' },
      { id: 2, interface_name: 'tun2' },
    ]
    wrapper.vm.templates = [
      { id: 't1', template_name: 'zeta' },
      { id: 't2', template_name: 'alpha' },
    ]
    await flushPromises()
    expect(wrapper.vm.sortedInterfaces.map(i => i.interface_name)).toEqual(['tun2', 'tun10'])
    expect(wrapper.vm.sortedAvailableTemplates.map(t => t.template_name)).toEqual(['alpha', 'zeta'])
  })

  it('applyTemplate copies tunnel_type + interface, clearTemplate resets selection', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.applyTemplate({ id: 't9', tunnel_type: 'split', interface_id: 7 })
    expect(wrapper.vm.selectedTemplate.id).toBe('t9')
    expect(wrapper.vm.formData.tunnel_type).toBe('split')
    expect(wrapper.vm.formData.interface_id).toBe(7)
    wrapper.vm.clearTemplate()
    expect(wrapper.vm.selectedTemplate).toBe(null)
  })

  it('loadData keeps only interface_type==="server" and unwraps {data} templates', async () => {
    getOpenVPNInterfaces.mockResolvedValue({
      interfaces: [
        { id: 1, interface_name: 'tun1', interface_type: 'server' },
        { id: 2, interface_name: 'tun2', interface_type: 'client' },
      ],
    })
    listClientTemplates.mockResolvedValue({ data: [{ id: 't1', template_name: 'a' }] })
    const wrapper = mountModal({ open: true })
    await flushPromises()
    expect(wrapper.vm.interfaces.map(i => i.id)).toEqual([1])
    expect(wrapper.vm.templates).toHaveLength(1)
  })

  it('submitCreate blocks and toasts when required fields are missing', async () => {
    const wrapper = mountModal()
    await flushPromises()
    await wrapper.vm.submitCreate()
    expect(showToast).toHaveBeenCalledWith('Please fill in all required fields', 'error')
    expect(createOpenVPNClient).not.toHaveBeenCalled()
  })

  it('submitCreate sends client, derives expires_at, and emits created', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.formData.client_name = 'laptop-1'
    wrapper.vm.formData.interface_id = 4
    wrapper.vm.formData.expires_in_hours = 24
    await flushPromises()
    await wrapper.vm.submitCreate()
    expect(createOpenVPNClient).toHaveBeenCalledTimes(1)
    const [ifaceId, body] = createOpenVPNClient.mock.calls[0]
    expect(ifaceId).toBe(4)
    expect(body.client_name).toBe('laptop-1')
    expect(typeof body.expires_at).toBe('string')
    expect(wrapper.emitted('created')).toBeTruthy()
  })

  it('submitCreate leaves expires_at undefined for permanent (0 hours)', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.formData.client_name = 'perm'
    wrapper.vm.formData.interface_id = 1
    wrapper.vm.formData.expires_in_hours = 0
    await flushPromises()
    await wrapper.vm.submitCreate()
    expect(createOpenVPNClient.mock.calls[0][1].expires_at).toBeUndefined()
  })
})
