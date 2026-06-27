// @vitest-environment jsdom
/**
 * AgentConfigModal — unit tests
 *
 * Agent declarative-config editor (tabs: endpoints/system/vpn/firewall/...).
 * Logic under test:
 *   - loadConfiguration maps the API's module list into the tab data refs
 *     (sysctl object->array, string packages->{name,state}) + public endpoints
 *   - getDesiredState rebuilds the JSON per tab (sysctl array->object)
 *   - add/remove helpers mutate the structured arrays
 *   - loadProfileTemplate fills sysctl from a profile; updateProfileRecommendation
 *   - saveConfiguration posts endpoints (endpoints tab) or the module config
 *   - resolveDrift posts + reloads
 *
 * `@/config/api.js`, `@/composables/useToast`, `@/composables/useDialog` are
 * APP-LOCAL → vi.mock'd, reset per-test. The real `@/config/sysctlProfiles.js`
 * is used unmocked (pure config). @headlessui Dialog + AppListbox are stubs.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
const showToast = vi.fn()
const showConfirm = vi.fn()
const showAlert = vi.fn()

vi.mock('@/config/api.js', () => ({ apiRequest: (...a) => apiRequest(...a) }))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast: (...a) => showToast(...a) }),
}))
vi.mock('@/composables/useDialog', () => ({
  useDialog: () => ({ showConfirm: (...a) => showConfirm(...a), showAlert: (...a) => showAlert(...a) }),
}))

import AgentConfigModal from './AgentConfigModal.vue'

const leaf = (name) => ({ name, render() { return h('span') } })
const passthrough = (name) => ({
  name,
  render() { return h('div', this.$slots.default ? this.$slots.default({}) : []) },
})

const STUBS = { Teleport: true }
for (const n of ['Dialog', 'DialogPanel', 'DialogTitle', 'TransitionChild', 'TransitionRoot']) STUBS[n] = passthrough(n)
for (const n of ['AppListbox', 'NumberInput']) STUBS[n] = leaf(n)

const CONFIG_RESPONSE = {
  agent: { public_ipv4: '203.0.113.5', public_fqdn: 'edge.example.net', endpoint_preference: 'fqdn' },
  modules: [
    {
      module_name: 'system_config',
      desired_state: {
        sysctl: { 'net.ipv4.ip_forward': '1' },
        packages: ['wireguard'],
        kernel_modules: ['wireguard'],
      },
    },
    {
      module_name: 'firewall_config',
      desired_state: { iptables: { ipv4_rules: [{ chain: 'INPUT', action: 'ACCEPT', rule: '-p tcp' }], ipv6_rules: [] } },
    },
  ],
}

function mountCmp(props = { isOpen: true, agentId: 'agent-1' }) {
  return mount(AgentConfigModal, { props, global: { stubs: STUBS } })
}

beforeEach(() => {
  apiRequest.mockReset().mockImplementation((url) => {
    if (typeof url === 'string' && url.endsWith('/config')) return Promise.resolve(CONFIG_RESPONSE)
    if (typeof url === 'string' && url.endsWith('/drift')) return Promise.resolve({ drift_items: [] })
    return Promise.resolve({})
  })
  showToast.mockReset()
  showConfirm.mockReset().mockResolvedValue(true)
  showAlert.mockReset().mockResolvedValue(undefined)
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('AgentConfigModal', () => {
  it('loadConfiguration maps modules + public endpoints into the data refs', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.publicEndpoints.ipv4).toBe('203.0.113.5')
    expect(wrapper.vm.publicEndpoints.preference).toBe('fqdn')
    expect(wrapper.vm.systemConfigData.sysctl).toEqual([{ key: 'net.ipv4.ip_forward', value: '1' }])
    expect(wrapper.vm.systemConfigData.packages).toEqual([{ name: 'wireguard', state: 'present' }])
    expect(wrapper.vm.firewallConfigData.iptables.ipv4_rules).toHaveLength(1)
  })

  it('getDesiredState rebuilds the sysctl object from the array', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    const state = wrapper.vm.getDesiredState('system')
    expect(state.sysctl).toEqual({ 'net.ipv4.ip_forward': '1' })
    expect(state.packages).toEqual([{ name: 'wireguard', state: 'present' }])
  })

  it('add/remove sysctl + package helpers mutate the arrays', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.addSysctlParam()
    expect(wrapper.vm.systemConfigData.sysctl).toHaveLength(2)
    wrapper.vm.removeSysctlParam(0)
    expect(wrapper.vm.systemConfigData.sysctl).toHaveLength(1)
    wrapper.vm.addPackage()
    expect(wrapper.vm.systemConfigData.packages.at(-1)).toEqual({ name: '', state: 'present' })
  })

  it('addWireGuardInterface / addOpenVPNInstance seed default rows', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.addWireGuardInterface()
    expect(wrapper.vm.vpnConfigData.wireguard.interfaces[0].listen_port).toBe(51820)
    wrapper.vm.addOpenVPNInstance()
    expect(wrapper.vm.vpnConfigData.openvpn.instances[0].protocol).toBe('udp')
  })

  it('loadProfileTemplate fills sysctl from the selected profile and alerts', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.selectedProfile = 'small_scale'
    await wrapper.vm.loadProfileTemplate()
    await flushPromises()
    expect(wrapper.vm.systemConfigData.sysctl.length).toBeGreaterThan(0)
    expect(wrapper.vm.systemConfigData.sysctl[0]).toHaveProperty('key')
    expect(showAlert).toHaveBeenCalled()
  })

  it('updateProfileRecommendation marks the optimal vs recommended profile', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.selectedProfile = 'small_scale'
    wrapper.vm.expectedUserCount = 50
    wrapper.vm.updateProfileRecommendation()
    expect(wrapper.vm.profileRecommendation).toContain('Optimal')
  })

  it('saveConfiguration on the endpoints tab posts the endpoints payload + emits', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    apiRequest.mockClear()
    wrapper.vm.activeTab = 'endpoints'
    await wrapper.vm.saveConfiguration()
    await flushPromises()
    const call = apiRequest.mock.calls.find((c) => String(c[0]).endsWith('/endpoints'))
    expect(call[1].method).toBe('POST')
    expect(call[1].data.public_ipv4).toBe('203.0.113.5')
    expect(wrapper.emitted('configUpdated')).toBeTruthy()
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('saveConfiguration on a module tab posts the desired_state config', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    apiRequest.mockClear()
    wrapper.vm.activeTab = 'system'
    await wrapper.vm.saveConfiguration()
    await flushPromises()
    const call = apiRequest.mock.calls.find((c) => String(c[0]).endsWith('/config/system_config'))
    expect(call[1].data.desired_state.sysctl).toEqual({ 'net.ipv4.ip_forward': '1' })
    expect(call[1].data.notify_agent).toBe(true)
  })

  it('resolveDrift posts the resolution and reloads configuration', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    apiRequest.mockClear()
    await wrapper.vm.resolveDrift('d1', 'accept')
    await flushPromises()
    const call = apiRequest.mock.calls.find((c) => String(c[0]).includes('/drift/d1/resolve'))
    expect(call[1].data.resolution).toBe('accept')
  })
})
