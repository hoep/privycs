// @vitest-environment jsdom
/**
 * AddIPSecInterface — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - onMounted fetches agents (filtered of system pseudo-agents), CAs and,
 *     when CAs exist, certificates
 *   - canProceed gates each wizard step (basic / network / auth)
 *   - nextStep advances only when canProceed and below the last step
 *   - getTypeLabel / getAuthLabel map values to display labels
 *   - createInterface builds the payload (splits comma lists, includes
 *     auth-method-specific fields) and navigates on success
 *   - a createInterface rejection surfaces a toast error and clears `creating`
 *
 * Real memory router; app-local services/composables mocked, shared libs real.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

vi.mock('@/services/ipsecApi', () => ({
  createIPSecInterface: vi.fn(),
  getIPSecCAs: vi.fn(),
  getIPSecCertificates: vi.fn(),
}))

vi.mock('@/config/api', () => ({
  apiRequest: vi.fn(),
}))

const toastSuccess = vi.fn()
const toastError = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ success: toastSuccess, error: toastError, showToast: vi.fn() }),
}))

import { createIPSecInterface, getIPSecCAs, getIPSecCertificates } from '@/services/ipsecApi'
import { apiRequest } from '@/config/api'
import AddIPSecInterface from './AddIPSecInterface.vue'

const routes = [
  { path: '/vpn/ipsec/add', name: 'add', component: AddIPSecInterface },
  { path: '/vpn/ipsec/interfaces', name: 'list', component: { template: '<div/>' } },
]

const childStubs = {
  AppListbox: { template: '<div class="listbox-stub" />' },
  SubnetWarning: { template: '<div />' },
  NumberInput: { template: '<input />' },
  AppSwitch: { template: '<div />' },
  AppRadioGroup: { template: '<div />' },
  HelpTooltip: { template: '<span />' },
  StrongSwanIcon: { template: '<span />' },
}

async function mountView({ agents = [], cas = [] } = {}) {
  apiRequest.mockResolvedValue(agents)
  getIPSecCAs.mockResolvedValue({ cas })
  getIPSecCertificates.mockResolvedValue({ certificates: [] })
  const router = createRouter({ history: createMemoryHistory(), routes })
  router.push('/vpn/ipsec/add')
  await router.isReady()
  const wrapper = mount(AddIPSecInterface, {
    global: { plugins: [router], stubs: childStubs },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('AddIPSecInterface', () => {
  beforeEach(() => {
    createIPSecInterface.mockReset()
    getIPSecCAs.mockReset()
    getIPSecCertificates.mockReset()
    apiRequest.mockReset()
    toastSuccess.mockReset()
    toastError.mockReset()
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('loads agents on mount and filters out the system pseudo-agent', async () => {
    const { wrapper } = await mountView({
      agents: [
        { id: 'agent-1' },
        { id: 'agent-host', is_system_agent: true },
        { id: 'privycs-system', is_system_agent: true },
        { id: 'system-agent' },
      ],
    })
    // agent-host is a real agent on the gateway host and must stay selectable.
    expect(wrapper.vm.agents.map((a) => a.id)).toEqual(['agent-1', 'agent-host'])
  })

  it('fetches certificates only when CAs exist', async () => {
    await mountView({ cas: [] })
    expect(getIPSecCertificates).not.toHaveBeenCalled()
    await mountView({ cas: [{ id: 1 }] })
    expect(getIPSecCertificates).toHaveBeenCalledWith(1)
  })

  it('canProceed gates the basic step on agent + name + type', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.canProceed).toBeFalsy()
    wrapper.vm.formData.agent_id = 'agent-1'
    wrapper.vm.formData.interface_name = 'vpn0'
    await flushPromises()
    expect(wrapper.vm.canProceed).toBeTruthy()
  })

  it('canProceed on the network step: road warrior needs its address, site-to-site its peer', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.currentStep = 1
    wrapper.vm.formData.interface_type = 'roadwarrior'
    wrapper.vm.formData.address = ''
    wrapper.vm.formData.remote_addrs = ''
    await flushPromises()
    expect(wrapper.vm.canProceed).toBe(false)
    // Clients connect from anywhere: no remote address is required.
    wrapper.vm.formData.address = '10.12.0.254/24'
    await flushPromises()
    expect(wrapper.vm.canProceed).toBe(true)

    wrapper.vm.formData.interface_type = 'site_to_site'
    await flushPromises()
    expect(wrapper.vm.canProceed).toBe(false)
    wrapper.vm.formData.remote_addrs = '203.0.113.1'
    await flushPromises()
    expect(wrapper.vm.canProceed).toBe(true)
  })

  it('canProceed enforces auth-method-specific requirements', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.currentStep = 2
    wrapper.vm.formData.auth_method = 'psk'
    wrapper.vm.formData.local_id = 'me@x.com'
    wrapper.vm.formData.psk = ''
    await flushPromises()
    expect(wrapper.vm.canProceed).toBe(false)
    wrapper.vm.formData.psk = 'a-very-long-shared-secret-string-32x'
    await flushPromises()
    expect(wrapper.vm.canProceed).toBe(true)
  })

  it('nextStep advances only while canProceed and below the last step', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.nextStep()
    expect(wrapper.vm.currentStep).toBe(0) // blocked: form empty
    wrapper.vm.formData.agent_id = 'agent-1'
    wrapper.vm.formData.interface_name = 'vpn0'
    await flushPromises()
    wrapper.vm.nextStep()
    expect(wrapper.vm.currentStep).toBe(1)
  })

  it('getTypeLabel and getAuthLabel map known + unknown values', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.getTypeLabel('roadwarrior')).toBe('Road Warrior')
    expect(wrapper.vm.getTypeLabel('site_to_site')).toBe('Site-to-Site')
    expect(wrapper.vm.getTypeLabel('mystery')).toBe('mystery')
    expect(wrapper.vm.getAuthLabel('psk')).toBe('Pre-Shared Key (PSK)')
    expect(wrapper.vm.getAuthLabel('eap-tls')).toBe('EAP-TLS')
    expect(wrapper.vm.getAuthLabel('weird')).toBe('weird')
  })

  it('createInterface builds a split payload and navigates on success', async () => {
    const { wrapper, router } = await mountView()
    createIPSecInterface.mockResolvedValue({ id: 1 })
    const push = vi.spyOn(router, 'push')
    Object.assign(wrapper.vm.formData, {
      agent_id: 'agent-1',
      interface_name: 'vpn0',
      interface_type: 'roadwarrior',
      auth_method: 'psk',
      local_id: 'me@x.com',
      psk: 'secret',
      remote_addrs: 'a.example.com, b.example.com',
      local_ts: '10.0.0.0/24',
    })
    await wrapper.vm.createInterface()
    await flushPromises()
    const payload = createIPSecInterface.mock.calls[0][0]
    expect(payload.remote_addrs).toEqual(['a.example.com', 'b.example.com'])
    expect(payload.local_ts).toEqual(['10.0.0.0/24'])
    expect(payload.psk).toBe('secret')
    expect(toastSuccess).toHaveBeenCalled()
    expect(push).toHaveBeenCalledWith('/vpn/ipsec/interfaces')
  })

  it('labels certificates with their CA name (the API has no issuer_cn)', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.formData.auth_method = 'pubkey'
    wrapper.vm.currentStep = 2
    wrapper.vm.certificates = [{ id: 7, common_name: 'vpn.example', ca_name: 'Office CA' }]
    await flushPromises()
    expect(wrapper.html()).not.toContain('undefined')
  })

  it('createInterface sends the certificate and CA under the API field names', async () => {
    const { wrapper } = await mountView()
    createIPSecInterface.mockResolvedValue({ id: 1 })
    Object.assign(wrapper.vm.formData, {
      agent_id: 'agent-1',
      interface_name: 'ips0',
      interface_type: 'roadwarrior',
      auth_method: 'pubkey',
      local_id: 'vpn.example',
      local_cert_id: 7,
      ca_cert_id: 3,
      address: '10.12.0.254/24',
    })
    await wrapper.vm.createInterface()
    await flushPromises()
    const payload = createIPSecInterface.mock.calls[0][0]
    expect(payload.local_cert_id).toBe(7)
    expect(payload.ca_id).toBe(3)
    expect(payload.ca_cert_id).toBeUndefined()
  })

  it('createInterface surfaces an error toast and clears creating on failure', async () => {
    const { wrapper } = await mountView()
    createIPSecInterface.mockRejectedValue(new Error('nope'))
    wrapper.vm.formData.agent_id = 'agent-1'
    wrapper.vm.formData.interface_name = 'vpn0'
    wrapper.vm.formData.local_id = 'me@x.com'
    await wrapper.vm.createInterface()
    await flushPromises()
    expect(toastError).toHaveBeenCalled()
    expect(wrapper.vm.creating).toBe(false)
  })
})
