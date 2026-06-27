// @vitest-environment jsdom
/**
 * DualMetricChart — unit tests
 *
 * Builds a two-axis ECharts option from `throughputData` / `latencyData`. We
 * never render real echarts: VChart (runtime name "Echarts") is replaced with a
 * pass-through stub so we can inspect the `:option`. The chart-theme composable
 * is app-local and mocked to fixed colors (no pinia). We assert the data
 * passthrough, the throughputType (line vs bar) switch, the dual y-axis
 * min/max scaling functions, and theme-color wiring.
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@/composables/useChartTheme', () => ({
  useChartTheme: () => ({
    isDarkMode: { value: false },
    currentTheme: { value: 'test' },
    themeColors: { value: ['#aa0000', '#00aa00', '#0000aa', '#aaaa00'] },
    tooltipColors: {
      value: { backgroundColor: '#111', borderColor: '#222', textColor: '#fff' },
    },
  }),
}))

import DualMetricChart from './DualMetricChart.vue'

const VChartStub = {
  name: 'v-chart',
  props: ['option', 'theme', 'autoresize'],
  template: '<div class="vchart-stub"></div>',
}

function mountChart(props = {}) {
  return mount(DualMetricChart, {
    props: {
      throughputData: [1, 2, 3],
      latencyData: [10, 20, 30],
      ...props,
    },
    global: { stubs: { Echarts: VChartStub, 'v-chart': VChartStub, VChart: VChartStub } },
  })
}

function getOption(wrapper) {
  return wrapper.findComponent(VChartStub).props('option')
}

describe('DualMetricChart', () => {
  afterEach(() => vi.restoreAllMocks())

  it('passes throughputData into the first series', () => {
    const opt = getOption(mountChart({ throughputData: [5, 6, 7] }))
    expect(opt.series[0].data).toEqual([5, 6, 7])
  })

  it('passes latencyData into the second series', () => {
    const opt = getOption(mountChart({ latencyData: [9, 8, 7] }))
    expect(opt.series[1].data).toEqual([9, 8, 7])
  })

  it('labels series from the throughputLabel/latencyLabel props', () => {
    const opt = getOption(mountChart({ throughputLabel: 'CPU', latencyLabel: 'Mem' }))
    expect(opt.series[0].name).toBe('CPU')
    expect(opt.series[1].name).toBe('Mem')
  })

  it('renders the throughput series as a line by default', () => {
    const opt = getOption(mountChart())
    expect(opt.series[0].type).toBe('line')
  })

  it('renders the throughput series as bars when throughputType is bar', () => {
    const opt = getOption(mountChart({ throughputType: 'bar' }))
    expect(opt.series[0].type).toBe('bar')
    // boundaryGap follows the bar mode on the x-axis.
    expect(opt.xAxis.boundaryGap).toBe(true)
  })

  it('wires theme colors into the two series', () => {
    const opt = getOption(mountChart())
    expect(opt.series[0].lineStyle.color).toBe('#aa0000') // themeColors[0]
    expect(opt.series[1].lineStyle.color).toBe('#aaaa00') // themeColors[3]
  })

  it('configures two y-axes whose max scales 10% above the data max', () => {
    const opt = getOption(mountChart())
    expect(opt.yAxis).toHaveLength(2)
    // max() multiplies the observed max by 1.1.
    expect(opt.yAxis[0].max({ max: 100 })).toBeCloseTo(110)
    // min() clamps to 0 when the observed min is not positive.
    expect(opt.yAxis[0].min({ min: 0 })).toBe(0)
    expect(opt.yAxis[0].min({ min: 50 })).toBeCloseTo(45)
  })

  it('disables animation to avoid the bar grow-from-zero replay', () => {
    const opt = getOption(mountChart())
    expect(opt.animation).toBe(false)
  })

  it('reacts to data prop changes by updating series data', async () => {
    const wrapper = mountChart()
    await wrapper.setProps({ throughputData: [42], latencyData: [99] })
    const opt = getOption(wrapper)
    expect(opt.series[0].data).toEqual([42])
    expect(opt.series[1].data).toEqual([99])
  })
})
