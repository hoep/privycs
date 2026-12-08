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
    expect(tiles[2].text()).toContain('2')
    expect(tiles[3].text()).toContain('of 259 reporting')
    expect(w.vm.statusText).toBe('live')
    w.unmount()
  })

  it('builds the rings from live data', async () => {
    apiRequest.mockResolvedValue(sample)
    const w = mount(LiveTrafficFunnelCard)
    await flushPromises()
    const rings = w.vm.rings()
    expect(rings[0].nodes).toEqual(['Phone', 'Tablet'])
    expect(rings[1].nodes).toEqual(['WireGuard', 'AmneziaWG', 'IPSec', 'OpenVPN', 'Site-to-site'])
    expect(rings[2].nodes).toEqual(['site2site', 'dev'])
    expect(rings[3].nodes).toEqual(['AT', 'Other exits', 'Site-to-site', 'No exit link']) // US has no busy exit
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
