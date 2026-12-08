// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount as vtuMount, flushPromises, RouterLinkStub } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

const mount = (c, o = {}) => vtuMount(c, { ...o, global: { stubs: { RouterLink: RouterLinkStub } } })
import LiveTrafficFunnelCard from './LiveTrafficFunnelCard.vue'

if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}

const sample = {
  clients_mbps: 3.79, s2s_mbps: 5.7, exits_mbps: 4.1, client_count: 2, exit_count: 259, exit_busy: 3, series_peak_mbps: 29.67,
  clients: [
    { name: 'Phone', agent: 'dev', interface: 'wgShield1', protocol: 'wireguard', mbps: 2.7, exit: 'AT-VIE-MV-001', exit_country: 'AT', exit_linked: true },
    { name: 'Tablet', agent: 'dev', interface: 'awgShield1', protocol: 'amneziawg', mbps: 1.09, exit: '', exit_country: '', exit_linked: false },
  ],
  ingress: [
    { name: 'wireguard', mbps: 2.7, count: 1 }, { name: 'amneziawg', mbps: 1.09, count: 1 },
    { name: 'ipsec', mbps: 0 }, { name: 'openvpn', mbps: 0 }, { name: 'site_to_site', mbps: 5.7, count: 2 },
  ],
  agents: [{ name: 'site2site', mbps: 5.6 }, { name: 'dev', mbps: 3.9 }],
  exits: [{ country: 'AT', mbps: 3.3, exits: 9, busy: 2 }, { country: 'US', mbps: 0.08, exits: 51, busy: 0 }],
  site_to_site: [{ name: 'Home', agent: 'site2site', mbps: 5.6 }],
  series: [{ t: '2026-12-08T16:00:00Z', clients_mbps: 1, s2s_mbps: 4 }, { t: '2026-12-08T16:01:00Z', clients_mbps: 2, s2s_mbps: 5 }],
  client_interfaces: [
    { name: 'wgRouter1', agent: 'dev', protocol: 'site_to_site', mbps: 5.6, active_peers: 2 },
    { name: 'wgShield1', agent: 'dev', protocol: 'wireguard', mbps: 2.7, active_peers: 1 },
    { name: 'wgShield1', agent: 'us', protocol: 'wireguard', mbps: 0.2, active_peers: 1 },
    { name: 'awgShield1', agent: 'dev', protocol: 'amneziawg', mbps: 0.004, active_peers: 0 },
  ],
  provider_interfaces: [
    { name: 'wgVPNProviders1', agent: 'dev', mbps: 3.3, exits: 60, busy: 2 },
    { name: 'wgVPNProviders4', agent: 'us', mbps: 0.05, exits: 50, busy: 0 },
  ],
  flows: [
    { interface: 'wgRouter1', agent: 'dev', provider: 'site_to_site', country: '', mbps: 5.6 },
    { interface: 'wgShield1', agent: 'dev', provider: 'wgVPNProviders1', country: 'AT', mbps: 2.7 },
    { interface: 'wgShield1', agent: 'us', provider: 'other', country: 'US', mbps: 0.2 },
    { interface: 'awgShield1', agent: 'dev', provider: 'direct', country: '', mbps: 0.004 },
  ],
}

beforeEach(() => {
  apiRequest.mockReset()
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null)
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.useRealTimers()
  document.body.innerHTML = ''
})

describe('LiveTrafficFunnelCard', () => {
  it('polls the live endpoint and fills the tiles', async () => {
    apiRequest.mockResolvedValue(sample)
    const w = mount(LiveTrafficFunnelCard, { attachTo: document.body })
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/live/traffic-funnel')
    const tiles = w.findAll('.lf-tiles .lst')
    expect(tiles).toHaveLength(4)
    expect(tiles[0].text()).toContain('3.79')
    expect(tiles[1].text()).toContain('5.7')
    expect(tiles[2].text()).toContain('3') // three interfaces above keepalive
    expect(tiles[2].text()).toContain('of 4 client interfaces')
    expect(tiles[3].text()).toContain('of 259 reporting')
    expect(w.vm.statusText).toBe('live')
    w.unmount()
  })

  it('builds the rings from live data', async () => {
    apiRequest.mockResolvedValue(sample)
    const w = mount(LiveTrafficFunnelCard)
    await flushPromises()
    const rings = w.vm.rings()
    // the same interface name on two agents is labelled with its agent
    expect(rings[0].nodes).toEqual(['wgRouter1', 'wgShield1@dev', 'wgShield1@us', 'awgShield1'])
    expect(rings[1].nodes).toEqual(['site2site', 'dev'])
    expect(rings[2].nodes).toEqual(['wgVPNProviders1', 'Direct', 'Site-to-site']) // idle provider hidden
    expect(rings[3].nodes).toEqual(['AT', 'Other']) // US has no busy exit
    const r3 = rings[3].nodes
    expect(w.vm.flowPath(sample.flows[1], r3)).toEqual(['wgShield1@dev', 'dev', 'wgVPNProviders1', 'AT'])
    expect(w.vm.flowPath(sample.flows[0], r3)).toEqual(['wgRouter1', 'dev', 'Site-to-site', null])
    expect(w.vm.flowPath(sample.flows[2], r3)).toEqual(['wgShield1@us', 'us', null, 'Other'])
    expect(w.vm.flowPath(sample.flows[3], r3)).toEqual(['awgShield1', 'dev', 'Direct', null])
    w.unmount()
  })

  it('keeps a browser-side history per poll', async () => {
    vi.useFakeTimers()
    apiRequest.mockResolvedValue(sample)
    const w = mount(LiveTrafficFunnelCard)
    await flushPromises()
    await vi.advanceTimersByTimeAsync(5000)
    expect(apiRequest).toHaveBeenCalledTimes(2)
    expect(w.vm.hist.ifaces).toEqual([3, 3])
    w.unmount()
  })

  it('shows the unavailable state when the request fails', async () => {
    apiRequest.mockRejectedValue(new Error('boom'))
    const w = mount(LiveTrafficFunnelCard)
    await flushPromises()
    expect(w.find('.lf-live').classes()).toContain('bad')
    expect(w.text()).toContain('live data unavailable')
    w.unmount()
  })

  it('links the full view to the Analytics tab', async () => {
    apiRequest.mockResolvedValue(sample)
    const w = mount(LiveTrafficFunnelCard)
    await flushPromises()
    expect(w.findComponent(RouterLinkStub).props('to')).toBe('/analytics/live-traffic')
    w.unmount()
  })
})
