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
  client_flows: [
    { device: 'K1', name: 'Phone', protocol: 'wireguard', agent: 'dev', interface: 'wgShield1', country: 'AT', direct: false, mbps: 2.7 },
    { device: 'K2', name: 'Laptop', protocol: 'wireguard', agent: 'dev', interface: 'wgMobile1', country: '', direct: true, mbps: 1 },
    { device: 'K1', name: 'Phone', protocol: 'wireguard', agent: 'us', interface: 'wgShield1', country: 'US', direct: false, mbps: 0.2 },
    { device: 'K3', name: 'Tablet', protocol: 'amneziawg', agent: 'dev', interface: 'awgShield1', country: 'AT', direct: false, mbps: 0.004 },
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
    expect(tiles[2].text()).toContain('Active clients2') // Phone and Laptop; Tablet only keepalives
    expect(tiles[2].text()).toContain('on 3 of 3 interfaces') // tunnels between sites are not client interfaces
    expect(tiles[3].text()).toContain('of 259 reporting')
    expect(w.vm.statusText).toBe('live')
    w.unmount()
  })

  const labels = (view) => view.rings.map((r) => r.nodes.map((n) => n.label))

  it('shows every client, interface, site and exit once', async () => {
    apiRequest.mockResolvedValue(sample)
    const w = mount(LiveTrafficFunnelCard)
    await flushPromises()
    const view = w.vm.view(true)
    expect(view.rings.map((r) => r.name)).toEqual(['CLIENTS', 'INTERFACES', 'SITES', 'EXITS'])
    expect(labels(view)).toEqual([
      ['Phone', 'Laptop', 'Tablet', 'Connected sites'], // Phone is on two sites, still one client
      ['wgShield1 · dev', 'wgMobile1', 'wgShield1 · us', 'awgShield1', 'Site-to-site tunnels'],
      ['dev', 'us'],
      ['Austria', 'United States', 'Direct, no exit', 'Site-to-site'],
    ])
    expect(view.rings[0].nodes[0].value).toBe('2.9')
    expect(view.rings[0].nodes.map((n) => n.dim)).toEqual([false, false, true, false])
    expect(view.links.map((l) => l.path)).toEqual([
      ['c:K1', 'i:dev/wgShield1', 'a:dev', 'e:AT'], ['c:K2', 'i:dev/wgMobile1', 'a:dev', 'direct'],
      ['c:K1', 'i:us/wgShield1', 'a:us', 'e:US'], ['c:K3', 'i:dev/awgShield1', 'a:dev', 'e:AT'], ['s2s', 's2s', 'a:dev', 's2s'],
    ])
    w.unmount()
  })

  it('folds the smallest clients and tells apart devices of the same name', async () => {
    const client_flows = Array.from({ length: 12 }, (_, i) => ({ device: 'K' + i, name: i < 2 ? 'iPhone' : 'Client ' + i,
      protocol: 'wireguard', agent: 'dev', interface: i ? 'wgShield1' : 'wgMobile1', country: i === 3 ? '' : 'AT', direct: false, mbps: 12 - i }))
    apiRequest.mockResolvedValue({ ...sample, client_flows, flows: [] })
    const w = mount(LiveTrafficFunnelCard)
    await flushPromises()
    const [clients, , , exits] = labels(w.vm.view(true))
    expect(clients).toEqual(['iPhone · wgMobile1', 'iPhone · wgShield1', 'Client 2', 'Client 3', 'Client 4', 'Client 5', 'Client 6', '5 more'])
    expect(exits).toEqual(['Austria', 'Unknown'])
    const rest = w.vm.view(true).links.filter((l) => l.path[0] === 'more')
    expect(rest).toHaveLength(1)
    expect(rest[0].mbps).toBe(15)
    expect(labels(w.vm.view(false))[0]).toHaveLength(12) // the full view has room for all
    w.unmount()
  })

  it('keeps a browser-side history per poll', async () => {
    vi.useFakeTimers()
    apiRequest.mockResolvedValue(sample)
    const w = mount(LiveTrafficFunnelCard)
    await flushPromises()
    await vi.advanceTimersByTimeAsync(5000)
    expect(apiRequest).toHaveBeenCalledTimes(2)
    expect(w.vm.hist.clients).toEqual([2, 2])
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
