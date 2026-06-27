// @vitest-environment jsdom
/**
 * TrafficFlowsTab — unit tests
 *
 * Traffic-flows browser tab. Logic under test (script-side, via defineExpose
 * is only `refresh`, so we drive the public surface through the rendered DOM
 * and the reactive vm):
 *   - sortBy(): 3-state cycle asc -> desc -> clear, resets currentPage
 *   - sortedFlows / paginatedFlows / totalPages: numeric + string sort, paging
 *   - formatNumber (K/M), formatBytes (B/KB/MB/GB), formatFlowTime
 *   - getAgentName / selectedAgentLabel fall back to agent_id
 *   - destBarWidth scales to the top destination, min 5%
 *   - selectTimeRange mutates filters + re-fetches
 *
 * `@/services/trafficFlowApi` and the lazily-imported `@/config/api` are
 * APP-LOCAL → vi.mock'd and reset per-test. @headlessui Menu/* children are
 * pass-through stubs via global.stubs (no SHARED lib vi.mock'd).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const listFlows = vi.fn()
const getTopDestinations = vi.fn()
const getFlowSummary = vi.fn()
const apiRequest = vi.fn()

vi.mock('@/services/trafficFlowApi', () => ({
  listFlows: (...a) => listFlows(...a),
  getTopDestinations: (...a) => getTopDestinations(...a),
  getFlowSummary: (...a) => getFlowSummary(...a),
}))
vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))

import TrafficFlowsTab from './TrafficFlowsTab.vue'

const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ active: false }) : [])
  },
})

function makeFlow(over = {}) {
  return {
    time: '2026-01-01T00:00:00Z',
    agent_id: 'agent-a',
    protocol: 'tcp',
    src_ip: '10.0.0.1',
    dst_ip: '10.0.0.2',
    dst_port: 443,
    process_name: 'curl',
    rx_bytes: 1024,
    tx_bytes: 2048,
    connection_count: 3,
    ...over,
  }
}

function mountTab() {
  return mount(TrafficFlowsTab, {
    global: {
      stubs: {
        Menu: passthrough('Menu'),
        MenuButton: passthrough('MenuButton'),
        MenuItems: passthrough('MenuItems'),
        MenuItem: passthrough('MenuItem'),
      },
    },
  })
}

beforeEach(() => {
  // onMounted fires fetchData → fetchFlows + getTopDestinations + getFlowSummary + apiRequest.
  listFlows.mockReset().mockResolvedValue({ flows: [], table: 'traffic_flows_timeseries' })
  getTopDestinations.mockReset().mockResolvedValue([])
  getFlowSummary.mockReset().mockResolvedValue({
    total_flows: 0, unique_destinations: 0, total_rx_bytes: 0, total_tx_bytes: 0, protocols: {}, table: '',
  })
  apiRequest.mockReset().mockResolvedValue({ agents: [] })
})

afterEach(() => {
  vi.clearAllMocks()
})

describe('TrafficFlowsTab', () => {
  it('mounts and runs onMounted fetchData without unhandled errors', async () => {
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.exists()).toBe(true)
    expect(listFlows).toHaveBeenCalledTimes(1)
    expect(getFlowSummary).toHaveBeenCalledTimes(1)
  })

  it('formatNumber formats thousands as K and millions as M', async () => {
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.vm.formatNumber(500)).toBe('500')
    expect(wrapper.vm.formatNumber(1500)).toBe('1.5K')
    expect(wrapper.vm.formatNumber(2000000)).toBe('2.0M')
    expect(wrapper.vm.formatNumber(0)).toBe('0')
  })

  it('formatBytes scales through B/KB/MB and zero', async () => {
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.vm.formatBytes(0)).toBe('0 B')
    expect(wrapper.vm.formatBytes(512)).toBe('512 B')
    expect(wrapper.vm.formatBytes(1024)).toBe('1.0 KB')
    expect(wrapper.vm.formatBytes(1048576)).toBe('1.0 MB')
  })

  it('sortBy cycles asc -> desc -> clear and sorts flows numerically', async () => {
    listFlows.mockResolvedValue({
      flows: [makeFlow({ rx_bytes: 30 }), makeFlow({ rx_bytes: 10 }), makeFlow({ rx_bytes: 20 })],
      table: 't',
    })
    const wrapper = mountTab()
    await flushPromises()

    wrapper.vm.sortBy('rx_bytes') // asc
    expect(wrapper.vm.sortedFlows.map(f => f.rx_bytes)).toEqual([10, 20, 30])

    wrapper.vm.sortBy('rx_bytes') // desc
    expect(wrapper.vm.sortedFlows.map(f => f.rx_bytes)).toEqual([30, 20, 10])

    wrapper.vm.sortBy('rx_bytes') // clear → original order preserved
    expect(wrapper.vm.sortedFlows.map(f => f.rx_bytes)).toEqual([30, 10, 20])
  })

  it('paginatedFlows respects pageSize and totalPages reflects it', async () => {
    const flows = Array.from({ length: 25 }, (_, i) => makeFlow({ dst_port: i }))
    listFlows.mockResolvedValue({ flows, table: 't' })
    const wrapper = mountTab()
    await flushPromises()

    expect(wrapper.vm.totalPages).toBe(2)
    expect(wrapper.vm.paginatedFlows).toHaveLength(20)
    wrapper.vm.currentPage = 2
    await flushPromises()
    expect(wrapper.vm.paginatedFlows).toHaveLength(5)
  })

  it('destBarWidth scales relative to top destination with a 5% floor', async () => {
    getTopDestinations.mockResolvedValue([
      { dst_ip: '1.1.1.1', dst_port: 53, connection_count: 100 },
      { dst_ip: '2.2.2.2', dst_port: 80, connection_count: 1 },
    ])
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.vm.destBarWidth({ connection_count: 100 })).toBe('100%')
    // 1/100 = 1% → clamped up to 5%
    expect(wrapper.vm.destBarWidth({ connection_count: 1 })).toBe('5%')
  })

  it('getAgentName / selectedAgentLabel fall back to agent_id when unknown', async () => {
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.vm.getAgentName('unknown-agent')).toBe('unknown-agent')
    expect(wrapper.vm.selectedAgentLabel).toBe('All Agents')
  })

  it('selectTimeRange updates the filter and re-fetches', async () => {
    const wrapper = mountTab()
    await flushPromises()
    listFlows.mockClear()
    wrapper.vm.selectTimeRange('7d')
    await flushPromises()
    expect(wrapper.vm.filters.time_range).toBe('7d')
    expect(listFlows).toHaveBeenCalledTimes(1)
  })
})
