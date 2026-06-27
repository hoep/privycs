// @vitest-environment jsdom
/**
 * FragmentationAnalyticsTab — unit tests
 *
 * Covers the tab's pure, deterministic logic without the network layer. The
 * app-local `@/config/api` module is vi.mock'd so loadData is inert. The
 * echarts `<v-chart>` is stubbed via mount-scoped global.stubs (never
 * vi.mock'd), the chart-theme store gets a real Pinia via global.plugins (not
 * mocked), and ResizeObserver is polyfilled with snapshot+restore so vue-echarts
 * imports cleanly under jsdom.
 *
 *   - sortedAgents: numeric-aware id sort, no prop mutation
 *   - interfaces / filteredInterfaces: distinct names, _global excluded, filter
 *   - latestStats: latest-timestamp pick, tx_dropped/tx_errors summed
 *   - getSeriesForInterface: [time, value] pairs for one interface
 *   - isRawData: true for table_type raw/1min
 */
import { describe, it, expect, vi, afterEach, beforeEach, beforeAll, afterAll } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'

vi.mock('@/config/api', () => ({
  apiRequest: vi.fn().mockResolvedValue({ data: [], data_points: 0, table: '' }),
}))

import FragmentationAnalyticsTab from './FragmentationAnalyticsTab.vue'

const STUBS = {
  VChart: true,
  'v-chart': true,
  // vue-echarts registers its component as `Echarts`; stub that name too so the
  // real canvas-backed chart never mounts under jsdom.
  Echarts: true,
  AppTooltip: { template: '<div><slot /></div>' },
  Menu: { template: '<div><slot /></div>' },
  MenuButton: { template: '<button><slot /></button>' },
  MenuItems: { template: '<div><slot /></div>' },
  MenuItem: { template: '<div><slot /></div>' },
}

function mountTab(props = {}) {
  return mount(FragmentationAnalyticsTab, {
    props: { agentId: null, agents: [], ...props },
    global: { stubs: STUBS, plugins: [createPinia()] },
  })
}

let savedRO
beforeAll(() => {
  savedRO = globalThis.ResizeObserver
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
})

afterAll(() => {
  globalThis.ResizeObserver = savedRO
})

beforeEach(() => {
  localStorage.clear()
})

afterEach(() => {
  vi.restoreAllMocks()
})

const SAMPLE = [
  { interface_name: 'wg0', time: '2024-01-01T00:00:00Z', ip_frag_fails: 1, ip_frag_creates: 10, tx_dropped: 2, tx_errors: 3 },
  { interface_name: 'wg0', time: '2024-01-01T00:05:00Z', ip_frag_fails: 4, ip_frag_creates: 40, tx_dropped: 5, tx_errors: 6 },
  { interface_name: 'wg1', time: '2024-01-01T00:05:00Z', ip_frag_fails: 7, ip_frag_creates: 70, tx_dropped: 1, tx_errors: 1 },
  { interface_name: '_global', time: '2024-01-01T00:05:00Z', ip_frag_fails: 9, ip_frag_creates: 90, tx_dropped: 9, tx_errors: 9 },
]

describe('FragmentationAnalyticsTab', () => {
  it('sortedAgents sorts numerically by id and does not mutate the prop', () => {
    const agents = [{ id: 'agent-10' }, { id: 'agent-2' }, { id: 'agent-1' }]
    const wrapper = mountTab({ agents })
    expect(wrapper.vm.sortedAgents.map(a => a.id)).toEqual(['agent-1', 'agent-2', 'agent-10'])
    expect(agents.map(a => a.id)).toEqual(['agent-10', 'agent-2', 'agent-1'])
  })

  it('interfaces returns distinct names excluding _global, sorted', async () => {
    const wrapper = mountTab()
    wrapper.vm.chartData = SAMPLE
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.interfaces).toEqual(['wg0', 'wg1'])
  })

  it('filteredInterfaces narrows to the selected interface', async () => {
    const wrapper = mountTab()
    wrapper.vm.chartData = SAMPLE
    wrapper.vm.selectedInterface = 'wg1'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.filteredInterfaces).toEqual(['wg1'])
  })

  it('latestStats returns zeros when there is no data', () => {
    const wrapper = mountTab()
    expect(wrapper.vm.latestStats).toEqual({ ipFragFails: 0, ipFragCreates: 0, txDropped: 0, txErrors: 0 })
  })

  it('latestStats uses the latest timestamp and sums tx fields across rows', async () => {
    const wrapper = mountTab()
    wrapper.vm.chartData = SAMPLE
    await wrapper.vm.$nextTick()
    // Latest timestamp is 00:05; rows there: wg0, wg1, _global.
    const stats = wrapper.vm.latestStats
    // ipFragFails/Creates read the first latest row.
    expect(stats.ipFragFails).toBe(4)
    expect(stats.ipFragCreates).toBe(40)
    // tx fields summed across all latest rows: 5 + 1 + 9 = 15 ; 6 + 1 + 9 = 16.
    expect(stats.txDropped).toBe(15)
    expect(stats.txErrors).toBe(16)
  })

  it('latestStats respects the selected interface filter', async () => {
    const wrapper = mountTab()
    wrapper.vm.chartData = SAMPLE
    wrapper.vm.selectedInterface = 'wg0'
    await wrapper.vm.$nextTick()
    const stats = wrapper.vm.latestStats
    // Only the wg0 row at the latest timestamp (00:05).
    expect(stats.ipFragFails).toBe(4)
    expect(stats.txDropped).toBe(5)
  })

  it('getSeriesForInterface returns [timestamp, value] pairs for one interface', async () => {
    const wrapper = mountTab()
    wrapper.vm.chartData = SAMPLE
    await wrapper.vm.$nextTick()
    const series = wrapper.vm.getSeriesForInterface('wg0', 'ip_frag_fails')
    expect(series).toHaveLength(2)
    expect(series[0][1]).toBe(1)
    expect(series[1][1]).toBe(4)
    // First element of each pair is an epoch timestamp.
    expect(series[0][0]).toBe(new Date('2024-01-01T00:00:00Z').getTime())
  })

  it('isRawData flags raw/1min table types and is false otherwise', async () => {
    const wrapper = mountTab()
    wrapper.vm.adaptiveMetadata = { table_type: 'raw' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isRawData).toBe(true)
    wrapper.vm.adaptiveMetadata = { table_type: 'hourly' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isRawData).toBe(false)
  })
})
