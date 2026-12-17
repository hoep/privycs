// @vitest-environment jsdom
/**
 * IPSecEditModal — unit tests
 *
 * The modal hydrates a reactive form from `interfaceData`, exposes friendly
 * type/auth display names, tracks identity changes (which force a restart),
 * marks remote_id required for certain interface types, and gates submit on
 * required fields + cross-protocol port/CIDR conflicts before PUTting a
 * normalized payload via updateIPSecInterface.
 *
 * We mock ONLY app-local modules: @/services/ipsecApi and @/composables/useToast.
 * The CIDR-overlap math is the real (pure) @/composables/useInterfaceValidation.
 * Shared libs (@headlessui/vue, @heroicons/*) + child UI widgets are stubbed via
 * mount-scoped global.stubs, never vi.mock.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const { updateIPSecInterface, getIPSecInterfacePPK, setIPSecInterfacePPK, toast } = vi.hoisted(() => ({
  updateIPSecInterface: vi.fn(() => Promise.resolve({})),
  getIPSecInterfacePPK: vi.fn(() => Promise.resolve({ mode: 'off', clients_total: 0, clients_with_ppk: 0 })),
  setIPSecInterfacePPK: vi.fn(() => Promise.resolve({})),
  toast: { success: vi.fn(), error: vi.fn(), info: vi.fn(), warning: vi.fn(), showToast: vi.fn() },
}))
vi.mock('@/services/ipsecApi', () => ({ updateIPSecInterface, getIPSecInterfacePPK, setIPSecInterfacePPK }))
vi.mock('@/composables/useToast', () => ({ useToast: () => toast }))

import IPSecEditModal from './IPSecEditModal.vue'

const stubs = {
  TransitionRoot: { template: '<div><slot /></div>' },
  TransitionChild: { template: '<div><slot /></div>' },
  Dialog: { template: '<div><slot /></div>' },
  DialogPanel: { template: '<div><slot /></div>' },
  DialogTitle: { template: '<h3><slot /></h3>' },
  StrongSwanIcon: true,
  // NumberInput passes its value through a real <input> so v-model works.
  NumberInput: {
    props: ['modelValue', 'error'],
    emits: ['update:modelValue'],
    template: '<input class="num" :value="modelValue" @input="$emit(\'update:modelValue\', Number($event.target.value))" @blur="$emit(\'blur\')" />',
  },
  XMarkIcon: true, ExclamationTriangleIcon: true, ChevronLeftIcon: true, ChevronRightIcon: true,
  CheckIcon: true, ArrowPathIcon: true,
}

function baseInterface(over = {}) {
  return {
    id: 1,
    agent_id: 'agent-1',
    interface_type: 'roadwarrior',
    auth_method: 'pubkey',
    listen_port: 500,
    local_id: 'gw@vpn',
    remote_id: '',
    virtual_ip_pool: '10.50.0.0/24',
    ...over,
  }
}

function mountModal(props = {}) {
  return mount(IPSecEditModal, {
    props: { open: true, interfaceData: baseInterface(), existingInterfaces: [], ...props },
    global: { stubs },
  })
}

// The Save button only mounts on the last tab; drive submit through the
// exposed handler (script-setup binding) for determinism.
async function save(wrapper) {
  await wrapper.vm.handleSubmit()
  await flushPromises()
}

describe('IPSecEditModal', () => {
  beforeEach(() => {
    updateIPSecInterface.mockReset()
    updateIPSecInterface.mockResolvedValue({})
    getIPSecInterfacePPK.mockReset()
    getIPSecInterfacePPK.mockResolvedValue({ mode: 'off', clients_total: 3, clients_with_ppk: 0 })
    setIPSecInterfacePPK.mockReset()
    setIPSecInterfacePPK.mockResolvedValue({})
    Object.values(toast).forEach(fn => fn.mockReset && fn.mockReset())
  })
  afterEach(() => { vi.restoreAllMocks() })

  it('renders friendly type and auth display names in the header', () => {
    const wrapper = mountModal({ interfaceData: baseInterface({ interface_type: 'site_to_site', auth_method: 'eap-mschapv2' }) })
    expect(wrapper.text()).toContain('Site-to-Site')
    expect(wrapper.text()).toContain('EAP-MSCHAPv2')
  })

  it('falls back to the raw value for an unknown type/auth', () => {
    const wrapper = mountModal({ interfaceData: baseInterface({ interface_type: 'weird_type', auth_method: 'odd' }) })
    expect(wrapper.text()).toContain('weird_type')
    expect(wrapper.text()).toContain('odd')
  })

  it('marks remote_id required (and shows the asterisk) for site_to_site interfaces', () => {
    const wrapper = mountModal({ interfaceData: baseInterface({ interface_type: 'site_to_site' }) })
    expect(wrapper.find('.req').exists()).toBe(true)
  })

  it('blocks submit and shows a required-field error when local_id is empty', async () => {
    const wrapper = mountModal({ interfaceData: baseInterface({ local_id: '' }) })
    await flushPromises()
    // local_id is empty -> submit short-circuits with the required message.
    await wrapper.vm.handleSubmit?.()
    await flushPromises()
    expect(wrapper.text()).toContain('Local Identity is required')
    expect(updateIPSecInterface).not.toHaveBeenCalled()
  })

  it('flags an inline port conflict against another protocol on the same agent', async () => {
    const wrapper = mountModal({
      existingInterfaces: [
        { id: 2, agent_id: 'agent-1', listen_port: 500, interface_name: 'wg-on-500', protocol: 'wireguard' },
      ],
    })
    await flushPromises()
    // NumberInput wires checkPortConflict to @change; call it directly.
    wrapper.vm.checkPortConflict()
    await flushPromises()
    expect(wrapper.text()).toContain('Port 500 is already in use')
    expect(wrapper.text()).toContain('wg-on-500')
  })

  it('lets a second IPsec interface on the same agent keep port 500', async () => {
    // strongSwan owns 500/4500 for every connection on the site; blocking this
    // made a site's second IPsec interface impossible to edit.
    const wrapper = mountModal({
      existingInterfaces: [
        { id: 2, agent_id: 'agent-1', listen_port: 500, interface_name: 'ike-other', protocol: 'ipsec' },
      ],
    })
    await flushPromises()
    wrapper.vm.checkPortConflict()
    await flushPromises()
    expect(wrapper.text()).not.toContain('Port 500 is already in use')
  })

  it('flags a CIDR overlap on the virtual_ip_pool via the real cidrOverlap', async () => {
    const wrapper = mountModal({
      existingInterfaces: [
        { id: 3, agent_id: 'agent-1', virtual_ip_pool: '10.50.0.0/16', interface_name: 'wide', protocol: 'ipsec' },
      ],
    })
    await flushPromises()
    const poolInput = wrapper.findAll('input').find(i => i.element.value === '10.50.0.0/24')
    await poolInput.trigger('blur')
    expect(wrapper.text()).toContain('overlaps with')
    expect(wrapper.text()).toContain('wide')
  })

  it('advances and retreats through the identity/security/options tabs', async () => {
    const wrapper = mountModal()
    await flushPromises()
    // currentTabIndex starts at 0 (identity).
    expect(wrapper.vm.currentTabIndex).toBe(0)
    wrapper.vm.goToNextTab()
    expect(wrapper.vm.currentTabIndex).toBe(1)
    wrapper.vm.goToNextTab()
    expect(wrapper.vm.currentTabIndex).toBe(2)
    // Clamped at the last tab.
    wrapper.vm.goToNextTab()
    expect(wrapper.vm.currentTabIndex).toBe(2)
    wrapper.vm.goToPreviousTab()
    expect(wrapper.vm.currentTabIndex).toBe(1)
  })

  it('flags identityChanged and marks restart_required in the payload when local_id changes', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.identityChanged).toBe(false)
    wrapper.vm.formData.local_id = 'new-gw@vpn'
    await flushPromises()
    expect(wrapper.vm.identityChanged).toBe(true)
    await save(wrapper)
    await flushPromises()
    expect(updateIPSecInterface).toHaveBeenCalledTimes(1)
    const [id, payload] = updateIPSecInterface.mock.calls[0]
    expect(id).toBe(1)
    expect(payload.local_id).toBe('new-gw@vpn')
    expect(payload.restart_required).toBe(true)
    expect(payload.identity_changed).toBe(true)
  })

  it('PUTs a clean payload (no restart flags) when only non-identity fields change', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.formData.remote_addrs = '1.1.1.1, 2.2.2.2'
    await save(wrapper)
    await flushPromises()
    const [, payload] = updateIPSecInterface.mock.calls[0]
    expect(payload.remote_addrs).toEqual(['1.1.1.1', '2.2.2.2'])
    expect(payload.restart_required).toBeUndefined()
  })

  it('loads the PPK mode and saves a changed mode through its own endpoint', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(getIPSecInterfacePPK).toHaveBeenCalledWith(1)
    expect(wrapper.vm.ppkMode).toBe('off')
    wrapper.vm.ppkMode = 'optional'
    await save(wrapper)
    expect(setIPSecInterfacePPK).toHaveBeenCalledWith(1, 'optional')
    expect(toast.warning).not.toHaveBeenCalled()
  })

  it('does not call the PPK endpoint when the mode is unchanged', async () => {
    const wrapper = mountModal()
    await flushPromises()
    await save(wrapper)
    expect(updateIPSecInterface).toHaveBeenCalledTimes(1)
    expect(setIPSecInterfacePPK).not.toHaveBeenCalled()
  })

  it('warns when the PPK mode was stored but not applied to the running interface', async () => {
    setIPSecInterfacePPK.mockResolvedValue({ mode: 'required', apply_error: 'agent offline' })
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.ppkMode = 'required'
    await save(wrapper)
    expect(toast.warning).toHaveBeenCalledWith(expect.stringContaining('agent offline'))
  })

  it('disables the PPK selector when the mode cannot be loaded', async () => {
    getIPSecInterfacePPK.mockRejectedValue(new Error('boom'))
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.ppkUnavailable).toBe(true)
    wrapper.vm.ppkMode = 'required'
    await save(wrapper)
    expect(setIPSecInterfacePPK).not.toHaveBeenCalled()
  })
})
