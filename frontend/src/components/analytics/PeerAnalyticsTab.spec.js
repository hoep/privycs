// @vitest-environment jsdom
/**
 * PeerAnalyticsTab — unit tests
 *
 * Covers the tab's pure, deterministic logic without the network layer. The
 * app-local data module (`@/config/api`) is vi.mock'd so onMounted's loadData
 * is inert. The echarts-backed child charts and the Headless Menu are stubbed
 * via mount-scoped global.stubs (never vi.mock'd — shared/UI libs).
 *
 *   - formatBytes / formatDuration: scaled units, threshold rounding
 *   - sortBy: 3-state asc -> desc -> cleared cycle
 *   - sortedPeers: column/direction sort, null handling, no prop mutation
 *   - displayPeers / interfaceList: agent + interface filters
 *   - aggregatedMetrics: zero-filled default vs mapped values
 *   - isRawData: true for table_type raw/1min
 */
import { describe, it, expect, vi, afterEach, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('@/config/api', () => ({
  apiRequest: vi.fn().mockResolvedValue({}),
}))

import PeerAnalyticsTab from './PeerAnalyticsTab.vue'

const STUBS = {
  PeerTrafficChart: true,
  PeerBandwidthChart: true,
  PeerUptimeHeatmap: true,
  PeerHandshakeDistribution: true,
  Menu: { template: '<div><slot /></div>' },
  MenuButton: { template: '<button><slot /></button>' },
  MenuItems: { template: '<div><slot /></div>' },
  MenuItem: { template: '<div><slot /></div>' },
}

// Mount and let onMounted's async loadData settle (the mocked apiRequest resolves
// to {} and resets the data refs to their empty defaults). Tests then set their
// own fixtures on top of a quiesced component, so no late promise wipes them.
async function mountTab(props = {}) {
  const wrapper = mount(PeerAnalyticsTab, {
    props: { agentId: null, agents: [], ...props },
    global: { stubs: STUBS },
  })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  localStorage.clear()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('PeerAnalyticsTab', () => {
  it('formatBytes: 0 -> "0 B" and scales with one decimal', async () => {
    const wrapper = await mountTab()
    expect(wrapper.vm.formatBytes(0)).toBe('0 B')
    expect(wrapper.vm.formatBytes(1024)).toBe('1.0 KB')
    expect(wrapper.vm.formatBytes(1024 * 1024)).toBe('1.0 MB')
  })

  it('formatDuration: seconds / minutes / hours / days thresholds', async () => {
    const wrapper = await mountTab()
    expect(wrapper.vm.formatDuration(0)).toBe('0s')
    expect(wrapper.vm.formatDuration(45)).toBe('45s')
    expect(wrapper.vm.formatDuration(120)).toBe('2m')
    expect(wrapper.vm.formatDuration(3600)).toBe('1.0h')
    expect(wrapper.vm.formatDuration(86400)).toBe('1.0d')
  })

  it('sortBy cycles a column through asc -> desc -> cleared', async () => {
    const wrapper = await mountTab()
    wrapper.vm.sortBy('peer_name')
    expect(wrapper.vm.sortColumn).toBe('peer_name')
    expect(wrapper.vm.sortOrder).toBe('asc')
    wrapper.vm.sortBy('peer_name')
    expect(wrapper.vm.sortOrder).toBe('desc')
    wrapper.vm.sortBy('peer_name')
    expect(wrapper.vm.sortColumn).toBe(null)
    expect(wrapper.vm.sortOrder).toBe(null)
  })

  it('sortedPeers sorts ascending by name and leaves displayPeers untouched', async () => {
    const wrapper = await mountTab()
    wrapper.vm.peersData = [
      { peer_name: 'charlie' },
      { peer_name: 'alpha' },
      { peer_name: 'bravo' },
    ]
    wrapper.vm.sortColumn = 'peer_name'
    wrapper.vm.sortOrder = 'asc'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.sortedPeers.map(p => p.peer_name)).toEqual(['alpha', 'bravo', 'charlie'])
    // Source array unchanged (sort runs on a copy).
    expect(wrapper.vm.peersData[0].peer_name).toBe('charlie')
  })

  it('sortedPeers pushes null/undefined values to the end', async () => {
    const wrapper = await mountTab()
    wrapper.vm.peersData = [
      { peer_name: 'zeta', last_handshake: '2024-01-01T00:00:00Z' },
      { peer_name: 'omega', last_handshake: null },
    ]
    wrapper.vm.sortColumn = 'last_handshake'
    wrapper.vm.sortOrder = 'asc'
    await wrapper.vm.$nextTick()
    // null is always sorted last regardless of direction.
    expect(wrapper.vm.sortedPeers[1].peer_name).toBe('omega')
  })

  it('displayPeers applies the agent and interface filters in turn', async () => {
    const wrapper = await mountTab()
    wrapper.vm.peersData = [
      { agent_id: 'A', interface_name: 'wg0' },
      { agent_id: 'A', interface_name: 'wg1' },
      { agent_id: 'B', interface_name: 'wg0' },
    ]
    // No filters -> all rows.
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.displayPeers).toHaveLength(3)

    // Agent filter narrows to agent A.
    wrapper.vm.filterAgentId = 'A'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.displayPeers).toHaveLength(2)

    // Interface filter narrows further to a single row.
    wrapper.vm.filterInterfaceName = 'wg1'
    await wrapper.vm.$nextTick()
    await wrapper.vm.$nextTick()
    const filtered = wrapper.vm.displayPeers
    expect(filtered).toHaveLength(1)
    expect(filtered[0].interface_name).toBe('wg1')
  })

  it('aggregatedMetrics returns zeros when no metrics are loaded', async () => {
    const wrapper = await mountTab()
    expect(wrapper.vm.aggregatedMetrics).toEqual({
      total_traffic_bytes: 0,
      active_connections: 0,
      avg_handshake_age_seconds: 0,
      connection_stability: 0,
      total_rx_bytes: 0,
      total_tx_bytes: 0,
    })
  })

  it('aggregatedMetrics maps loaded values and isRawData flags raw tables', async () => {
    const wrapper = await mountTab()
    wrapper.vm.metricsData = { total_traffic_bytes: 500, active_connections: 3 }
    wrapper.vm.adaptiveMetadata = { table_type: 'raw' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.aggregatedMetrics.total_traffic_bytes).toBe(500)
    expect(wrapper.vm.aggregatedMetrics.active_connections).toBe(3)
    expect(wrapper.vm.isRawData).toBe(true)

    wrapper.vm.adaptiveMetadata = { table_type: 'hourly' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isRawData).toBe(false)
  })
})
