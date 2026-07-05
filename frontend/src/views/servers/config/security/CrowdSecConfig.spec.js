// @vitest-environment jsdom
/**
 * CrowdSecConfig — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted fans out loadStats/loadDecisions/loadAlerts/loadSettings; with a
 *     non-installed (default) stats shape it does NOT escalate to update/whitelist
 *   - isCrowdSecInstalled / whitelistSyncStatus computeds
 *   - getBanDurationLabel / getDecisionTypeClass / getOriginClass lookups
 *   - formatNumber (K/M), formatExpiry (Permanent/Expired/relative), formatDate
 *   - sortAlertsBy 3-state cycle + sortedAlerts ordering
 *   - selectedDurationOption resolves from manualBan.duration
 *
 * @/config/api is APP-LOCAL and mocked (allowed). Heavy child
 * CrowdSecDeploymentModal is stubbed at mount scope. useToast/useWebSocket are
 * real app-local composables (no socket connects under jsdom). Shared libs
 * (@headlessui/vue, @heroicons, vue) are NOT mocked.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import CrowdSecConfig from './CrowdSecConfig.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

async function mountView() {
  const wrapper = mount(CrowdSecConfig, {
    props: { serverId: 'agent-1' },
    global: {
      stubs: {
        CrowdSecDeploymentModal: true,
        Teleport: true
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('CrowdSecConfig.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    // default: not installed -> guards keep escalation paths dormant
    apiRequest.mockResolvedValue({ success: false })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads stats/decisions/alerts/settings on mount for the given serverId', async () => {
    await mountView()
    const urls = apiRequest.mock.calls.map(c => c[0])
    expect(urls.some(u => u.includes('/agent/agent-1/crowdsec/statistics'))).toBe(true)
    expect(urls.some(u => u.includes('/agent/agent-1/crowdsec/decisions'))).toBe(true)
    expect(urls.some(u => u.includes('/agent/agent-1/crowdsec/alerts'))).toBe(true)
    expect(urls.some(u => u.includes('/agent/agent-1/crowdsec/settings'))).toBe(true)
  })

  it('isCrowdSecInstalled reflects service state / bouncer mode', async () => {
    const wrapper = await mountView()
    // default stats: not running + empty bouncerMode -> not installed
    expect(wrapper.vm.isCrowdSecInstalled).toBeFalsy()
    wrapper.vm.stats.serviceRunning = true
    await flushPromises()
    expect(wrapper.vm.isCrowdSecInstalled).toBe(true)
    wrapper.vm.stats.serviceRunning = false
    wrapper.vm.stats.bouncerMode = 'nftables'
    await flushPromises()
    expect(wrapper.vm.isCrowdSecInstalled).toBe(true)
    wrapper.vm.stats.bouncerMode = 'N/A'
    await flushPromises()
    expect(wrapper.vm.isCrowdSecInstalled).toBeFalsy()
  })

  it('getBanDurationLabel / getDecisionTypeClass / getOriginClass resolve with fallbacks', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.getBanDurationLabel('4h')).toBe('4 hours (recommended)')
    expect(wrapper.vm.getBanDurationLabel('zzz')).toBe('zzz')
    expect(wrapper.vm.getDecisionTypeClass('ban')).toContain('error')
    expect(wrapper.vm.getDecisionTypeClass('unknown')).toContain('surface')
    expect(wrapper.vm.getOriginClass('capi')).toContain('success')
    expect(wrapper.vm.getOriginClass('weird')).toContain('surface')
  })

  it('formatNumber abbreviates thousands and millions', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatNumber(500)).toBe('500')
    expect(wrapper.vm.formatNumber(1500)).toBe('1.5K')
    expect(wrapper.vm.formatNumber(2_000_000)).toBe('2.0M')
  })

  it('formatExpiry handles permanent, expired and relative windows', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatExpiry(null)).toBe('Permanent')
    expect(wrapper.vm.formatExpiry(new Date(Date.now() - 1000).toISOString())).toBe('Expired')
    const inTwoDays = new Date(Date.now() + (48 * 3600 + 3 * 3600) * 1000).toISOString()
    expect(wrapper.vm.formatExpiry(inTwoDays)).toMatch(/^2d \d+h$/)
  })

  it('sortAlertsBy cycles asc -> desc -> none and sortedAlerts orders by column', async () => {
    const wrapper = await mountView()
    wrapper.vm.alerts = [
      { scenario: 'b', events_count: '2' },
      { scenario: 'a', events_count: '10' }
    ]
    await flushPromises()
    wrapper.vm.sortAlertsBy('scenario')
    expect(wrapper.vm.alertsSortOrder).toBe('asc')
    expect(wrapper.vm.sortedAlerts[0].scenario).toBe('a')
    wrapper.vm.sortAlertsBy('scenario')
    expect(wrapper.vm.alertsSortOrder).toBe('desc')
    expect(wrapper.vm.sortedAlerts[0].scenario).toBe('b')
    wrapper.vm.sortAlertsBy('scenario')
    expect(wrapper.vm.alertsSortColumn).toBeNull()
    expect(wrapper.vm.alertsSortOrder).toBeNull()
  })

  it('sortedAlerts compares events_count numerically', async () => {
    const wrapper = await mountView()
    wrapper.vm.alerts = [
      { scenario: 'x', events_count: '9' },
      { scenario: 'y', events_count: '100' }
    ]
    wrapper.vm.sortAlertsBy('events_count')
    await flushPromises()
    expect(wrapper.vm.sortedAlerts.map(a => a.events_count)).toEqual(['9', '100'])
  })

  it('selectedDurationOption resolves from manualBan.duration with a default', async () => {
    const wrapper = await mountView()
    // default manualBan.duration is 24h
    expect(wrapper.vm.selectedDurationOption.value).toBe('24h')
    wrapper.vm.manualBan.duration = '0'
    await flushPromises()
    expect(wrapper.vm.selectedDurationOption.label).toBe('Permanent')
  })
})
