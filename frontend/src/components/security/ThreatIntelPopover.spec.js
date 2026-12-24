// @vitest-environment jsdom
/**
 * ThreatIntelPopover — unit tests
 *
 * The component's portable logic lives in setup() helpers and the
 * loadThreatData() flow, both driven through the app-local `useThreatIntel`
 * composable (vi.mock'd here):
 *   - getRiskIcon(level): maps risk levels to the correct heroicon component
 *     (critical/high share one, medium/low/unknown each differ)
 *   - formatDate(str): localized string, 'N/A' for empty, passthrough on
 *     an unparseable value
 *   - loadThreatData(): checks config first; when configured it calls
 *     lookupIP(ip) and stores the result; guarded so it only runs once
 *   - autoLoad prop triggers loadThreatData on mount
 *
 * Headless UI Popover and heroicons are stubbed via mount-scoped
 * global.stubs (shared libs — never vi.mock'd). Only useThreatIntel
 * (app-local) is vi.mock'd, reset per test.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const ti = {
  configured: false,
  lookupIP: vi.fn(),
  checkThreatIntelStatus: vi.fn(),
}

vi.mock('@/composables/useThreatIntel', () => {
  const { computed } = require('vue')
  return {
    useThreatIntel: () => ({
      threatIntelConfigured: computed(() => ti.configured),
      lookupIP: (...a) => ti.lookupIP(...a),
      checkThreatIntelStatus: (...a) => ti.checkThreatIntelStatus(...a),
      getRiskLevelClass: () => 'risk-class',
      getRiskLevelLabel: (lvl) => `LBL:${lvl}`,
    }),
  }
})

import ThreatIntelPopover from './ThreatIntelPopover.vue'

// Marker stubs so we can identify which heroicon getRiskIcon returns.
const stub = (name) => ({ name, template: `<svg data-icon="${name}" />` })
const STUBS = {
  Popover: { template: '<div><slot :open="false" /></div>' },
  PopoverButton: { template: '<button><slot /></button>' },
  PopoverPanel: { template: '<div><slot :close="() => {}" /></div>' },
  ChevronDownIcon: stub('ChevronDownIcon'),
  ShieldExclamationIcon: stub('ShieldExclamationIcon'),
  ExclamationCircleIcon: stub('ExclamationCircleIcon'),
  ExclamationTriangleIcon: stub('ExclamationTriangleIcon'),
  InformationCircleIcon: stub('InformationCircleIcon'),
  CheckCircleIcon: stub('CheckCircleIcon'),
  ClockIcon: stub('ClockIcon'),
  ArrowPathIcon: stub('ArrowPathIcon'),
}

function mountPopover(props = {}) {
  return mount(ThreatIntelPopover, {
    props: { ip: '198.51.100.1', ...props },
    global: { stubs: STUBS },
  })
}

beforeEach(() => {
  ti.configured = false
  ti.lookupIP = vi.fn().mockResolvedValue(null)
  ti.checkThreatIntelStatus = vi.fn().mockResolvedValue(undefined)
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('ThreatIntelPopover', () => {
  it('renders the IP address in the trigger', () => {
    const wrapper = mountPopover({ ip: '203.0.113.5' })
    expect(wrapper.text()).toContain('203.0.113.5')
  })

  it('getRiskIcon returns the same component for critical and high', () => {
    const wrapper = mountPopover()
    // heroicons compile to anonymous render fns; assert by reference identity.
    expect(wrapper.vm.getRiskIcon('critical')).toBe(wrapper.vm.getRiskIcon('high'))
  })

  it('getRiskIcon maps medium/low/unknown to mutually distinct components', () => {
    const wrapper = mountPopover()
    const medium = wrapper.vm.getRiskIcon('medium')
    const low = wrapper.vm.getRiskIcon('low')
    const unknown = wrapper.vm.getRiskIcon('whatever')
    const critical = wrapper.vm.getRiskIcon('critical')
    const set = new Set([medium, low, unknown, critical])
    // four risk buckets -> four different icon components
    expect(set.size).toBe(4)
  })

  it('formatDate returns N/A for empty and a localized string otherwise', () => {
    const wrapper = mountPopover()
    expect(wrapper.vm.formatDate(undefined)).toBe('N/A')
    expect(wrapper.vm.formatDate('')).toBe('N/A')
    const out = wrapper.vm.formatDate('2026-03-04T05:06:07Z')
    expect(out).toBe(new Date('2026-03-04T05:06:07Z').toLocaleString())
  })

  it('does not auto-load when autoLoad is unset', async () => {
    mountPopover()
    await flushPromises()
    expect(ti.checkThreatIntelStatus).not.toHaveBeenCalled()
    expect(ti.lookupIP).not.toHaveBeenCalled()
  })

  it('autoLoad checks status but skips lookup when unconfigured', async () => {
    ti.configured = false
    mountPopover({ autoLoad: true })
    await flushPromises()
    expect(ti.checkThreatIntelStatus).toHaveBeenCalledTimes(1)
    expect(ti.lookupIP).not.toHaveBeenCalled()
  })

  it('autoLoad performs the lookup and stores the result when configured', async () => {
    ti.configured = true
    ti.lookupIP = vi.fn().mockResolvedValue({ ip: '198.51.100.1', risk_score: 80, risk_level: 'high' })
    const wrapper = mountPopover({ autoLoad: true })
    await flushPromises()
    expect(ti.lookupIP).toHaveBeenCalledWith('198.51.100.1')
    expect(wrapper.vm.threatData.risk_score).toBe(80)
  })

  it('shows why a lookup failed and tries again on the next click', async () => {
    ti.configured = true
    ti.lookupIP.mockRejectedValueOnce(new Error('HTTP 502: AbuseIPDB: rate limit reached'))
    const wrapper = mountPopover({ autoLoad: true })
    await flushPromises()
    expect(wrapper.text()).toContain('AbuseIPDB: rate limit reached')
    ti.lookupIP.mockResolvedValueOnce({
      ip: '1.2.3.4', risk_score: 0, risk_level: 'low', queried_at: new Date().toISOString(),
      otx_queried: true, service_errors: { otx: 'invalid API key' }
    })
    await wrapper.vm.loadThreatData()
    await flushPromises()
    expect(wrapper.text()).toContain('invalid API key')
  })

  it('loadThreatData is guarded so a second call is a no-op', async () => {
    ti.configured = true
    ti.lookupIP = vi.fn().mockResolvedValue({ ip: '198.51.100.1', risk_score: 10, risk_level: 'low' })
    const wrapper = mountPopover({ autoLoad: true })
    await flushPromises()
    expect(ti.lookupIP).toHaveBeenCalledTimes(1)
    await wrapper.vm.loadThreatData()
    await flushPromises()
    expect(ti.lookupIP).toHaveBeenCalledTimes(1)
  })
})
