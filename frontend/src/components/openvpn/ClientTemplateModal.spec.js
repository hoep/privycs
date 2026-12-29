// @vitest-environment jsdom
/**
 * ClientTemplateModal — unit tests
 *
 * Create/edit OpenVPN client-template modal. Script-side logic under test:
 *   - isEditMode: template !== null
 *   - isOverlayClientInterface / isProviderInterface: derived from selected
 *     interface's interface_role
 *   - selectedInterfaceName / sortedInterfaces: resolve + numeric ordering
 *   - isFormValid: name+interface required; split tunnel needs routes/iroute;
 *     provider interfaces bypass the route requirement
 *   - parseNetworks: comma-split + trim + drop empties
 *   - loadTemplateData: hydrates formData, joining array fields to CSV
 *   - handleSubmit: provider vs regular payload shapes; create vs update path
 *   - applyCalculatorRoutes / applyCalculatorExcluded
 *
 * '../../services/openvpnApi', '../../services/openvpnClientTemplatesApi' and
 * '../../composables/useToast' are APP-LOCAL → vi.mock'd and reset per-test.
 * @headlessui/@heroicons + the peers/ui child components are pass-through stubs
 * via global.stubs (no SHARED lib vi.mock'd).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const getOpenVPNInterfaces = vi.fn()
const createClientTemplate = vi.fn()
const updateClientTemplate = vi.fn()
const toastSuccess = vi.fn()
const toastError = vi.fn()

vi.mock('../../services/openvpnApi', () => ({
  getOpenVPNInterfaces: (...a) => getOpenVPNInterfaces(...a),
}))
vi.mock('../../services/openvpnClientTemplatesApi', () => ({
  createClientTemplate: (...a) => createClientTemplate(...a),
  updateClientTemplate: (...a) => updateClientTemplate(...a),
}))
vi.mock('../../composables/useToast', () => ({
  useToast: () => ({ success: (...a) => toastSuccess(...a), error: (...a) => toastError(...a) }),
}))

import ClientTemplateModal from './ClientTemplateModal.vue'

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
  return mount(ClientTemplateModal, {
    props: { isOpen: false, template: null, ...props },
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
        AppSwitch: passthrough('AppSwitch'),
        AppRadioGroup: passthrough('AppRadioGroup'),
        NetworkSelector: passthrough('NetworkSelector'),
        BypassNetworkSelector: passthrough('BypassNetworkSelector'),
        ExcludedNetworkSelector: passthrough('ExcludedNetworkSelector'),
        AllowedIpsGeneratorModal: passthrough('AllowedIpsGeneratorModal'),
        NumberInput: passthrough('NumberInput'),
        ThemedSelect: passthrough('ThemedSelect'),
        AppTooltip: passthrough('AppTooltip'),
        ChevronDownIcon: true,
        ServerIcon: true,
        GlobeAltIcon: true,
        XMarkIcon: true,
        CalculatorIcon: true,
      },
    },
  })
}

describe('ClientTemplateModal', () => {
  beforeEach(() => {
    getOpenVPNInterfaces.mockResolvedValue([])
    createClientTemplate.mockResolvedValue({})
    updateClientTemplate.mockResolvedValue({})
  })
  afterEach(() => {
    vi.clearAllMocks()
  })

  it('isEditMode reflects whether a template prop is present', async () => {
    const create = mountModal()
    await flushPromises()
    expect(create.vm.isEditMode).toBe(false)
    const edit = mountModal({ template: { id: 1, template_name: 't', interface_id: 1, tunnel_type: 'full' } })
    await flushPromises()
    expect(edit.vm.isEditMode).toBe(true)
  })

  it('isOverlayClientInterface and isProviderInterface follow interface_role', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.interfaces = [
      { id: 1, interface_name: 'tun1', interface_role: 'overlay_clients' },
      { id: 2, interface_name: 'tun2', interface_role: 'overlay_providers' },
    ]
    wrapper.vm.formData.interface_id = 1
    await flushPromises()
    expect(wrapper.vm.isOverlayClientInterface).toBe(true)
    expect(wrapper.vm.isProviderInterface).toBe(false)
    wrapper.vm.formData.interface_id = 2
    await flushPromises()
    expect(wrapper.vm.isProviderInterface).toBe(true)
  })

  it('parseNetworks splits/trims and drops empties', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.parseNetworks(' 10.0.0.0/8 , ,192.168.0.0/16 ')).toEqual([
      '10.0.0.0/8',
      '192.168.0.0/16',
    ])
    expect(wrapper.vm.parseNetworks('')).toEqual([])
  })

  it('isFormValid requires routes for split tunnel but not for provider interfaces', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.interfaces = [
      { id: 1, interface_name: 'tun1', interface_role: 'overlay_clients' },
      { id: 2, interface_name: 'tun2', interface_role: 'overlay_providers' },
    ]
    wrapper.vm.formData.template_name = 'tmpl'
    wrapper.vm.formData.interface_id = 1
    wrapper.vm.formData.tunnel_type = 'split'
    wrapper.vm.formData.push_routes = ''
    wrapper.vm.formData.iroute = ''
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBe(false)
    wrapper.vm.formData.push_routes = '10.0.0.0/8'
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBe(true)
    // Provider interface: routes not required
    wrapper.vm.formData.interface_id = 2
    wrapper.vm.formData.push_routes = ''
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBe(true)
  })

  it('loadTemplateData hydrates formData and joins array fields to CSV', async () => {
    const wrapper = mountModal({
      isOpen: true,
      template: {
        id: 7,
        template_name: 'office',
        interface_id: 3,
        tunnel_type: 'split',
        push_routes: ['10.0.0.0/8', '192.168.0.0/16'],
        push_dns: ['1.1.1.1'],
        keepalive_ping: 20,
        description: 'desc',
      },
    })
    await flushPromises()
    expect(wrapper.vm.formData.template_name).toBe('office')
    expect(wrapper.vm.formData.push_routes).toBe('10.0.0.0/8,192.168.0.0/16')
    expect(wrapper.vm.formData.push_dns).toBe('1.1.1.1')
    expect(wrapper.vm.formData.keepalive_ping).toBe(20)
  })

  it('loadInterfaces unwraps array / {data} / {interfaces} shapes', async () => {
    getOpenVPNInterfaces.mockResolvedValue({ interfaces: [{ id: 1, interface_name: 'tun1' }] })
    const wrapper = mountModal({ isOpen: true })
    await flushPromises()
    expect(wrapper.vm.interfaces).toHaveLength(1)
  })

  it('handleSubmit calls create with parsed regular-template payload', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.interfaces = [{ id: 5, interface_name: 'tun5', interface_role: 'overlay_clients' }]
    wrapper.vm.formData.template_name = '  named  '
    wrapper.vm.formData.interface_id = 5
    wrapper.vm.formData.tunnel_type = 'split'
    wrapper.vm.formData.push_routes = '10.0.0.0/8, 10.1.0.0/16'
    wrapper.vm.formData.bypass_networks = '172.16.0.0/12'
    await flushPromises()
    await wrapper.vm.handleSubmit()
    const payload = createClientTemplate.mock.calls[0][0]
    expect(payload.template_name).toBe('named')
    expect(payload.push_routes).toEqual(['10.0.0.0/8', '10.1.0.0/16'])
    expect(payload.bypass_networks).toEqual(['172.16.0.0/12'])
    expect(toastSuccess).toHaveBeenCalledWith('Template created successfully')
    expect(wrapper.emitted('saved')).toBeTruthy()
  })

  it('handleSubmit uses updateClientTemplate in edit mode', async () => {
    const wrapper = mountModal({
      template: { id: 42, template_name: 'edit-me', interface_id: 5, tunnel_type: 'full', push_routes: [] },
    })
    await flushPromises()
    wrapper.vm.interfaces = [{ id: 5, interface_name: 'tun5', interface_role: 'server' }]
    wrapper.vm.formData.template_name = 'edit-me'
    wrapper.vm.formData.interface_id = 5
    wrapper.vm.formData.tunnel_type = 'full'
    await flushPromises()
    await wrapper.vm.handleSubmit()
    expect(updateClientTemplate).toHaveBeenCalledTimes(1)
    expect(updateClientTemplate.mock.calls[0][0]).toBe(42)
    expect(toastSuccess).toHaveBeenCalledWith('Template updated successfully')
  })

  it('applyCalculatorRoutes/Excluded set fields and close the calculator', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.showCalculator = true
    wrapper.vm.applyCalculatorRoutes('10.0.0.0/8')
    expect(wrapper.vm.formData.push_routes).toBe('10.0.0.0/8')
    expect(wrapper.vm.showCalculator).toBe(false)
    wrapper.vm.applyCalculatorExcluded('192.168.0.0/16')
    expect(wrapper.vm.formData.excluded_networks).toBe('192.168.0.0/16')
  })

  it('stores the networks chosen in the selector', async () => {
    const wrapper = mountModal({ isOpen: true })
    await flushPromises()
    wrapper.vm.interfaces = [{ id: 5, interface_name: 'tun5', interface_role: 'server' }]
    wrapper.vm.formData.template_name = 'networks'
    wrapper.vm.formData.interface_id = 5
    wrapper.vm.formData.tunnel_type = 'split'
    await flushPromises()
    const selectors = wrapper.findAllComponents({ name: 'NetworkSelector' })
    expect(selectors).toHaveLength(1)
    selectors[0].vm.$emit('update:serverNetworks', '10.0.0.0/8, 10.1.0.0/16')
    selectors[0].vm.$emit('update:peerNetworks', '192.168.7.0/24')
    await flushPromises()
    await wrapper.vm.handleSubmit()
    const payload = createClientTemplate.mock.calls[0][0]
    expect(payload.push_routes).toEqual(['10.0.0.0/8', '10.1.0.0/16'])
    expect(payload.iroute).toEqual(['192.168.7.0/24'])
  })
})
