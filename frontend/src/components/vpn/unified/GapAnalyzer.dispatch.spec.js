// @vitest-environment jsdom
// (component-mount tests need a DOM; the project test script passes
//  --environment jsdom, this annotation keeps the file green under a bare
//  `vitest run` too.)
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// ---------------------------------------------------------------------------
// Mock every API/service module the component imports so we can assert WHICH
// endpoints the protocol dispatch in runCompare() actually hits, and WHICH
// protocol the apply (POST /api/v1/peers/sync, clone-move) sends. The headless
// UI pieces are stubbed to keep the mount lightweight and deterministic.
// ---------------------------------------------------------------------------

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

const listInterfaces = vi.fn()
vi.mock('@/services/unifiedVpnApi', () => ({ listInterfaces: (...a) => listInterfaces(...a) }))

const getInterface = vi.fn()
vi.mock('@/services/interfacesApi', () => ({ getInterface: (...a) => getInterface(...a) }))

const listPeerBypassNetworks = vi.fn()
const listPeerExcludedNetworks = vi.fn()
const getPeerRouting = vi.fn()
vi.mock('@/services/overlayClientRoutingApi', () => ({
  listPeerBypassNetworks: (...a) => listPeerBypassNetworks(...a),
  listPeerExcludedNetworks: (...a) => listPeerExcludedNetworks(...a),
  getPeerRouting: (...a) => getPeerRouting(...a),
}))

const listIPSecBypassNetworks = vi.fn()
vi.mock('@/services/ipsecApi', () => ({ listIPSecBypassNetworks: (...a) => listIPSecBypassNetworks(...a) }))

const toastSuccess = vi.fn()
const toastError = vi.fn()
const toastInfo = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ success: toastSuccess, error: toastError, info: toastInfo }),
}))

// useRoute → no deep-link query so onMounted does not auto-compare.
const route = { query: {} }
vi.mock('vue-router', () => ({ useRoute: () => route }))

import GapAnalyzer from './GapAnalyzer.vue'

const stub = { template: '<div><slot /></div>' }
const globalStubs = {
  Listbox: stub,
  ListboxButton: stub,
  ListboxOptions: stub,
  ListboxOption: stub,
  Switch: stub,
  Dialog: stub,
  DialogPanel: stub,
  DialogTitle: stub,
  TransitionRoot: stub,
  TransitionChild: stub,
  ConfirmationModal: stub,
  AppTooltip: stub,
}

// Mount, wait for onMounted's interface load, then drive a compare for the
// given parent/clone ids by invoking the component's runCompare through the
// Compare button. Returns the wrapper.
async function mountAndCompare(parentId, cloneId) {
  const wrapper = mount(GapAnalyzer, { global: { stubs: globalStubs } })
  await flushPromises()
  // twin/status calls happen on mount; clear them so the assertions only see
  // the compare traffic.
  apiRequest.mockClear()
  const keyOf = (id) => wrapper.vm.interfaceOptions.find((o) => o.id === id).key
  wrapper.vm.selectedParentKey = keyOf(parentId)
  wrapper.vm.selectedCloneKey = keyOf(cloneId)
  await wrapper.vm.$nextTick()
  await wrapper.vm.runCompare()
  await flushPromises()
  return wrapper
}

const urls = () => apiRequest.mock.calls.map((c) => c[0])
const syncBody = () =>
  apiRequest.mock.calls.find((c) => c[0] === '/api/v1/peers/sync')?.[1]?.data
const cloneMoveBody = () =>
  apiRequest.mock.calls.find((c) => c[0] === '/api/v1/peers/clone-move/execute')?.[1]?.data

