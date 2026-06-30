// @vitest-environment jsdom
/**
 * ConnectedClientsChart — unit tests
 *
 * Fetches connected-client history and renders a single bar series. We never
 * render real echarts: VChart is a pass-through stub so we can inspect the
 * `:option`. The app-local api module and chart-theme composable are mocked
 * (no pinia, no network). autoRefresh is disabled so no real interval runs.
 * We assert the loading/error/data branches, the trailing-bucket drop, the
 * maxBars windowing per range, the emitted `delta`, and the range endpoint.
 */
import { describe, it, expect, vi, afterEach, beforeAll } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

beforeAll(() => {
  if (typeof globalThis.ResizeObserver === 'undefined') {
    globalThis.ResizeObserver = class {
      observe() {}
      unobserve() {}
      disconnect() {}
    }
  }
})

const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({ apiRequest: (...a) => apiRequest(...a) }))
vi.mock('@/composables/useChartTheme', () => ({
  useChartTheme: () => ({
    currentTheme: { value: 'test' },
    themeColors: { value: ['#aa0000', '#00aa00', '#0000aa', '#aaaa00'] },
    tooltipColors: {
      value: { backgroundColor: '#111', borderColor: '#222', textColor: '#fff' },
    },
  }),
}))

import ConnectedClientsChart from './ConnectedClientsChart.vue'

const VChartStub = {
  name: 'v-chart',
  props: ['option', 'theme', 'autoresize'],
  template: '<div class="vchart-stub"></div>',
}

function mountChart(props = {}) {
  return mount(ConnectedClientsChart, {
    props: { autoRefresh: false, ...props },
    global: { stubs: { Echarts: VChartStub, 'v-chart': VChartStub, VChart: VChartStub } },
  })
}

const getOption = (w) => w.findComponent(VChartStub).props('option')

// n buckets with increasing client counts; timestamp is a plain ISO string.
function buckets(values) {
  const start = Date.UTC(2026, 0, 1, 0, 0, 0)
  return values.map((v, i) => ({
    connected_clients: v,
    timestamp: new Date(start + i * 3600 * 1000).toISOString(),
  }))
}

describe('ConnectedClientsChart', () => {
  afterEach(() => {
    vi.restoreAllMocks()
    apiRequest.mockReset()
  })

  it('renders a single bar series once data resolves', async () => {
    apiRequest.mockResolvedValue({ data: buckets([1, 2, 3, 99]) })
    const wrapper = mountChart()
    await flushPromises()
    const opt = getOption(wrapper)
    expect(opt.series).toHaveLength(1)
    expect(opt.series[0].type).toBe('bar')
    // x-axis categories are positional indices, one per displayed bar.
    expect(opt.xAxis.data).toEqual([0, 1, 2])
  })

  it('renders the error message when the fetch rejects', async () => {
    apiRequest.mockRejectedValue(new Error('down'))
    const wrapper = mountChart()
    await flushPromises()
    expect(wrapper.text()).toContain('Failed to load historical data')
    expect(wrapper.findComponent(VChartStub).exists()).toBe(false)
  })

  it('requests the history endpoint for the selected range', async () => {
    apiRequest.mockResolvedValue({ data: [] })
    mountChart({ range: '1w' })
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/connected-clients/history/1w')
  })

  it('drops the trailing (in-progress) bucket from the rendered bars', async () => {
    apiRequest.mockResolvedValue({ data: buckets([5, 6, 7, 99]) })
    const wrapper = mountChart()
    await flushPromises()
    const opt = getOption(wrapper)
    // Last bucket (99) is partial and dropped.
    expect(opt.series[0].data).toEqual([5, 6, 7])
  })

  it('caps the rendered bars at maxBars for the 1d range (12)', async () => {
    // 20 completed + 1 trailing = 21; trailing dropped -> 20; capped to 12.
    apiRequest.mockResolvedValue({ data: buckets(Array.from({ length: 21 }, (_, i) => i)) })
    const wrapper = mountChart({ range: '1d' })
    await flushPromises()
    const opt = getOption(wrapper)
    expect(opt.series[0].data).toHaveLength(12)
    // The 12 most-recent completed buckets: values 8..19.
    expect(opt.series[0].data[0]).toBe(8)
    expect(opt.series[0].data[11]).toBe(19)
  })

  it('emits the current connectedClients minus the last displayed bar', async () => {
    apiRequest.mockResolvedValue({ data: buckets([10, 14, 17, 99]) })
    // Trailing partial bucket (99) dropped -> displayData = [10,14,17], last bar 17.
    const wrapper = mountChart({ connectedClients: 20 })
    await flushPromises()
    const events = wrapper.emitted('delta')
    expect(events).toBeTruthy()
    // 20 (current live count) - 17 (last displayed bar) = 3.
    expect(events[events.length - 1]).toEqual([3])
  })

  it('emits a zero delta when no current value is provided', async () => {
    apiRequest.mockResolvedValue({ data: buckets([10, 14, 17, 99]) })
    const wrapper = mountChart() // no connectedClients prop
    await flushPromises()
    const events = wrapper.emitted('delta')
    expect(events[events.length - 1]).toEqual([0])
  })

  it('recomputes the delta against the new last bar when the range changes', async () => {
    apiRequest.mockResolvedValue({ data: buckets([10, 14, 17, 99]) })
    const wrapper = mountChart({ connectedClients: 20, range: '1d' })
    await flushPromises()
    // Range change -> refetch -> displayData = [22,25] (trailing 99 dropped), last bar 25.
    apiRequest.mockResolvedValue({ data: buckets([22, 25, 99]) })
    await wrapper.setProps({ range: '1mo' })
    await flushPromises()
    const events = wrapper.emitted('delta')
    // Latest delta reflects the NEW last bar: 20 - 25 = -5.
    expect(events[events.length - 1]).toEqual([-5])
  })

  it('refetches when the range prop changes', async () => {
    apiRequest.mockResolvedValue({ data: [] })
    const wrapper = mountChart({ range: '1d' })
    await flushPromises()
    apiRequest.mockClear()
    await wrapper.setProps({ range: '1mo' })
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/connected-clients/history/1mo')
  })
})
