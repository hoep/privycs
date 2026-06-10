// @vitest-environment jsdom
// (component-mount tests need a DOM; the project test script passes
//  --environment jsdom, this annotation keeps the file green under a bare
//  `vitest run` too.)
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// ---------------------------------------------------------------------------
// Mock every API/service module the component imports so we can assert WHICH
// endpoints the protocol dispatch in runCompare() actually hits. The headless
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
vi.mock('@/services/overlayClientRoutingApi', () => ({
  listPeerBypassNetworks: (...a) => listPeerBypassNetworks(...a),
  listPeerExcludedNetworks: (...a) => listPeerExcludedNetworks(...a),
}))

const listIPSecBypassNetworks = vi.fn()
vi.mock('@/services/ipsecApi', () => ({ listIPSecBypassNetworks: (...a) => listIPSecBypassNetworks(...a) }))

vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ success: vi.fn(), error: vi.fn(), info: vi.fn() }),
}))

// useRoute → no deep-link query so onMounted does not auto-compare.
vi.mock('vue-router', () => ({ useRoute: () => ({ query: {} }) }))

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
  wrapper.vm.selectedParentId = parentId
  wrapper.vm.selectedCloneId = cloneId
  await wrapper.vm.$nextTick()
  await wrapper.vm.runCompare()
  await flushPromises()
  return wrapper
}

const urls = () => apiRequest.mock.calls.map((c) => c[0])

describe('GapAnalyzer protocol dispatch', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    // Default: twin/status + any stray apiRequest resolves empty.
    apiRequest.mockResolvedValue({})
    listPeerBypassNetworks.mockResolvedValue([])
    listPeerExcludedNetworks.mockResolvedValue([])
    listIPSecBypassNetworks.mockResolvedValue([])
    getInterface.mockResolvedValue({ interface: { address: ['10.10.0.1/24'] } })
  })

  it('WireGuard pair → /api/v1/peers + getInterface + overlay bypass endpoints', async () => {
    listInterfaces.mockResolvedValue({
      interfaces: [
        { id: 1, interface_name: 'wg0', protocol: 'wireguard', network_address: '10.10.0.0/24' },
        { id: 2, interface_name: 'wg1', protocol: 'wireguard', network_address: '10.20.0.0/24' },
      ],
    })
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
    listInterfaces.mockResolvedValue({
      interfaces: [
        { id: 5, interface_name: 'ipsec0', protocol: 'ipsec', network_address: '10.30.0.0/24' },
        { id: 6, interface_name: 'ipsec1', protocol: 'ipsec', network_address: '10.40.0.0/24' },
      ],
    })
    apiRequest.mockImplementation((url, opts) => {
      if (url === '/api/v1/ipsec/connections') {
        const ifId = opts?.params?.interface_id
        if (ifId === 5) {
          return Promise.resolve({
            connections: [{ id: 700, interface_id: 5, connection_name: 'phone', remote_id: 'phone@x', virtual_ip: '10.30.0.7' }],
          })
        }
        return Promise.resolve({
          connections: [{ id: 800, interface_id: 6, connection_name: 'phone', remote_id: 'phone@x', virtual_ip: '10.40.0.7' }],
        })
      }
      return Promise.resolve({})
    })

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
    listInterfaces.mockResolvedValue({
      interfaces: [
        { id: 8, interface_name: 'ovpn0', protocol: 'openvpn', network_address: '10.50.0.0/24' },
        { id: 9, interface_name: 'ovpn1', protocol: 'openvpn', network_address: '10.60.0.0/24' },
      ],
    })
    apiRequest.mockImplementation((url) => {
      if (url === '/api/v1/openvpn/interfaces/8/clients') {
        return Promise.resolve({ clients: [{ id: 900, interface_id: 8, client_name: 'laptop', certificate_serial: 'S1', assigned_ip: '10.50.0.4' }] })
      }
      if (url === '/api/v1/openvpn/interfaces/9/clients') {
        return Promise.resolve({ clients: [{ id: 901, interface_id: 9, client_name: 'laptop', certificate_serial: 'S1', assigned_ip: '10.60.0.4' }] })
      }
      return Promise.resolve({})
    })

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
})
