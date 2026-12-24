// @vitest-environment jsdom
/**
 * AddExtendedIPSecConnectionModal — unit tests
 *
 * Multi-page dialog to create an IPSec connection from a template. Logic:
 *   - isFormValid (interface + connection_name); selectedUserEmail lookup
 *   - selectedDurationLabel maps expires_in_hours -> human label
 *   - availableTemplates filters by selected interface; availableCertificates
 *     filters client + non-revoked; showCertificateSelector for pubkey/eap-tls
 *   - sorted* computeds order entities case-insensitively
 *   - getTemplateTypeLabel / getAuthMethodLabel / formatDate helpers
 *   - applyTemplate maps TS + roadwarrior smart defaults + bypass CSV
 *   - saveConnection builds payload (expires_at from hours), POSTs, toasts,
 *     emits created+close
 *
 * `@/config/api`, `@/services/ipsecTemplatesApi`, `@/services/ipsecApi` and
 * `@/composables/useToast` are APP-LOCAL → vi.mock'd, reset per-test.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
const listIPSecTemplates = vi.fn()
const getIPSecCAs = vi.fn()
const getIPSecCertificates = vi.fn()
const addIPSecNetworks = vi.fn()
const showToast = vi.fn()

vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))
vi.mock('@/services/ipsecTemplatesApi', async (orig) => {
  const actual = await orig()
  return { ...actual, listIPSecTemplates: (...a) => listIPSecTemplates(...a) }
})
vi.mock('@/services/ipsecApi', () => ({
  getIPSecCAs: (...a) => getIPSecCAs(...a),
  getIPSecCertificates: (...a) => getIPSecCertificates(...a),
  addIPSecNetworks: (...a) => addIPSecNetworks(...a),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast: (...a) => showToast(...a) }),
}))

import AddExtendedIPSecConnectionModal from './AddExtendedIPSecConnectionModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const leaf = (name) => ({ name, render() { return h('span') } })
const passthrough = (name) => ({
  name,
  render() { return h('div', this.$slots.default ? this.$slots.default({ active: false }) : []) },
})

const STUBS = {}
for (const n of ['Dialog', 'DialogPanel', 'DialogTitle', 'TransitionRoot', 'TransitionChild']) STUBS[n] = passthrough(n)
for (const n of ['Menu', 'MenuButton', 'MenuItems', 'MenuItem', 'BypassNetworkSelector', 'ExcludedNetworkSelector', 'AppTooltip']) STUBS[n] = leaf(n)

function mountCmp(props = { open: true }) {
  return mount(AddExtendedIPSecConnectionModal, {
    props: { users: [{ id: 'u1', email: 'b@x.io' }, { id: 'u2', email: 'a@x.io' }], ...props },
    global: { stubs: STUBS },
  })
}

beforeEach(() => {
  apiRequest.mockReset().mockResolvedValue({ interfaces: [] })
  listIPSecTemplates.mockReset().mockResolvedValue({ templates: [] })
  getIPSecCAs.mockReset().mockResolvedValue({ cas: [] })
  getIPSecCertificates.mockReset().mockResolvedValue({ certificates: [] })
  addIPSecNetworks.mockReset().mockResolvedValue([])
  showToast.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('AddExtendedIPSecConnectionModal', () => {
  it('isFormValid requires an interface and a connection name', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBeFalsy()
    wrapper.vm.selectedInterface = { id: 1, interface_name: 'wg0' }
    wrapper.vm.formData.connection_name = 'conn'
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBeTruthy()
  })

  it('selectedDurationLabel maps hours to a human label', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.selectedDurationLabel).toBe('Permanent (no expiry)')
    wrapper.vm.formData.expires_in_hours = 24
    await flushPromises()
    expect(wrapper.vm.selectedDurationLabel).toBe('24 hours')
    wrapper.vm.formData.expires_in_hours = 999
    await flushPromises()
    expect(wrapper.vm.selectedDurationLabel).toBe('999 hours')
  })

  it('selectedUserEmail resolves the assigned user', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.selectedUserEmail).toBe('')
    wrapper.vm.formData.user_id = 'u1'
    await flushPromises()
    expect(wrapper.vm.selectedUserEmail).toBe('b@x.io')
  })

  it('availableTemplates filters by the selected interface', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.templates = [
      { id: 1, template_name: 'T1', interface_id: 5 },
      { id: 2, template_name: 'T2', interface_id: 9 },
      { id: 3, template_name: 'T3' }, // no interface => always available
    ]
    wrapper.vm.selectedInterface = { id: 5, interface_name: 'wg0' }
    await flushPromises()
    expect(wrapper.vm.availableTemplates.map((t) => t.id).sort()).toEqual([1, 3])
  })

  it('availableCertificates keeps client + non-revoked; showCertificateSelector by auth method', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.certificates = [
      { id: 1, ca_id: 7, certificate_type: 'client', expires_at: '2099-01-01T00:00:00Z' },
      { id: 2, ca_id: 7, certificate_type: 'client', expires_at: '2099-01-01T00:00:00Z', revoked_at: '2026-01-01T00:00:00Z' },
      { id: 3, ca_id: 7, certificate_type: 'server', expires_at: '2099-01-01T00:00:00Z' },
      { id: 4, ca_id: 7, certificate_type: 'client', expires_at: '2020-01-01T00:00:00Z' },
      { id: 5, ca_id: 8, certificate_type: 'client', expires_at: '2099-01-01T00:00:00Z' },
    ]
    wrapper.vm.selectedInterface = { id: 5, interface_name: 'ips0', ca_id: 7 }
    await flushPromises()
    expect(wrapper.vm.availableCertificates.map((c) => c.id)).toEqual([1])
    wrapper.vm.selectedTemplate = { auth_method: 'pubkey' }
    await flushPromises()
    expect(wrapper.vm.showCertificateSelector).toBe(true)
    wrapper.vm.selectedTemplate = { auth_method: 'psk' }
    await flushPromises()
    expect(wrapper.vm.showCertificateSelector).toBe(false)
  })

  it('label/format helpers fall back gracefully', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.getTemplateTypeLabel('nope')).toBe('nope')
    expect(wrapper.vm.getAuthMethodLabel(null)).toBe('PSK')
    expect(wrapper.vm.formatDate(null)).toBe('N/A')
    expect(wrapper.vm.formatDate('2024-01-15T00:00:00Z')).toMatch(/\d/)
  })

  it('applyTemplate maps TS, roadwarrior defaults and bypass CSV', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.applyTemplate({
      template_name: 'RW', template_type: 'roadwarrior',
      local_ts: ['10.0.0.0/24'], bypass_networks: ['172.16.0.0/12'],
    })
    expect(wrapper.vm.formData.local_ts).toBe('10.0.0.0/24')
    expect(wrapper.vm.formData.remote_address).toBe('%any')
    expect(wrapper.vm.formData.remote_ts).toBe('0.0.0.0/0')
    expect(wrapper.vm.formData.bypass_networks).toBe('172.16.0.0/12')
  })

  it('saveConnection posts the payload with computed expires_at, toasts + emits', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    apiRequest.mockResolvedValueOnce({ id: 77 })
    wrapper.vm.selectedInterface = { id: 4, interface_name: 'wg0' }
    Object.assign(wrapper.vm.formData, { connection_name: 'MyConn', remote_ts: '0.0.0.0/0', expires_in_hours: 24 })
    await wrapper.vm.saveConnection()
    await flushPromises()
    const postCall = apiRequest.mock.calls.find((c) => c[1]?.method === 'POST')
    expect(postCall[0]).toBe('/api/v1/ipsec/interfaces/4/connections')
    const body = JSON.parse(postCall[1].body)
    expect(body.connection_name).toBe('MyConn')
    expect(body.remote_ts).toEqual(['0.0.0.0/0'])
    expect(typeof body.expires_at).toBe('string')
    expect(showToast).toHaveBeenCalledWith('IPSec connection "MyConn" created successfully', 'success')
    expect(wrapper.emitted('created')).toBeTruthy()
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('sends the template\'s networks and names those that could not be stored', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    apiRequest.mockResolvedValue({ id: 77 })
    addIPSecNetworks.mockImplementation((id, networks, type) =>
      Promise.resolve(type === 'excluded' ? ['10.9.0.0/24 (overlaps)'] : []))
    wrapper.vm.selectedInterface = { id: 5, interface_name: 'ips0', interface_role: 'overlay_clients' }
    wrapper.vm.applyTemplate({ template_name: 'T', push_routes: ['10.1.0.0/16'], peer_networks: ['10.2.0.0/24'], bypass_networks: ['10.3.0.0/24'] })
    wrapper.vm.formData.connection_name = 'conn'
    wrapper.vm.formData.excluded_networks = '10.9.0.0/24'
    await wrapper.vm.saveConnection()
    const body = JSON.parse(apiRequest.mock.calls.at(-1)[1].body)
    expect(body).toMatchObject({ server_networks: ['10.1.0.0/16'], peer_networks: ['10.2.0.0/24'] })
    expect(addIPSecNetworks).toHaveBeenCalledWith(77, ['10.3.0.0/24'], 'bypass')
    expect(showToast).toHaveBeenCalledWith(expect.stringContaining('10.9.0.0/24 (overlaps)'), 'warning', 10000)
  })
})
