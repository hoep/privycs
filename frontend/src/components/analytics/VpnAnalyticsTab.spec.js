// @vitest-environment jsdom
/**
 * VpnAnalyticsTab — unit tests
 *
 * Covers the tab's pure, deterministic logic without the network layer. The
 * app-local data modules (`@/services/analyticsApi`, `@/config/api`) are
 * vi.mock'd so onMounted's loadMetrics is inert. Child components (PeerAvatar,
 * FlagIcon, GeolocationTooltip, AppTooltip) and the Headless Menu are stubbed
 * via mount-scoped global.stubs (never vi.mock'd — shared/UI libs).
 *
 *   - formatBytes / formatBandwidth: scaled units with one decimal
 *   - getTimeRangeSeconds: known ranges + default fallback
 *   - aggregatedMetrics: zero default + avg-bandwidth derivation
 *   - sortedPeers + toggleSort: column/direction sort, no prop mutation
 *   - isRawData: true for table_type raw/1min
 */
import { describe, it, expect, vi, afterEach, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('@/services/analyticsApi', () => ({
  getVpnMetrics: vi.fn().mockResolvedValue(null),
  getVpnTraffic: vi.fn().mockResolvedValue(null),
  getVpnPeers: vi.fn().mockResolvedValue(null),
}))

vi.mock('@/config/api', () => ({
  apiRequest: vi.fn().mockResolvedValue({}),
}))

import VpnAnalyticsTab from './VpnAnalyticsTab.vue'

const STUBS = {
  PeerAvatar: true,
  FlagIcon: true,
  GeolocationTooltip: true,
  AppTooltip: { template: '<div><slot /></div>' },
  Menu: { template: '<div><slot /></div>' },
  MenuButton: { template: '<button><slot /></button>' },
  MenuItems: { template: '<div><slot /></div>' },
  MenuItem: { template: '<div><slot /></div>' },
}

// Mount and let onMounted's async loadMetrics settle (the mocked services resolve
// and reset the data refs to their empty defaults). Tests then set their own
// fixtures on top of a quiesced component, so no late promise wipes them.
async function mountTab(props = {}) {
  const wrapper = mount(VpnAnalyticsTab, {
    props: { agentId: 'agent-1', agents: [], ...props },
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

describe('VpnAnalyticsTab', () => {
  it('formatBytes: 0 -> "0 B" and scales with one decimal', async () => {
    const wrapper = await mountTab()
    expect(wrapper.vm.formatBytes(0)).toBe('0 B')
    expect(wrapper.vm.formatBytes(1024)).toBe('1.0 KB')
    expect(wrapper.vm.formatBytes(1024 * 1024 * 1024)).toBe('1.0 GB')
  })

  it('formatBandwidth: 0 -> "0 B/s" and scales per second', async () => {
    const wrapper = await mountTab()
    expect(wrapper.vm.formatBandwidth(0)).toBe('0 B/s')
    expect(wrapper.vm.formatBandwidth(2048)).toBe('2.0 KB/s')
  })

  it('getTimeRangeSeconds: known ranges plus default fallback', async () => {
    const wrapper = await mountTab()
    expect(wrapper.vm.getTimeRangeSeconds('1h')).toBe(3600)
    expect(wrapper.vm.getTimeRangeSeconds('7d')).toBe(7 * 24 * 3600)
    // The buttons of the page use these names.
    expect(wrapper.vm.getTimeRangeSeconds('1d')).toBe(24 * 3600)
    expect(wrapper.vm.getTimeRangeSeconds('1w')).toBe(7 * 24 * 3600)
    expect(wrapper.vm.getTimeRangeSeconds('1y')).toBe(365 * 24 * 3600)
    // Unknown range falls back to one hour.
    expect(wrapper.vm.getTimeRangeSeconds('nonsense')).toBe(3600)
  })

  it('aggregatedMetrics returns zeros when no metrics are loaded', async () => {
    const wrapper = await mountTab()
    expect(wrapper.vm.aggregatedMetrics).toEqual({
      total_vpn_traffic_bytes: 0,
      avg_bandwidth_bytes_per_sec: 0,
      avg_latency_ms: 0,
      latency_measured: false,
      connection_stability: 0,
    })
  })

  it('aggregatedMetrics derives avg bandwidth from rx+tx over the time range', async () => {
    const wrapper = await mountTab()
    // 3600 bytes total over the default '1h' (3600s) range -> 1 byte/s.
    wrapper.vm.metricsData = {
      total_rx_bytes: 2000,
      total_tx_bytes: 1600,
      total_vpn_traffic_bytes: 3600,
      avg_latency_ms: 12,
    }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.aggregatedMetrics.avg_bandwidth_bytes_per_sec).toBe(1)
    expect(wrapper.vm.aggregatedMetrics.total_vpn_traffic_bytes).toBe(3600)
    expect(wrapper.vm.aggregatedMetrics.avg_latency_ms).toBe(12)
  })

  it('toggleSort: same column flips direction, new column resets to desc', async () => {
    const wrapper = await mountTab()
    // Default column is 'traffic' / 'desc'.
    wrapper.vm.toggleSort('traffic')
    expect(wrapper.vm.sortDirection).toBe('asc')
    wrapper.vm.toggleSort('latency')
    expect(wrapper.vm.sortColumn).toBe('latency')
    expect(wrapper.vm.sortDirection).toBe('desc')
  })

  it('sortedPeers orders by the active column without mutating the source', async () => {
    const wrapper = await mountTab()
    wrapper.vm.peersData = [
      { peer_name: 'a', peer_public_key: 'keyAAAAAAAAAAAAAAAAA', total_traffic_bytes: 100 },
      { peer_name: 'b', peer_public_key: 'keyBBBBBBBBBBBBBBBBB', total_traffic_bytes: 300 },
      { peer_name: 'c', peer_public_key: 'keyCCCCCCCCCCCCCCCCC', total_traffic_bytes: 200 },
    ]
    wrapper.vm.sortColumn = 'traffic'
    wrapper.vm.sortDirection = 'desc'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.sortedPeers.map(p => p.total_traffic_bytes)).toEqual([300, 200, 100])
    // Source order preserved.
    expect(wrapper.vm.peersData.map(p => p.total_traffic_bytes)).toEqual([100, 300, 200])
  })

  it('sortedPeers sorts string columns with localeCompare', async () => {
    const wrapper = await mountTab()
    wrapper.vm.peersData = [
      { peer_name: 'gamma', peer_public_key: 'keyGGGGGGGGGGGGGGGGG' },
      { peer_name: 'alpha', peer_public_key: 'keyAAAAAAAAAAAAAAAAA' },
      { peer_name: 'beta', peer_public_key: 'keyBBBBBBBBBBBBBBBBB' },
    ]
    wrapper.vm.sortColumn = 'name'
    wrapper.vm.sortDirection = 'asc'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.sortedPeers.map(p => p.peer_name)).toEqual(['alpha', 'beta', 'gamma'])
  })

  it('isRawData flags raw/1min table types and is false otherwise', async () => {
    const wrapper = await mountTab()
    wrapper.vm.adaptiveMetadata = { table_type: '1min' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isRawData).toBe(true)
    wrapper.vm.adaptiveMetadata = { table_type: 'daily' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.isRawData).toBe(false)
  })
})
