// @vitest-environment jsdom
/**
 * FirewallConfig — unit tests
 *
 * Logic under test (read from source, src/views/servers/config/FirewallConfig.vue):
 *   - onMounted loadConfiguration() fetches /config then /firewall_config/active, hydrating
 *     firewallConfigData (normalised rules) and activeRulesData
 *   - addIPv4Rule / removeIPv4Rule / addIPv6Rule / removeIPv6Rule mutate the rule arrays
 *   - generateRulePreview() assembles a deterministic iptables/ip6tables command string
 *   - validateConfiguration() warns when no SSH rule is present
 *   - adoptActiveRule() copies a system rule into the desired config (per ip-version)
 *   - removeActiveRule()/cancelRemoveRule() drive the confirm-modal state
 *   - confirmRemoveRule() POSTs the remove endpoint and splices the active rule out
 *
 * Only the app-local @/config/api module is mocked (never a shared lib). A REAL memory
 * vue-router is installed. The real useToast composable is harmless. ConfirmationModal /
 * AppListbox / AppTooltip children are shallow-stubbed so nothing touches unimplemented APIs.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

import FirewallConfig from './FirewallConfig.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', name: 'home', component: { template: '<div />' } }]
})

const stubs = { ConfirmationModal: true, AppListbox: true, AppTooltip: true }

// loadConfiguration() makes two calls: /config then /firewall_config/active.
function setupHappyApi() {
  apiRequest.mockImplementation((url) => {
    if (url.endsWith('/config')) {
      return Promise.resolve({
        modules: [{
          module_name: 'firewall_config',
          desired_state: {
            iptables: {
              ipv4_rules: [{ chain: 'INPUT', action: 'ACCEPT', destination_port: '22', comment: 'ssh' }],
              ipv6_rules: []
            }
          }
        }]
      })
    }
    if (url.endsWith('/active')) {
      return Promise.resolve({
        ipv4_rules: [{ chain: 'INPUT', action: 'DROP', protocol: 'tcp' }],
        ipv6_rules: [],
        read_at: '2026-01-01T00:00:00.000Z'
      })
    }
    return Promise.resolve({})
  })
}

async function mountView() {
  const wrapper = mount(FirewallConfig, {
    props: { serverId: 'agent-1' },
    global: { plugins: [router], stubs }
  })
  await flushPromises()
  return wrapper
}

describe('FirewallConfig.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    setupHappyApi()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads desired + active firewall rules on mount', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/admin/agent/agent-1/config')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/admin/agent/agent-1/config/firewall_config/active')
    expect(wrapper.vm.firewallConfigData.iptables.ipv4_rules).toHaveLength(1)
    expect(wrapper.vm.firewallConfigData.iptables.ipv4_rules[0].chain).toBe('INPUT')
    expect(wrapper.vm.activeRulesData.ipv4_rules).toHaveLength(1)
    expect(wrapper.vm.activeRulesData.last_updated).toBe('2026-01-01T00:00:00.000Z')
  })

  it('addIPv4Rule / removeIPv4Rule mutate the IPv4 array', async () => {
    const wrapper = await mountView()
    const start = wrapper.vm.firewallConfigData.iptables.ipv4_rules.length
    wrapper.vm.addIPv4Rule()
    expect(wrapper.vm.firewallConfigData.iptables.ipv4_rules).toHaveLength(start + 1)
    expect(wrapper.vm.firewallConfigData.iptables.ipv4_rules.at(-1).action).toBe('ACCEPT')
    wrapper.vm.removeIPv4Rule(start)
    expect(wrapper.vm.firewallConfigData.iptables.ipv4_rules).toHaveLength(start)
  })

  it('addIPv6Rule / removeIPv6Rule mutate the IPv6 array', async () => {
    const wrapper = await mountView()
    wrapper.vm.addIPv6Rule()
    expect(wrapper.vm.firewallConfigData.iptables.ipv6_rules).toHaveLength(1)
    wrapper.vm.removeIPv6Rule(0)
    expect(wrapper.vm.firewallConfigData.iptables.ipv6_rules).toHaveLength(0)
  })

  it('generateRulePreview assembles a deterministic command string', async () => {
    const wrapper = await mountView()
    const rule = {
      chain: 'INPUT', action: 'ACCEPT', protocol: 'tcp',
      source: '10.0.0.0/8', destination_port: '22', in_interface: 'eth0', comment: 'allow ssh'
    }
    const out = wrapper.vm.generateRulePreview(rule, 'iptables')
    expect(out).toContain('iptables -A INPUT')
    expect(out).toContain('-i eth0')
    expect(out).toContain('-p tcp')
    expect(out).toContain('-s 10.0.0.0/8')
    expect(out).toContain('--dport 22')
    expect(out).toContain('-j ACCEPT')
    expect(out).toContain('--comment "allow ssh"')
  })

  it('generateRulePreview honours the ip6tables command and omits empty fields', async () => {
    const wrapper = await mountView()
    const out = wrapper.vm.generateRulePreview({ chain: 'FORWARD', action: 'DROP' }, 'ip6tables')
    expect(out).toBe('ip6tables -A FORWARD -j DROP')
  })

  it('adoptActiveRule appends a normalised rule into the chosen ip-version', async () => {
    const wrapper = await mountView()
    const before4 = wrapper.vm.firewallConfigData.iptables.ipv4_rules.length
    wrapper.vm.adoptActiveRule({ chain: 'OUTPUT', action: 'DROP' }, 'ipv4')
    expect(wrapper.vm.firewallConfigData.iptables.ipv4_rules).toHaveLength(before4 + 1)
    const adopted = wrapper.vm.firewallConfigData.iptables.ipv4_rules.at(-1)
    expect(adopted.chain).toBe('OUTPUT')
    expect(adopted.protocol).toBe('') // normalised default
  })

  it('removeActiveRule opens the modal; cancelRemoveRule closes it without an API call', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    wrapper.vm.removeActiveRule({ chain: 'INPUT' }, 'ipv4', 0)
    expect(wrapper.vm.showRemoveModal).toBe(true)
    wrapper.vm.cancelRemoveRule()
    expect(wrapper.vm.showRemoveModal).toBe(false)
    expect(wrapper.vm.ruleToRemove).toBeNull()
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('confirmRemoveRule posts the remove endpoint and splices the active rule out', async () => {
    const wrapper = await mountView()
    wrapper.vm.removeActiveRule({ chain: 'INPUT', action: 'DROP' }, 'ipv4', 0)
    apiRequest.mockClear()
    apiRequest.mockResolvedValue({ success: true })
    await wrapper.vm.confirmRemoveRule()
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith(
      '/api/v1/admin/agent/agent-1/config/firewall_config/remove_rule',
      expect.objectContaining({ method: 'POST' })
    )
    expect(wrapper.vm.activeRulesData.ipv4_rules).toHaveLength(0)
    expect(wrapper.vm.showRemoveModal).toBe(false)
  })
})
