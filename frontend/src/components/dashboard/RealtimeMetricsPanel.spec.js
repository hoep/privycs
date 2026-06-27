// @vitest-environment jsdom
/**
 * RealtimeMetricsPanel — unit tests (empty-state branch)
 *
 * The panel pulls live metrics from app-local composables (useRealtimeMetrics,
 * useAgentMetrics, useToast) and historical data from a metrics-history API. All
 * of those are app-local and mocked here (no pinia, no WebSocket, no network);
 * the chart-theme composable and the child chart components are stubbed so no
 * echarts canvas is ever touched. With no metrics available the panel renders a
 * compact "no data / connecting" placeholder — we assert that branch and the
 * connection-status wording it derives, which is the safely observable surface
 * given the component exposes no public API. Fake timers swallow the 1s clock.
 */
import { describe, it, expect, vi, afterEach, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref } from 'vue'

// --- app-local composable / service mocks (NOT shared libs) ---
const rtState = {
  metrics: ref(null),
  currentMetrics: ref(null),
  performanceMetrics: ref(null),
  systemHealth: ref(null),
  isConnected: ref(false),
  isConnecting: ref(false),
  connectionError: ref(null),
  lastUpdate: ref(null),
}
vi.mock('@/composables/useRealtimeMetrics', () => ({
  useRealtimeMetrics: () => ({
    ...rtState,
    connect: vi.fn(),
    disconnect: vi.fn(),
    getMetricColorClass: () => '',
  }),
}))
vi.mock('@/composables/useAgentMetrics', () => ({
  useAgentMetrics: () => ({
    summary: ref(null),
    aggregatedVpn: ref(null),
    status: ref(null),
    isLoading: ref(false),
    hasData: ref(false),
  }),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast: vi.fn() }),
}))
vi.mock('@/composables/useChartTheme', () => ({
  useChartTheme: () => ({
    currentTheme: { value: 'test' },
    themeColors: { value: ['#aa0000', '#00aa00', '#0000aa', '#aaaa00'] },
  }),
}))
const fetchServerMetricsHistory = vi.fn().mockResolvedValue({ data: [] })
const fetchVPNMetricsHistory = vi.fn().mockResolvedValue({ data: [] })
vi.mock('@/services/metricsHistoryApi', () => ({
  fetchServerMetricsHistory: (...a) => fetchServerMetricsHistory(...a),
  fetchVPNMetricsHistory: (...a) => fetchVPNMetricsHistory(...a),
}))
vi.mock('@/config/api', () => ({ apiRequest: vi.fn().mockResolvedValue({ data: [] }) }))

import RealtimeMetricsPanel from './RealtimeMetricsPanel.vue'

const ChartStub = { name: 'chart-stub', template: '<div class="chart-stub"></div>' }

function mountPanel() {
  return mount(RealtimeMetricsPanel, {
    global: {
      stubs: {
        Echarts: ChartStub,
        'v-chart': ChartStub,
        VChart: ChartStub,
        DualMetricChart: ChartStub,
        MetricTrendChart: ChartStub,
      },
    },
  })
}

describe('RealtimeMetricsPanel (empty state)', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    rtState.metrics.value = null
    rtState.currentMetrics.value = null
    rtState.performanceMetrics.value = null
    rtState.systemHealth.value = null
    rtState.isConnected.value = false
    rtState.isConnecting.value = false
    rtState.connectionError.value = null
  })

  afterEach(() => {
    vi.runOnlyPendingTimers()
    vi.useRealTimers()
    vi.clearAllMocks()
  })

  it('renders the empty-state placeholder when there are no metrics', async () => {
    const wrapper = mountPanel()
    await flushPromises()
    // hasMetrics is false -> the live grid is not rendered.
    expect(wrapper.find('.chart-stub').exists()).toBe(false)
    expect(wrapper.text()).toContain('No metrics data available')
  })

  it('shows the connecting message while the stream is connecting', async () => {
    rtState.isConnecting.value = true
    const wrapper = mountPanel()
    await flushPromises()
    expect(wrapper.text()).toContain('Connecting to metrics stream...')
    expect(wrapper.text()).not.toContain('No metrics data available')
  })

  it('loads historical server and VPN metrics on mount', async () => {
    mountPanel()
    await flushPromises()
    expect(fetchServerMetricsHistory).toHaveBeenCalledTimes(1)
    expect(fetchVPNMetricsHistory).toHaveBeenCalledTimes(1)
  })

  it('stays in the empty state when historical fetches return no data', async () => {
    fetchServerMetricsHistory.mockResolvedValueOnce({ data: [] })
    fetchVPNMetricsHistory.mockResolvedValueOnce({ data: [] })
    const wrapper = mountPanel()
    await flushPromises()
    expect(wrapper.text()).toContain('No metrics data available')
  })

  it('survives a rejected historical fetch without throwing', async () => {
    fetchServerMetricsHistory.mockRejectedValueOnce(new Error('history down'))
    const wrapper = mountPanel()
    await flushPromises()
    // Error is caught internally; the placeholder still renders.
    expect(wrapper.text()).toContain('No metrics data available')
  })

  it('renders the live grid once historical CPU data is present', async () => {
    fetchServerMetricsHistory.mockResolvedValueOnce({
      data: [{ cpu_usage_percent: 42, memory_usage_percent: 55, disk_usage_percent: 33 }],
    })
    const wrapper = mountPanel()
    await flushPromises()
    // hasMetrics flips true -> placeholder gone, the System panel header shows.
    expect(wrapper.text()).not.toContain('No metrics data available')
    expect(wrapper.text()).toContain('System')
  })

  it('does not leak the 1s clock interval after unmount', async () => {
    const wrapper = mountPanel()
    await flushPromises()
    const cleared = vi.spyOn(globalThis, 'clearInterval')
    wrapper.unmount()
    expect(cleared).toHaveBeenCalled()
  })
})