const WG_IFACES = [
  { id: 1, interface_name: 'wg0', protocol: 'wireguard', network_address: '10.10.0.0/24' },
  { id: 2, interface_name: 'wg1', protocol: 'wireguard', network_address: '10.20.0.0/24' },
]
const IPSEC_IFACES = [
  { id: 5, interface_name: 'ipsec0', protocol: 'ipsec', network_address: '10.30.0.0/24' },
  { id: 6, interface_name: 'ipsec1', protocol: 'ipsec', network_address: '10.40.0.0/24' },
]
const OVPN_IFACES = [
  { id: 8, interface_name: 'ovpn0', protocol: 'openvpn', network_address: '10.50.0.0/24' },
  { id: 9, interface_name: 'ovpn1', protocol: 'openvpn', network_address: '10.60.0.0/24' },
]

// Two IPSec connections that differ in a SYNCED column (device_type) so a gap
// action exists to apply.
const ipsecPairApi = (url, opts) => {
  if (url === '/api/v1/ipsec/connections') {
    const ifId = opts?.params?.interface_id
    if (ifId === 5) {
      return Promise.resolve({
        connections: [{
          id: 700, interface_id: 5, connection_name: 'phone', remote_id: 'phone@x',
          virtual_ip: '10.30.0.7', device_type: 'ios',
        }],
      })
    }
    return Promise.resolve({
      connections: [{
        id: 800, interface_id: 6, connection_name: 'phone', remote_id: 'phone@x',
        virtual_ip: '10.40.0.7', device_type: 'android',
      }],
    })
  }
  return Promise.resolve({ status: 'synced', applied: true })
}

// Two OpenVPN clients that differ in a SYNCED column (client_type).
const ovpnPairApi = (url) => {
  if (url === '/api/v1/openvpn/interfaces/8/clients') {
    return Promise.resolve({
      clients: [{
        id: 900, interface_id: 8, client_name: 'laptop', certificate_serial: 'S1',
        assigned_ip: '10.50.0.4', client_type: 'client',
      }],
    })
  }
  if (url === '/api/v1/openvpn/interfaces/9/clients') {
    return Promise.resolve({
      clients: [{
        id: 901, interface_id: 9, client_name: 'laptop', certificate_serial: 'S1',
        assigned_ip: '10.60.0.4', client_type: 'site',
      }],
    })
  }
  return Promise.resolve({ status: 'synced', applied: true })
}

