// @vitest-environment jsdom
/**
 * WireGuardPeerEditModal — unit tests
 *
 * Paged peer-edit dialog. Logic under test (script-side, no network):
 *   - interface-role computeds (provider / overlay-client / routing /
 *     server-or-standard) derived from the interfaceRole prop
 *   - peerNameValidation: only strict for overlay_providers — rejects
 *     slash/space, leading digit, and >15-byte names; lax everywhere else
 *   - peerNameByteCount counts UTF-8 bytes
 *   - sortedUsers / selectedUserLabel label helpers
 *   - handleAllowedIpsGenerated writes the generated IPs into formData
 *
 * The modal is mounted with open=false so the props.open watch never fires
 * its data-load (no API call during render). `@/config/api`,
 * `@/services/overlayClientRoutingApi` and `@/composables/useToast` are
 * APP-LOCAL → vi.mock'd. All heavy child components + @headlessui pieces are
 * shallow-stubbed (shallow:true) — no SHARED lib vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
const showToast = vi.fn()

vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast: (...a) => showToast(...a) }),
}))
vi.mock('@/services/overlayClientRoutingApi', () => ({
  listPeerBypassNetworks: vi.fn().mockResolvedValue([]),
  addPeerBypassNetwork: vi.fn().mockResolvedValue({}),
  deletePeerBypassNetwork: vi.fn().mockResolvedValue({}),
  listPeerExcludedNetworks: vi.fn().mockResolvedValue([]),
  addPeerExcludedNetwork: vi.fn().mockResolvedValue({}),
  deletePeerExcludedNetwork: vi.fn().mockResolvedValue({}),
  // The edit modal sends its DESIRED SET as one PUT instead of applying a delta
  // request by request; success:true is the shape the component checks.
  replacePeerBypassNetworks: vi.fn().mockResolvedValue({ success: true }),
  replacePeerExcludedNetworks: vi.fn().mockResolvedValue({ success: true }),
}))

import WireGuardPeerEditModal from './WireGuardPeerEditModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


function mountModal(props = {}) {
  return mount(WireGuardPeerEditModal, {
    props: { open: false, peer: null, interfaceRole: '', ...props },
    shallow: true,
  })
}

beforeEach(() => {
  apiRequest.mockReset().mockResolvedValue({})
  showToast.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('WireGuardPeerEditModal', () => {
  it('derives provider/overlay/routing flags from the interfaceRole prop', async () => {
    const provider = mountModal({ interfaceRole: 'overlay_providers' })
    await flushPromises()
    expect(provider.vm.isProviderInterface).toBe(true)
    expect(provider.vm.isServerOrStandardInterface).toBe(false)

    const overlay = mountModal({ interfaceRole: 'overlay_clients' })
    expect(overlay.vm.isOverlayClientInterface).toBe(true)

    const routing = mountModal({ interfaceRole: 'routing' })
    expect(routing.vm.isRoutingInterface).toBe(true)
  })

  it('treats empty/unknown roles as server-or-standard', async () => {
    const wrapper = mountModal({ interfaceRole: '' })
    await flushPromises()
    expect(wrapper.vm.isServerOrStandardInterface).toBe(true)
    expect(wrapper.vm.isProviderInterface).toBe(false)
  })

  it('peerNameValidation stays lax for non-provider interfaces', async () => {
    const wrapper = mountModal({ interfaceRole: 'server' })
    await flushPromises()
    wrapper.vm.formData.peer_name = 'has spaces/and-slashes'
    await flushPromises()
    expect(wrapper.vm.peerNameValidation.valid).toBe(true)
  })

  it('peerNameValidation rejects slashes and spaces for overlay_providers', async () => {
    const wrapper = mountModal({ interfaceRole: 'overlay_providers' })
    await flushPromises()
    wrapper.vm.formData.peer_name = 'bad name'
    await flushPromises()
    expect(wrapper.vm.peerNameValidation.valid).toBe(false)
    expect(wrapper.vm.peerNameValidation.error).toContain('slash')
  })

  it('peerNameValidation rejects a leading digit and over-long names for providers', async () => {
    const wrapper = mountModal({ interfaceRole: 'overlay_providers' })
    await flushPromises()
    wrapper.vm.formData.peer_name = '1peer'
    await flushPromises()
    expect(wrapper.vm.peerNameValidation.valid).toBe(false)
    expect(wrapper.vm.peerNameValidation.error).toContain('number')

    wrapper.vm.formData.peer_name = 'abcdefghijklmnop' // 16 bytes
    await flushPromises()
    expect(wrapper.vm.peerNameValidation.valid).toBe(false)
    expect(wrapper.vm.peerNameValidation.error).toContain('too long')
  })

  it('peerNameByteCount counts UTF-8 bytes, not characters', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.formData.peer_name = 'abc'
    await flushPromises()
    expect(wrapper.vm.peerNameByteCount).toBe(3)
    wrapper.vm.formData.peer_name = 'é' // 2 bytes UTF-8
    await flushPromises()
    expect(wrapper.vm.peerNameByteCount).toBe(2)
  })

  it('sortedUsers orders by label and selectedUserLabel resolves the assigned user', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.users = [
      { id: 'b', display_name: 'Bravo' },
      { id: 'a', display_name: 'alpha' },
    ]
    await flushPromises()
    expect(wrapper.vm.sortedUsers.map((u) => u.id)).toEqual(['a', 'b'])
    expect(wrapper.vm.selectedUserLabel).toBe('No user assigned')
    wrapper.vm.formData.user_id = 'b'
    await flushPromises()
    expect(wrapper.vm.selectedUserLabel).toBe('Bravo')
  })

  it('handleAllowedIpsGenerated writes generated IPs into the form', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.handleAllowedIpsGenerated('10.0.0.0/24, 10.0.1.0/24')
    await flushPromises()
    expect(wrapper.vm.formData.allowed_ips).toBe('10.0.0.0/24, 10.0.1.0/24')
    expect(wrapper.vm.showAllowedIpsGenerator).toBe(false)
  })

  it('renames an exit through /rename first and sends the update without the name', async () => {
    const wrapper = mountModal({
      interfaceRole: 'overlay_providers',
      peer: { id: 7, peer_name: 'mv-de-1', peer_type: 'vpn_exit', interface_id: 3 },
    })
    await flushPromises()
    Object.assign(wrapper.vm.formData, { peer_name: 'mv-de-2', peer_type: 'vpn_exit', tunnel_type: 'full' })
    apiRequest.mockResolvedValue({ success: true, message: 'Exit saved and applied on the site' })

    await wrapper.vm.handleSubmit()
    await flushPromises()

    const calls = apiRequest.mock.calls.map(([url, opts]) => [url, opts?.method, opts?.body && JSON.parse(opts.body)])
    const rename = calls.find(([url]) => url === '/api/v1/peers/7/rename')
    const update = calls.find(([url, method]) => url === '/api/v1/peers/7' && method === 'PUT')
    expect(rename?.[2]).toEqual({ new_peer_name: 'mv-de-2' })
    expect(update).toBeTruthy()
    expect(update[2]).not.toHaveProperty('peer_name')
    expect(calls.indexOf(rename)).toBeLessThan(calls.indexOf(update))
    // The gateway's answer about the running exit is shown.
    expect(showToast).toHaveBeenCalledWith('Exit saved and applied on the site', 'success')
  })

  it('does not call /rename for an unchanged exit name or a normal peer', async () => {
    const exit = mountModal({
      interfaceRole: 'overlay_providers',
      peer: { id: 8, peer_name: 'mv-se-1', peer_type: 'vpn_exit', interface_id: 3 },
    })
    await flushPromises()
    Object.assign(exit.vm.formData, { peer_name: 'mv-se-1', peer_type: 'vpn_exit', tunnel_type: 'full' })
    await exit.vm.handleSubmit()

    const client = mountModal({ peer: { id: 9, peer_name: 'laptop', peer_type: 'client', interface_id: 4 } })
    await flushPromises()
    Object.assign(client.vm.formData, { peer_name: 'laptop-2', tunnel_type: 'full' })
    await client.vm.handleSubmit()
    await flushPromises()

    expect(apiRequest.mock.calls.some(([url]) => String(url).endsWith('/rename'))).toBe(false)
  })

  // Opens the dialog for a peer; save() returns the body sent to the gateway.
  async function openPeer(peer, role) {
    apiRequest.mockImplementation(async (url, opts) => {
      if (opts?.method === 'PUT') return { success: true, message: 'Peer updated' }
      if (url === `/api/v1/peers/${peer.id}`) return peer
      return url === '/api/v1/users' ? { users: [] } : { interface_role: role }
    })
    const wrapper = mountModal({ open: true, peer: { id: peer.id, peer_name: 'old list entry' }, interfaceRole: role })
    await flushPromises()
    const save = async () => {
      await wrapper.vm.handleSubmit()
      await flushPromises()
      const put = apiRequest.mock.calls.find(([, o]) => o?.method === 'PUT')
      return put && JSON.parse(put[1].body)
    }
    return { vm: wrapper.vm, save }
  }

  it('shows the stored values, also a keepalive of 0, and saves them unchanged', async () => {
    const { vm, save } = await openPeer({
      id: 1, peer_name: 'laptop', peer_type: 'client', interface_id: 3, allowed_ips: '10.0.0.5/32, fd00::5/128, 192.168.9.0/24',
      peer_networks: '192.168.9.0/24', server_networks: '10.1.0.0/16', persistent_keepalive: 0,
    }, 'server')
    expect(vm.formData).toMatchObject({ peer_name: 'laptop', wg_interface_ip: '10.0.0.5/32', wg_interface_ipv6: 'fd00::5/128', tunnel_type: 'split', persistent_keepalive: 0 })
    const body = await save()
    expect(body).toMatchObject({ allowed_ips: ['10.0.0.5/32', 'fd00::5/128'], server_networks: '10.1.0.0/16', persistent_keepalive: 0 })
    expect(body).not.toHaveProperty('peer_networks')
  })

  it('keeps tunnel type and Allowed IPs in step', async () => {
    const { vm, save } = await openPeer({ id: 2, peer_type: 'client', allowed_ips: '10.0.0.6/32', server_networks: '10.1.0.0/16' }, 'overlay_clients')
    vm.selectTunnelType('full')
    expect(vm.formData.allowed_ips).toBe('0.0.0.0/0, ::/0')
    vm.setAllowedIps('10.2.0.0/16')
    expect(vm.formData.tunnel_type).toBe('split')
    vm.selectTunnelType('full')
    expect((await save()).server_networks).toBe('')
  })

  it('refuses a split tunnel without networks', async () => {
    const { vm, save } = await openPeer({ id: 3, peer_type: 'client', allowed_ips: '10.0.0.7/32' }, 'server')
    vm.selectTunnelType('split')
    expect(await save()).toBeUndefined()
    expect(vm.formError).toContain('at least one network')
  })

  it('leaves the networks of a router without an address alone', async () => {
    const { vm, save } = await openPeer({ id: 4, peer_type: 'router', allowed_ips: '10.9.0.0/24' }, 'routing')
    expect(vm.formData.wg_interface_ip).toBe('')
    const body = await save()
    expect(body.allowed_ips).toEqual([])
    expect(body).not.toHaveProperty('server_networks')
    expect(body).not.toHaveProperty('peer_networks')
  })

  it('sends cleared bypass networks and drops excluded ones in a split tunnel', async () => {
    const api = await import('@/services/overlayClientRoutingApi')
    api.listPeerBypassNetworks.mockResolvedValueOnce({ networks: [{ network: '10.5.0.0/16' }] })
    api.listPeerExcludedNetworks.mockResolvedValueOnce({ networks: [{ network: '10.6.0.0/16' }] })
    api.replacePeerBypassNetworks.mockResolvedValue({ success: true })
    api.replacePeerExcludedNetworks.mockResolvedValue({ success: true })
    const { vm, save } = await openPeer({ id: 5, peer_type: 'client', allowed_ips: '10.0.0.8/32' }, 'overlay_clients')
    vm.formData.bypass_networks = ''
    vm.setAllowedIps('10.7.0.0/16')
    await save()
    expect(api.replacePeerBypassNetworks).toHaveBeenLastCalledWith(5, 'wireguard', [])
    expect(api.replacePeerExcludedNetworks).toHaveBeenLastCalledWith(5, 'wireguard', [])
  })

  it('does not save when the current values could not be loaded', async () => {
    apiRequest.mockRejectedValue(new Error('offline'))
    const wrapper = mountModal({ open: true, peer: { id: 6 }, interfaceRole: 'server' })
    await flushPromises()
    apiRequest.mockClear()
    await wrapper.vm.handleSubmit()
    expect(apiRequest).not.toHaveBeenCalled()
    expect(wrapper.vm.formError).toContain('offline')
  })
})
