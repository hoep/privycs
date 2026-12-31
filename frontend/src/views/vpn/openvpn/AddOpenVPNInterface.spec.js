// @vitest-environment jsdom
/**
 * AddOpenVPNInterface — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - onMounted fetches existing interfaces, seeds next free port/name,
 *     and loads agents (filtered of system pseudo-agents)
 *   - usedPorts / usedNames + suggestAvailablePort / suggestAvailableInterfaceName
 *   - checkPortConflict / checkNameConflict produce warnings scoped by agent
 *   - parseServerNetwork validates CIDR and computes the client range
 *   - canProceed / isClientMode / getRoleModeLabel / getInterfaceTypeFromRole
 *   - createInterface builds a server vs client payload and navigates
 *
 * Real memory router; app-local services/composables mocked, shared libs real.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

vi.mock('@/services/openvpnApi', () => ({
  createOpenVPNInterface: vi.fn(),
  getOpenVPNCAs: vi.fn().mockResolvedValue({ cas: [{ id: 7, name: 'Office CA' }] }),
}))

vi.mock('@/config/api', () => ({
  apiRequest: vi.fn(),
}))

vi.mock('@/services/overlayApi.js', () => ({
  getProviderInterfaces: vi.fn().mockResolvedValue({ interfaces: [] }),
}))

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast }),
}))

import { createOpenVPNInterface } from '@/services/openvpnApi'
import { apiRequest } from '@/config/api'
import AddOpenVPNInterface from './AddOpenVPNInterface.vue'

const routes = [
  { path: '/vpn/openvpn/add', name: 'add', component: AddOpenVPNInterface },
  { path: '/vpn/openvpn/interfaces', name: 'list', component: { template: '<div/>' } },
]

const childStubs = {
  ThemedSelect: { template: '<div />' },
  SubnetWarning: { template: '<div />' },
  NumberInput: { template: '<input />' },
  AppListbox: { template: '<div />' },
}

// apiRequest is called for several different URLs on mount. Route by URL so
// each call resolves to a complete shape and no render path throws.
function wireApi({ existing = [], agents = [] } = {}) {
  apiRequest.mockImplementation((url) => {
    if (url === '/api/v1/openvpn/interfaces') return Promise.resolve({ interfaces: existing })
    if (url === '/api/v1/agents') return Promise.resolve(agents)
    return Promise.resolve({})
  })
}

async function mountView(opts = {}) {
  wireApi(opts)
  const router = createRouter({ history: createMemoryHistory(), routes })
  router.push('/vpn/openvpn/add')
  await router.isReady()
  const wrapper = mount(AddOpenVPNInterface, {
    global: { plugins: [router], stubs: childStubs },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('AddOpenVPNInterface', () => {
  beforeEach(() => {
    createOpenVPNInterface.mockReset()
    apiRequest.mockReset()
    showToast.mockReset()
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('seeds next free port and name from existing interfaces and filters agents', async () => {
    const { wrapper } = await mountView({
      existing: [
        { interface_name: 'ovpn0', listen_port: 1194 },
        { interface_name: 'ovpn1', listen_port: 1195 },
      ],
      // agent-host: a real agent on the gateway host (is_system_agent, connected);
      // it must stay selectable. Only the virtual pseudo-agent is dropped.
      agents: [{ id: 'agent-1' }, { id: 'agent-host', is_system_agent: true }, { id: 'privycs-system', is_system_agent: true }],
    })
    expect(wrapper.vm.formData.port).toBe(1196)
    expect(wrapper.vm.formData.interface_name).toBe('ovpn2')
    expect(wrapper.vm.agents.map((a) => a.id)).toEqual(['agent-1', 'agent-host'])
  })

  it('usedPorts / usedNames reflect existing interfaces', async () => {
    const { wrapper } = await mountView({
      existing: [{ interface_name: 'ovpn0', listen_port: 1194 }],
    })
    expect(wrapper.vm.usedPorts).toContain(1194)
    expect(wrapper.vm.usedNames).toContain('ovpn0')
  })

  it('checkPortConflict warns on a same-agent collision only', async () => {
    const { wrapper } = await mountView({
      existing: [{ interface_name: 'ovpn0', listen_port: 1194, agent_id: 'a1' }],
    })
    wrapper.vm.formData.agent_id = 'a1'
    wrapper.vm.formData.port = 1194
    wrapper.vm.checkPortConflict()
    expect(wrapper.vm.portConflictWarning).toContain('already in use')

    wrapper.vm.formData.agent_id = 'a2'
    wrapper.vm.checkPortConflict()
    expect(wrapper.vm.portConflictWarning).toBe('')
  })

  it('checkNameConflict warns when the name is taken', async () => {
    const { wrapper } = await mountView({
      existing: [{ interface_name: 'ovpn0', listen_port: 1194 }],
    })
    wrapper.vm.formData.interface_name = 'ovpn0'
    wrapper.vm.checkNameConflict()
    expect(wrapper.vm.nameConflictWarning).toContain('already in use')
    wrapper.vm.formData.interface_name = 'ovpn-free'
    wrapper.vm.checkNameConflict()
    expect(wrapper.vm.nameConflictWarning).toBe('')
  })

  it('parseServerNetwork validates format and computes a client range', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.formData.server_network = 'not-a-cidr'
    wrapper.vm.parseServerNetwork()
    expect(wrapper.vm.serverNetworkError).toContain('Invalid format')

    wrapper.vm.formData.server_network = '10.8.0.254/24'
    wrapper.vm.parseServerNetwork()
    expect(wrapper.vm.serverNetworkError).toBe('')
    expect(wrapper.vm.networkInfo.network).toBe('10.8.0.0/24')
    expect(wrapper.vm.networkInfo.clientRange).toContain('10.8.0.')
  })

  it('canProceed / isClientMode / role-mode helpers behave as written', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.currentStep = 1
    wrapper.vm.formData.interface_role = 'server'
    wrapper.vm.formData.interface_mode = 'server'
    await flushPromises()
    expect(wrapper.vm.canProceed).toBeTruthy()
    expect(wrapper.vm.getRoleModeLabel).toBe('VPN Server - Server Mode')
    expect(wrapper.vm.getInterfaceTypeFromRole('routing', 'server')).toBe('p2p')

    wrapper.vm.formData.interface_mode = 'client'
    await flushPromises()
    expect(wrapper.vm.isClientMode).toBe(true)
  })

  it('createInterface builds a server payload and navigates on success', async () => {
    const { wrapper, router } = await mountView()
    createOpenVPNInterface.mockResolvedValue({ id: 1 })
    const push = vi.spyOn(router, 'push')
    Object.assign(wrapper.vm.formData, {
      agent_id: 'agent-1',
      interface_name: 'ovpn5',
      interface_role: 'server',
      interface_mode: 'server',
      port: 1200,
      protocol: 'udp',
      server_network: '10.8.0.254/24',
      dns_servers: '1.1.1.1, 8.8.8.8',
    })
    await wrapper.vm.createInterface()
    await flushPromises()
    const payload = createOpenVPNInterface.mock.calls[0][0]
    expect(payload.listen_port).toBe(1200)
    expect(payload.push_dns).toEqual(['1.1.1.1', '8.8.8.8'])
    expect(payload.interface_type).toBe('server')
    expect(push).toHaveBeenCalledWith('/vpn/openvpn/interfaces')
  })

  it('sends an existing CA of the selected site, and none for a new CA', async () => {
    const { wrapper } = await mountView()
    createOpenVPNInterface.mockResolvedValue({ id: 1 })
    wrapper.vm.formData.agent_id = 'a1'
    await flushPromises()
    expect(wrapper.vm.caOptions.map(o => o.value)).toEqual([0, 7])
    await wrapper.vm.createInterface()
    expect(createOpenVPNInterface.mock.lastCall[0]).not.toHaveProperty('ca_id')
    wrapper.vm.formData.ca_id = 7
    await wrapper.vm.createInterface()
    expect(createOpenVPNInterface.mock.lastCall[0].ca_id).toBe(7)
  })

  it('createInterface omits server-only fields in client mode', async () => {
    const { wrapper } = await mountView()
    createOpenVPNInterface.mockResolvedValue({ id: 1 })
    Object.assign(wrapper.vm.formData, {
      agent_id: 'agent-1',
      interface_name: 'ovpn-c',
      interface_role: 'routing',
      interface_mode: 'client',
    })
    await wrapper.vm.createInterface()
    await flushPromises()
    const payload = createOpenVPNInterface.mock.calls[0][0]
    expect(payload.listen_port).toBeUndefined()
    expect(payload.tls_mode).toBeUndefined()
  })
})
