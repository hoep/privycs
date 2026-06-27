// @vitest-environment jsdom
/**
 * SiteLatencyChart — unit tests
 *
 * The component transforms a `history` array into ECharts series and derives
 * latency statistics (avg/max/min) that surface in the chart option's markLine
 * label and markPoint. We never render real echarts: VChart is replaced with a
 * pass-through stub so we can read the `:option` it receives. The chart-theme
 * composable is app-local, so it is mocked to stable colors (no pinia).
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'

// App-local composable mock — keeps pinia and CSS-var probing out of the test.
vi.mock('@/composables/useChartTheme', () => ({
  useChartTheme: () => ({
    currentTheme: { value: 'test' },
    themeColors: { value: ['#111111', '#222222', '#333333', '#444444'] },
    isDarkMode: { value: false },
  }),
}))

import SiteLatencyChart from './SiteLatencyChart.vue'

// Pass-through stub that records the option prop it is handed.
const VChartStub = {
  name: 'v-chart',
  props: ['option', 'theme', 'autoresize'],
  template: '<div class="vchart-stub"></div>',
}

function mountChart(history, timeRange = '1h') {
  return mount(SiteLatencyChart, {
    props: { history, timeRange },
    // vue-echarts' component is named "Echarts" at runtime; stub that so the
    // heavy real chart never renders. Template alias keys cover the binding too.
    global: { stubs: { Echarts: VChartStub, 'v-chart': VChartStub, VChart: VChartStub } },
  })
}

function getOption(wrapper) {
  return wrapper.findComponent(VChartStub).props('option')
}

const sample = [
  { timestamp: '2026-06-01T10:00:00Z', latency_ms: 10, packet_loss_percent: 0 },
  { timestamp: '2026-06-01T10:01:00Z', latency_ms: 30, packet_loss_percent: 2 },
  { timestamp: '2026-06-01T10:02:00Z', latency_ms: 20, packet_loss_percent: 1 },
]

describe('SiteLatencyChart', () => {
  afterEach(() => vi.restoreAllMocks())

  it('builds two series (Latency, Packet Loss) from history', () => {
    const opt = getOption(mountChart(sample))
    expect(opt.series.map(s => s.name)).toEqual(['Latency', 'Packet Loss'])
  })

  it('maps latency values into the Latency series data points', () => {
    const opt = getOption(mountChart(sample))
    const latencyValues = opt.series[0].data.map(p => p[1])
    expect(latencyValues).toEqual([10, 30, 20])
  })

  it('maps packet-loss values into the Packet Loss series data points', () => {
    const opt = getOption(mountChart(sample))
    const lossValues = opt.series[1].data.map(p => p[1])
    expect(lossValues).toEqual([0, 2, 1])
  })

  it('computes the average latency for the markLine label', () => {
    const opt = getOption(mountChart(sample))
    // avg of 10/30/20 = 20.00
    const markLine = opt.series[0].markLine.data[0]
    expect(markLine.yAxis).toBe(20)
    expect(markLine.label.formatter).toContain('20.00')
  })

  it('renders a zero average markLine for empty history', () => {
    const opt = getOption(mountChart([]))
    expect(opt.series[0].data).toEqual([])
    expect(opt.series[0].markLine.data[0].yAxis).toBe(0)
    expect(opt.series[0].markLine.data[0].label.formatter).toContain('0.00')
  })

  it('pulls latency-line color from the mocked theme colors', () => {
    const opt = getOption(mountChart(sample))
    // themeColors[0] is the primary latency color.
    expect(opt.series[0].lineStyle.color).toBe('#111111')
    // themeColors[3] is the packet-loss color.
    expect(opt.series[1].lineStyle.color).toBe('#444444')
  })

  it('configures a dual y-axis with packet loss capped at 100', () => {
    const opt = getOption(mountChart(sample))
    expect(opt.yAxis).toHaveLength(2)
    expect(opt.yAxis[1].max).toBe(100)
  })

  it('reacts to history prop changes by recomputing series data', async () => {
    const wrapper = mountChart(sample)
    await wrapper.setProps({
      history: [{ timestamp: '2026-06-01T11:00:00Z', latency_ms: 99, packet_loss_percent: 5 }],
    })
    const opt = getOption(wrapper)
    expect(opt.series[0].data.map(p => p[1])).toEqual([99])
    expect(opt.series[0].markLine.data[0].yAxis).toBe(99)
  })
})
