// @vitest-environment jsdom
/**
 * AddSimpleIPSecConnectionModal — unit tests
 *
 * 2-page "add IPSec connection" modal. We mount it closed (open=false) so the
 * TransitionRoot (:show="open") renders nothing and onMounted skips the
 * interface fetch — leaving the pure logic under test:
 *   - isFormValid: needs a selected interface AND a non-blank connection_name
 *   - isOverlayClientInterface: true only for interface_role==='overlay_clients'
 *   - sortedInterfaces: case-insensitive A->Z sort
 *   - selectInterface: sets the selected interface
 *   - fetchInterfaces: unwraps {interfaces} (or array) into the list
 *   - resetForm + handleClose: clears state and emits 'close'
 *   - submitCreate: posts the parsed payload and emits 'created'
 *
 * APP-LOCAL deps (@/config/api, @/services/ipsecApi, @/composables/useToast)
 * are vi.mock'd and reset per-test. Headless UI + child selectors are
 * mount-scoped stubs; no SHARED lib is vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const apiRequest = vi.fn()
const showToast = vi.fn()
const addIPSecBypassNetwork = vi.fn()

vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast }) }))
vi.mock('@/services/ipsecApi', () => ({
  addIPSecBypassNetwork: (...a) => addIPSecBypassNetwork(...a),
}))

import AddSimpleIPSecConnectionModal from './AddSimpleIPSecConnectionModal.vue'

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
  Menu: passthrough(),
  MenuButton: { template: '<button><slot /></button>' },
  MenuItems: passthrough(),
  MenuItem: passthrough(),
  AppListbox: inert,
  AppTooltip: passthrough(),
  BypassNetworkSelector: inert,
  ExcludedNetworkSelector: inert,
}

function mountModal(props = {}) {
  return mount(AddSimpleIPSecConnectionModal, {
    props: { open: false, ...props },
    global: { stubs },
  })
}

describe('AddSimpleIPSecConnectionModal', () => {
  let wrapper
  beforeEach(async () => {
    apiRequest.mockResolvedValue({ id: 'conn-1' })
    wrapper = mountModal()
    await flushPromises()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('does not fetch interfaces while closed', () => {
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('isFormValid requires both an interface and a non-blank name', async () => {
    expect(wrapper.vm.isFormValid).toBeFalsy()
    wrapper.vm.selectInterface({ id: 5, interface_name: 'ipsec0' })
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isFormValid).toBeFalsy()
    wrapper.vm.formData.connection_name = '  '
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isFormValid).toBeFalsy()
    wrapper.vm.formData.connection_name = 'office'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isFormValid).toBeTruthy()
  })

  it('isOverlayClientInterface is true only for overlay_clients role', async () => {
    wrapper.vm.selectInterface({ id: 1, interface_role: 'overlay_clients' })
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isOverlayClientInterface).toBe(true)
    wrapper.vm.selectInterface({ id: 2, interface_role: 'server' })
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

  it('fetchInterfaces unwraps the {interfaces} response', async () => {
    apiRequest.mockResolvedValueOnce({ interfaces: [{ id: 7, interface_name: 'ips7' }] })
    await wrapper.vm.fetchInterfaces()
    expect(wrapper.vm.interfaces.map(i => i.id)).toEqual([7])
  })

  it('resetForm clears form state and selection', async () => {
    wrapper.vm.selectInterface({ id: 3, interface_name: 'x' })
    wrapper.vm.formData.connection_name = 'dirty'
    wrapper.vm.formData.remote_id = 'r'
    await wrapper.vm.$nextTick()
    wrapper.vm.resetForm()
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.formData.connection_name).toBe('')
    expect(wrapper.vm.formData.remote_id).toBe('')
    expect(wrapper.vm.selectedInterface).toBeNull()
  })

  it('handleClose resets and emits close', async () => {
    wrapper.vm.formData.connection_name = 'dirty'
    wrapper.vm.handleClose()
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.formData.connection_name).toBe('')
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('submitCreate posts the parsed payload and emits created', async () => {
    wrapper.vm.selectInterface({ id: 9, interface_name: 'ips9', interface_role: 'server' })
    wrapper.vm.formData.connection_name = 'branch'
    wrapper.vm.localTsInput = '10.0.0.0/24, 10.0.1.0/24'
    await wrapper.vm.$nextTick()
    await wrapper.vm.submitCreate()
    expect(apiRequest).toHaveBeenCalledWith(
      '/api/v1/ipsec/interfaces/9/connections',
      expect.objectContaining({ method: 'POST' }),
    )
    const body = JSON.parse(apiRequest.mock.calls.at(-1)[1].body)
    expect(body.connection_name).toBe('branch')
    expect(body.local_ts).toEqual(['10.0.0.0/24', '10.0.1.0/24'])
    expect(wrapper.emitted('created')).toBeTruthy()
  })
})
