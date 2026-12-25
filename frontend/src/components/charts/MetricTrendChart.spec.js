// @vitest-environment jsdom
/**
 * MetricTrendChart — unit tests
 *
 * Builds a single-series ECharts line option from a numeric `data` array. We
 * never render real echarts: VChart is replaced with a pass-through stub so we
 * can inspect the `:option`. The chart-theme composable is app-local and mocked
 * to fixed colors (no pinia). Real logic under test:
 *  - chartData passthrough (clone of props.data).
 *  - getColorForValue threshold ladder: critical > warning > theme primary.
 *  - yAxis fixed 0..100 scale + hidden axes.
 *  - markLine threshold rendering (present only when thresholds are set).
 *  - generateTimeLabels produces one HH:MM:SS label per data point.
 *  - the area gradient toggles with showArea.
 */
import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@/composables/useChartTheme', () => ({
  useChartTheme: () => ({
    isDarkMode: { value: false },
    currentTheme: { value: 'test' },
    themeColors: { value: ['#abcdef', '#123456', '#0a0b0c', '#fedcba'] },
    tooltipColors: {
      value: { backgroundColor: '#111', borderColor: '#222', textColor: '#fff' },
    },
  }),
}))

import MetricTrendChart from './MetricTrendChart.vue'

const VChartStub = {
  name: 'v-chart',
  props: ['option', 'theme', 'autoresize'],
  template: '<div class="vchart-stub"></div>',
}

function mountChart(props = {}) {
  return mount(MetricTrendChart, {
    props: { data: [10, 20, 30], ...props },
    global: { stubs: { Echarts: VChartStub, 'v-chart': VChartStub, VChart: VChartStub } },
  })
}

function getOption(wrapper) {
  return wrapper.findComponent(VChartStub).props('option')
}

describe('MetricTrendChart', () => {
  it('passes the numeric data array straight through to the line series', () => {
    const wrapper = mountChart({ data: [5, 15, 25] })
    const opt = getOption(wrapper)
    expect(opt.series[0].type).toBe('line')
    expect(opt.series[0].data).toEqual([5, 15, 25])
  })

  it('locks the y-axis to a 0..100 hidden scale', () => {
    const opt = getOption(mountChart())
    expect(opt.yAxis.min).toBe(0)
    expect(opt.yAxis.max).toBe(100)
    expect(opt.yAxis.show).toBe(false)
    expect(opt.xAxis.show).toBe(false)
  })

  it('uses the theme primary color for the line below any threshold', () => {
    const wrapper = mountChart({ data: [10, 20, 30] })
    const opt = getOption(wrapper)
    // Latest value 30; no thresholds set -> themeColors[0].
    expect(opt.series[0].lineStyle.color).toBe('#abcdef')
  })

  it('switches to the warning color when the latest value crosses the warning threshold', () => {
    const wrapper = mountChart({ data: [10, 85], warningThreshold: 80, criticalThreshold: 95 })
    const opt = getOption(wrapper)
    expect(opt.series[0].lineStyle.color).toBe('#F59E0B')
  })

  it('switches to the critical color when the latest value crosses the critical threshold', () => {
    const wrapper = mountChart({ data: [10, 98], warningThreshold: 80, criticalThreshold: 95 })
    const opt = getOption(wrapper)
    expect(opt.series[0].lineStyle.color).toBe('#EF4444')
  })

  it('renders one markLine per configured threshold', () => {
    const noThreshold = getOption(mountChart({ data: [1, 2] }))
    expect(noThreshold.series[0].markLine.data).toHaveLength(0)

    const bothThresholds = getOption(
      mountChart({ data: [1, 2], warningThreshold: 70, criticalThreshold: 90 })
    )
    expect(bothThresholds.series[0].markLine.data).toHaveLength(2)
    expect(bothThresholds.series[0].markLine.data[0].yAxis).toBe(70)
    expect(bothThresholds.series[0].markLine.data[1].yAxis).toBe(90)
  })

  it('emits one HH:MM:SS x-axis label per data point', () => {
    const opt = getOption(mountChart({ data: [1, 2, 3, 4] }))
    expect(opt.xAxis.data).toHaveLength(4)
    opt.xAxis.data.forEach((label) => {
      expect(label).toMatch(/^\d{2}:\d{2}:\d{2}( [AP]M)?$/)
    })
  })

  it('drops the area gradient when showArea is false', () => {
    const withArea = getOption(mountChart({ data: [1, 2], showArea: true }))
    expect(withArea.series[0].areaStyle).not.toBeNull()

    const withoutArea = getOption(mountChart({ data: [1, 2], showArea: false }))
    expect(withoutArea.series[0].areaStyle).toBeNull()
  })
})
