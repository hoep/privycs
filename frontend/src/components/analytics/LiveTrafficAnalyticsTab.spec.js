// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

import LiveTrafficAnalyticsTab from './LiveTrafficAnalyticsTab.vue'

const sample = {
  clients_mbps: 3.79, s2s_mbps: 5.7, exits_mbps: 4.1, client_count: 2, exit_count: 259, exit_busy: 3, series_peak_mbps: 29.67,
  clients: [
    { name: 'Phone', agent: 'dev', protocol: 'wireguard', mbps: 2.7, exit: 'AT-VIE-MV-001', exit_country: 'AT', exit_linked: true },
    { name: 'Tablet', agent: 'dev', protocol: 'amneziawg', mbps: 1.09, exit: '', exit_country: '', exit_linked: false },
  ],
  ingress: [
    { name: 'wireguard', mbps: 2.7, count: 1 }, { name: 'amneziawg', mbps: 1.09, count: 1 },
    { name: 'ipsec', mbps: 0 }, { name: 'openvpn', mbps: 0 }, { name: 'site_to_site', mbps: 5.7, count: 2 },
  ],
  agents: [{ name: 'dev', mbps: 3.9 }],
  exits: [{ country: 'AT', mbps: 3.3, exits: 9, busy: 2 }],
  site_to_site: [{ name: 'Home', agent: 'site2site', mbps: 5.6 }],
  series: [],
  client_interfaces: [{ name: 'wgShield1', agent: 'dev', protocol: 'wireguard', mbps: 2.7, active_peers: 1 }],
  provider_interfaces: [{ name: 'wgVPNProviders1', agent: 'dev', mbps: 3.3, exits: 60, busy: 2 }],
  flows: [{ interface: 'wgShield1', agent: 'dev', provider: 'wgVPNProviders1', country: 'AT', mbps: 2.7 }],
}

beforeEach(() => {
  apiRequest.mockReset()
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null)
})
afterEach(() => vi.restoreAllMocks())

describe('LiveTrafficAnalyticsTab', () => {
  it('renders the live tables around the funnel', async () => {
    apiRequest.mockResolvedValue(sample)
    const w = mount(LiveTrafficAnalyticsTab)
    await flushPromises()
    const t = w.text()
    expect(t).toContain('Top clients')
    expect(t).toContain('AT-VIE-MV-001')
    expect(t).not.toContain('no exit link')
    expect(t).toContain('2 of 9 carrying traffic')
    expect(t).toContain('Client interfaces')
    expect(t).toContain('WireGuard · dev · 1 active')
    expect(t).toContain('2 of 60 exits carrying traffic')
    expect(t).toContain('Home')
    expect(w.findAll('.lf-layout-tiles .lst')).toHaveLength(4)
    expect(w.find('canvas.lf-canvas-full').exists()).toBe(true)
    w.unmount()
  })

  it('shows the unavailable state on errors', async () => {
    apiRequest.mockRejectedValue(new Error('boom'))
    const w = mount(LiveTrafficAnalyticsTab)
    await flushPromises()
    expect(w.find('.lf-live').classes()).toContain('bad')
    expect(w.text()).toContain('No client routed through an exit right now.')
    expect(w.text()).toContain('No interface reported counters.')
    w.unmount()
  })
})
