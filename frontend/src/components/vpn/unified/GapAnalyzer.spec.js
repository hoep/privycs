// @vitest-environment jsdom
/**
 * GapAnalyzer — unit tests
 *
 * The digital-twin interface comparator. The pure comparison engine lives in
 * ./gapAnalyzer.logic.js (kept REAL here — exercising it is the point). This
 * spec drives the component's own derived state:
 *   - interfaceOptions / cloneInterfaceOptions (same-protocol filtering + sort)
 *   - parentLabel / cloneLabel / canCompare
 *   - verdict roll-up and the sortBy()/sortedRows() sort state machine
 *   - itemClass() per-entry highlight, dlgDir() sync-direction, syncableActions
 *
 * App-local service modules are vi.mock'd (onMounted loads interfaces + twin
 * status). vue-router is a SHARED library, so instead of mocking it we install
 * a real in-memory router via global.plugins. Headless primitives are
 * pass-through stubs via global.stubs. No shared library is ever vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

const apiRequest = vi.fn()
const listInterfaces = vi.fn()

vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))
vi.mock('@/services/unifiedVpnApi', () => ({ listInterfaces: (...a) => listInterfaces(...a) }))
vi.mock('@/services/interfacesApi', () => ({ getInterface: vi.fn().mockResolvedValue({}) }))
vi.mock('@/services/overlayClientRoutingApi', () => ({
  listPeerBypassNetworks: vi.fn().mockResolvedValue([]),
  listPeerExcludedNetworks: vi.fn().mockResolvedValue([]),
  getPeerRouting: vi.fn().mockResolvedValue({ configured: false }),
}))
vi.mock('@/services/ipsecApi', () => ({ listIPSecBypassNetworks: vi.fn().mockResolvedValue([]) }))

import GapAnalyzer from './GapAnalyzer.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ active: false, selected: false }) : [])
  },
})

const stubs = {
  Listbox: passthrough('Listbox'),
  ListboxButton: passthrough('ListboxButton'),
  ListboxOptions: passthrough('ListboxOptions'),
  ListboxOption: passthrough('ListboxOption'),
  Dialog: passthrough('Dialog'),
  DialogPanel: passthrough('DialogPanel'),
  DialogTitle: passthrough('DialogTitle'),
  TransitionRoot: passthrough('TransitionRoot'),
  TransitionChild: passthrough('TransitionChild'),
  ConfirmationModal: true,
  AppSwitch: true,
  AppTooltip: true,
}

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', component: { render: () => h('div') } }],
  })
}

async function mountAnalyzer(interfaces = []) {
  listInterfaces.mockResolvedValue({ interfaces })
  apiRequest.mockResolvedValue({})
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(GapAnalyzer, {
    global: { plugins: [router], stubs },
  })
  await flushPromises()
  return wrapper
}

const WG = [
  { id: 1, interface_name: 'wg0', agent_id: 'parent', protocol: 'wireguard' },
  { id: 2, interface_name: 'wg1', agent_id: 'clone', protocol: 'wireguard' },
]

beforeEach(() => {
  apiRequest.mockReset()
  listInterfaces.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('GapAnalyzer', () => {
  it('renders the header and the empty-state prompt before any comparison', async () => {
    const wrapper = await mountAnalyzer()
    expect(wrapper.text()).toContain('Gap Analyzer')
    expect(wrapper.text()).toContain('Pick a parent and a clone interface')
  })

  it('interfaceOptions are built from the loaded interfaces and sorted by label', async () => {
    const wrapper = await mountAnalyzer([
      { id: 1, interface_name: 'wg-z', agent_id: 'a', protocol: 'wireguard' },
      { id: 2, interface_name: 'wg-a', agent_id: 'a', protocol: 'wireguard' },
    ])
    const labels = wrapper.vm.interfaceOptions.map(o => o.label)
    expect(labels[0]).toContain('wg-a')
    expect(labels[1]).toContain('wg-z')
  })

  it('cloneInterfaceOptions excludes the parent and keeps only same-protocol interfaces', async () => {
    const wrapper = await mountAnalyzer([
      { id: 1, interface_name: 'wg0', agent_id: 'a', protocol: 'wireguard' },
      { id: 2, interface_name: 'wg1', agent_id: 'b', protocol: 'wireguard' },
      { id: 3, interface_name: 'ov0', agent_id: 'c', protocol: 'openvpn' },
    ])
    wrapper.vm.selectedParentKey = 'wireguard:1'
    await flushPromises()
    const ids = wrapper.vm.cloneInterfaceOptions.map(o => o.id)
    expect(ids).toEqual([2]) // self (1) excluded, openvpn (3) excluded
  })

  it('parentLabel / cloneLabel resolve and canCompare requires two distinct ids', async () => {
    const wrapper = await mountAnalyzer(WG)
    expect(wrapper.vm.canCompare).toBe(false)
    wrapper.vm.selectedParentKey = 'wireguard:1'
    wrapper.vm.selectedCloneKey = 'wireguard:1'
    await flushPromises()
    expect(wrapper.vm.canCompare).toBe(false) // same id
    wrapper.vm.selectedCloneKey = 'wireguard:2'
    await flushPromises()
    expect(wrapper.vm.canCompare).toBe(true)
    expect(wrapper.vm.parentLabel).toContain('wg0')
    expect(wrapper.vm.cloneLabel).toContain('wg1')
  })

  it('verdict counts gapped rows and surfaces the structural totals', async () => {
    const wrapper = await mountAnalyzer(WG)
    wrapper.vm.allRows = [
      { peer: 'p1', field: 'address', gap: true },
      { peer: 'p1', field: 'keepalive', gap: false },
      { peer: 'p2', field: 'address', gap: true },
    ]
    wrapper.vm.structural = { onlyParent: 1, onlyClone: 0, peerPairs: 2 }
    await flushPromises()
    expect(wrapper.vm.verdict).toEqual({ gaps: 2, peerPairs: 2, onlyParent: 1, onlyClone: 0 })
  })

  it('sortBy toggles order on the same column and resets to asc on a new column', async () => {
    const wrapper = await mountAnalyzer(WG)
    expect(wrapper.vm.sortColumn).toBe('status')
    expect(wrapper.vm.sortOrder).toBe('desc')
    wrapper.vm.sortBy('status') // same column → flip
    expect(wrapper.vm.sortOrder).toBe('asc')
    wrapper.vm.sortBy('peer') // new column → asc
    expect(wrapper.vm.sortColumn).toBe('peer')
    expect(wrapper.vm.sortOrder).toBe('asc')
  })

  it('sortedRows honours showOnlyDiffs and sorts by the active column', async () => {
    const wrapper = await mountAnalyzer(WG)
    wrapper.vm.allRows = [
      { peer: 'bravo', field: 'a', gap: true },
      { peer: 'alpha', field: 'b', gap: false },
    ]
    wrapper.vm.showOnlyDiffs = true
    await flushPromises()
    // only the gapped row survives
    expect(wrapper.vm.sortedRows.map(r => r.peer)).toEqual(['bravo'])
    wrapper.vm.showOnlyDiffs = false
    wrapper.vm.sortBy('peer') // status→peer, asc
    await flushPromises()
    expect(wrapper.vm.sortedRows.map(r => r.peer)).toEqual(['alpha', 'bravo'])
  })

  it('itemClass highlights only entries missing from the other side of a gapped row', async () => {
    const wrapper = await mountAnalyzer(WG)
    const gapRow = { gap: true }
    // present on both sides → no highlight
    expect(wrapper.vm.itemClass(gapRow, '10.0.0.5', ['10.0.0.5'])).toBe('')
    // missing on the other side → highlighted (non-empty class)
    expect(wrapper.vm.itemClass(gapRow, '10.0.0.9', ['10.0.0.5'])).not.toBe('')
    // a matched (non-gap) row never highlights
    expect(wrapper.vm.itemClass({ gap: false }, '10.0.0.9', [])).toBe('')
  })
})

// ---------------------------------------------------------------------------
// GAP DETECTION — the compared field set per protocol must equal the set the
// backend reconciler syncs. Anything less hides drift; anything more promises a
// fix the sync will never deliver.
// ---------------------------------------------------------------------------

const IPSEC = [
  { id: 5, interface_name: 'ipsec0', agent_id: 'p', protocol: 'ipsec', network_address: '10.30.0.0/24' },
  { id: 6, interface_name: 'ipsec1', agent_id: 'c', protocol: 'ipsec', network_address: '10.40.0.0/24' },
]
const OVPN = [
  { id: 8, interface_name: 'ovpn0', agent_id: 'p', protocol: 'openvpn', network_address: '10.50.0.0/24' },
  { id: 9, interface_name: 'ovpn1', agent_id: 'c', protocol: 'openvpn', network_address: '10.60.0.0/24' },
]

// Drive buildPairRows directly with the protocol spec — the same call
// runCompare() makes, minus the fetching.
const rowsFor = async (wrapper, protocol, parentEnt, cloneEnt, opts = {}) => {
  const { getProtocolSpec } = await import('./gapAnalyzer.logic')
  const ctx = opts.ctx || { parentIfaceAddr: [], cloneIfaceAddr: [] }
  return wrapper.vm.buildPairRows(
    protocol, getProtocolSpec(protocol), ctx, parentEnt, cloneEnt,
    opts.bypassMap || {}, opts.excludedMap || {}, opts.ruleMap || {})
}
const rowFor = (rows, field) => rows.find(r => r.field === field)

describe('GapAnalyzer gap detection (per protocol)', () => {
  it('WireGuard diffs every settings column of the sync plan', async () => {
    const wrapper = await mountAnalyzer(WG)
    const rows = await rowsFor(wrapper, 'wireguard',
      { id: 1, peer_name: 'alice', public_key: 'K', allowed_ips: '10.10.0.5/32', peer_type: 'client', user_id: 'u1', persistent_keepalive: 25, dns_only: false, expires_at: null },
      { id: 2, peer_name: 'alice', public_key: 'K', allowed_ips: '10.20.0.5/32', peer_type: 'site', user_id: 'u2', persistent_keepalive: 15, dns_only: true, expires_at: null })

    for (const f of ['peer_type', 'user_id', 'persistent_keepalive', 'dns_only']) {
      expect(rowFor(rows, f), `missing row: ${f}`).toBeTruthy()
      expect(rowFor(rows, f).gap, `${f} must be a gap`).toBe(true)
    }
    // equal values never produce a gap (steady state = no drift reported)
    expect(rowFor(rows, 'peer_name').gap).toBe(false)
    expect(rowFor(rows, 'expires_at').gap).toBe(false)
  })

  it('WireGuard: client_allowed_ips is derived, never a gap', async () => {
    const wrapper = await mountAnalyzer(WG)
    const rows = await rowsFor(wrapper, 'wireguard',
      { id: 1, peer_name: 'a', public_key: 'K', allowed_ips: '10.10.0.5/32', client_allowed_ips: '10.10.0.0/24' },
      { id: 2, peer_name: 'a', public_key: 'K', allowed_ips: '10.20.0.5/32', client_allowed_ips: '10.20.0.0/24' })
    const row = rowFor(rows, 'client_allowed_ips')
    expect(row.gap).toBe(false)
    expect(row.note).toContain('never synced')
  })

  it('IPSec: pool-assigned VIPs are informational, but device_type / user_id are gaps', async () => {
    const wrapper = await mountAnalyzer(IPSEC)
    const rows = await rowsFor(wrapper, 'ipsec',
      { id: 700, connection_name: 'phone', remote_id: 'p@x', virtual_ip: '10.30.0.7', device_type: 'ios', user_id: 'u1' },
      { id: 800, connection_name: 'phone', remote_id: 'p@x', virtual_ip: '10.40.0.99', device_type: 'android', user_id: 'u1' })

    // Different host octet — but virtual_ip is NOT in SyncConnectionFieldsToClone.
    expect(rowFor(rows, 'VIP (IPv4)').gap).toBe(false)
    expect(rowFor(rows, 'VIP (IPv4)').note).toContain('re-homed by design')
    // device_type IS synced → a real, fixable gap.
    expect(rowFor(rows, 'device_type').gap).toBe(true)
    expect(rowFor(rows, 'user_id').gap).toBe(false)
  })

  it('IPSec: a remote_id difference stays a gap (it IS synced)', async () => {
    const wrapper = await mountAnalyzer(IPSEC)
    const rows = await rowsFor(wrapper, 'ipsec',
      { id: 700, connection_name: 'phone', remote_id: 'phone@parent' },
      { id: 800, connection_name: 'phone', remote_id: 'phone@clone' })
    const row = rowFor(rows, 'remote_id (IKE identity)')
    expect(row.gap).toBe(true)
    expect(row.note).toContain('copied verbatim by the sync')
  })

  it('OpenVPN: assigned IPs are informational, client_type / persistent_tunnel are gaps', async () => {
    const wrapper = await mountAnalyzer(OVPN)
    const rows = await rowsFor(wrapper, 'openvpn',
      { id: 900, client_name: 'laptop', certificate_serial: 'S1', assigned_ip: '10.50.0.4', client_type: 'client', persistent_tunnel: true },
      { id: 901, client_name: 'laptop', certificate_serial: 'S1', assigned_ip: '10.60.0.77', client_type: 'site', persistent_tunnel: false })

    expect(rowFor(rows, 'VIP (IPv4)').gap).toBe(false)
    expect(rowFor(rows, 'VIP (IPv4)').note).toContain('re-homed by design')
    expect(rowFor(rows, 'client_type').gap).toBe(true)
    expect(rowFor(rows, 'persistent_tunnel').gap).toBe(true)
    expect(rowFor(rows, 'client_name').gap).toBe(false)
  })

  it('bypass and excluded networks are compared per network_type, not merged', async () => {
    const wrapper = await mountAnalyzer(WG)
    // The SAME CIDR exists as a bypass row on both sides, and as an EXCLUDED
    // row on the parent only. Merging the two types would hide the excluded
    // gap (or invent a bypass one).
    const rows = await rowsFor(wrapper, 'wireguard',
      { id: 1, peer_name: 'a', public_key: 'K', allowed_ips: '10.10.0.5/32' },
      { id: 2, peer_name: 'a', public_key: 'K', allowed_ips: '10.20.0.5/32' },
      {
        bypassMap: { 1: [{ network: '10.0.0.0/8' }], 2: [{ network: '10.0.0.0/8' }] },
        excludedMap: { 1: [{ network: '10.0.0.0/8' }], 2: [] },
      })

    expect(rowFor(rows, 'Bypass Networks').gap).toBe(false)
    expect(rowFor(rows, 'Excluded Networks').gap).toBe(true)
  })

  it('routing_policy drift is detected for every protocol; the exit binding never is', async () => {
    const wrapper = await mountAnalyzer(IPSEC)
    const rows = await rowsFor(wrapper, 'ipsec',
      { id: 700, connection_name: 'phone', remote_id: 'p@x' },
      { id: 800, connection_name: 'phone', remote_id: 'p@x' },
      {
        ruleMap: {
          700: { configured: true, routing_policy: 'geo_nearest', exit_peer_name: 'exit-de' },
          800: { configured: true, routing_policy: 'manual', exit_peer_name: 'exit-us' },
        },
      })

    expect(rowFor(rows, 'routing_policy').gap).toBe(true)
    // The exit binding names a row that exists on one agent only — the sync
    // never copies it, so it must not read as a fixable gap.
    expect(rowFor(rows, 'exit binding').gap).toBe(false)
  })

  it('no routing rule on either side emits no routing rows at all', async () => {
    const wrapper = await mountAnalyzer(OVPN)
    const rows = await rowsFor(wrapper, 'openvpn',
      { id: 900, client_name: 'l', certificate_serial: 'S1' },
      { id: 901, client_name: 'l', certificate_serial: 'S1' },
      { ruleMap: { 900: { configured: false }, 901: { configured: false } } })
    expect(rowFor(rows, 'routing_policy')).toBeUndefined()
    expect(rowFor(rows, 'exit binding')).toBeUndefined()
  })

  it('a converged pair reports zero gaps (steady state is silent)', async () => {
    const wrapper = await mountAnalyzer(OVPN)
    const ent = (id) => ({
      id, client_name: 'laptop', certificate_serial: 'S1', client_type: 'client',
      user_id: 'u1', persistent_tunnel: true, certificate_revoked: false,
      push_routes: ['10.0.0.0/8'], iroutes: [],
    })
    const rows = await rowsFor(wrapper, 'openvpn',
      { ...ent(900), assigned_ip: '10.50.0.4' },
      { ...ent(901), assigned_ip: '10.60.0.4' },
      { ruleMap: { 900: { configured: true, routing_policy: 'geo_nearest' }, 901: { configured: true, routing_policy: 'geo_nearest' } } })
    expect(rows.filter(r => r.gap)).toEqual([])
  })

  it('names the synced columns the read API cannot expose instead of hiding them', async () => {
    const wrapper = await mountAnalyzer(IPSEC)
    wrapper.vm.selectedParentKey = 'ipsec:5'
    wrapper.vm.selectedCloneKey = 'ipsec:6'
    wrapper.vm.comparedOnce = true
    wrapper.vm.allRows = [{ peer: 'p', field: 'device_type', gap: true }]
    await flushPromises()
    expect(wrapper.vm.unreadableSyncedFields).toContain('auth_method')
    expect(wrapper.vm.unreadableSyncedFields).toContain('eap_identity')
  })
})
