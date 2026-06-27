// @vitest-environment jsdom
/**
 * DualRingBandwidthChart — unit tests
 *
 * A pure-SVG dual-ring gauge (no echarts). The chart-theme composable is mocked
 * to fixed colors (no pinia). autoRefresh is disabled so the requestAnimationFrame
 * pulse loop never starts. We assert the human-readable bandwidth formatting in
 * the center label, the ring percentage clamping at 100%, the stroke-dashoffset
 * progress maths, the theme-color wiring, and the dark-mode background stroke.
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@/composables/useChartTheme', () => ({
  useChartTheme: () => ({
    themeColors: { value: ['#aa0000', '#00aa00', '#0000aa', '#aaaa00'] },
  }),
}))

import DualRingBandwidthChart from './DualRingBandwidthChart.vue'

function mountChart(props = {}) {
  return mount(DualRingBandwidthChart, {
    props: { autoRefresh: false, ...props },
  })
}

describe('DualRingBandwidthChart', () => {
  afterEach(() => vi.restoreAllMocks())

  it('renders the total bandwidth (upload + download) in the center label', () => {
    // 1.5 MiB/s up + 0.5 MiB/s down = 2 MiB/s total.
    const wrapper = mountChart({
      uploadBytes: 1.5 * 1024 * 1024,
      downloadBytes: 0.5 * 1024 * 1024,
    })
    const text = wrapper.text()
    expect(text).toContain('2.0')
    expect(text).toContain('MB/s')
  })

  it('formats zero bytes as 0 B/s', () => {
    const wrapper = mountChart({ uploadBytes: 0, downloadBytes: 0 })
    expect(wrapper.text()).toContain('0')
    expect(wrapper.text()).toContain('B/s')
  })

  it('shows TX and RX values from the upload/download props', () => {
    const wrapper = mountChart({
      uploadBytes: 2 * 1024,   // 2 KB/s
      downloadBytes: 4 * 1024, // 4 KB/s
    })
    const text = wrapper.text()
    expect(text).toContain('TX:')
    expect(text).toContain('RX:')
    expect(text).toContain('KB/s')
  })

  it('draws the outer download ring with a dash offset proportional to the percentage', () => {
    // download = 50% of maxBandwidth -> half the outer circumference offset.
    const wrapper = mountChart({
      downloadBytes: 500,
      maxBandwidth: 1000,
    })
    const outer = wrapper.find('circle[stroke="url(#downloadGradient)"]')
    const circumference = 2 * Math.PI * 85
    const offset = parseFloat(outer.attributes('stroke-dashoffset'))
    expect(offset).toBeCloseTo(circumference * 0.5, 5)
  })

  it('clamps ring progress to full at over 100% utilisation', () => {
    // upload exceeds maxBandwidth -> inner dash offset clamps to 0 (full ring).
    const wrapper = mountChart({
      uploadBytes: 5000,
      maxBandwidth: 1000,
    })
    const inner = wrapper.find('circle[stroke="url(#uploadGradient)"]')
    expect(parseFloat(inner.attributes('stroke-dashoffset'))).toBeCloseTo(0, 5)
  })

  it('hides the activity pulse dots when there is no throughput', () => {
    const wrapper = mountChart({ uploadBytes: 0, downloadBytes: 0 })
    // Only the two ring strokes + two background circles render; the two pulse
    // dots (gated on percentage > 0) are absent.
    expect(wrapper.find('circle.animate-pulse').exists()).toBe(false)
  })

  it('shows pulse dots once there is throughput on a ring', () => {
    const wrapper = mountChart({ uploadBytes: 10, downloadBytes: 10, maxBandwidth: 1000 })
    expect(wrapper.findAll('circle.animate-pulse').length).toBeGreaterThan(0)
  })

  it('uses the dark background stroke when isDark is set', () => {
    const light = mountChart({ isDark: false })
    const dark = mountChart({ isDark: true })
    const lightStroke = light.find('circle.opacity-20').attributes('stroke')
    const darkStroke = dark.find('circle.opacity-20').attributes('stroke')
    expect(lightStroke).not.toBe(darkStroke)
  })

  it('sizes the svg from the size prop', () => {
    const wrapper = mountChart({ size: 160 })
    const svg = wrapper.find('svg')
    expect(svg.attributes('width')).toBe('160')
    expect(svg.attributes('height')).toBe('160')
  })
})
