// @vitest-environment jsdom
/**
 * ShieldList — unit tests
 *
 * Connections table with client-side search/latency-filter/sort/pagination.
 * Logic under test (script-side):
 *   - filteredConnections: search across peer/exit/city fields, latency
 *     bucket filter (excellent/good/acceptable/poor), and multi-key sort
 *   - paginatedConnections / totalPages: pageSize=10 slicing
 *   - pure formatters: formatPeerName (truncate >20), formatPolicy
 *     (capitalize), getPolicyColorClass switch
 *   - row click + action buttons emit the documented events
 *
 * No app-local module is mocked (the component is self-contained). The
 * @headlessui Menu/* and the PeerAvatar/AppTooltip children are pass-through
 * stubs supplied via global.stubs — no SHARED lib is vi.mock'd.
 */
import { describe, it, expect } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import ShieldList from './ShieldList.vue'

const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ active: false }) : [])
  },
})

function makeConn(over = {}) {
  return {
    peer_id: over.peer_id ?? 'p1',
    peer_name: 'alpha-client',
    peer_type: 'other',
    exit_peer_name: 'exit-de',
    client_city: 'Vienna',
    client_country_code: 'AT',
    exit_city: 'Berlin',
    exit_country_code: 'DE',
    latency_ms: 42,
    routing_policy: 'latency',
    ...over,
  }
}

function mountList(connections = [], selectedConnection = null) {
  return mount(ShieldList, {
    props: { connections, selectedConnection },
    global: {
      stubs: {
        Menu: passthrough('Menu'),
        MenuButton: passthrough('MenuButton'),
        MenuItems: passthrough('MenuItems'),
        MenuItem: passthrough('MenuItem'),
        PeerAvatar: passthrough('PeerAvatar'),
        AppTooltip: passthrough('AppTooltip'),
      },
    },
  })
}

describe('ShieldList', () => {
  it('renders all connections by default and the "N of M" counter', async () => {
    const conns = [makeConn({ peer_id: 'a' }), makeConn({ peer_id: 'b' })]
    const wrapper = mountList(conns)
    await flushPromises()
    expect(wrapper.vm.filteredConnections).toHaveLength(2)
    expect(wrapper.text()).toContain('2 of 2')
  })

  it('search filters across peer name, exit name and city fields', async () => {
    const conns = [
      makeConn({ peer_id: 'a', peer_name: 'alpha-client', client_city: 'Vienna' }),
      makeConn({ peer_id: 'b', peer_name: 'beta-host', client_city: 'Linz' }),
    ]
    const wrapper = mountList(conns)
    wrapper.vm.searchQuery = 'vienna'
    await flushPromises()
    expect(wrapper.vm.filteredConnections).toHaveLength(1)
    expect(wrapper.vm.filteredConnections[0].peer_id).toBe('a')
  })

  it('latency bucket filter keeps only matching connections', async () => {
    const conns = [
      makeConn({ peer_id: 'a', latency_ms: 10 }),
      makeConn({ peer_id: 'b', latency_ms: 75 }),
      makeConn({ peer_id: 'c', latency_ms: 250 }),
    ]
    const wrapper = mountList(conns)
    wrapper.vm.selectedLatencyFilter = 'poor'
    await flushPromises()
    expect(wrapper.vm.filteredConnections.map((c) => c.peer_id)).toEqual(['c'])
    wrapper.vm.selectedLatencyFilter = 'excellent'
    await flushPromises()
    expect(wrapper.vm.filteredConnections.map((c) => c.peer_id)).toEqual(['a'])
  })

  it('sorts ascending and descending by latency', async () => {
    const conns = [
      makeConn({ peer_id: 'a', latency_ms: 100 }),
      makeConn({ peer_id: 'b', latency_ms: 20 }),
      makeConn({ peer_id: 'c', latency_ms: 60 }),
    ]
    const wrapper = mountList(conns)
    wrapper.vm.selectedSort = 'latency'
    await flushPromises()
    expect(wrapper.vm.filteredConnections.map((c) => c.peer_id)).toEqual(['b', 'c', 'a'])
    wrapper.vm.selectedSort = 'latency_desc'
    await flushPromises()
    expect(wrapper.vm.filteredConnections.map((c) => c.peer_id)).toEqual(['a', 'c', 'b'])
  })

  it('paginates at pageSize=10 and reports totalPages', async () => {
    const conns = Array.from({ length: 23 }, (_, i) =>
      makeConn({ peer_id: `p${i}`, latency_ms: i }),
    )
    const wrapper = mountList(conns)
    await flushPromises()
    expect(wrapper.vm.totalPages).toBe(3)
    expect(wrapper.vm.paginatedConnections).toHaveLength(10)
    wrapper.vm.currentPage = 3
    await flushPromises()
    expect(wrapper.vm.paginatedConnections).toHaveLength(3)
  })

  it('formatPeerName truncates names longer than 20 chars and formatPolicy capitalizes', () => {
    const wrapper = mountList([makeConn()])
    expect(wrapper.vm.formatPeerName('short')).toBe('short')
    expect(wrapper.vm.formatPeerName(null)).toBe('Unknown')
    expect(wrapper.vm.formatPeerName('a'.repeat(25))).toBe('a'.repeat(20) + '...')
    expect(wrapper.vm.formatPolicy('manual')).toBe('Manual')
    expect(wrapper.vm.formatPolicy(null)).toBe('Unknown')
  })

  it('getPolicyColorClass returns the geo class for geo and a fallback for unknown', () => {
    const wrapper = mountList([makeConn()])
    expect(wrapper.vm.getPolicyColorClass('geo')).toContain('info')
    expect(wrapper.vm.getPolicyColorClass('mystery')).toContain('surface-secondary')
  })

  it('emits connection-click with the row payload and view-details on the info button', async () => {
    const conn = makeConn({ peer_id: 'click-me' })
    const wrapper = mountList([conn])
    await flushPromises()
    await wrapper.find('tbody tr').trigger('click')
    expect(wrapper.emitted('connection-click')[0][0].peer_id).toBe('click-me')
    // Last action button in the row is "View Details"
    const buttons = wrapper.findAll('tbody tr button')
    await buttons[buttons.length - 1].trigger('click')
    expect(wrapper.emitted('view-details')[0][0].peer_id).toBe('click-me')
  })
})
