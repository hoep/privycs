// @vitest-environment jsdom
/**
 * PeerUptimeHeatmap — unit tests
 *
 * A pure, deterministic CSS-grid heatmap (no ECharts, no network). We assert
 * the empty-state branch, the derived `totalPeers` / `isTruncated` flags, and
 * the `matrix` computed that turns the flat `data` array into peer rows x
 * timestamp cells with up/down/no-data classes and tooltips, plus the top-N
 * (maxPeers = 15) truncation behaviour.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import PeerUptimeHeatmap from './PeerUptimeHeatmap.vue'

function mountHeatmap(props = {}) {
  return mount(PeerUptimeHeatmap, { props: { data: [], ...props } })
}

// Two timestamps, two peers, mixed connected state.
const SAMPLE = [
  { peer_id: 1, peer_name: 'alpha', timestamp: '2024-01-01T00:00:00Z', is_connected: true },
  { peer_id: 1, peer_name: 'alpha', timestamp: '2024-01-01T00:10:00Z', is_connected: false },
  { peer_id: 2, peer_name: 'bravo', timestamp: '2024-01-01T00:00:00Z', is_connected: true },
  // peer 2 has no row for the 00:10 timestamp -> a "no data" cell
]

describe('PeerUptimeHeatmap', () => {
  it('renders the empty state when data is empty', () => {
    const wrapper = mountHeatmap({ data: [] })
    expect(wrapper.find('.empty-state').exists()).toBe(true)
    expect(wrapper.text()).toContain('No Connection History')
    expect(wrapper.find('.heat-grid').exists()).toBe(false)
  })

  it('hasData / totalPeers reflect distinct peer_ids', () => {
    const wrapper = mountHeatmap({ data: SAMPLE })
    expect(wrapper.vm.hasData).toBe(true)
    expect(wrapper.vm.totalPeers).toBe(2)
  })

  it('totalPeers is 0 and isTruncated false for empty data', () => {
    const wrapper = mountHeatmap({ data: [] })
    expect(wrapper.vm.totalPeers).toBe(0)
    expect(wrapper.vm.isTruncated).toBe(false)
  })

  it('builds one matrix row per peer and one cell per distinct timestamp', () => {
    const wrapper = mountHeatmap({ data: SAMPLE })
    const { rows, xLabels } = wrapper.vm.matrix
    expect(rows).toHaveLength(2)
    // Two distinct timestamps -> two cells per row, two x labels.
    expect(rows[0].cells).toHaveLength(2)
    expect(xLabels).toHaveLength(2)
  })

  it('maps is_connected to up/down classes and missing rows to no-data', () => {
    const wrapper = mountHeatmap({ data: SAMPLE })
    const { rows } = wrapper.vm.matrix
    const alpha = rows.find(r => r.peer === 'alpha')
    const bravo = rows.find(r => r.peer === 'bravo')
    // alpha: connected then disconnected
    expect(alpha.cells[0].cls).toBe('up')
    expect(alpha.cells[1].cls).toBe('down')
    // bravo: connected at t0, no row at t1 -> empty class (no data)
    expect(bravo.cells[0].cls).toBe('up')
    expect(bravo.cells[1].cls).toBe('')
  })

  it('cell tooltips include the peer name, time and human state', () => {
    const wrapper = mountHeatmap({ data: SAMPLE })
    const alpha = wrapper.vm.matrix.rows.find(r => r.peer === 'alpha')
    expect(alpha.cells[0].title).toContain('alpha')
    expect(alpha.cells[0].title).toContain('Connected')
    expect(alpha.cells[1].title).toContain('Disconnected')
    const bravo = wrapper.vm.matrix.rows.find(r => r.peer === 'bravo')
    expect(bravo.cells[1].title).toContain('No data')
  })

  it('truncates to the first 15 peers (by sorted peer_id) and flags isTruncated', () => {
    const big = []
    for (let id = 1; id <= 20; id++) {
      big.push({ peer_id: id, peer_name: `p${id}`, timestamp: '2024-01-01T00:00:00Z', is_connected: true })
    }
    const wrapper = mountHeatmap({ data: big })
    expect(wrapper.vm.totalPeers).toBe(20)
    expect(wrapper.vm.isTruncated).toBe(true)
    expect(wrapper.vm.matrix.rows).toHaveLength(15)
    expect(wrapper.find('.trunc').text()).toContain('top 15 of 20')
  })

  it('renders a legend with the three states once data is present', () => {
    const wrapper = mountHeatmap({ data: SAMPLE })
    const legend = wrapper.find('.heat-legend')
    expect(legend.exists()).toBe(true)
    expect(legend.text()).toContain('Connected')
    expect(legend.text()).toContain('Disconnected')
    expect(legend.text()).toContain('No data')
  })
})
