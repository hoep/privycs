// @vitest-environment jsdom
/**
 * OpenVPNClientEditModal — unit tests
 *
 * On open the modal loads users + (optionally) interface data, hydrates a
 * 3-page form, derives overlay-vs-routing visibility, sorts the user list and
 * resolves the selected-user label, and on submit parses the comma/newline
 * route fields into arrays and PUTs them. We mock ONLY app-local modules
 * (@/config/api, @/services/overlayClientRoutingApi, @/composables/useToast) and
 * stub the shared Headless/heroicons libs + child selectors via mount-scoped
 * global.stubs — never vi.mock on a shared lib.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const { apiRequest, routingApi, showToast } = vi.hoisted(() => ({
  apiRequest: vi.fn(),
  routingApi: {
    listPeerBypassNetworks: vi.fn(() => Promise.resolve({ networks: [] })),
    addPeerBypassNetwork: vi.fn(() => Promise.resolve({})),
    deletePeerBypassNetwork: vi.fn(() => Promise.resolve({})),
    listPeerExcludedNetworks: vi.fn(() => Promise.resolve({ networks: [] })),
    addPeerExcludedNetwork: vi.fn(() => Promise.resolve({})),
    deletePeerExcludedNetwork: vi.fn(() => Promise.resolve({})),
    // The edit modal sends its DESIRED SET as one PUT instead of applying a delta
    // request by request; success:true is the shape the component checks.
    replacePeerBypassNetworks: vi.fn(() => Promise.resolve({ success: true })),
    replacePeerExcludedNetworks: vi.fn(() => Promise.resolve({ success: true })),
  },
  showToast: vi.fn(),
}))
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))
vi.mock('@/services/overlayClientRoutingApi', () => routingApi)
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast }) }))

import OpenVPNClientEditModal from './OpenVPNClientEditModal.vue'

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
  Listbox: { template: '<div><slot /></div>' },
  ListboxButton: { template: '<button><slot /></button>' },
  ListboxOptions: { template: '<div><slot /></div>' },
  ListboxOption: { template: '<div><slot /></div>' },
  XMarkIcon: true, ExclamationCircleIcon: true, ChevronUpDownIcon: true,
  CheckIcon: true, GlobeAltIcon: true, CalculatorIcon: true,
  PeerTypeSelector: { template: '<div class="stub-peertype" />' },
  NetworkSelector: { template: '<div class="stub-network" />' },
  BypassNetworkSelector: { template: '<div class="stub-bypass" />' },
  ExcludedNetworkSelector: { template: '<div class="stub-excluded" />' },
  AllowedIpsGeneratorModal: { template: '<div class="stub-calc" />' },
  AppTooltip: { template: '<div><slot /></div>' },
  AppSwitch: { template: '<input type="checkbox" />' },
}

function baseClient(over = {}) {
  return { id: 5, client_name: 'laptop', client_type: 'laptop', user_id: '', ...over }
}

// The API as the modal uses it: users, interface, the client itself, the PUT.
function api({ users = [], client = baseClient(), put = () => Promise.resolve({}) } = {}) {
  apiRequest.mockImplementation((url, opts = {}) => {
    if (opts.method === 'PUT') return put()
    if (url === '/api/v1/users') return Promise.resolve({ users })
    if (url === '/api/v1/openvpn/clients/5') return client instanceof Error ? Promise.reject(client) : Promise.resolve(client)
    return Promise.resolve({})
  })
}
const putBody = () => JSON.parse(apiRequest.mock.calls.find(c => c[1]?.method === 'PUT')[1].body)

function mountModal(props = {}) {
  return mount(OpenVPNClientEditModal, {
    props: { open: true, client: baseClient(), interfaceRole: '', ...props },
    global: { stubs },
  })
}

describe('OpenVPNClientEditModal', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    api()
    Object.values(routingApi).forEach(fn => { fn.mockReset(); fn.mockResolvedValue({ networks: [] }) })
    showToast.mockReset()
  })
  afterEach(() => { vi.restoreAllMocks() })

  it('shows the NetworkSelector for a non-overlay (routing) client', async () => {
    const wrapper = mountModal({ interfaceRole: 'server' })
    await flushPromises()
    expect(wrapper.find('.stub-network').exists()).toBe(true)
    expect(wrapper.find('.stub-bypass').exists()).toBe(false)
  })

  it('shows bypass + excluded selectors for an overlay_clients interface', async () => {
    const wrapper = mountModal({ interfaceRole: 'overlay_clients' })
    await flushPromises()
    expect(wrapper.find('.stub-bypass').exists()).toBe(true)
    expect(wrapper.find('.stub-excluded').exists()).toBe(true)
  })

  it('sorts the user list case-insensitively by display name/email', async () => {
    api({
      users: [
        { id: 'c', email: 'charlie@x', display_name: 'Charlie' },
        { id: 'a', email: 'alice@x', display_name: 'alice' },
        { id: 'b', email: 'bob@x', display_name: 'Bob' },
      ],
    })
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.sortedUsers.map(u => u.id)).toEqual(['a', 'b', 'c'])
  })

  it('resolves the selected-user label and the no-user fallback', async () => {
    api({
      client: baseClient({ user_id: 'u1' }),
      users: [{ id: 'u1', email: 'u1@x', display_name: 'User One' }],
    })
    const wrapper = mountModal({ client: baseClient({ user_id: 'u1' }) })
    await flushPromises()
    expect(wrapper.vm.selectedUserLabel).toBe('User One')
    wrapper.vm.formData.user_id = ''
    expect(wrapper.vm.selectedUserLabel).toBe('No user assigned')
  })

  it('navigates the 3-page wizard and shows the step counter', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.text()).toContain('step 1 of 3')
    await wrapper.findAll('.tabs2 button')[2].trigger('click') // Connectivity
    expect(wrapper.text()).toContain('step 3 of 3')
  })

  it('parses push_routes (comma/newline) into an array on submit and PUTs it', async () => {
    const wrapper = mountModal()
    await flushPromises()
    apiRequest.mockClear()
    wrapper.vm.formData.push_routes = '10.0.0.0/8\n192.168.1.0/24, 172.16.0.0/12'
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    const putCall = apiRequest.mock.calls.find(c => c[1]?.method === 'PUT')
    expect(putCall[0]).toBe('/api/v1/openvpn/clients/5')
    const body = JSON.parse(putCall[1].body)
    expect(body.push_routes).toEqual(['10.0.0.0/8', '192.168.1.0/24', '172.16.0.0/12'])
  })

  it('toasts success and emits updated+close after a clean save', async () => {
    const wrapper = mountModal()
    await flushPromises()
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(showToast).toHaveBeenCalledWith(expect.stringContaining('updated successfully'), 'success')
    expect(wrapper.emitted('updated')).toBeTruthy()
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('surfaces an inline error and an error toast when the update fails', async () => {
    api({ put: () => Promise.reject(new Error('update boom')) })
    const wrapper = mountModal()
    await flushPromises()
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('update boom')
    expect(showToast).toHaveBeenCalledWith(expect.stringContaining('Failed to update'), 'error')
  })

  it('reads the routes from the server, not from the list row, and saves them unchanged', async () => {
    api({ client: baseClient({ assigned_ip: '10.8.0.9', push_routes: ['10.1.0.0/16'], iroutes: ['192.168.9.0/24'] }) })
    const wrapper = mountModal({ interfaceRole: 'server' })
    await flushPromises()
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(putBody()).toMatchObject({ static_ip: '10.8.0.9', push_routes: ['10.1.0.0/16'], iroutes: ['192.168.9.0/24'] })
  })

  it('sends empty values so that a field can be cleared', async () => {
    api({ client: baseClient({ user_id: 'u1', push_routes: ['10.1.0.0/16'], iroutes: ['192.168.9.0/24'] }) })
    const wrapper = mountModal({ interfaceRole: 'server' })
    await flushPromises()
    Object.assign(wrapper.vm.formData, { user_id: '', push_routes: '', iroutes: '' })
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(putBody()).toMatchObject({ user_id: '', push_routes: [], iroutes: [] })
  })

  it.each([
    ['the client', () => api({ client: new Error('offline') })],
    ['the excluded networks', () => routingApi.listPeerExcludedNetworks.mockRejectedValue(new Error('offline'))],
  ])('does not save when %s could not be read', async (_, breakIt) => {
    breakIt()
    const wrapper = mountModal()
    await flushPromises()
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('Failed to load client data')
    expect(apiRequest.mock.calls.some(c => c[1]?.method === 'PUT')).toBe(false)
    expect(routingApi.replacePeerExcludedNetworks).not.toHaveBeenCalled()
  })

  it('shows what the server could not finish', async () => {
    api({ put: () => Promise.resolve({ warning: 'old certificate still valid' }) })
    const wrapper = mountModal()
    await flushPromises()
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(showToast).toHaveBeenCalledWith('old certificate still valid', 'warning', 15000)
  })
})
