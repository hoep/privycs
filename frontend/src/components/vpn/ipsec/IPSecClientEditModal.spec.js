// @vitest-environment jsdom
/**
 * IPSecClientEditModal — unit tests
 *
 * The modal derives role-based visibility (overlay vs routing-like) from the
 * interfaceRole prop (falling back to the client's embedded role), hydrates a
 * form from a possibly-thin client object (re-fetching the full connection when
 * remote_id is missing), and on submit builds a DIFF payload — only changed
 * fields are PUT, and an unchanged form sends nothing.
 *
 * We mock ONLY app-local modules: @/services/ipsecApi and @/composables/useToast.
 * Shared libs (@headlessui/vue, @heroicons/*) and child UI selectors are stubbed
 * via mount-scoped global.stubs — never vi.mock. Behavior is asserted through the
 * rendered network section and the recorded ipsecApi calls.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// vi.hoisted so the mock objects exist when the hoisted vi.mock factories run.
const { api, showToast } = vi.hoisted(() => ({
  api: {
    updateIPSecConnection: vi.fn(() => Promise.resolve({})),
    getIPSecInterface: vi.fn(() => Promise.resolve({})),
    getIPSecCertificates: vi.fn(() => Promise.resolve({ certificates: [] })),
    getIPSecConnection: vi.fn(() => Promise.resolve({})),
    listIPSecBypassNetworks: vi.fn(() => Promise.resolve({ networks: [] })),
    addIPSecNetworks: vi.fn(() => Promise.resolve([])),
    deleteIPSecBypassNetwork: vi.fn(() => Promise.resolve({})),
    getIPSecInterfacePPK: vi.fn(() => Promise.resolve({ mode: 'off' })),
    rotateIPSecConnectionPPK: vi.fn(() => Promise.resolve({})),
  },
  showToast: vi.fn(),
}))
vi.mock('@/services/ipsecApi', () => api)
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast }) }))

import IPSecClientEditModal from './IPSecClientEditModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const stubs = {
  TransitionRoot: { template: '<div><slot /></div>' },
  TransitionChild: { template: '<div><slot /></div>' },
  Dialog: { template: '<div><slot /></div>' },
  DialogPanel: { template: '<div><slot /></div>' },
  DialogTitle: { template: '<h3><slot /></h3>' },
  XMarkIcon: true, ExclamationCircleIcon: true, ArrowPathIcon: true,
  // Child selectors render a marker so role-gated visibility is observable.
  PeerTypeSelector: { template: '<div class="stub-peertype" />' },
  AppListbox: { template: '<div class="stub-cert" />' },
  NetworkSelector: { template: '<div class="stub-network" />' },
  BypassNetworkSelector: { template: '<div class="stub-bypass" />' },
  ExcludedNetworkSelector: { template: '<div class="stub-excluded" />' },
}

function fullClient(over = {}) {
  return {
    id: 42,
    connection_name: 'phone',
    device_type: 'mobile',
    remote_address: '%any',
    remote_id: 'phone@vpn',
    remote_cert_id: null,
    server_networks: [],
    peer_networks: [],
    expires_at: null,
    ...over,
  }
}

function mountModal(props = {}) {
  return mount(IPSecClientEditModal, {
    props: { open: true, client: fullClient(), interfaceRole: '', ...props },
    global: { stubs },
  })
}

describe('IPSecClientEditModal', () => {
  beforeEach(() => {
    Object.values(api).forEach(fn => { fn.mockReset(); fn.mockResolvedValue({}) })
    api.addIPSecNetworks.mockResolvedValue([])
    api.listIPSecBypassNetworks.mockResolvedValue({ networks: [] })
    showToast.mockReset()
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('shows the NetworkSelector for routing-like roles (server/client/routing)', async () => {
    const wrapper = mountModal({ interfaceRole: 'server' })
    await flushPromises()
    expect(wrapper.find('.stub-network').exists()).toBe(true)
    expect(wrapper.find('.stub-bypass').exists()).toBe(false)
  })

  it('shows bypass + excluded selectors for the overlay_clients role', async () => {
    const wrapper = mountModal({ interfaceRole: 'overlay_clients' })
    await flushPromises()
    expect(wrapper.find('.stub-bypass').exists()).toBe(true)
    expect(wrapper.find('.stub-excluded').exists()).toBe(true)
    expect(wrapper.find('.stub-network').exists()).toBe(false)
  })

  it('renders the "no network options" hint when neither role flag matches', async () => {
    const wrapper = mountModal({ interfaceRole: '' })
    await flushPromises()
    expect(wrapper.text()).toContain('No network options for this configuration')
  })

  it('falls back to the role embedded on the client object when interfaceRole is empty', async () => {
    const wrapper = mountModal({
      interfaceRole: '',
      client: fullClient({ interface_role: 'overlay_clients' }),
    })
    await flushPromises()
    expect(wrapper.find('.stub-bypass').exists()).toBe(true)
  })

  it('hydrates the full connection from the API when the client comes from the unified list', async () => {
    api.getIPSecConnection.mockResolvedValue(
      { id: 7, connection_name: 'hydrated', remote_id: 'r@x', remote_address: '1.2.3.4', expires_at: null })
    const wrapper = mountModal({ client: { id: 7, connection_name: 'thin' } })
    await flushPromises()
    // Connection name input reflects the hydrated value.
    const nameInput = wrapper.findAll('input[type="text"]')[0]
    expect(nameInput.element.value).toBe('hydrated')
    expect(api.getIPSecConnection).toHaveBeenCalledWith(7)
  })

  it('sends an empty/no PUT when nothing changed (pure diff payload)', async () => {
    const wrapper = mountModal({ client: fullClient() })
    await flushPromises()
    api.updateIPSecConnection.mockClear()
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    // No fields changed -> payload empty -> updateIPSecConnection never called.
    expect(api.updateIPSecConnection).not.toHaveBeenCalled()
    // Still emits updated so the parent can refresh.
    expect(wrapper.emitted('updated')).toBeTruthy()
  })

  it('PUTs only the changed field and toasts success', async () => {
    const wrapper = mountModal({ client: fullClient() })
    await flushPromises()
    api.updateIPSecConnection.mockClear()
    const nameInput = wrapper.findAll('input[type="text"]')[0]
    await nameInput.setValue('phone-renamed')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(api.updateIPSecConnection).toHaveBeenCalledTimes(1)
    const [id, payload] = api.updateIPSecConnection.mock.calls[0]
    expect(id).toBe(42)
    expect(payload).toEqual({ connection_name: 'phone-renamed' })
    expect(showToast).toHaveBeenCalledWith(expect.stringContaining('phone-renamed'), 'success')
  })

  it('surfaces an inline error and an error toast when the update fails', async () => {
    api.updateIPSecConnection.mockRejectedValueOnce(new Error('server boom'))
    const wrapper = mountModal({ client: fullClient() })
    await flushPromises()
    await wrapper.findAll('input[type="text"]')[0].setValue('changed')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('server boom')
    expect(showToast).toHaveBeenCalledWith(expect.stringContaining('Failed to update'), 'error')
  })

  it('offers a new PPK only when the interface has PPKs on', async () => {
    api.getIPSecInterfacePPK.mockResolvedValue({ mode: 'off' })
    const off = mountModal({ client: fullClient({ interface_id: 7 }) })
    await flushPromises()
    expect(api.getIPSecInterfacePPK).toHaveBeenCalledWith(7)
    expect(off.find('[data-testid="ppk-section"]').exists()).toBe(false)

    api.getIPSecInterfacePPK.mockResolvedValue({ mode: 'optional' })
    const on = mountModal({ client: fullClient({ interface_id: 7 }) })
    await flushPromises()
    expect(on.find('[data-testid="ppk-section"]').exists()).toBe(true)
  })

  it('rotates this client\'s PPK and tells the operator a fresh profile is needed', async () => {
    api.getIPSecInterfacePPK.mockResolvedValue({ mode: 'required' })
    const wrapper = mountModal({ client: fullClient({ interface_id: 7 }) })
    await flushPromises()
    await wrapper.find('[data-testid="ppk-rotate"]').trigger('click')
    await flushPromises()
    expect(api.rotateIPSecConnectionPPK).toHaveBeenCalledWith(42)
    expect(showToast).toHaveBeenCalledWith(expect.stringContaining('fresh profile'), 'success')
  })

  it('warns when the new PPK was stored but not applied yet', async () => {
    api.getIPSecInterfacePPK.mockResolvedValue({ mode: 'optional' })
    api.rotateIPSecConnectionPPK.mockResolvedValue({ apply_error: 'agent offline' })
    const wrapper = mountModal({ client: fullClient({ interface_id: 7 }) })
    await flushPromises()
    await wrapper.find('[data-testid="ppk-rotate"]').trigger('click')
    await flushPromises()
    expect(showToast).toHaveBeenCalledWith(expect.stringContaining('agent offline'), 'warning')
  })

  it('refuses to save when the stored data could not be loaded', async () => {
    api.listIPSecBypassNetworks.mockRejectedValue(new Error('down'))
    const wrapper = mountModal({ interfaceRole: 'overlay_clients' })
    await flushPromises()
    expect(wrapper.text()).toContain('Failed to load client data: down')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(api.updateIPSecConnection).not.toHaveBeenCalled()
    expect(wrapper.emitted('updated')).toBeFalsy()
  })

  it('sets and removes the end of the access', async () => {
    const wrapper = mountModal({ client: fullClient({ expires_at: '2020-01-01T10:00:00Z' }) })
    await flushPromises()
    expect(wrapper.text()).toContain('The access has expired')
    await wrapper.find('#ipsec-access-until').setValue('2099-05-01T12:30')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(api.updateIPSecConnection.mock.calls[0][1]).toEqual({ expires_at: new Date('2099-05-01T12:30').toISOString() })

    api.updateIPSecConnection.mockClear()
    await wrapper.find('#ipsec-access-until').setValue('')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(api.updateIPSecConnection.mock.calls[0][1]).toEqual({ clear_expiry: true })
  })

  it('announces a new identity and passes on the warning of the server', async () => {
    api.updateIPSecConnection.mockResolvedValue({ warning: 'the site is offline' })
    const wrapper = mountModal({ client: fullClient({ remote_cert_id: 9 }) })
    await flushPromises()
    expect(wrapper.find('[data-testid="identity-hint"]').exists()).toBe(false)
    await wrapper.findAll('input[type="text"]')[2].setValue('other@vpn')
    expect(wrapper.find('[data-testid="identity-hint"]').text()).toContain('fresh profile')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(showToast).toHaveBeenCalledWith(expect.stringContaining('the site is offline'), 'warning', 10000)
  })

  it('offers only valid client certificates of the interface\'s CA', async () => {
    api.getIPSecInterface.mockResolvedValue({ id: 7, ca_id: 3 })
    api.getIPSecCertificates.mockResolvedValue({ certificates: [
      { id: 1, common_name: 'a', certificate_type: 'client', expires_at: '2099-01-01T00:00:00Z' },
      { id: 2, common_name: 'b', certificate_type: 'client', expires_at: '2099-01-01T00:00:00Z', revoked_at: '2026-01-01T00:00:00Z' },
      { id: 3, common_name: 'c', certificate_type: 'server', expires_at: '2099-01-01T00:00:00Z' },
      { id: 4, common_name: 'd', certificate_type: 'client', expires_at: '2020-01-01T00:00:00Z' },
    ] })
    const wrapper = mountModal({ client: fullClient({ interface_id: 7 }) })
    await flushPromises()
    expect(api.getIPSecCertificates).toHaveBeenCalledWith(3, { limit: 1000 })
    expect(wrapper.vm.availableCerts.map(c => c.id)).toEqual([1])
  })

  it('stays open and names the networks that were not saved', async () => {
    api.listIPSecBypassNetworks.mockResolvedValue({ networks: [{ id: 5, network: '10.1.0.0/24' }] })
    api.addIPSecNetworks.mockResolvedValue(['bad (invalid)'])
    const wrapper = mountModal({ interfaceRole: 'overlay_clients' })
    await flushPromises()
    wrapper.vm.formData.bypass_networks_string = 'bad'
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(api.deleteIPSecBypassNetwork).toHaveBeenCalledWith(42, 5)
    expect(wrapper.text()).toContain('bad (invalid)')
    expect(wrapper.emitted('updated')).toBeFalsy()
  })
})