describe('GapAnalyzer protocol dispatch', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    // Default: twin/status + any stray apiRequest resolves empty.
    apiRequest.mockResolvedValue({})
    listPeerBypassNetworks.mockResolvedValue([])
    listPeerExcludedNetworks.mockResolvedValue([])
    listIPSecBypassNetworks.mockResolvedValue([])
    getPeerRouting.mockResolvedValue({ configured: false })
    getInterface.mockResolvedValue({ interface: { address: ['10.10.0.1/24'] } })
  })

  it('WireGuard pair → /api/v1/peers + getInterface + overlay bypass endpoints', async () => {
    listInterfaces.mockResolvedValue({ interfaces: WG_IFACES })
    apiRequest.mockImplementation((url) => {
      if (url === '/api/v1/peers') {
        return Promise.resolve({
          peers: [
            { id: 100, interface_id: 1, peer_name: 'alice', public_key: 'K', allowed_ips: '10.10.0.5/32' },
            { id: 200, interface_id: 2, peer_name: 'alice', public_key: 'K', allowed_ips: '10.20.0.5/32' },
          ],
        })
      }
      return Promise.resolve({})
    })

    await mountAndCompare(1, 2)

    expect(urls()).toContain('/api/v1/peers')
    expect(getInterface).toHaveBeenCalledWith(1)
    expect(getInterface).toHaveBeenCalledWith(2)
    // WG bypass via the overlay routing service, not the IPSec one.
    expect(listPeerBypassNetworks).toHaveBeenCalled()
    expect(listPeerExcludedNetworks).toHaveBeenCalled()
    expect(listIPSecBypassNetworks).not.toHaveBeenCalled()
    // No IPSec / OpenVPN endpoints were touched.
    expect(urls().some((u) => u.includes('/ipsec/'))).toBe(false)
    expect(urls().some((u) => u.includes('/openvpn/'))).toBe(false)
  })

  it('IPSec pair → /api/v1/ipsec/connections (per interface) + IPSec bypass endpoint', async () => {
    listInterfaces.mockResolvedValue({ interfaces: IPSEC_IFACES })
    apiRequest.mockImplementation(ipsecPairApi)

    await mountAndCompare(5, 6)

    const ipsecCalls = apiRequest.mock.calls.filter((c) => c[0] === '/api/v1/ipsec/connections')
    expect(ipsecCalls.length).toBe(2)
    expect(ipsecCalls.map((c) => c[1].params.interface_id).sort()).toEqual([5, 6])
    // IPSec bypass uses the dedicated IPSec service, not the WG overlay one.
    expect(listIPSecBypassNetworks).toHaveBeenCalled()
    expect(listPeerBypassNetworks).not.toHaveBeenCalled()
    // No WG /api/v1/peers traffic, no getInterface (WG detail).
    expect(urls()).not.toContain('/api/v1/peers')
    expect(getInterface).not.toHaveBeenCalled()
  })

  it('OpenVPN pair → /api/v1/openvpn/interfaces/{id}/clients + overlay bypass endpoint', async () => {
    listInterfaces.mockResolvedValue({ interfaces: OVPN_IFACES })
    apiRequest.mockImplementation(ovpnPairApi)

    await mountAndCompare(8, 9)

    expect(urls()).toContain('/api/v1/openvpn/interfaces/8/clients')
    expect(urls()).toContain('/api/v1/openvpn/interfaces/9/clients')
    // OpenVPN per-client bypass goes through the protocol-agnostic overlay
    // routing endpoint (client type auto-detected server-side).
    expect(listPeerBypassNetworks).toHaveBeenCalled()
    expect(listPeerExcludedNetworks).toHaveBeenCalled()
    expect(listIPSecBypassNetworks).not.toHaveBeenCalled()
    expect(urls()).not.toContain('/api/v1/peers')
  })

  it('bypass and excluded networks are fetched per network_type, for every protocol', async () => {
    listInterfaces.mockResolvedValue({ interfaces: IPSEC_IFACES })
    apiRequest.mockImplementation(ipsecPairApi)

    await mountAndCompare(5, 6)

    // Both connection ids, both network types — never one merged request.
    const calls = listIPSecBypassNetworks.mock.calls
    expect(calls).toContainEqual([700, 'bypass'])
    expect(calls).toContainEqual([700, 'excluded'])
    expect(calls).toContainEqual([800, 'bypass'])
    expect(calls).toContainEqual([800, 'excluded'])
  })

  it('routing rules are fetched per entity for every protocol', async () => {
    listInterfaces.mockResolvedValue({ interfaces: OVPN_IFACES })
    apiRequest.mockImplementation(ovpnPairApi)

    await mountAndCompare(8, 9)

    expect(getPeerRouting).toHaveBeenCalledWith(900, 'openvpn')
    expect(getPeerRouting).toHaveBeenCalledWith(901, 'openvpn')
  })
})

