// @vitest-environment jsdom
/**
 * BandwidthTrendCard — unit tests
 *
 * The card fetches bandwidth history, converts cumulative bytes-per-bucket into
 * a bytes/sec rate (download mirrored negative), and renders an ECharts area
 * chart plus a legend showing the average up/download. Pure helpers under test:
 * a unit-aware bandwidth formatter, a hex/rgb alpha-channel helper, the avgTx/
 * avgRx legend computeds, and the range selector that re-loads on change.
 *
 * We mock ONLY app-local modules: @/config/api (controllable history) and
 * @/composables/useChartTheme (static colors). The shared vue-echarts <v-chart>
 * is stubbed via mount-scoped global.stubs; the setInterval auto-refresh runs
 * under fake timers that are restored in afterEach.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ref } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'

const apiState = vi.hoisted(() => ({ data: [], fail: false, urls: [] }))
vi.mock('@/config/api', () => ({
  apiRequest: (url) => {
    apiState.urls.push(url)
    return apiState.fail ? Promise.reject(new Error('Failed to fetch')) : Promise.resolve({ data: apiState.data })
  },
}))
vi.mock('@/composables/useChartTheme', () => ({
  useChartTheme: () => ({
    themeColors: ref(['#111111', '#222222', '#333333', '#444444']),
    tooltipColors: ref({ backgroundColor: '#000000', borderColor: '#101010', textColor: '#ffffff' }),
  }),
}))

import BandwidthTrendCard from './BandwidthTrendCard.vue'

// jsdom lacks ResizeObserver, which vue-echarts touches on mount. Polyfill it as
// an env shim (NOT a module mock) so the stub-or-real chart never throws.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

// vue-echarts' component is named "Echarts" at runtime; stub that (plus the
// import-binding aliases) so the real ECharts canvas never mounts.
const VChartStub = { name: 'v-chart', template: '<div class="stub-chart" />' }
const stubs = { Echarts: VChartStub, 'v-chart': VChartStub, VChart: VChartStub }

async function mountCard(points = []) {
  apiState.data = points
  const wrapper = mount(BandwidthTrendCard, { global: { stubs } })
  await flushPromises()
  return wrapper
}

function point(time, tx, rx) {
  return { time, tx, rx }
}

describe('BandwidthTrendCard', () => {
  beforeEach(() => { apiState.data = []; apiState.fail = false; apiState.urls = []; vi.useFakeTimers() })
  afterEach(() => { vi.runOnlyPendingTimers(); vi.useRealTimers(); vi.restoreAllMocks() })

  it('shows the no-data state when the history is empty', async () => {
    const wrapper = await mountCard([])
    expect(wrapper.text()).toContain('No bandwidth data available')
  })

  // Brave Shields drops any request whose path contains /metrics/.
  it('fetches the history from a path without /metrics/', async () => {
    await mountCard([])
    expect(apiState.urls[0]).toBe('/api/v1/dashboard/bandwidth/history?range=1h')
  })

  it('shows a load error, not the no-data state, when the request fails', async () => {
    apiState.fail = true
    const wrapper = await mountCard([])
    expect(wrapper.text()).toContain('could not be loaded')
    expect(wrapper.text()).not.toContain('No bandwidth data available')
  })

  it('renders the chart and legend once data is present', async () => {
    const now = new Date(Date.now() - 600000).toISOString()
    const wrapper = await mountCard([point(now, 600, 1200), point(now, 1200, 2400)])
    expect(wrapper.find('.stub-chart').exists()).toBe(true)
    expect(wrapper.text()).toContain('Upload')
    expect(wrapper.text()).toContain('Download')
  })

  it('formats bandwidth with the correct unit thresholds', async () => {
    const wrapper = await mountCard([])
    const fmt = wrapper.vm.formatBandwidth
    expect(fmt(0)).toBe('0 B/s')
    expect(fmt(512)).toBe('512 B/s')
    expect(fmt(2048)).toBe('2.0 KB/s')
    expect(fmt(5 * 1048576)).toBe('5.0 MB/s')
    expect(fmt(3 * 1073741824)).toBe('3.00 GB/s')
  })

  it('returns 0 B/s for nullish or NaN byte rates', async () => {
    const wrapper = await mountCard([])
    expect(wrapper.vm.formatBandwidth(null)).toBe('0 B/s')
    expect(wrapper.vm.formatBandwidth(NaN)).toBe('0 B/s')
  })

  it('appends an alpha channel to hex and rgb colors', async () => {
    const wrapper = await mountCard([])
    // 0.5 alpha -> 0x80 hex suffix on a hex color.
    expect(wrapper.vm.alphaColor('#ff0000', 0.5)).toBe('#ff000080')
    expect(wrapper.vm.alphaColor('rgb(10,20,30)', 0.25)).toBe('rgba(10,20,30, 0.25)')
  })

  it('converts cumulative bytes per 1h bucket to a per-second rate (download negated)', async () => {
    const now = new Date(Date.now() - 600000).toISOString()
    // 1h range -> bucketSeconds = 60; tx 1200/60 = 20, rx negated -> -(2400/60) = -40.
    const wrapper = await mountCard([point(now, 1200, 2400)])
    expect(wrapper.vm.txData).toEqual([20])
    expect(wrapper.vm.rxData).toEqual([-40])
  })

  it('leaves out the period that is still running', async () => {
    const at = (ms) => new Date(Date.now() - ms).toISOString()
    const wrapper = await mountCard([point(at(600000), 1200, 2400), point(at(20000), 60, 60)])
    expect(wrapper.vm.txData).toEqual([20])
  })

  it('computes legend averages, taking the absolute value for download', async () => {
    const now = new Date(Date.now() - 600000).toISOString()
    // tx [20,40] avg 30 -> "30 B/s"; rx stored [-40,-80], avg abs 60 -> "60 B/s".
    const wrapper = await mountCard([point(now, 1200, 2400), point(now, 2400, 4800)])
    expect(wrapper.vm.avgTx).toBe('30 B/s')
    expect(wrapper.vm.avgRx).toBe('60 B/s')
  })

  it('shows a placeholder average when there is no data', async () => {
    const wrapper = await mountCard([])
    expect(wrapper.vm.avgTx).toBe('--')
    expect(wrapper.vm.avgRx).toBe('--')
  })
})
