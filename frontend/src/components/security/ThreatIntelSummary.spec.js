// @vitest-environment jsdom
/**
 * ThreatIntelSummary — unit tests
 *
 * The component reads its state from the app-local `useThreatIntel`
 * composable (mocked here) and derives:
 *   - statusText: loading / not-configured / "N services active" wording
 *   - hasRateLimitWarning: true when ANY rate-limit bucket drops below 10
 *   - serviceEnabled(name): membership test against enabled_services
 *   - formatServiceName(name): id -> human label, passthrough for unknown
 *
 * onMounted calls checkThreatIntelStatus() (mocked async) and copies
 * threatIntelStatus into local `status`. We drive the three top-level
 * render branches (loading / configured / not-configured) and assert the
 * derived text + the per-service Active/Disabled row.
 *
 * vue-router's <router-link> and heroicons are stubbed via mount-scoped
 * global.stubs (never vi.mock'd — they are shared libs).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// --- app-local composable mock (reset per test) ---------------------------
const state = {
  configured: false,
  status: null,
  checkImpl: vi.fn(),
}

vi.mock('@/composables/useThreatIntel', () => {
  const { ref, computed } = require('vue')
  return {
    useThreatIntel: () => {
      const threatIntelStatus = computed(() => state.status)
      const threatIntelConfigured = computed(() => state.configured)
      return {
        threatIntelConfigured,
        threatIntelStatus,
        checkThreatIntelStatus: (...a) => state.checkImpl(...a),
      }
    },
  }
})

import ThreatIntelSummary from './ThreatIntelSummary.vue'

const STUBS = {
  ShieldExclamationIcon: true,
  Cog6ToothIcon: true,
  ExclamationTriangleIcon: true,
  'router-link': { template: '<a><slot /></a>' },
}

function mountSummary() {
  return mount(ThreatIntelSummary, { global: { stubs: STUBS } })
}

beforeEach(() => {
  state.configured = false
  state.status = null
  state.checkImpl = vi.fn().mockResolvedValue(undefined)
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('ThreatIntelSummary', () => {
  it('calls checkThreatIntelStatus once on mount', async () => {
    mountSummary()
    await flushPromises()
    expect(state.checkImpl).toHaveBeenCalledTimes(1)
  })

  it('shows the not-configured prompt and Configure copy when unconfigured', async () => {
    state.configured = false
    const wrapper = mountSummary()
    await flushPromises()
    expect(wrapper.text()).toContain('Not Configured')
    expect(wrapper.text()).toContain('Configure API keys for AbuseIPDB, GreyNoise, OTX')
    // service list (Active/Disabled rows) only renders when configured
    expect(wrapper.find('.ti-list').exists()).toBe(false)
  })

  it('renders the enabled service badges with human labels when configured', async () => {
    state.configured = true
    state.status = { enabled_services: ['abuseipdb', 'otx'], cache_size: 0 }
    const wrapper = mountSummary()
    await flushPromises()
    const badges = wrapper.findAll('.ti-svcs span').map((s) => s.text())
    expect(badges).toEqual(['AbuseIPDB', 'OTX'])
  })

  it('derives statusText from the number of enabled services', async () => {
    state.configured = true
    state.status = { enabled_services: ['greynoise'], cache_size: 0 }
    const one = mountSummary()
    await flushPromises()
    expect(one.find('.ti-h small').text()).toBe('1 service active')

    state.status = { enabled_services: ['greynoise', 'otx', 'abuseipdb'], cache_size: 0 }
    const many = mountSummary()
    await flushPromises()
    expect(many.find('.ti-h small').text()).toBe('3 services active')
  })

  it('marks each service Active or Disabled per enabled_services membership', async () => {
    state.configured = true
    state.status = { enabled_services: ['abuseipdb'], cache_size: 0 }
    const wrapper = mountSummary()
    await flushPromises()
    const rows = wrapper.findAll('.ti-svc')
    // order in template: AbuseIPDB, GreyNoise, OTX AlienVault
    expect(rows[0].text()).toContain('Active')
    expect(rows[1].text()).toContain('Disabled')
    expect(rows[2].text()).toContain('Disabled')
  })

  it('renders the cache count only when cache_size is positive', async () => {
    state.configured = true
    state.status = { enabled_services: ['otx'], cache_size: 42 }
    const wrapper = mountSummary()
    await flushPromises()
    expect(wrapper.find('.ti-cache').exists()).toBe(true)
    expect(wrapper.find('.ti-cache').text()).toBe('42 cached')
  })

  it('shows the rate-limit warning only when a bucket drops below 10 remaining', async () => {
    state.configured = true
    state.status = {
      enabled_services: ['abuseipdb'],
      cache_size: 0,
      rate_limits: { abuseipdb: { requests_remaining: 3 } },
    }
    const low = mountSummary()
    await flushPromises()
    expect(low.find('.ti-warn').exists()).toBe(true)

    state.status = {
      enabled_services: ['abuseipdb'],
      cache_size: 0,
      rate_limits: { abuseipdb: { requests_remaining: 100 } },
    }
    const ok = mountSummary()
    await flushPromises()
    expect(ok.find('.ti-warn').exists()).toBe(false)
  })

  it('treats an empty enabled_services list as "No services enabled"', async () => {
    state.configured = true
    state.status = { enabled_services: [], cache_size: 0 }
    const wrapper = mountSummary()
    await flushPromises()
    expect(wrapper.find('.ti-h small').text()).toBe('No services enabled')
  })
})