describe('GapAnalyzer manual sync — all protocols', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    apiRequest.mockResolvedValue({})
    listPeerBypassNetworks.mockResolvedValue([])
    listPeerExcludedNetworks.mockResolvedValue([])
    listIPSecBypassNetworks.mockResolvedValue([])
    getPeerRouting.mockResolvedValue({ configured: false })
    getInterface.mockResolvedValue({ interface: { address: ['10.10.0.1/24'] } })
  })

  it('offers a sync action for an IPSec pair with a gap and posts protocol=ipsec', async () => {
    listInterfaces.mockResolvedValue({ interfaces: IPSEC_IFACES })
    apiRequest.mockImplementation(ipsecPairApi)

    const wrapper = await mountAndCompare(5, 6)

    // The WireGuard-only restriction is gone: the pair is syncable.
    expect(wrapper.vm.canManualSync).toBe(true)
    expect(wrapper.vm.syncableActions.length).toBe(1)
    const action = wrapper.vm.syncableActions[0]
    expect(action.kind).toBe('pair')
    expect(action.parentId).toBe(700)
    expect(action.cloneId).toBe(800)
    // The old "WireGuard only" copy must not be rendered any more.
    expect(wrapper.text()).not.toContain('available for WireGuard only')

    wrapper.vm.openSync(action, 'toClone')
    await wrapper.vm.confirmSync()
    await flushPromises()

    expect(syncBody()).toEqual({ protocol: 'ipsec', base_peer_id: 700, target_peer_id: 800 })
  })

  it('offers a sync action for an OpenVPN pair and posts protocol=openvpn (reverse direction)', async () => {
    listInterfaces.mockResolvedValue({ interfaces: OVPN_IFACES })
    apiRequest.mockImplementation(ovpnPairApi)

    const wrapper = await mountAndCompare(8, 9)

    expect(wrapper.vm.canManualSync).toBe(true)
    const action = wrapper.vm.syncableActions[0]
    wrapper.vm.openSync(action, 'toParent')
    await wrapper.vm.confirmSync()
    await flushPromises()

    // toParent → the CLONE client is the base, the PARENT client the target.
    expect(syncBody()).toEqual({ protocol: 'openvpn', base_peer_id: 901, target_peer_id: 900 })
  })

  it('WireGuard keeps its behaviour and posts protocol=wireguard', async () => {
    listInterfaces.mockResolvedValue({ interfaces: WG_IFACES })
    apiRequest.mockImplementation((url) => {
      if (url === '/api/v1/peers') {
        return Promise.resolve({
          peers: [
            { id: 100, interface_id: 1, peer_name: 'alice', public_key: 'K', allowed_ips: '10.10.0.5/32', peer_type: 'client' },
            { id: 200, interface_id: 2, peer_name: 'alice', public_key: 'K', allowed_ips: '10.20.0.5/32', peer_type: 'site' },
          ],
        })
      }
      return Promise.resolve({ status: 'synced', applied: true, plan: [{ field: 'peer_type' }] })
    })

    const wrapper = await mountAndCompare(1, 2)
    const action = wrapper.vm.syncableActions[0]
    wrapper.vm.openSync(action, 'toClone')
    await wrapper.vm.confirmSync()
    await flushPromises()

    expect(syncBody()).toEqual({ protocol: 'wireguard', base_peer_id: 100, target_peer_id: 200 })
    expect(toastSuccess).toHaveBeenCalled()
  })

  it('a one-sided IPSec connection is cloned with protocol=ipsec, not wireguard', async () => {
    listInterfaces.mockResolvedValue({ interfaces: IPSEC_IFACES })
    apiRequest.mockImplementation((url, opts) => {
      if (url === '/api/v1/ipsec/connections') {
        const ifId = opts?.params?.interface_id
        if (ifId === 5) {
          return Promise.resolve({
            connections: [{ id: 700, interface_id: 5, connection_name: 'phone', remote_id: 'phone@x' }],
          })
        }
        return Promise.resolve({ connections: [] })
      }
      return Promise.resolve({ summary: { success: 1 } })
    })

    const wrapper = await mountAndCompare(5, 6)
    const action = wrapper.vm.syncableActions[0]
    expect(action.kind).toBe('onlyParent')

    wrapper.vm.openSync(action, 'clone')
    await wrapper.vm.confirmSync()
    await flushPromises()

    expect(cloneMoveBody()).toEqual({
      peer_ids: [700],
      target_interface_id: 6,
      mode: 'clone',
      protocol: 'ipsec',
      allow_reassign: true,
    })
  })

  it('never posts a sync for a protocol the backend dispatcher rejects', async () => {
    listInterfaces.mockResolvedValue({
      interfaces: [
        { id: 20, interface_name: 'x0', protocol: 'ppp' },
        { id: 21, interface_name: 'x1', protocol: 'ppp' },
      ],
    })
    apiRequest.mockResolvedValue({})

    const wrapper = await mountAndCompare(20, 21)

    expect(wrapper.vm.canManualSync).toBe(false)
    expect(wrapper.vm.syncableActions.length).toBe(0)
    expect(urls()).not.toContain('/api/v1/peers/sync')

    // Even a forced confirm refuses to hit the endpoint.
    wrapper.vm.openSync({ kind: 'pair', label: 'x', parentId: 1, cloneId: 2, gapCount: 1, gapRows: [] }, 'toClone')
    await wrapper.vm.confirmSync()
    await flushPromises()
    expect(urls()).not.toContain('/api/v1/peers/sync')
    expect(toastError).toHaveBeenCalled()
  })

  it('surfaces a deploy_failed (HTTP 502) as "DB synced, agent re-deploy failed" and re-compares', async () => {
    listInterfaces.mockResolvedValue({ interfaces: IPSEC_IFACES })
    let syncCalls = 0
    apiRequest.mockImplementation((url, opts) => {
      if (url === '/api/v1/peers/sync') {
        syncCalls++
        const err = new Error('HTTP 502: DB synced but agent re-deploy failed')
        err.status = 502
        return Promise.reject(err)
      }
      return ipsecPairApi(url, opts)
    })

    const wrapper = await mountAndCompare(5, 6)
    const before = apiRequest.mock.calls.filter((c) => c[0] === '/api/v1/ipsec/connections').length

    wrapper.vm.openSync(wrapper.vm.syncableActions[0], 'toClone')
    await wrapper.vm.confirmSync()
    await flushPromises()

    expect(syncCalls).toBe(1)
    expect(toastError).toHaveBeenCalledWith(expect.stringContaining('agent re-deploy failed'))
    // The DB WAS written on a deploy_failed → the table must be refreshed.
    const after = apiRequest.mock.calls.filter((c) => c[0] === '/api/v1/ipsec/connections').length
    expect(after).toBeGreaterThan(before)
  })

  it('reports already_twin without claiming a sync happened', async () => {
    listInterfaces.mockResolvedValue({ interfaces: IPSEC_IFACES })
    apiRequest.mockImplementation((url, opts) => {
      if (url === '/api/v1/peers/sync') return Promise.resolve({ status: 'already_twin', applied: false })
      return ipsecPairApi(url, opts)
    })

    const wrapper = await mountAndCompare(5, 6)
    wrapper.vm.openSync(wrapper.vm.syncableActions[0], 'toClone')
    await wrapper.vm.confirmSync()
    await flushPromises()

    expect(toastInfo).toHaveBeenCalledWith(expect.stringContaining('already a digital twin'))
    expect(toastSuccess).not.toHaveBeenCalled()
  })
})

describe('GapAnalyzer with the same ids in several protocols', () => {
  it('a twin link opens the pair of its own protocol', async () => {
    listInterfaces.mockResolvedValue({ interfaces: [
      { id: 5, interface_name: 'wg5', protocol: 'wireguard' },
      { id: 6, interface_name: 'wg6', protocol: 'wireguard' },
      { id: 5, interface_name: 'ipsec5', protocol: 'ipsec' },
      { id: 6, interface_name: 'ipsec6', protocol: 'ipsec' },
    ] })
    apiRequest.mockReset().mockResolvedValue({ connections: [] })
    route.query = { protocol: 'ipsec', parent: '5', clone: '6' }
    const wrapper = mount(GapAnalyzer, { global: { stubs: globalStubs } })
    await flushPromises()
    route.query = {}

    expect(wrapper.vm.parentLabel).toContain('ipsec5')
    expect(wrapper.vm.cloneLabel).toContain('ipsec6')
    expect(urls()).toContain('/api/v1/ipsec/connections')
    expect(urls()).not.toContain('/api/v1/peers')
  })
})
