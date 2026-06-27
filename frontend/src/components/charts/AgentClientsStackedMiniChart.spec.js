// @vitest-environment jsdom
/**
 * AgentClientsStackedMiniChart — unit tests
 *
 * Fetches per-protocol client history from the API and builds a stacked-bar
 * ECharts option. We never render real echarts: VChart is replaced with a
 * pass-through stub so we can inspect the `:option`. The app-local api module
 * and the chart-theme composable are mocked (no pinia, no network). We assert
 * the loading -> data -> empty render branches, the 5-minute downsample bucket,
 * the per-protocol series mapping, the brand COLORS, and the exposed latestPoint.
 */
import { describe, it, expect, vi, afterEach, beforeAll } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// vue-echarts wires a ResizeObserver via :autoresize; jsdom lacks it. We never
// render the real chart (it is stubbed), but the safety net keeps any stray
// instance from throwing an unhandled rejection.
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
    tooltipColors: {
      value: { backgroundColor: '#111', borderColor: '#222', textColor: '#fff' },
    },
  }),
}))

import AgentClientsStackedMiniChart from './AgentClientsStackedMiniChart.vue'

const VChartStub = {
  name: 'v-chart',
  props: ['option', 'theme', 'autoresize'],
  template: '<div class="vchart-stub"></div>',
}

function mountChart(props = {}) {
  return mount(AgentClientsStackedMiniChart, {
    props: { agentId: 'agent-x', autoRefresh: false, ...props },
    global: { stubs: { Echarts: VChartStub, 'v-chart': VChartStub, VChart: VChartStub } },
  })
}

function getOption(wrapper) {
  return wrapper.findComponent(VChartStub).props('option')
}

// Build N history points at fixed 2-minute spacing starting at a known epoch.
function makeHistory(n, base = 0) {
  const start = Date.UTC(2026, 0, 1, 0, 0, 0)
  return Array.from({ length: n }, (_, i) => ({
    timestamp: new Date(start + i * 2 * 60 * 1000).toISOString(),
    wireguard_clients: base + i,
    openvpn_clients: base + i * 2,
    ipsec_clients: base + i * 3,
  }))
}

describe('AgentClientsStackedMiniChart', () => {
  afterEach(() => {
    vi.restoreAllMocks()
    apiRequest.mockReset()
  })

  it('shows the empty-state message when the API returns no data', async () => {
    apiRequest.mockResolvedValue({ data: [] })
    const wrapper = mountChart()
    await flushPromises()
    expect(wrapper.text()).toContain('No client data')
    expect(wrapper.findComponent(VChartStub).exists()).toBe(false)
  })

  it('requests the per-agent client history endpoint with the agentId prop', async () => {
    apiRequest.mockResolvedValue({ data: [] })
    mountChart({ agentId: 'site-42' })
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/site-42/clients/history')
  })

  it('renders the chart with three stacked protocol series once data arrives', async () => {
    apiRequest.mockResolvedValue({ data: makeHistory(3) })
    const wrapper = mountChart()
    await flushPromises()
    const opt = getOption(wrapper)
    expect(opt.series).toHaveLength(3)
    expect(opt.series.map(s => s.name)).toEqual(['WireGuard', 'OpenVPN', 'IPSec'])
    expect(opt.series.every(s => s.stack === 'clients' && s.type === 'bar')).toBe(true)
  })

  it('maps each protocol field into its own series data array', async () => {
    // Two points 6 minutes apart fall into separate 5-minute buckets so both
    // survive the downsample. wg = i, ovpn = 2i, ipsec = 3i.
    const start = Date.UTC(2026, 0, 1, 0, 0, 0)
    const data = [0, 1].map(i => ({
      timestamp: new Date(start + i * 6 * 60 * 1000).toISOString(),
      wireguard_clients: i,
      openvpn_clients: i * 2,
      ipsec_clients: i * 3,
    }))
    apiRequest.mockResolvedValue({ data })
    const wrapper = mountChart()
    await flushPromises()
    const opt = getOption(wrapper)
    expect(opt.series[0].data).toEqual([0, 1])
    expect(opt.series[1].data).toEqual([0, 2])
    expect(opt.series[2].data).toEqual([0, 3])
  })

  it('downsamples to one point per 5-minute bucket (keeps the last in each bucket)', async () => {
    // 9 points at 2-min spacing span 16 minutes -> buckets at 0,5,10,15 min = 4 points.
    apiRequest.mockResolvedValue({ data: makeHistory(9) })
    const wrapper = mountChart()
    await flushPromises()
    const opt = getOption(wrapper)
    expect(opt.series[0].data).toHaveLength(4)
    expect(opt.xAxis.data).toHaveLength(4)
  })

  it('defaults missing protocol counts to 0', async () => {
    apiRequest.mockResolvedValue({ data: [{ timestamp: new Date().toISOString() }] })
    const wrapper = mountChart()
    await flushPromises()
    const opt = getOption(wrapper)
    expect(opt.series[0].data).toEqual([0])
    expect(opt.series[1].data).toEqual([0])
    expect(opt.series[2].data).toEqual([0])
  })

  it('exposes the latest data point and the brand COLORS map', async () => {
    const history = makeHistory(3)
    apiRequest.mockResolvedValue({ data: history })
    const wrapper = mountChart()
    await flushPromises()
    expect(wrapper.vm.latestPoint).toEqual(history[history.length - 1])
    expect(wrapper.vm.COLORS).toEqual({
      wireguard: '#88171A',
      openvpn: '#EA7E20',
      ipsec: '#3B82F6',
    })
  })

  it('swallows API errors and falls out of the loading state into empty', async () => {
    apiRequest.mockRejectedValue(new Error('boom'))
    const wrapper = mountChart()
    await flushPromises()
    expect(wrapper.text()).toContain('No client data')
  })
})
