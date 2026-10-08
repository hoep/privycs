// @vitest-environment jsdom
/**
 * AlertsView — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted loadAgents()/loadAlerts() merge CrowdSec + Suricata feeds
 *   - effSeverity() collapses banned/blocked rows to 'low'
 *   - severity KPI computeds (critical/high/medium/low/total) react to data
 *   - filteredAlerts honours the agent + severity filters; pagination computeds
 *   - the severity KPI cards drive selectedSeverities (click-to-filter)
 *   - evSev() maps severity -> short token; alertSid() reads the suricata sid
 *   - formatAlertTitle()/formatAlertReason() parse the Suricata scenario string
 *   - getTimeRangeMs() returns the windowed millisecond budget
 *
 * Only app-local modules are mocked: @/config/api, @/composables/useWebSocket,
 * @/composables/useGeolocation. A REAL memory vue-router is installed. Child
 * presentation components are shallow-stubbed. localStorage is cleared between
 * tests so the persisted severity/time-range refs start from defaults.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

const wsOn = vi.fn(() => () => {})
vi.mock('@/composables/useWebSocket', () => ({
  useWebSocket: () => ({ connected: { value: false }, connect: vi.fn(), disconnect: vi.fn(), on: wsOn })
}))

vi.mock('@/composables/useGeolocation', () => ({
  useGeolocation: () => ({
    geolocationAvailable: { value: false },
    checkGeolocationStatus: vi.fn().mockResolvedValue(false),
    batchLookupIPs: vi.fn().mockResolvedValue(new Map())
  })
}))

import AlertsView from './AlertsView.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', name: 'home', component: { template: '<div />' } }]
})

const stubs = {
  Menu: true, MenuButton: true, MenuItem: true, MenuItems: true,
  FlagIcon: true, GeolocationTooltip: true, ThreatCategoryBadge: true
}

// Default API responses: one agent, suricata returns two alerts of differing severity.
function setupApi() {
  apiRequest.mockImplementation((url) => {
    if (url === '/api/servers') return Promise.resolve([{ id: 'agent-a' }])
    if (url.includes('/crowdsec/alerts')) return Promise.resolve({ success: true, alerts: [] })
    if (url.includes('/suricata/alerts')) {
      return Promise.resolve({
        status: 'success',
        data: { alerts: [
          { id: 's1', signature: 'ET CINS Threat', category: 'Misc', src_ip: '1.2.3.4', timestamp: new Date().toISOString(), severity: 'critical' },
          { id: 's2', signature: 'GPL ICMP', category: 'Info', src_ip: '5.6.7.8', timestamp: new Date().toISOString(), severity: 'high' }
        ] }
      })
    }
    if (url.includes('/security-events')) return Promise.resolve({ events: [] })
    return Promise.resolve({})
  })
}

async function mountView() {
  const wrapper = mount(AlertsView, { global: { plugins: [router], stubs } })
  await flushPromises()
  return wrapper
}

describe('AlertsView.vue', () => {
  beforeEach(() => {
    localStorage.clear()
    apiRequest.mockReset()
    setupApi()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads agents and merges Suricata alerts on mount', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/servers')
    expect(wrapper.vm.agents).toEqual([{ id: 'agent-a' }])
    expect(wrapper.vm.alerts).toHaveLength(2)
    expect(wrapper.vm.alerts.map(a => a.severity).sort()).toEqual(['critical', 'high'])
  })

  it('severity KPI computeds reflect the loaded alerts', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.totalAlerts).toBe(2)
    expect(wrapper.vm.criticalAlerts).toBe(1)
    expect(wrapper.vm.highAlerts).toBe(1)
    expect(wrapper.vm.mediumAlerts).toBe(0)
  })

  it('effSeverity collapses a banned/blocked row to low', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.effSeverity({ banned: true, severity: 'critical' })).toBe('low')
    expect(wrapper.vm.effSeverity({ severity: 'High' })).toBe('high')
    expect(wrapper.vm.effSeverity({})).toBe('unknown')
  })

  it('filteredAlerts honours the agent filter', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.filteredAlerts).toHaveLength(2)
    wrapper.vm.selectedAgentId = 'nonexistent'
    await flushPromises()
    expect(wrapper.vm.filteredAlerts).toHaveLength(0)
  })

  it('severity KPI cards filter the feed and toggle back off when re-clicked', async () => {
    const wrapper = await mountView()
    const cards = wrapper.findAll('.dx-kpi.is-clickable')
    expect(cards).toHaveLength(5)

    // Card 1 owns 'critical'.
    await cards[0].trigger('click')
    expect(wrapper.vm.selectedSeverities).toEqual(['critical'])
    expect(wrapper.vm.filteredAlerts).toHaveLength(1)
    expect(cards[0].attributes('aria-pressed')).toBe('true')
    expect(cards[0].classes()).toContain('is-active')

    // Re-clicking the active card restores every severity.
    await cards[0].trigger('click')
    expect(wrapper.vm.selectedSeverities).toEqual(['critical', 'high', 'medium', 'low'])
    expect(wrapper.vm.filteredAlerts).toHaveLength(2)
    expect(cards[0].attributes('aria-pressed')).toBe('false')
  })

  it('severity KPI cards switch between each other and rewind pagination', async () => {
    const wrapper = await mountView()
    const cards = wrapper.findAll('.dx-kpi.is-clickable')

    wrapper.vm.currentPage = 2
    await cards[1].trigger('click')
    expect(wrapper.vm.selectedSeverities).toEqual(['high'])
    expect(wrapper.vm.currentPage).toBe(1)

    // Switching to another card replaces the selection rather than clearing it.
    await cards[2].trigger('click')
    expect(wrapper.vm.selectedSeverities).toEqual(['medium'])
    expect(cards[1].classes()).not.toContain('is-active')

    // The Total card is the all-sentinel: it resets back to every severity.
    await cards[4].trigger('click')
    expect(wrapper.vm.selectedSeverities).toEqual(['critical', 'high', 'medium', 'low'])
    expect(wrapper.vm.filteredAlerts).toHaveLength(2)
    expect(cards[4].attributes('aria-pressed')).toBe('true')
  })

  it('pagination computeds derive total pages and the current slice', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.totalPages).toBe(1)
    expect(wrapper.vm.paginatedAlerts).toHaveLength(2)
    expect(wrapper.vm.paginationStart).toBe(1)
    expect(wrapper.vm.paginationEnd).toBe(2)
  })

  it('evSev maps a severity string to its short feed token', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.evSev('critical')).toBe('crit')
    expect(wrapper.vm.evSev('High')).toBe('high')
    expect(wrapper.vm.evSev('medium')).toBe('med')
    expect(wrapper.vm.evSev('whatever')).toBe('low')
  })

  it('alertSid reads the suricata signature id from any known shape', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.alertSid({ _suricata: { signature_id: 2100366 } })).toBe(2100366)
    expect(wrapper.vm.alertSid({ signature_id: 42 })).toBe(42)
    expect(wrapper.vm.alertSid({})).toBeNull()
  })

  it('formatAlertTitle/formatAlertReason parse the Suricata scenario string', async () => {
    const wrapper = await mountView()
    const alert = { scenario: 'Suricata IDS Alert: ET CINS Active Threat (Severity: high, foo)' }
    expect(wrapper.vm.formatAlertTitle(alert)).toBe('Suricata IDS Alert (severity:high)')
    expect(wrapper.vm.formatAlertReason(alert)).toBe('ET CINS Active Threat (Severity: high, foo)')
    expect(wrapper.vm.formatAlertTitle({})).toBe('Unknown Alert')
  })

  it('getTimeRangeMs returns the windowed millisecond budget', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.getTimeRangeMs('1h')).toBe(60 * 60 * 1000)
    expect(wrapper.vm.getTimeRangeMs('1d')).toBe(24 * 60 * 60 * 1000)
    expect(wrapper.vm.getTimeRangeMs('bogus')).toBe(60 * 60 * 1000)
  })

  // A busy agent returns well over 50k Suricata rows for 24h. The live handler
  // used to slice the whole feed to 50000 on the first live alert, so the count
  // collapsed from ~117k to exactly 50000 seconds after every page load.
  it('a live alert never truncates a feed loaded above the live cap', async () => {
    const loaded = Array.from({ length: 60000 }, (_, i) => ({
      id: `s${i}`, signature: 'ET Test', category: 'Misc', src_ip: '1.2.3.4',
      timestamp: new Date().toISOString(), severity: 'medium'
    }))
    apiRequest.mockImplementation((url) => {
      if (url === '/api/servers') return Promise.resolve([{ id: 'agent-a' }])
      if (url.includes('/suricata/alerts')) return Promise.resolve({ status: 'success', data: { alerts: loaded } })
      if (url.includes('/security-events')) return Promise.resolve({ events: [] })
      return Promise.resolve({ success: true, alerts: [] })
    })
    const wrapper = await mountView()
    expect(wrapper.vm.alerts).toHaveLength(60000)

    const live = wsOn.mock.calls.find(c => c[0] === 'suricata_security_alert')[1]
    await live({ alert_id: 'live-1', agent_id: 'agent-a', signature: 'ET Live', src_ip: '9.9.9.9' })

    expect(wrapper.vm.alerts).toHaveLength(60000)
    expect(wrapper.vm.alerts[0].id).toBe('live-1')
    expect(wrapper.vm.totalAlerts).toBe(60000)
  })

  it('a live alert grows a feed that is below the live cap', async () => {
    const wrapper = await mountView()
    const live = wsOn.mock.calls.find(c => c[0] === 'suricata_security_alert')[1]
    await live({ alert_id: 'live-1', agent_id: 'agent-a', signature: 'ET Live', src_ip: '9.9.9.9' })
    expect(wrapper.vm.alerts).toHaveLength(3)
    expect(wrapper.vm.alerts[0].id).toBe('live-1')
  })
})
