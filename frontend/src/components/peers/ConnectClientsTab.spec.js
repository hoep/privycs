// @vitest-environment jsdom
/**
 * ConnectClientsTab — unit tests
 *
 * Tab listing "connect_client" peers + enrollment tokens. Logic under test
 * (computed/methods in <script setup lang="ts">), asserted through rendered DOM:
 *   - connectPeers   filters props.peers down to peer_type === 'connect_client'
 *   - stats          total / connected / disconnected counts (rendered KPIs)
 *   - filteredPeers  status + interface + search filtering
 *   - sortedPeers    default A->Z by peer_name
 *   - empty-state    "No connect clients" when there are none
 *   - onMounted      loads enrollment tokens (getEnrollmentTokens mocked)
 *
 * APP-LOCAL deps are vi.mock'd and reset per-test:
 *   - @/services/connectEnrollmentApi (getEnrollmentTokens + mutations)
 *   - @/composables/useGeolocation / useDialog / useToast
 * The shared headlessui primitives and the echarts-backed PeersGeoGraph (geo
 * view is NOT the default) are stubbed mount-scoped — never vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const getEnrollmentTokens = vi.fn()
const createEnrollmentToken = vi.fn()
const apiRequest = vi.fn()

vi.mock('@/config/api.js', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))

vi.mock('@/services/connectEnrollmentApi', () => ({
  getEnrollmentTokens: (...a) => getEnrollmentTokens(...a),
  createEnrollmentToken: (...a) => createEnrollmentToken(...a),
  revokeEnrollmentToken: vi.fn(),
  deleteEnrollmentToken: vi.fn(),
}))
vi.mock('@/composables/useGeolocation', () => ({
  useGeolocation: () => ({
    geolocationAvailable: { value: false },
    lookupIP: vi.fn(),
    batchLookupIPs: vi.fn().mockResolvedValue(new Map()),
    checkGeolocationStatus: vi.fn().mockResolvedValue(false),
  }),
}))
vi.mock('@/composables/useDialog', () => ({
  useDialog: () => ({ showConfirm: vi.fn().mockResolvedValue(false) }),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast: vi.fn() }),
}))

import ConnectClientsTab from './ConnectClientsTab.vue'

const passThroughStub = (name) => ({
  name,
  render() {
    const slot = this.$slots.default
    return h('div', slot ? slot({ active: false, open: true, checked: false }) : [])
  },
})

const stubNames = [
  'Menu', 'MenuButton', 'MenuItems', 'MenuItem',
  'Dialog', 'DialogPanel', 'DialogTitle', 'TransitionChild', 'TransitionRoot',
  'Listbox', 'ListboxButton', 'ListboxOptions', 'ListboxOption',
  'RadioGroup', 'RadioGroupLabel', 'RadioGroupOption',
  'PeerAvatar', 'PeersGeoGraph', 'FlagIcon', 'GeolocationTooltip', 'AppTooltip',
]
const stubs = Object.fromEntries(stubNames.map((n) => [n, passThroughStub(n)]))

const PEERS = [
  { id: 1, peer_name: 'zeta', peer_type: 'connect_client', public_key: 'KZ', interface_name: 'wg0', interface_id: 1, allowed_ips: ['10.0.0.3/32'], endpoint: null, is_connected: true, last_handshake_time: null },
  { id: 2, peer_name: 'alpha', peer_type: 'connect_client', public_key: 'KA', interface_name: 'wg0', interface_id: 1, allowed_ips: ['10.0.0.2/32'], endpoint: null, is_connected: false, last_handshake_time: null },
  { id: 3, peer_name: 'regular', peer_type: 'client', public_key: 'KR', interface_name: 'wg0', interface_id: 1, allowed_ips: ['10.0.0.9/32'], endpoint: null, is_connected: true, last_handshake_time: null },
]

const INTERFACES = [{ id: 1, interface_name: 'wg0', interface_role: 'server' }]

function mountTab(props = {}) {
  return mount(ConnectClientsTab, {
    props: {
      peers: PEERS,
      interfaces: INTERFACES,
      loading: false,
      gatewayUrl: 'https://gw.example.test',
      ...props,
    },
    global: { stubs },
  })
}

beforeEach(() => {
  getEnrollmentTokens.mockReset()
  // loadTokens does `tokens.value = data || []` — the real API resolves an array.
  getEnrollmentTokens.mockResolvedValue([])
  createEnrollmentToken.mockReset().mockResolvedValue({ id: 1, token: 't', label: 'L' })
  apiRequest.mockReset().mockResolvedValue({
    users: [{ id: 'anna_berger', email: 'anna@example.com', full_name: 'Anna Berger' }],
  })
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('ConnectClientsTab', () => {
  it('loads enrollment tokens on mount', async () => {
    mountTab()
    await flushPromises()
    expect(getEnrollmentTokens).toHaveBeenCalled()
  })

  it('counts only connect_client peers in the stats KPIs', async () => {
    const wrapper = mountTab()
    await flushPromises()
    const kpiValues = wrapper.findAll('.if-kpi .v').map((n) => n.text())
    // total=2 (regular client excluded), connected=1, disconnected=1.
    expect(kpiValues[0]).toBe('2')
    expect(kpiValues[1]).toBe('1')
    expect(kpiValues[2]).toBe('1')
  })

  it('counts every redeemed token as used, also an expired or revoked one', async () => {
    const past = '2020-01-01T00:00:00Z', future = '2999-01-01T00:00:00Z'
    getEnrollmentTokens.mockResolvedValue([
      { id: 1, expires_at: past, max_uses: 1, use_count: 1, is_revoked: false },
      { id: 2, expires_at: future, max_uses: 1, use_count: 1, is_revoked: false },
      { id: 3, expires_at: future, max_uses: 1, use_count: 1, is_revoked: true },
      { id: 4, expires_at: future, max_uses: 5, use_count: 1, is_revoked: false },
      { id: 5, expires_at: future, max_uses: 1, use_count: 0, is_revoked: false },
      { id: 6, expires_at: past, max_uses: 1, use_count: 0, is_revoked: false },
    ])
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.vm.tokenStats).toEqual({ total: 6, active: 2, used: 4 })
  })

  it('excludes non-connect_client peers from the table', async () => {
    const wrapper = mountTab()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('zeta')
    expect(text).toContain('alpha')
    expect(text).not.toContain('regular')
  })

  it('renders connect peers sorted A->Z by name by default', async () => {
    const wrapper = mountTab()
    await flushPromises()
    const text = wrapper.text()
    expect(text.indexOf('alpha')).toBeLessThan(text.indexOf('zeta'))
  })

  it('shows the empty state when there are no connect clients', async () => {
    const wrapper = mountTab({
      peers: [{ ...PEERS[2] }], // only a "client", no connect_client
    })
    await flushPromises()
    expect(wrapper.text()).toContain('No connect clients')
  })

  it('reports zero stats when no connect clients exist', async () => {
    const wrapper = mountTab({ peers: [{ ...PEERS[2] }] })
    await flushPromises()
    const kpiValues = wrapper.findAll('.if-kpi .v').map((n) => n.text())
    expect(kpiValues[0]).toBe('0')
    expect(kpiValues[1]).toBe('0')
    expect(kpiValues[2]).toBe('0')
  })

  it('counts both connected and disconnected connect clients', async () => {
    const wrapper = mountTab({
      peers: [
        { ...PEERS[0], is_connected: true },
        { ...PEERS[1], is_connected: true },
      ],
    })
    await flushPromises()
    const kpiValues = wrapper.findAll('.if-kpi .v').map((n) => n.text())
    expect(kpiValues[0]).toBe('2')
    expect(kpiValues[1]).toBe('2')
    expect(kpiValues[2]).toBe('0')
  })

  it('renders without throwing for an empty peers/interfaces set', async () => {
    const wrapper = mountTab({ peers: [], interfaces: [] })
    await flushPromises()
    expect(wrapper.text()).toContain('No connect clients')
    expect(getEnrollmentTokens).toHaveBeenCalled()
  })

  it('offers the users as token owners and sends the chosen user_id', async () => {
    const wrapper = mountTab()
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/users')
    const opts = wrapper.vm.userOptions
    expect(opts[0]).toEqual({ value: '', label: 'No user' })
    expect(opts[1]).toEqual({ value: 'anna_berger', label: 'Anna Berger (anna@example.com)' })

    wrapper.vm.newToken.label = 'Laptops'
    wrapper.vm.newToken.interface_id = 1
    wrapper.vm.newToken.user_id = 'anna_berger'
    await wrapper.vm.createToken()
    expect(createEnrollmentToken.mock.calls[0][0].user_id).toBe('anna_berger')
  })
})
