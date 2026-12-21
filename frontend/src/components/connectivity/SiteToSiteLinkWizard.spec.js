// @vitest-environment jsdom
/**
 * SiteToSiteLinkWizard — unit tests
 *
 * Agent-to-agent S2S quick-link wizard. Logic under test:
 *   - tunnelAddressError validates both CIDRs share a network + distinct hosts
 *   - derivedTunnelNetwork derives the network from Site A's address
 *   - availableAgentsForA/B exclude the opposite side + sort case-insensitively
 *   - canProceedStep1 / canProceedStep2 gate the wizard pages
 *   - resetState restores the form; simulateProgress marks step done/active
 *   - deploy() posts createQuickLink and seeds the progress UI
 *   - loadData pre-fills two host IPs from suggestSubnet
 *
 * `@/services/siteToSiteApi` is APP-LOCAL → vi.mock'd, reset per-test. The
 * @headlessui Menu/* + app child components are pass-through/leaf stubs (no
 * SHARED lib vi.mock'd).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const createQuickLink = vi.fn()
const getAvailableAgents = vi.fn()
const suggestSubnet = vi.fn()
const getLink = vi.fn()

vi.mock('@/services/siteToSiteApi', () => ({
  createQuickLink: (...a) => createQuickLink(...a),
  getAvailableAgents: (...a) => getAvailableAgents(...a),
  suggestSubnet: (...a) => suggestSubnet(...a),
  getLink: (...a) => getLink(...a),
}))

import SiteToSiteLinkWizard from './SiteToSiteLinkWizard.vue'

const leaf = (name) => ({ name, render() { return h('span') } })
const passthrough = (name) => ({
  name,
  render() { return h('div', this.$slots.default ? this.$slots.default({}) : []) },
})

const STUBS = {}
for (const n of ['Menu', 'MenuButton', 'MenuItem', 'MenuItems']) STUBS[n] = passthrough(n)
for (const n of ['NetworkSelector', 'NumberInput']) STUBS[n] = leaf(n)

function mountCmp(props = { isOpen: true }) {
  return mount(SiteToSiteLinkWizard, { props, global: { stubs: STUBS } })
}

beforeEach(() => {
  getAvailableAgents.mockReset().mockResolvedValue([])
  suggestSubnet.mockReset().mockResolvedValue('10.100.50.0/24')
  createQuickLink.mockReset().mockResolvedValue({ link_id: 'L1' })
  getLink.mockReset().mockResolvedValue({ status: 'deploying' })
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.useRealTimers()
})

describe('SiteToSiteLinkWizard', () => {
  it('tunnelAddressError flags mismatched networks and same host IPs', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.form.site_a.tunnel_address = '10.100.50.254/24'
    wrapper.vm.form.site_b.tunnel_address = '10.100.60.253/24'
    await flushPromises()
    expect(wrapper.vm.tunnelAddressError).toMatch(/Network addresses differ/)
    wrapper.vm.form.site_b.tunnel_address = '10.100.50.254/24'
    await flushPromises()
    expect(wrapper.vm.tunnelAddressError).toMatch(/same host IP/)
  })

  it('tunnelAddressError is empty for a valid distinct-host pair', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.form.site_a.tunnel_address = '10.100.50.254/24'
    wrapper.vm.form.site_b.tunnel_address = '10.100.50.253/24'
    await flushPromises()
    expect(wrapper.vm.tunnelAddressError).toBe('')
  })

  it('derivedTunnelNetwork derives the network from Site A', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.form.site_a.tunnel_address = '10.100.50.254/24'
    await flushPromises()
    expect(wrapper.vm.derivedTunnelNetwork).toBe('10.100.50.0/24')
  })

  it('availableAgentsForA excludes Site B and sorts case-insensitively', async () => {
    getAvailableAgents.mockResolvedValue([
      { agent_id: 'beta' }, { agent_id: 'Alpha' }, { agent_id: 'gamma' },
    ])
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.form.site_b.agent_id = 'gamma'
    await flushPromises()
    expect(wrapper.vm.availableAgentsForA.map((a) => a.agent_id)).toEqual(['Alpha', 'beta'])
  })

  it('canProceedStep1 / canProceedStep2 gate the pages', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.canProceedStep1).toBeFalsy()
    wrapper.vm.form.site_a.agent_id = 'a'
    wrapper.vm.form.site_b.agent_id = 'b'
    await flushPromises()
    expect(wrapper.vm.canProceedStep1).toBeTruthy()
    expect(wrapper.vm.canProceedStep2).toBeFalsy()
    wrapper.vm.form.link_name = 'link'
    wrapper.vm.form.site_a.tunnel_address = '10.100.50.254/24'
    wrapper.vm.form.site_b.tunnel_address = '10.100.50.253/24'
    await flushPromises()
    expect(wrapper.vm.canProceedStep2).toBeTruthy()
  })

  it('simulateProgress marks earlier steps done and the current step active', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.simulateProgress(2, 40, 'Working...')
    await flushPromises()
    expect(wrapper.vm.deploySteps[0].done).toBe(true)
    expect(wrapper.vm.deploySteps[2].active).toBe(true)
    expect(wrapper.vm.deployProgress).toBe(40)
    expect(wrapper.vm.deployLabel).toBe('Working...')
  })

  it('loadData pre-fills two distinct host IPs from the suggested subnet', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.form.site_a.tunnel_address).toBe('10.100.50.254/24')
    expect(wrapper.vm.form.site_b.tunnel_address).toBe('10.100.50.253/24')
  })

  it('deploy posts createQuickLink with parsed LAN networks and enters deploying state', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    // Fake timers keep the post-deploy setInterval poll from firing async
    // getLink calls into later tests.
    vi.useFakeTimers()
    Object.assign(wrapper.vm.form, {
      link_name: 'My Link', server_side: 'a',
      site_a: { agent_id: 'a', tunnel_address: '10.100.50.254/24', lan_networks_str: '192.168.1.0/24, 192.168.2.0/24' },
      site_b: { agent_id: 'b', tunnel_address: '10.100.50.253/24', lan_networks_str: '' },
    })
    const p = wrapper.vm.deploy()
    await Promise.resolve()
    await p
    expect(createQuickLink).toHaveBeenCalledTimes(1)
    const arg = createQuickLink.mock.calls[0][0]
    expect(arg.link_name).toBe('My Link')
    expect(arg.site_a.lan_networks).toEqual(['192.168.1.0/24', '192.168.2.0/24'])
    expect(arg.site_b.lan_networks).toEqual([])
    expect(wrapper.vm.deployStatus).toBe('deploying')
    vi.clearAllTimers()
    vi.useRealTimers()
  })
  it('reports a missing handshake after the poll window instead of success', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    vi.useFakeTimers()
    Object.assign(wrapper.vm.form, {
      link_name: 'My Link', server_side: 'a',
      site_a: { agent_id: 'a', tunnel_address: '10.100.50.254/24', lan_networks_str: '' },
      site_b: { agent_id: 'b', tunnel_address: '10.100.50.253/24', lan_networks_str: '' },
    })
    await wrapper.vm.deploy()
    // Still deploying after 60 s: keep waiting (both sides can take > 200 s).
    for (let i = 0; i < 30; i++) {
      await vi.advanceTimersByTimeAsync(2000)
    }
    expect(wrapper.vm.deployStatus).toBe('deploying')
    for (let i = 30; i < 180; i++) {
      await vi.advanceTimersByTimeAsync(2000)
    }
    expect(wrapper.vm.deployStatus).toBe('pending')
    expect(wrapper.vm.deployLabel).toMatch(/no handshake yet/)
    const steps = wrapper.vm.deploySteps
    expect(steps[steps.length - 1].done).toBe(false)
    expect(steps[0].done).toBe(true)
    expect(wrapper.emitted('created')).toBeTruthy()
    vi.clearAllTimers()
    vi.useRealTimers()
  })
})
