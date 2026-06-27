// @vitest-environment jsdom
/**
 * SitesLatencyMiniChart — unit tests
 *
 * Builds a multi-series time-axis latency option from an aggregate `data` array
 * plus optional per-agent `agentSeries`. We never render real echarts: VChart is
 * a pass-through stub so we can inspect the `:option`. The chart-theme composable
 * is mocked to fixed colors (no pinia). We assert the aggregate-vs-average series
 * naming, the [timestamp, value] tuple mapping, the y-axis min/max padding across
 * ALL series, the short-name derivation, and the latency tooltip formatter.
 */
import { describe, it, expect, vi, afterEach, beforeAll } from 'vitest'
import { mount } from '@vue/test-utils'

beforeAll(() => {
  if (typeof globalThis.ResizeObserver === 'undefined') {
    globalThis.ResizeObserver = class {
      observe() {}
      unobserve() {}
      disconnect() {}
    }
  }
})

vi.mock('@/composables/useChartTheme', () => ({
  useChartTheme: () => ({
    isDarkMode: { value: false },
    currentTheme: { value: 'test' },
    themeColors: { value: ['#aa0000', '#00aa00', '#0000aa', '#aaaa00', '#aa00aa', '#00aaaa'] },
    tooltipColors: {
      value: { backgroundColor: '#111', borderColor: '#222', textColor: '#fff' },
    },
  }),
}))

import SitesLatencyMiniChart from './SitesLatencyMiniChart.vue'

const VChartStub = {
  name: 'v-chart',
  props: ['option', 'theme', 'autoresize'],
  template: '<div class="vchart-stub"></div>',
}

function mountChart(props = {}) {
  return mount(SitesLatencyMiniChart, {
    props,
    global: { stubs: { Echarts: VChartStub, 'v-chart': VChartStub, VChart: VChartStub } },
  })
}

const getOption = (w) => w.findComponent(VChartStub).props('option')

describe('SitesLatencyMiniChart', () => {
  afterEach(() => vi.restoreAllMocks())

  it('renders a single "Latency" series from the aggregate data', () => {
    const opt = getOption(mountChart({ data: [{ latency_ms: 5, timestamp: '2026-01-01T00:00:00Z' }] }))
    expect(opt.series).toHaveLength(1)
    expect(opt.series[0].name).toBe('Latency')
  })

  it('maps each aggregate point to a [timestamp, value] tuple', () => {
    const opt = getOption(mountChart({
      data: [
        { latency_ms: 12, timestamp: 't0' },
        { latency_ms: 34, timestamp: 't1' },
      ],
    }))
    expect(opt.series[0].data).toEqual([['t0', 12], ['t1', 34]])
  })

  it('falls back through latency_ms -> latency -> raw value when reading a point', () => {
    const opt = getOption(mountChart({
      data: [{ latency: 7, timestamp: 't0' }, 9],
    }))
    expect(opt.series[0].data).toEqual([['t0', 7], [undefined, 9]])
  })

  it('renames the aggregate series to "Average" and appends per-agent series', () => {
    const opt = getOption(mountChart({
      data: [{ latency_ms: 10, timestamp: 't0' }],
      agentSeries: [
        { name: 'agent-wireguard-eu-site2site', data: [{ latency_ms: 20, timestamp: 't0' }] },
      ],
    }))
    expect(opt.series).toHaveLength(2)
    expect(opt.series[0].name).toBe('Average')
    // "agent-" stripped, >2 hyphen segments -> last segment, capitalized.
    expect(opt.series[1].name).toBe('Site2site')
  })

  it('uses an explicit per-agent color when provided, else a theme color', () => {
    const opt = getOption(mountChart({
      data: [{ latency_ms: 10, timestamp: 't0' }],
      agentSeries: [
        { name: 'one', color: '#abcdef', data: [{ latency_ms: 1, timestamp: 't0' }] },
        { name: 'two', data: [{ latency_ms: 2, timestamp: 't0' }] },
      ],
    }))
    expect(opt.series[1].itemStyle.color).toBe('#abcdef')
    // Second agent (index 1) picks contrastOrder[1] = themeColors[3].
    expect(opt.series[2].itemStyle.color).toBe('#aaaa00')
  })

  it('pads the y-axis min/max across BOTH aggregate and agent values', () => {
    const opt = getOption(mountChart({
      data: [{ latency_ms: 10, timestamp: 't0' }],
      agentSeries: [{ name: 'a', data: [{ latency_ms: 110, timestamp: 't0' }] }],
    }))
    // values 10 and 110 -> range 100, padding 20 -> min 0 (clamped), max 130.
    expect(opt.yAxis.min).toBe(0)
    expect(opt.yAxis.max).toBe(130)
  })

  it('uses a default y-axis range when there is no data at all', () => {
    const opt = getOption(mountChart({ data: [] }))
    expect(opt.series).toHaveLength(0)
    expect(opt.yAxis.min).toBe(0)
    expect(opt.yAxis.max).toBe(1)
  })

  it('formats sub-millisecond latency as microseconds in the tooltip', () => {
    const opt = getOption(mountChart({ data: [{ latency_ms: 0.5, timestamp: '2026-01-01T00:00:00Z' }] }))
    const html = opt.tooltip.formatter([
      { seriesName: 'Latency', dataIndex: 0, value: ['2026-01-01T00:00:00Z', 0.5], color: '#abc' },
    ])
    expect(html).toContain('500us')
  })
})
