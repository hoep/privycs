// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

import LiveAttackAnalyticsTab from './LiveAttackAnalyticsTab.vue'

const response = {
  cursor: { alert: 100, ban: 10, decision: 20 },
  events: [],
  bans: [
    { id: 9, t: '2026-12-08T16:00:00Z', ip: '198.51.100.1', agent: 'us', reason: 'ET CINS Active Threat Intelligence', duration: '720h', origin: 'suricata' },
    { id: 19, t: '2026-12-08T16:01:00Z', ip: '198.51.100.2', agent: 'dev', reason: 'Suricata IDS Alert (severity:high): ET SCAN MySQL', duration: '4h', origin: 'crowdsec' },
  ],
  stats: {
    alerts: 1584, sources: 842, bans: 59, critical: 11, whitelisted: 0,
    per_minute: [{ t: '2026-12-08T16:00:00Z', count: 30 }],
    categories: [{ name: 'Suspicious Traffic', count: 1307 }],
    agents: [{ name: 'dev', count: 631 }],
    signatures: [{ name: 'ET DROP Dshield Block Listed Source group 1', count: 387 }],
    ports: [{ name: 'High ports (scan)', count: 753 }],
  },
}

beforeEach(() => {
  apiRequest.mockReset()
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null)
})
afterEach(() => vi.restoreAllMocks())

describe('LiveAttackAnalyticsTab', () => {
  it('renders signatures, services, the ban feed and agents', async () => {
    apiRequest.mockResolvedValue(response)
    const w = mount(LiveAttackAnalyticsTab)
    await flushPromises()
    const t = w.text()
    expect(t).toContain('DROP Dshield Block Listed Source group 1')
    expect(t).toContain('High ports (scan)')
    expect(t).toContain('SCAN MySQL') // CrowdSec prefix stripped
    expect(w.findAll('.lf-feed-row')[0].text()).toContain('198.51.100.2') // newest first
    expect(t).toContain('CrowdSec')
    expect(w.findAll('.lf-layout-tiles .lst')).toHaveLength(4)
    w.unmount()
  })

  it('shows empty states without data', async () => {
    apiRequest.mockResolvedValue({ cursor: {}, events: [], bans: [], stats: {} })
    const w = mount(LiveAttackAnalyticsTab)
    await flushPromises()
    expect(w.text()).toContain('No alerts in the last hour.')
    expect(w.text()).toContain('No bans in the last hour.')
    w.unmount()
  })
})
