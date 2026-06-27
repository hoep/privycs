// @vitest-environment jsdom
/**
 * NetworkAnalyticsTab — unit tests
 *
 * We cover the tab's pure, deterministic logic — the byte/bandwidth/number
 * formatters and the derived computeds — without exercising the network
 * layer. The app-local data services (`@/services/analyticsApi`,
 * `@/config/api`) are vi.mock'd so onMounted's loadMetrics is inert.
 *
 *   - formatBytes: 0 -> '0 B', otherwise scaled unit with 1 decimal
 *   - formatBandwidth: Mbps below 1000, else Gbps with 1 decimal
 *   - formatNumber: raw / K / M thresholds
 *   - sortedAgents: numeric-aware id sort, does not mutate the prop
 *   - isRawData: true for table_type raw/1min
 *   - aggregatedMetrics: zero-filled default vs mapped values
 *
 * The echarts-backed child charts, Headless Menu, and AppTooltip are stubbed
 * via mount-scoped global.stubs (never vi.mock'd — shared/UI libs).
 */
import { describe, it, expect, vi, afterEach, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@/services/analyticsApi', () => ({
  getNetworkMetrics: vi.fn().mockResolvedValue(null),
  getNetworkTraffic: vi.fn().mockResolvedValue(null),
  getNetworkInterfaces: vi.fn().mockResolvedValue(null),
}))

vi.mock('@/config/api', () => ({
  apiRequest: vi.fn().mockResolvedValue({}),
}))

import NetworkAnalyticsTab from './NetworkAnalyticsTab.vue'

const STUBS = {
  NetworkTrafficChart: true,
  NetworkBandwidthChart: true,
  AppTooltip: { template: '<div><slot /></div>' },
  Menu: { template: '<div><slot /></div>' },
  MenuButton: { template: '<button><slot /></button>' },
  MenuItems: { template: '<div><slot /></div>' },
  MenuItem: { template: '<div><slot /></div>' },
}

function mountTab(props = {}) {
  return mount(NetworkAnalyticsTab, {
    props: { agentId: null, agents: [], ...props },
    global: { stubs: STUBS },
  })
}

beforeEach(() => {
  localStorage.clear()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('NetworkAnalyticsTab', () => {
  it('formatBytes: 0 bytes renders as "0 B" and scales with one decimal', () => {
    const wrapper = mountTab()
    expect(wrapper.vm.formatBytes(0)).toBe('0 B')
    expect(wrapper.vm.formatBytes(1024)).toBe('1.0 KB')
    expect(wrapper.vm.formatBytes(1536)).toBe('1.5 KB')
    expect(wrapper.vm.formatBytes(1024 * 1024)).toBe('1.0 MB')
  })

  it('formatBandwidth: stays in Mbps below 1000, switches to Gbps above', () => {
    const wrapper = mountTab()
    expect(wrapper.vm.formatBandwidth(250)).toBe('250.0 Mbps')
    expect(wrapper.vm.formatBandwidth(1500)).toBe('1.5 Gbps')
    expect(wrapper.vm.formatBandwidth(1000)).toBe('1.0 Gbps')
  })

  it('formatNumber: raw, thousands (K) and millions (M)', () => {
    const wrapper = mountTab()
    expect(wrapper.vm.formatNumber(42)).toBe('42')
    expect(wrapper.vm.formatNumber(2500)).toBe('2.5K')
    expect(wrapper.vm.formatNumber(3_400_000)).toBe('3.4M')
  })

  it('sortedAgents sorts ids numeric-aware without mutating the prop', () => {
    const agents = [{ id: 'a-10' }, { id: 'a-2' }, { id: 'a-1' }]
    const wrapper = mountTab({ agents })
    expect(wrapper.vm.sortedAgents.map((a) => a.id)).toEqual(['a-1', 'a-2', 'a-10'])
    // original prop array is untouched
    expect(agents.map((a) => a.id)).toEqual(['a-10', 'a-2', 'a-1'])
  })

  it('aggregatedMetrics returns a zero-filled default when no data is loaded', () => {
    const wrapper = mountTab()
    expect(wrapper.vm.aggregatedMetrics).toEqual({
      total_traffic_bytes: 0,
      avg_bandwidth_mbps: 0,
      active_interfaces: 0,
      network_efficiency: 0,
      total_rx_bytes: 0,
      total_tx_bytes: 0,
    })
  })

  it('aggregatedMetrics maps loaded metric fields through', async () => {
    const wrapper = mountTab()
    wrapper.vm.metricsData = {
      total_traffic_bytes: 2048,
      avg_bandwidth_mbps: 12.5,
      active_interfaces: 4,
      network_efficiency: 88,
      total_rx_bytes: 1000,
      total_tx_bytes: 1048,
    }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.aggregatedMetrics.total_traffic_bytes).toBe(2048)
    expect(wrapper.vm.aggregatedMetrics.active_interfaces).toBe(4)
  })

  it('isRawData reflects the adaptive metadata table_type', async () => {
    const wrapper = mountTab()
    expect(wrapper.vm.isRawData).toBe(false)
    wrapper.vm.adaptiveMetadata = { table_type: 'raw' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isRawData).toBe(true)
    wrapper.vm.adaptiveMetadata = { table_type: '1min' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isRawData).toBe(true)
    wrapper.vm.adaptiveMetadata = { table_type: 'hourly' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isRawData).toBe(false)
  })

  it('renders the formatted KPI values into the dashboard cells', () => {
    const wrapper = mountTab()
    // default aggregated metrics -> all zero-formatted
    const cells = wrapper.findAll('.dx-kpi .v').map((c) => c.text())
    expect(cells[0]).toBe('0 B') // total traffic
    expect(cells[1]).toBe('0.0 Mbps') // avg bandwidth
    expect(cells[2]).toBe('0') // active interfaces
  })
})
