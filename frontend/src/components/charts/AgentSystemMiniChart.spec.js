// @vitest-environment jsdom
/**
 * AgentSystemMiniChart — unit tests
 *
 * Fetches an agent's system history, maps each row to cpu/memory percentage
 * arrays, and renders one of three states: loading, "no system data", or the
 * DualMetricChart. It also exposes latestCpu/latestMemory (last sample, or null
 * when empty). We mock only APP-LOCAL @/config/api and stub the heavy chart
 * child — never a shared library.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({ apiRequest: (...a) => apiRequest(...a) }))

import AgentSystemMiniChart from './AgentSystemMiniChart.vue'

const DualStub = {
  name: 'DualMetricChart',
  props: ['throughputData', 'latencyData'],
  template: '<div class="dual-stub"></div>',
}

async function mountChart(rows, opts = {}) {
  if (rows instanceof Error) apiRequest.mockRejectedValue(rows)
  else apiRequest.mockResolvedValue({ success: true, data: rows })
  const wrapper = mount(AgentSystemMiniChart, {
    props: { agentId: 'agent-9', autoRefresh: false, ...opts },
    global: { stubs: { DualMetricChart: DualStub } },
  })
  await flushPromises()
  return wrapper
}

const sample = [
  { cpu_usage_percent: 10, memory_used_percent: 40 },
  { cpu_usage_percent: 25, memory_used_percent: 55 },
]

describe('AgentSystemMiniChart', () => {
  beforeEach(() => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    apiRequest.mockReset()
  })
  afterEach(() => {
    vi.clearAllTimers()
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  it('requests the agent system history for the given agentId', async () => {
    await mountChart(sample)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/agent-9/system/history?limit=30')
  })

  it('renders the chart once data has loaded', async () => {
    const wrapper = await mountChart(sample)
    expect(wrapper.findComponent(DualStub).exists()).toBe(true)
  })

  it('maps cpu_usage_percent rows into the throughput series', async () => {
    const wrapper = await mountChart(sample)
    expect(wrapper.findComponent(DualStub).props('throughputData')).toEqual([10, 25])
  })

  it('maps memory_used_percent rows into the latency series', async () => {
    const wrapper = await mountChart(sample)
    expect(wrapper.findComponent(DualStub).props('latencyData')).toEqual([40, 55])
  })

  it('shows the empty state when the history is empty', async () => {
    const wrapper = await mountChart([])
    expect(wrapper.text()).toContain('No system data')
    expect(wrapper.findComponent(DualStub).exists()).toBe(false)
  })

  it('defaults missing percentages to 0', async () => {
    const wrapper = await mountChart([{ cpu_usage_percent: 5 }, {}])
    expect(wrapper.findComponent(DualStub).props('throughputData')).toEqual([5, 0])
    expect(wrapper.findComponent(DualStub).props('latencyData')).toEqual([0, 0])
  })

  it('exposes latestCpu/latestMemory as the last sample', async () => {
    const wrapper = await mountChart(sample)
    expect(wrapper.vm.latestCpu).toBe(25)
    expect(wrapper.vm.latestMemory).toBe(55)
  })

  it('keeps the empty state (and null latest values) when the API rejects', async () => {
    const wrapper = await mountChart(new Error('network down'))
    expect(wrapper.text()).toContain('No system data')
    expect(wrapper.vm.latestCpu).toBeNull()
    expect(wrapper.vm.latestMemory).toBeNull()
  })
})
