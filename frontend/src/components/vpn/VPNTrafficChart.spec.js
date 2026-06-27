// @vitest-environment jsdom
/**
 * VPNTrafficChart — unit tests
 *
 * The component is a self-contained renderer with several pure display
 * computeds/helpers: bar-mode percentage widths against a "nice rounded"
 * max, human-readable formatBytes, the line-mode SVG path generation
 * (M ... L ... and the closed area path), and the time-label derivation.
 * We assert those real branches end-to-end through the rendered DOM.
 *
 * The chartTheme store is an APP-LOCAL pinia store that transitively pulls
 * in @/config/api + echarts; we mock it (app-local only) so the test stays
 * deterministic and light. Reset in afterEach.
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@/stores/chartTheme', () => ({
  useChartThemeStore: () => ({
    getSemanticColor: (name) => (name === 'info' ? '#1111ff' : '#22cc22'),
  }),
}))

import VPNTrafficChart from './VPNTrafficChart.vue'

function mountChart(props = {}) {
  return mount(VPNTrafficChart, { props })
}

afterEach(() => {
  vi.clearAllMocks()
})

describe('VPNTrafficChart', () => {
  it('formats bytes into human-readable units in the bar labels', () => {
    // 1024 -> 1 KB, 1048576 -> 1 MB
    const wrapper = mountChart({ chartType: 'bar', bytesReceived: 1024, bytesSent: 1048576 })
    const txt = wrapper.text()
    expect(txt).toContain('1 KB')
    expect(txt).toContain('1 MB')
  })

  it('renders "0 Bytes" for zero traffic', () => {
    const wrapper = mountChart({ chartType: 'bar', bytesReceived: 0, bytesSent: 0 })
    expect(wrapper.text()).toContain('0 Bytes')
  })

  it('computes bar widths relative to a rounded max (rx 50%, tx 100%)', () => {
    // max(50,100)=100 -> magnitude 100 -> ceil(100/100)*100 = 100.
    const wrapper = mountChart({ chartType: 'bar', bytesReceived: 50, bytesSent: 100 })
    const bars = wrapper.findAll('.rounded-full > div')
    const widths = bars.map((b) => b.attributes('style'))
    expect(widths[0]).toContain('width: 50%')
    expect(widths[1]).toContain('width: 100%')
  })

  it('honours an explicit maxBytes for the percentage scale', () => {
    const wrapper = mountChart({ chartType: 'bar', bytesReceived: 25, bytesSent: 0, maxBytes: 100 })
    const firstBar = wrapper.findAll('.rounded-full > div')[0]
    expect(firstBar.attributes('style')).toContain('width: 25%')
  })

  it('renders an SVG with line + area paths in line mode', () => {
    const points = [
      { timestamp: new Date('2020-01-01T10:00:00Z'), rx: 0, tx: 100 },
      { timestamp: new Date('2020-01-01T11:00:00Z'), rx: 100, tx: 50 },
    ]
    const wrapper = mountChart({ chartType: 'line', dataPoints: points })
    const svg = wrapper.find('svg')
    expect(svg.exists()).toBe(true)
    const paths = wrapper.findAll('path').map((p) => p.attributes('d'))
    // At least one line path begins with the SVG move command.
    expect(paths.some((d) => d && d.startsWith('M '))).toBe(true)
    // The area path is a closed shape ending with Z.
    expect(paths.some((d) => d && d.trim().endsWith('Z'))).toBe(true)
  })

  it('uses the theme info/success colors for the line strokes', () => {
    const points = [
      { timestamp: new Date('2020-01-01T10:00:00Z'), rx: 10, tx: 20 },
      { timestamp: new Date('2020-01-01T11:00:00Z'), rx: 30, tx: 40 },
    ]
    const wrapper = mountChart({ chartType: 'line', dataPoints: points })
    const strokes = wrapper.findAll('path[stroke]').map((p) => p.attributes('stroke'))
    expect(strokes).toContain('#1111ff') // info
    expect(strokes).toContain('#22cc22') // success
  })

  it('renders no line/area paths when there is only flat zero data', () => {
    // maxValue 0 -> generateLinePath returns null -> no <path d> rendered.
    const points = [
      { timestamp: new Date('2020-01-01T10:00:00Z'), rx: 0, tx: 0 },
      { timestamp: new Date('2020-01-01T11:00:00Z'), rx: 0, tx: 0 },
    ]
    const wrapper = mountChart({ chartType: 'line', dataPoints: points })
    const dataPaths = wrapper.findAll('path').filter((p) => p.attributes('d'))
    expect(dataPaths.length).toBe(0)
  })

  it('shows the stats summary block only when showStats is true', () => {
    const off = mountChart({ chartType: 'bar', bytesReceived: 5, showStats: false })
    expect(off.text()).not.toContain('Total Received')

    const on = mountChart({ chartType: 'bar', bytesReceived: 5, showStats: true })
    expect(on.text()).toContain('Total Received')
    expect(on.text()).toContain('Total Sent')
  })
})
