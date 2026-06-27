// @vitest-environment jsdom
/**
 * SecurityAnalyticsTab — unit tests
 *
 * Covers the tab's pure, deterministic logic without the network layer. The
 * app-local data modules (`@/services/securityMetricsApi`,
 * `@/services/adaptiveSecurityMetricsApi`) are vi.mock'd so onMounted's
 * loadMetrics is inert. The echarts `<v-chart>` is stubbed via mount-scoped
 * global.stubs (never vi.mock'd), the chart-theme store gets a real Pinia via
 * global.plugins (not mocked), and ResizeObserver is polyfilled with
 * snapshot+restore so vue-echarts imports cleanly under jsdom.
 *
 *   - formatNumber / formatYAxis: raw / K / M thresholds
 *   - calculateSuccessRate: percentage, divide-by-zero guard
 *   - sortedAgents: numeric-aware id sort, no prop mutation
 *   - aggregatedMetrics: zero default + delta-sum aggregation
 *   - isRawData: true for table_type raw/1min
 */
import { describe, it, expect, vi, afterEach, beforeEach, beforeAll, afterAll } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'

vi.mock('@/services/securityMetricsApi', () => ({
  getLatestMetrics: vi.fn().mockResolvedValue(null),
  getBanStatistics: vi.fn().mockResolvedValue([]),
  getBanReleaseStatistics: vi.fn().mockResolvedValue([]),
}))

vi.mock('@/services/adaptiveSecurityMetricsApi', () => ({
  getAdaptiveSecurityMetricsHistory: vi.fn().mockResolvedValue({ data: [], metadata: null }),
}))

import SecurityAnalyticsTab from './SecurityAnalyticsTab.vue'

const STUBS = {
  VChart: true,
  'v-chart': true,
  // vue-echarts registers its component as `Echarts`; stub that name too so the
  // real canvas-backed chart never mounts under jsdom.
  Echarts: true,
  AppTooltip: { template: '<div><slot /></div>' },
  Menu: { template: '<div><slot /></div>' },
  MenuButton: { template: '<button><slot /></button>' },
  MenuItems: { template: '<div><slot /></div>' },
  MenuItem: { template: '<div><slot /></div>' },
}

function mountTab(props = {}) {
  return mount(SecurityAnalyticsTab, {
    // agentId is required; leave selectedAgent null so onMounted stays inert.
    props: { agentId: 'agent-1', agents: [], selectedAgent: null, ...props },
    global: { stubs: STUBS, plugins: [createPinia()] },
  })
}

let savedRO
beforeAll(() => {
  savedRO = globalThis.ResizeObserver
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
})

afterAll(() => {
  globalThis.ResizeObserver = savedRO
})

beforeEach(() => {
  localStorage.clear()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('SecurityAnalyticsTab', () => {
  it('formatNumber: raw, thousands (K) and millions (M)', () => {
    const wrapper = mountTab()
    expect(wrapper.vm.formatNumber(42)).toBe('42')
    expect(wrapper.vm.formatNumber(2500)).toBe('2.5K')
    expect(wrapper.vm.formatNumber(3_400_000)).toBe('3.4M')
  })

  it('formatYAxis: mirrors formatNumber thresholds', () => {
    const wrapper = mountTab()
    expect(wrapper.vm.formatYAxis(900)).toBe('900')
    expect(wrapper.vm.formatYAxis(1500)).toBe('1.5K')
    expect(wrapper.vm.formatYAxis(2_000_000)).toBe('2.0M')
  })

  it('calculateSuccessRate: percentage with a divide-by-zero guard', () => {
    const wrapper = mountTab()
    expect(wrapper.vm.calculateSuccessRate(0, 0)).toBe(0)
    expect(wrapper.vm.calculateSuccessRate(50, 100)).toBe(50)
    expect(wrapper.vm.calculateSuccessRate(3, 4)).toBe(75)
  })

  it('sortedAgents sorts numerically by id and does not mutate the prop', () => {
    const agents = [{ id: 'agent-10' }, { id: 'agent-2' }, { id: 'agent-1' }]
    const wrapper = mountTab({ agents })
    expect(wrapper.vm.sortedAgents.map(a => a.id)).toEqual(['agent-1', 'agent-2', 'agent-10'])
    expect(agents.map(a => a.id)).toEqual(['agent-10', 'agent-2', 'agent-1'])
  })

  it('aggregatedMetrics returns zeros when history is empty', () => {
    const wrapper = mountTab()
    expect(wrapper.vm.aggregatedMetrics).toEqual({
      alerts_generated: 0,
      events_processed_total: 0,
      processing_success_rate: 0,
      active_threats: 0,
    })
  })

  it('aggregatedMetrics sums per-minute deltas and takes max active threats', async () => {
    const wrapper = mountTab()
    wrapper.vm.metricsHistory = [
      { alerts_generated: 2, events_processed_total: 10, events_processed_ok: 8, active_threats: 5 },
      { alerts_generated: 3, events_processed_total: 10, events_processed_ok: 7, active_threats: 9 },
    ]
    await wrapper.vm.$nextTick()
    const agg = wrapper.vm.aggregatedMetrics
    expect(agg.alerts_generated).toBe(5)
    expect(agg.events_processed_total).toBe(20)
    // success rate = (8+7)/20 * 100 = 75
    expect(agg.processing_success_rate).toBe(75)
    // active_threats is a gauge -> max across the period.
    expect(agg.active_threats).toBe(9)
  })

  it('isRawData flags raw/1min table types and is false otherwise', async () => {
    const wrapper = mountTab()
    wrapper.vm.adaptiveMetadata = { table_type: '1min' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isRawData).toBe(true)
    wrapper.vm.adaptiveMetadata = { table_type: 'daily' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isRawData).toBe(false)
  })
})
