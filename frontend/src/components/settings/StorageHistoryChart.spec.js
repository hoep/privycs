// @vitest-environment jsdom
/**
 * StorageHistoryChart — unit tests
 *
 * Storage-usage snapshot panel + ECharts trend. Logic under test (script):
 *   - onMounted loadStorageHistory() pulls snapshots + trend; loading flips false
 *   - currentSnapshot computed = the last snapshot (null when none)
 *   - formatSize: <1 MB -> KB, <1024 -> MB, else GB
 *   - chartOption returns {} for <2 snapshots, else a populated series option
 *   - recordSnapshot() records then reloads; a service error is captured into
 *     `error`; recording flips back to false
 *   - empty / single-snapshot / error render branches
 *
 * `../../services/dataRetentionApi` and `@/composables/useChartTheme` are
 * APP-LOCAL → vi.mock'd and reset per-test. The shared `vue-echarts` component
 * is a pass-through stub via mount-scoped global.stubs (NEVER vi.mock'd, so it
 * cannot leak). Heroicons are stubbed the same way.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h, ref } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import StorageHistoryChart from './StorageHistoryChart.vue'

const getStorageHistory = vi.fn()
const recordStorageSnapshot = vi.fn()
vi.mock('../../services/dataRetentionApi', () => ({
  getStorageHistory: (...a) => getStorageHistory(...a),
  recordStorageSnapshot: (...a) => recordStorageSnapshot(...a),
}))

vi.mock('@/composables/useChartTheme', () => ({
  useChartTheme: () => ({
    currentTheme: ref('test-dark'),
    isDarkMode: ref(true),
    themeColors: ref(['#111', '#222', '#333', '#444', '#555']),
  }),
}))

const iconStub = (name) => ({ name, render: () => h('span', { class: name }) })
const ICONS = ['CameraIcon', 'ChartBarIcon', 'ExclamationTriangleIcon', 'ArrowPathIcon']

function snap(over = {}) {
  return {
    recorded_at: '2026-06-01T00:00:00Z',
    total_size_mb: 10, raw_size_mb: 4, one_min_size_mb: 2,
    five_min_size_mb: 1, hourly_size_mb: 1, daily_size_mb: 2,
    ...over,
  }
}

// jsdom lacks ResizeObserver + a real canvas, both of which vue-echarts touches
// when it mounts. Polyfill them (env shims, NOT module mocks) so the real chart
// can mount headlessly without throwing — we never assert on its internals.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}
if (typeof HTMLCanvasElement !== 'undefined' && !HTMLCanvasElement.prototype.__patched) {
  HTMLCanvasElement.prototype.getContext = () => ({
    measureText: () => ({ width: 0 }),
    fillRect() {}, clearRect() {}, save() {}, restore() {},
    beginPath() {}, moveTo() {}, lineTo() {}, stroke() {}, fill() {},
    arc() {}, closePath() {}, translate() {}, scale() {}, rotate() {},
    setTransform() {}, drawImage() {}, createLinearGradient: () => ({ addColorStop() {} }),
    setLineDash() {}, rect() {}, clip() {},
  })
  HTMLCanvasElement.prototype.__patched = true
}

// The chart itself (vue-echarts) is a SHARED library — we must NOT vi.mock it.
// Instead we replace it with a mount-scoped stub. vue-echarts registers its
// component `name` as 'echarts', so that is the key vue-test-utils matches for
// the <script setup> import; we also key the local binding/kebab tag for safety.
// This keeps the real canvas/ResizeObserver code from ever running, so there are
// no async rejections, and nothing leaks because the stub is per-mount only.
const VChartStub = { name: 'VChartStub', render: () => h('div', { class: 'vchart-stub' }) }

function mountChart() {
  const stubs = { echarts: VChartStub, VChart: VChartStub, 'v-chart': VChartStub }
  for (const i of ICONS) stubs[i] = iconStub(i)
  return mount(StorageHistoryChart, { global: { stubs } })
}

beforeEach(() => {
  getStorageHistory.mockReset()
  recordStorageSnapshot.mockReset()
  getStorageHistory.mockResolvedValue({ snapshots: [], trend: null })
  recordStorageSnapshot.mockResolvedValue({})
})

afterEach(() => {
  vi.clearAllMocks()
})

describe('StorageHistoryChart', () => {
  it('loads history on mount and clears loading; shows the no-data state when empty', async () => {
    const wrapper = mountChart()
    await flushPromises()
    expect(getStorageHistory).toHaveBeenCalledTimes(1)
    expect(wrapper.vm.loading).toBe(false)
    expect(wrapper.text()).toContain('No storage data')
    expect(wrapper.vm.currentSnapshot).toBeNull()
  })

  it('currentSnapshot returns the last snapshot in the list', async () => {
    getStorageHistory.mockResolvedValue({
      snapshots: [snap({ total_size_mb: 5 }), snap({ total_size_mb: 20 })],
      trend: null,
    })
    const wrapper = mountChart()
    await flushPromises()
    expect(wrapper.vm.currentSnapshot.total_size_mb).toBe(20)
  })

  it('formatSize buckets into KB / MB / GB', async () => {
    const wrapper = mountChart()
    await flushPromises()
    expect(wrapper.vm.formatSize(0.5)).toBe('512.00 KB')
    expect(wrapper.vm.formatSize(10)).toBe('10.00 MB')
    expect(wrapper.vm.formatSize(2048)).toBe('2.00 GB')
  })

  it('chartOption is {} for fewer than 2 snapshots and populated otherwise', async () => {
    const wrapper = mountChart()
    await flushPromises()
    expect(wrapper.vm.chartOption).toEqual({})

    getStorageHistory.mockResolvedValue({ snapshots: [snap(), snap({ recorded_at: '2026-06-02T00:00:00Z' })], trend: null })
    const w2 = mountChart()
    await flushPromises()
    expect(Array.isArray(w2.vm.chartOption.series)).toBe(true)
    expect(w2.vm.chartOption.series).toHaveLength(5)
    expect(w2.vm.chartOption.series[0].data).toHaveLength(2)
  })

  it('renders the chart container (Storage Trend) when there are 2+ snapshots', async () => {
    getStorageHistory.mockResolvedValue({ snapshots: [snap(), snap({ recorded_at: '2026-06-02T00:00:00Z' })], trend: null })
    const wrapper = mountChart()
    await flushPromises()
    expect(wrapper.text()).toContain('Storage Trend')
    expect(wrapper.find('.vchart-stub').exists()).toBe(true)
  })

  it('shows the single-snapshot hint (no chart) when exactly one snapshot exists', async () => {
    getStorageHistory.mockResolvedValue({ snapshots: [snap()], trend: null })
    const wrapper = mountChart()
    await flushPromises()
    expect(wrapper.text()).toContain('First Snapshot Recorded')
    expect(wrapper.find('.vchart-stub').exists()).toBe(false)
  })

  it('recordSnapshot records then reloads history', async () => {
    const wrapper = mountChart()
    await flushPromises()
    getStorageHistory.mockResolvedValue({ snapshots: [snap()], trend: null })
    await wrapper.vm.recordSnapshot()
    await flushPromises()
    expect(recordStorageSnapshot).toHaveBeenCalledTimes(1)
    // initial mount load + the reload after recording
    expect(getStorageHistory).toHaveBeenCalledTimes(2)
    expect(wrapper.vm.recording).toBe(false)
  })

  it('captures a record error into `error` and stops recording', async () => {
    const wrapper = mountChart()
    await flushPromises()
    recordStorageSnapshot.mockRejectedValue(new Error('record failed'))
    await wrapper.vm.recordSnapshot()
    await flushPromises()
    expect(wrapper.vm.error).toBe('record failed')
    expect(wrapper.vm.recording).toBe(false)
  })

  it('captures a load error into `error`', async () => {
    getStorageHistory.mockRejectedValue(new Error('load failed'))
    const wrapper = mountChart()
    await flushPromises()
    expect(wrapper.vm.error).toBe('load failed')
    expect(wrapper.text()).toContain('load failed')
  })
})
