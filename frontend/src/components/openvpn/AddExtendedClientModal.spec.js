// @vitest-environment jsdom
/**
 * AddExtendedClientModal — unit tests
 *
 * Extended OpenVPN client-creation modal. Script-side logic under test:
 *   - selectedDurationLabel: permanent vs known option vs raw-hours fallback
 *   - selectedInterfaceName / selectedUserLabel: resolve from collections
 *   - availableTemplates: all when no interface, else templates with no
 *     interface_id OR matching the selected interface (String compare)
 *   - sortedInterfaces / sortedUsers / sortedTemplates: numeric/locale ordering
 *   - isOverlayClientInterface / selectedInterfaceNetwork / hasIPv6
 *   - isFormValid: interface + name>=3 chars + static_ip required
 *   - applyTemplate / clearTemplate / selectInterface
 *   - loadData: filters interface_type==='server', unwraps templates
 *   - saveClient: builds payload, splits CSV route fields, emits 'created'
 *
 * '@/services/openvpnApi', '@/services/openvpnClientTemplatesApi' and
 * '@/config/api' are APP-LOCAL → vi.mock'd and reset per-test. getAllPeerTypes
 * (a pure util) is exercised for real. @headlessui/@heroicons + the peers/ui
 * child components are pass-through stubs via global.stubs (no SHARED lib
 * vi.mock'd).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const getOpenVPNInterfaces = vi.fn()
const createOpenVPNClient = vi.fn()
const listClientTemplates = vi.fn()
const apiRequest = vi.fn()

vi.mock('@/services/openvpnApi', () => ({
  getOpenVPNInterfaces: (...a) => getOpenVPNInterfaces(...a),
  createOpenVPNClient: (...a) => createOpenVPNClient(...a),
}))
vi.mock('@/services/openvpnClientTemplatesApi', () => ({
  listClientTemplates: (...a) => listClientTemplates(...a),
}))
vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))

const { routingApi, showToast } = vi.hoisted(() => ({
  routingApi: { replacePeerBypassNetworks: vi.fn(), replacePeerExcludedNetworks: vi.fn() },
  showToast: vi.fn(),
}))
vi.mock('@/services/overlayClientRoutingApi', () => routingApi)
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast }) }))

import AddExtendedClientModal from './AddExtendedClientModal.vue'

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
  return mount(AddExtendedClientModal, {
    props: { open: false, users: [], ...props },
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
        BypassNetworkSelector: passthrough('BypassNetworkSelector'),
        ExcludedNetworkSelector: passthrough('ExcludedNetworkSelector'),
        NetworkSelector: passthrough('NetworkSelector'),
        AllowedIpsGeneratorModal: passthrough('AllowedIpsGeneratorModal'),
        AppTooltip: passthrough('AppTooltip'),
        AppSwitch: passthrough('AppSwitch'),
        ChevronDownIcon: true,
        ExclamationCircleIcon: true,
        XMarkIcon: true,
        CalculatorIcon: true,
      },
    },
  })
}

describe('AddExtendedClientModal', () => {
  beforeEach(() => {
    getOpenVPNInterfaces.mockResolvedValue({ interfaces: [] })
    listClientTemplates.mockResolvedValue({ data: [] })
    createOpenVPNClient.mockResolvedValue({})
    apiRequest.mockResolvedValue([])
  })
  afterEach(() => {
    vi.clearAllMocks()
  })

  it('selectedDurationLabel covers permanent, known option and raw fallback', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.selectedDurationLabel).toBe('Permanent (no expiry)')
    wrapper.vm.formData.expires_in_hours = 24
    await flushPromises()
    expect(wrapper.vm.selectedDurationLabel).toBe('24 hours')
    wrapper.vm.formData.expires_in_hours = 999
    await flushPromises()
    expect(wrapper.vm.selectedDurationLabel).toBe('999 hours')
  })

  it('selectedInterfaceName and selectedUserLabel resolve from the collections', async () => {
    const wrapper = mountModal({ users: [{ id: 'u1', display_name: 'Alice', email: 'a@x' }] })
    await flushPromises()
    wrapper.vm.interfaces = [{ id: 3, interface_name: 'tun3' }]
    wrapper.vm.formData.interface_id = '3'
    wrapper.vm.formData.user_id = 'u1'
    await flushPromises()
    expect(wrapper.vm.selectedInterfaceName).toBe('tun3')
    expect(wrapper.vm.selectedUserLabel).toBe('Alice')
  })

  it('availableTemplates returns all, then filters by null-or-matching interface_id', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.templates = [
      { id: 1, template_name: 'a', interface_id: 2 },
      { id: 2, template_name: 'b' },
      { id: 3, template_name: 'c', interface_id: 9 },
    ]
    await flushPromises()
    expect(wrapper.vm.availableTemplates).toHaveLength(3)
    wrapper.vm.formData.interface_id = '2'
    await flushPromises()
    expect(wrapper.vm.availableTemplates.map(t => t.id).sort()).toEqual([1, 2])
  })

  it('sortedInterfaces and sortedUsers sort numerically / by display name', async () => {
    const wrapper = mountModal({
      users: [
        { id: 'u1', display_name: 'Zara', email: 'z@x' },
        { id: 'u2', display_name: 'Amy', email: 'a@x' },
      ],
    })
    await flushPromises()
    wrapper.vm.interfaces = [
      { id: 1, interface_name: 'tun10' },
      { id: 2, interface_name: 'tun2' },
    ]
    await flushPromises()
    expect(wrapper.vm.sortedInterfaces.map(i => i.interface_name)).toEqual(['tun2', 'tun10'])
    expect(wrapper.vm.sortedUsers.map(u => u.display_name)).toEqual(['Amy', 'Zara'])
  })

  it('isOverlayClientInterface / network / hasIPv6 derive from selected interface', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.interfaces = [
      { id: 4, interface_name: 'tun4', interface_role: 'overlay_clients', server_network: '10.8.0.0/24', server_network_ipv6: 'fd00::/64' },
    ]
    wrapper.vm.formData.interface_id = '4'
    await flushPromises()
    expect(wrapper.vm.isOverlayClientInterface).toBe(true)
    expect(wrapper.vm.selectedInterfaceNetwork).toBe('10.8.0.0/24')
    expect(wrapper.vm.selectedInterfaceHasIPv6).toBe(true)
  })

  it('isFormValid needs interface, a name of >= 3 chars, and a static_ip', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBe(false)
    wrapper.vm.formData.interface_id = '1'
    wrapper.vm.formData.client_name = 'ab'
    wrapper.vm.formData.static_ip = '10.8.0.2'
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBe(false) // name too short
    wrapper.vm.formData.client_name = 'abc'
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBe(true)
  })

  it('applyTemplate copies fields, selectInterface stringifies id, clearTemplate resets', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.applyTemplate({
      id: 9,
      template_name: 't',
      client_type: 'server',
      interface_id: 6,
      push_routes: ['10.0.0.0/8'],
      iroute: ['192.168.0.0/16'],
      bypass_networks: ['172.16.0.0/12'],
    })
    expect(wrapper.vm.selectedTemplate.id).toBe(9)
    expect(wrapper.vm.formData.client_type).toBe('server')
    expect(wrapper.vm.formData.interface_id).toBe('6')
    expect(wrapper.vm.formData.server_networks).toBe('10.0.0.0/8')
    expect(wrapper.vm.formData.peer_networks).toBe('192.168.0.0/16')
    wrapper.vm.selectInterface({ id: 11 })
    expect(wrapper.vm.formData.interface_id).toBe('11')
    wrapper.vm.clearTemplate()
    expect(wrapper.vm.selectedTemplate).toBe(null)
  })

  it('loadData keeps server interfaces only and unwraps {data} templates', async () => {
    getOpenVPNInterfaces.mockResolvedValue({
      interfaces: [
        { id: 1, interface_name: 'tun1', interface_type: 'server' },
        { id: 2, interface_name: 'tun2', interface_type: 'client' },
      ],
    })
    listClientTemplates.mockResolvedValue({ data: [{ id: 1, template_name: 'x' }] })
    const wrapper = mountModal({ open: true })
    await flushPromises()
    expect(wrapper.vm.interfaces.map(i => i.id)).toEqual([1])
    expect(wrapper.vm.templates).toHaveLength(1)
  })

  it('saveClient builds payload, splits CSV routes, and emits created', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.formData.interface_id = '7'
    wrapper.vm.formData.client_name = 'branch'
    wrapper.vm.formData.static_ip = '10.8.0.5'
    wrapper.vm.formData.server_networks = '10.0.0.0/8, 10.1.0.0/16\nroute 10.2.0.0 255.255.0.0'
    wrapper.vm.formData.peer_networks = '192.168.5.0/24'
    await flushPromises()
    await wrapper.vm.saveClient()
    expect(createOpenVPNClient).toHaveBeenCalledTimes(1)
    const [ifaceId, payload] = createOpenVPNClient.mock.calls[0]
    expect(ifaceId).toBe('7')
    expect(payload.push_routes).toEqual(['10.0.0.0/8', '10.1.0.0/16', 'route 10.2.0.0 255.255.0.0'])
    expect(payload.iroutes).toEqual(['192.168.5.0/24'])
    expect(wrapper.emitted('created')).toBeTruthy()
  })

  it('stores bypass and excluded networks for the new client and reports a failure', async () => {
    createOpenVPNClient.mockResolvedValue({ id: 44 })
    routingApi.replacePeerBypassNetworks.mockResolvedValue({ success: true })
    routingApi.replacePeerExcludedNetworks.mockRejectedValue(new Error('site offline'))
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.interfaces = [{ id: 4, interface_name: 'tun4', interface_role: 'overlay_clients', server_network: '10.8.0.0/24' }]
    Object.assign(wrapper.vm.formData, {
      interface_id: '4', client_name: 'branch', static_ip: '10.8.0.5',
      bypass_networks: '10.0.0.0/8', excluded_networks: '192.168.0.0/16',
    })
    await flushPromises()
    await wrapper.vm.saveClient()
    expect(routingApi.replacePeerBypassNetworks).toHaveBeenCalledWith(44, 'openvpn', ['10.0.0.0/8'])
    expect(routingApi.replacePeerExcludedNetworks).toHaveBeenCalledWith(44, 'openvpn', ['192.168.0.0/16'])
    expect(showToast).toHaveBeenCalledWith(expect.stringContaining('site offline'), 'error', 15000)
    expect(wrapper.emitted('created')).toBeTruthy()
  })

  it('saveClient short-circuits when the form is invalid', async () => {
    const wrapper = mountModal()
    await flushPromises()
    await wrapper.vm.saveClient()
    expect(createOpenVPNClient).not.toHaveBeenCalled()
  })
})
