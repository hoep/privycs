// @vitest-environment jsdom
/**
 * AddSimpleIPSecTemplateModal — unit tests
 *
 * "Quick IPSec template" modal. We mount it closed (open=false) so the
 * TransitionRoot (:show="open") renders nothing and the onMounted fetch is
 * skipped — leaving the pure logic under test:
 *   - isFormValid: needs a non-blank template_name AND a selected interface
 *   - isOverlayClientInterface: true only for interface_role==='overlay_clients'
 *   - sortedInterfaces: case-insensitive numeric A->Z sort
 *   - getAuthLabel / getIkeVersion: label lookups with defaults
 *   - onInterfaceSelected: auto-fills name + derives tunnel mode from local_ts
 *   - fetchInterfaces: unwraps {interfaces} (or array)
 *   - resetForm + handleClose: clears state and emits 'close'
 *   - submitCreate: builds the full-tunnel payload and emits 'saved'
 *
 * APP-LOCAL deps (@/services/ipsecTemplatesApi, @/services/ipsecApi,
 * @/composables/useToast) are vi.mock'd and reset per-test. Headless UI +
 * child selectors are mount-scoped stubs; no SHARED lib is vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const createIPSecTemplate = vi.fn()
const listIPSecInterfaces = vi.fn()
const showToast = vi.fn()

vi.mock('@/services/ipsecTemplatesApi', () => ({
  createIPSecTemplate: (...a) => createIPSecTemplate(...a),
}))
vi.mock('@/services/ipsecApi', () => ({
  listIPSecInterfaces: (...a) => listIPSecInterfaces(...a),
}))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast }) }))

import AddSimpleIPSecTemplateModal from './AddSimpleIPSecTemplateModal.vue'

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
  TransitionRoot: { props: ['show'], template: '<div v-if="show"><slot /></div>' },
  TransitionChild: passthrough(),
  Listbox: passthrough(),
  ListboxButton: { template: '<button><slot /></button>' },
  ListboxLabel: passthrough('label'),
  ListboxOptions: passthrough('ul'),
  ListboxOption: passthrough('li'),
  RadioGroup: passthrough(),
  RadioGroupOption: passthrough(),
  RadioGroupLabel: passthrough('span'),
  AppTooltip: passthrough(),
  BypassNetworkSelector: inert,
}

function mountModal(props = {}) {
  return mount(AddSimpleIPSecTemplateModal, {
    props: { open: false, ...props },
    global: { stubs },
  })
}

describe('AddSimpleIPSecTemplateModal', () => {
  let wrapper
  beforeEach(async () => {
    createIPSecTemplate.mockResolvedValue({ id: 'tpl-1' })
    listIPSecInterfaces.mockResolvedValue({ interfaces: [] })
    wrapper = mountModal()
    await flushPromises()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('does not fetch interfaces while closed', () => {
    expect(listIPSecInterfaces).not.toHaveBeenCalled()
  })

  it('isFormValid requires both a name and a selected interface', async () => {
    expect(wrapper.vm.isFormValid).toBeFalsy()
    wrapper.vm.formData.template_name = '  '
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isFormValid).toBeFalsy()
    wrapper.vm.formData.template_name = 'mine'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isFormValid).toBeFalsy()
    wrapper.vm.selectedInterface = { id: 1, interface_name: 'ipsec0' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isFormValid).toBeTruthy()
  })

  it('isOverlayClientInterface only for the overlay_clients role', async () => {
    wrapper.vm.selectedInterface = { interface_role: 'overlay_clients' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isOverlayClientInterface).toBe(true)
    wrapper.vm.selectedInterface = { interface_role: 'server' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isOverlayClientInterface).toBe(false)
  })

  it('sortedInterfaces orders names case-insensitively and numerically', async () => {
    wrapper.vm.interfaces = [
      { id: 1, interface_name: 'Ipsec10' },
      { id: 2, interface_name: 'ipsec2' },
    ]
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.sortedInterfaces.map(i => i.interface_name)).toEqual(['ipsec2', 'Ipsec10'])
  })

  it('getAuthLabel and getIkeVersion fall back to sane defaults', () => {
    expect(wrapper.vm.getAuthLabel('psk')).toBe('Pre-Shared Key')
    expect(wrapper.vm.getAuthLabel('pubkey')).toBe('Certificate')
    expect(wrapper.vm.getAuthLabel(undefined)).toBe('PSK')
    expect(wrapper.vm.getIkeVersion('ikev1')).toBe('1')
    expect(wrapper.vm.getIkeVersion('ikev2')).toBe('2')
    expect(wrapper.vm.getIkeVersion('weird')).toBe('2')
  })

  it('onInterfaceSelected auto-names and picks split mode for a scoped local_ts', async () => {
    wrapper.vm.onInterfaceSelected({
      id: 7,
      interface_name: 'branch',
      local_ts: ['10.0.0.0/24'],
      remote_ts: ['10.1.0.0/24'],
    })
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.formData.interface_id).toBe(7)
    expect(wrapper.vm.formData.template_name).toBe('branch Template')
    expect(wrapper.vm.tunnelMode).toBe('split')
    expect(wrapper.vm.localTsInput).toBe('10.0.0.0/24')
  })

  it('onInterfaceSelected defaults to full tunnel when local_ts is empty', async () => {
    wrapper.vm.onInterfaceSelected({ id: 8, interface_name: 'full', local_ts: [], remote_ts: [] })
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.tunnelMode).toBe('full')
    expect(wrapper.vm.localTsInput).toBe('')
  })

  it('fetchInterfaces unwraps the {interfaces} response', async () => {
    listIPSecInterfaces.mockResolvedValueOnce({ interfaces: [{ id: 9, interface_name: 'ips9' }] })
    await wrapper.vm.fetchInterfaces()
    expect(wrapper.vm.interfaces.map(i => i.id)).toEqual([9])
  })

  it('handleClose resets form state and emits close', async () => {
    wrapper.vm.formData.template_name = 'dirty'
    wrapper.vm.selectedInterface = { id: 1 }
    wrapper.vm.handleClose()
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.formData.template_name).toBe('')
    expect(wrapper.vm.selectedInterface).toBeNull()
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('submitCreate posts a full-tunnel payload derived from the interface', async () => {
    wrapper.vm.formData.template_name = 'office'
    wrapper.vm.formData.template_type = 'site-to-site'
    wrapper.vm.selectedInterface = {
      id: 5,
      interface_name: 'ipsec5',
      interface_mode: 'ikev2',
      auth_method: 'pubkey',
      ike_proposals: 'aes256-sha256-modp2048',
    }
    wrapper.vm.formData.interface_id = 5
    wrapper.vm.tunnelMode = 'full'
    await wrapper.vm.$nextTick()
    await wrapper.vm.submitCreate()
    await flushPromises()
    expect(createIPSecTemplate).toHaveBeenCalledTimes(1)
    const payload = createIPSecTemplate.mock.calls[0][0]
    expect(payload.template_name).toBe('office')
    expect(payload.interface_id).toBe(5)
    expect(payload.auth_method).toBe('pubkey')
    expect(payload.ike_version).toBe(2)
    expect(payload.local_ts).toEqual(['0.0.0.0/0', '::/0'])
    expect(payload.ike_proposals).toEqual(['aes256-sha256-modp2048'])
    expect(wrapper.emitted('saved')).toBeTruthy()
  })
})
