// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount as vtuMount, flushPromises, RouterLinkStub } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

const mount = (c, o = {}) => vtuMount(c, { ...o, global: { stubs: { RouterLink: RouterLinkStub } } })
import LiveAttackFunnelCard from './LiveAttackFunnelCard.vue'

if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}

const stats = {
  alerts: 1584, sources: 842, bans: 59, critical: 11, whitelisted: 0,
  per_minute: [{ t: '2026-12-08T16:00:00Z', count: 30 }, { t: '2026-12-08T16:01:00Z', count: 12 }],
  categories: [{ name: 'Suspicious Traffic', count: 1307 }, { name: 'Vulnerability Scanning', count: 254 }],
  agents: [{ name: 'dev', count: 631 }, { name: 'us', count: 361 }],
  signatures: [{ name: 'ET DROP Dshield Block Listed Source group 1', count: 387 }],
  ports: [{ name: 'High ports (scan)', count: 753 }, { name: 'PostgreSQL', count: 21 }],
  top_sources: [{ name: '198.51.100.7', count: 34 }, { name: '198.51.100.8', count: 17 }],
}
const first = {
  cursor: { alert: 100, ban: 10, decision: 20 },
  events: [{ id: 99, t: '2026-12-08T16:01:10Z', category: 'Suspicious Traffic', severity: 'medium', agent: 'dev', port: 4444, banned: false, whitelisted: false }],
  bans: [
    { id: 9, t: '2026-12-08T16:00:00Z', ip: '198.51.100.1', agent: 'us', reason: 'ET CINS Active Threat Intelligence', duration: '720h', origin: 'suricata' },
    { id: 19, t: '2026-12-08T16:01:00Z', ip: '198.51.100.2', agent: 'dev', reason: 'Suricata IDS Alert (severity:high): ET SCAN MySQL', duration: '4h', origin: 'crowdsec' },
  ],
  stats,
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

describe('LiveAttackFunnelCard', () => {
  it('fills the tiles from the hour statistics', async () => {
    apiRequest.mockResolvedValue(first)
    const w = mount(LiveAttackFunnelCard)
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/live/attack-funnel')
    const tiles = w.findAll('.lf-tiles .lst')
    expect(tiles[0].text()).toContain('1584')
    expect(tiles[0].text()).toContain('12 in the current minute')
    expect(tiles[2].text()).toContain('59')
    expect(tiles[3].text()).toContain('11')
    w.unmount()
  })

  it('sends the cursor on the next poll', async () => {
    vi.useFakeTimers()
    apiRequest.mockResolvedValue(first)
    const w = mount(LiveAttackFunnelCard)
    await flushPromises()
    apiRequest.mockResolvedValue({ ...first, events: [], bans: [], cursor: { alert: 101, ban: 10, decision: 20 } })
    await vi.advanceTimersByTimeAsync(5000)
    expect(apiRequest).toHaveBeenLastCalledWith('/api/v1/live/attack-funnel?alert=100&ban=10&decision=20')
    expect(w.vm.cursor.alert).toBe(101)
    w.unmount()
  })

  it('lists the newest ban first', async () => {
    apiRequest.mockResolvedValue(first)
    const w = mount(LiveAttackFunnelCard)
    await flushPromises()
    expect(w.vm.feed.map((b) => b.ip)).toEqual(['198.51.100.2', '198.51.100.1'])
    w.unmount()
  })

  it('maps alerts to their funnel path', async () => {
    apiRequest.mockResolvedValue(first)
    const w = mount(LiveAttackFunnelCard)
    await flushPromises()
    const ban = w.vm.particleFor({ source: '203.0.113.9', category: 'Vulnerability Scanning', agent: 'us', severity: 'medium', banned: true }, false)
    expect(ban.path).toEqual(['more', 'Vulnerability Scanning', 'us', 'banned'])
    expect(ban.stop).toBe(4)
    expect(ban.color).toBe('danger')
    const plain = w.vm.particleFor({ source: '198.51.100.7', category: 'Suspicious Traffic', agent: 'dev', severity: 'medium' }, false)
    expect(plain.path).toEqual(['198.51.100.7', 'Suspicious Traffic', 'dev', 'alert'])
    expect(plain.stop).toBe(3)
    expect(plain.color).toBe('warn')
    const highOnly = w.vm.particleFor({ category: 'Data Exfiltration', agent: 'dev', severity: 'critical', banned: false }, false)
    expect(highOnly.path[3]).toBe('alert')
    expect(highOnly.color).toBe('warn') // red is reserved for banned
    expect(highOnly.size).toBeGreaterThan(plain.size)
    const wl = w.vm.particleFor({ category: 'Suspicious Traffic', agent: 'dev', banned: true, whitelisted: true }, false)
    expect(wl.path[3]).toBe('whitelisted')
    expect(wl.stop).toBe(3)
    const labels = w.vm.rings(true).map((r) => [r.name, ...r.nodes.map((n) => n.label)])
    expect(labels).toEqual([['SOURCES', '198.51.100.7', '198.51.100.8', '840 more'], ['DETECTION', 'Suspicious Traffic', 'Vulnerability Scanning'],
      ['SITES', 'dev', 'us'], ['RESPONSE', 'Alert only', 'Banned', 'Whitelisted']])
    w.unmount()
  })

  it('shows the unavailable state when the request fails', async () => {
    apiRequest.mockRejectedValue(new Error('boom'))
    const w = mount(LiveAttackFunnelCard)
    await flushPromises()
    expect(w.text()).toContain('live data unavailable')
    w.unmount()
  })

  it('links the full view to the Analytics tab', async () => {
    apiRequest.mockResolvedValue(first)
    const w = mount(LiveAttackFunnelCard)
    await flushPromises()
    expect(w.findComponent(RouterLinkStub).props('to')).toBe('/analytics/live-attacks')
    w.unmount()
  })
})
