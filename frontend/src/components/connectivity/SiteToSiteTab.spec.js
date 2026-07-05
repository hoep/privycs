// @vitest-environment jsdom
/**
 * SiteToSiteTab — unit tests
 *
 * S2S link list + topology + edit/delete. Logic under test:
 *   - fetchLinks loads listLinksMeta, emits count-updated
 *   - kpis aggregates active/total links, distinct sites, routed subnets,
 *     avg latency and total transfer
 *   - fmtBytes / fmtMs / allSubnets format helpers
 *   - parseCIDR + editTunnelAddressError validate the edit form CIDRs
 *   - editFormValid gates Save; openEdit hydrates editForm from a link
 *   - externalSide picks the agent-less side; linksForNode resolves a node's links
 *   - topology builds a hub + spokes + one edge per link
 *
 * `@/services/siteToSiteApi` + `@/composables/useToast` are APP-LOCAL →
 * vi.mock'd, reset per-test. Child modals/selectors are leaf stubs.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const listLinksMeta = vi.fn()
const deleteLink = vi.fn()
const updateLink = vi.fn()
const toastSuccess = vi.fn()
const toastError = vi.fn()

vi.mock('@/services/siteToSiteApi', () => ({
  listLinksMeta: (...a) => listLinksMeta(...a),
  deleteLink: (...a) => deleteLink(...a),
  updateLink: (...a) => updateLink(...a),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ success: (...a) => toastSuccess(...a), error: (...a) => toastError(...a) }),
}))

import SiteToSiteTab from './SiteToSiteTab.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const leaf = (name) => ({ name, render() { return h('span') } })
const passthrough = (name) => ({
  name,
  render() { return h('div', this.$slots.default ? this.$slots.default({}) : []) },
})

const STUBS = {}
for (const n of ['Menu', 'MenuButton', 'MenuItem', 'MenuItems']) STUBS[n] = passthrough(n)
for (const n of [
  'SiteToSiteLinkWizard', 'SiteToSiteExternalLinkWizard', 'NetworkSelector',
  'ConfirmationModal', 'AppTooltip', 'NumberInput',
]) STUBS[n] = leaf(n)

function mountCmp() {
  return mount(SiteToSiteTab, { global: { stubs: STUBS } })
}

const LINKS = [
  {
    id: '1', link_name: 'AB', status: 'connected',
    site_a_agent_id: 'agent-a', site_b_agent_id: 'agent-b',
    site_a_hostname: 'agent-a', site_b_hostname: 'agent-b',
    site_a_lan_networks: ['192.168.1.0/24'], site_b_lan_networks: ['192.168.2.0/24'],
    site_a_subnet: '10.100.50.254/24', site_b_subnet: '10.100.50.253/24',
    latency_ms: 10, rx_bytes: 2048, tx_bytes: 1024, server_side: 'a',
    persistent_keepalive: 25, mtu: 1420,
  },
  {
    id: '2', link_name: 'AC', status: 'deploying',
    site_a_agent_id: 'agent-a', site_b_agent_id: '',
    site_a_hostname: 'agent-a', site_b_hostname: '',
    site_a_lan_networks: ['10.0.0.0/8'], site_b_lan_networks: [],
    site_a_subnet: '10.100.51.1/24', site_b_subnet: '10.100.51.2/24',
    latency_ms: 30, rx_bytes: 0, tx_bytes: 0,
  },
]

beforeEach(() => {
  listLinksMeta.mockReset().mockResolvedValue({ links: [], gatewayHostname: 'agent-a' })
  deleteLink.mockReset().mockResolvedValue(undefined)
  updateLink.mockReset().mockResolvedValue({})
  toastSuccess.mockReset()
  toastError.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('SiteToSiteTab', () => {
  it('fetchLinks loads meta and emits count-updated', async () => {
    listLinksMeta.mockResolvedValue({ links: LINKS, gatewayHostname: 'agent-a' })
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.links).toHaveLength(2)
    expect(wrapper.vm.gatewayHostname).toBe('agent-a')
    expect(wrapper.emitted('count-updated')).toBeTruthy()
  })

  it('kpis aggregates links, sites, subnets, latency and transfer', async () => {
    listLinksMeta.mockResolvedValue({ links: LINKS, gatewayHostname: 'agent-a' })
    const wrapper = mountCmp()
    await flushPromises()
    const k = wrapper.vm.kpis
    expect(k.totalLinks).toBe(2)
    expect(k.activeLinks).toBe(1)
    expect(k.connectedSites).toBe(2) // agent-a, agent-b (empty id ignored)
    expect(k.routedSubnets).toBe(3)
    expect(k.avgLatency).toBe(20)
    expect(k.rxTotal).toBe(2048)
    expect(k.txTotal).toBe(1024)
  })

  it('fmtBytes / fmtMs format helpers produce readable values', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.fmtBytes(0)).toBe('0 B')
    expect(wrapper.vm.fmtBytes(2048)).toBe('2.0 KB')
    expect(wrapper.vm.fmtMs(0)).toBe('—')
    expect(wrapper.vm.fmtMs(12.4)).toBe('12 ms')
  })

  it('editTunnelAddressError validates the edit form CIDR pair', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.editForm.site_a.tunnel_address = '10.100.50.254/24'
    wrapper.vm.editForm.site_b.tunnel_address = '10.100.60.253/24'
    await flushPromises()
    expect(wrapper.vm.editTunnelAddressError).toMatch(/Network addresses differ/)
    wrapper.vm.editForm.site_b.tunnel_address = '10.100.50.253/24'
    await flushPromises()
    expect(wrapper.vm.editTunnelAddressError).toBe('')
  })

  it('openEdit hydrates editForm and editFormValid follows the CIDRs', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.openEdit(LINKS[0])
    await flushPromises()
    expect(wrapper.vm.editForm.link_name).toBe('AB')
    expect(wrapper.vm.editForm.site_a.tunnel_address).toBe('10.100.50.254/24')
    expect(wrapper.vm.editForm.site_a.lan_networks_str).toBe('192.168.1.0/24')
    expect(wrapper.vm.editFormValid).toBe(true)
  })

  it('externalSide picks the agent-less side', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.externalSide(LINKS[0])).toBe('') // both have agents
    expect(wrapper.vm.externalSide(LINKS[1])).toBe('b') // site_b has no agent
  })

  it('saveEdit calls updateLink with trimmed fields and toasts success', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.openEdit(LINKS[0])
    await flushPromises()
    await wrapper.vm.saveEdit()
    await flushPromises()
    expect(updateLink).toHaveBeenCalledWith('1', expect.objectContaining({ link_name: 'AB' }))
    expect(toastSuccess).toHaveBeenCalledWith('Link updated successfully')
  })

  it('topology builds a hub, spokes and one edge per link', async () => {
    listLinksMeta.mockResolvedValue({ links: LINKS, gatewayHostname: 'agent-a' })
    const wrapper = mountCmp()
    await flushPromises()
    const topo = wrapper.vm.topology
    expect(topo.hub.name).toBe('agent-a') // gateway hostname anchors the hub
    expect(topo.edges).toHaveLength(2)
    // agent-b + the external side of link 2 => 2 spokes
    expect(topo.spokes.length).toBe(2)
  })
})
