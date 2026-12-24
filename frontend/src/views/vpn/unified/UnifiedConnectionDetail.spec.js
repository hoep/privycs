// @vitest-environment jsdom
/**
 * UnifiedConnectionDetail — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - onMounted calls getConnection(protocol, id) and clears `loading`
 *   - excluded networks load from the API of the client's protocol
 *   - protocolIcon / canDisconnect / statusBadgeClass computeds
 *   - handleDisconnect only fires when canDisconnect is true
 *   - formatDate returns 'Never' for empty, a string otherwise
 *   - formatDuration returns 'N/A' for empty and a d/h or h/m label
 *   - a getConnection rejection sets `error` and clears `loading`
 *
 * Real memory router is installed (route params pushed before mount).
 * App-local services are mocked; shared libs (vue-router/heroicons) are real.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

vi.mock('@/services/unifiedVpnApi', () => ({
  getConnection: vi.fn(),
  disconnectConnection: vi.fn(),
  downloadConnectionConfig: vi.fn(),
  getProtocolDisplayName: (p) => ({ wireguard: 'WireGuard', openvpn: 'OpenVPN' }[p] || p),
  formatTransferBytes: (b) => `${b}B`,
}))

vi.mock('@/services/overlayClientRoutingApi', () => ({
  listPeerExcludedNetworks: vi.fn(),
}))

vi.mock('@/services/ipsecApi', () => ({
  getIPSecConnection: vi.fn(),
  listIPSecBypassNetworks: vi.fn(),
}))
const { showToast } = vi.hoisted(() => ({ showToast: vi.fn() }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast }) }))
vi.mock('@/components/ipsec/IPSecProfileDownloadModal.vue', () => ({
  default: { props: ['open', 'connection'], template: '<div v-if="open" class="profile-dialog" />' },
}))

import { getIPSecConnection, listIPSecBypassNetworks } from '@/services/ipsecApi'
import {
  getConnection,
  disconnectConnection,
  downloadConnectionConfig,
} from '@/services/unifiedVpnApi'
import { listPeerExcludedNetworks } from '@/services/overlayClientRoutingApi'
import UnifiedConnectionDetail from './UnifiedConnectionDetail.vue'

const routes = [
  { path: '/vpn/unified/connections', name: 'connections', component: { template: '<div/>' } },
  { path: '/vpn/unified/connections/:protocol/:id', name: 'detail', component: UnifiedConnectionDetail },
  { path: '/vpn/unified/interfaces/:protocol/:id', name: 'iface', component: { template: '<div/>' } },
]

function makeConnection(over = {}) {
  return {
    id: 42,
    protocol: 'openvpn',
    connection_name: 'client-a',
    interface_name: 'ovpn0',
    interface_id: 7,
    is_connected: true,
    transfer_rx: 1000,
    transfer_tx: 500,
    created_at: '2026-01-01T00:00:00Z',
    ...over,
  }
}

async function mountView(conn = makeConnection(), opts = {}) {
  getConnection.mockResolvedValue(opts.raw ? conn : { data: conn })
  listPeerExcludedNetworks.mockResolvedValue({ networks: opts.excluded || [] })
  const router = createRouter({ history: createMemoryHistory(), routes })
  router.push({ name: 'detail', params: { protocol: conn?.protocol || 'openvpn', id: String(conn?.id ?? 1) } })
  await router.isReady()
  const wrapper = mount(UnifiedConnectionDetail, {
    global: {
      plugins: [router],
      stubs: { AppTooltip: { template: '<span><slot /></span>' } },
    },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('UnifiedConnectionDetail', () => {
  beforeEach(() => {
    getConnection.mockReset()
    disconnectConnection.mockReset()
    downloadConnectionConfig.mockReset()
    listPeerExcludedNetworks.mockReset()
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('fetches the connection on mount and clears loading', async () => {
    const { wrapper } = await mountView()
    expect(getConnection).toHaveBeenCalledWith('openvpn', '42')
    expect(wrapper.vm.loading).toBe(false)
    expect(wrapper.vm.connection.connection_name).toBe('client-a')
  })

  it('unwraps a bare response (no .data envelope)', async () => {
    const { wrapper } = await mountView(makeConnection({ connection_name: 'bare' }), { raw: true })
    expect(wrapper.vm.connection.connection_name).toBe('bare')
  })

  it('loads excluded networks for openvpn connections', async () => {
    const { wrapper } = await mountView(makeConnection({ protocol: 'openvpn' }), {
      excluded: [{ network: '192.168.0.0/24' }],
    })
    expect(listPeerExcludedNetworks).toHaveBeenCalledWith(42, 'openvpn')
    expect(wrapper.vm.excludedNetworks).toHaveLength(1)
  })

  it('shows an IPSec client with its own data and offers the profile dialog', async () => {
    getIPSecConnection.mockResolvedValue({ id: 42, expires_at: null, server_networks: ['10.8.0.0/16'] })
    listIPSecBypassNetworks.mockResolvedValue({ networks: [{ network: '192.168.7.0/24' }] })
    const { wrapper } = await mountView(makeConnection({
      protocol: 'ipsec', identifier: 'phone@vpn', tunnel_address: '10.5.0.2,fd00::2', assigned_networks: '0.0.0.0/0',
    }))
    expect(listPeerExcludedNetworks).not.toHaveBeenCalled()
    for (const text of ['phone@vpn', '10.5.0.2, fd00::2', 'No expiry', '10.8.0.0/16', '192.168.7.0/24']) {
      expect(wrapper.text()).toContain(text)
    }
    await wrapper.vm.handleDownloadConfig()
    await flushPromises()
    expect(downloadConnectionConfig).not.toHaveBeenCalled()
    expect(wrapper.find('.profile-dialog').exists()).toBe(true)
  })

  it('names the file by protocol and shows the reason of a refused download', async () => {
    window.URL.createObjectURL = vi.fn(() => 'blob:x')
    window.URL.revokeObjectURL = vi.fn()
    const names = []
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function () { names.push(this.download) })
    downloadConnectionConfig.mockResolvedValue(new Blob(['x']))
    for (const protocol of ['openvpn', 'wireguard']) {
      const { wrapper } = await mountView(makeConnection({ protocol }))
      await wrapper.vm.handleDownloadConfig()
    }
    expect(names).toEqual(['client-a.ovpn', 'client-a.conf'])

    downloadConnectionConfig.mockRejectedValue(new Error('HTTP 409: no private key stored'))
    const { wrapper } = await mountView()
    await wrapper.vm.handleDownloadConfig()
    expect(showToast).toHaveBeenCalledWith('no private key stored', 'error')
  })

  it('canDisconnect is true only for a connected openvpn client', async () => {
    const { wrapper } = await mountView(makeConnection({ protocol: 'openvpn', is_connected: true }))
    expect(wrapper.vm.canDisconnect).toBe(true)

    const { wrapper: wg } = await mountView(makeConnection({ protocol: 'wireguard', is_connected: true }))
    expect(wg.vm.canDisconnect).toBe(false)
  })

  it('handleDisconnect calls the API then re-fetches', async () => {
    const { wrapper } = await mountView(makeConnection({ protocol: 'openvpn', is_connected: true }))
    disconnectConnection.mockResolvedValue({})
    getConnection.mockResolvedValue({ data: makeConnection({ is_connected: false }) })
    await wrapper.vm.handleDisconnect()
    await flushPromises()
    expect(disconnectConnection).toHaveBeenCalledWith('openvpn', '42')
    expect(getConnection).toHaveBeenCalledTimes(2)
  })

  it('formatDate and formatDuration handle empty + populated input', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.formatDate(null)).toBe('Never')
    expect(typeof wrapper.vm.formatDate('2026-01-01T00:00:00Z')).toBe('string')
    expect(wrapper.vm.formatDuration(null)).toBe('N/A')
    const twoDaysAgo = new Date(Date.now() - 50 * 3600000).toISOString()
    expect(wrapper.vm.formatDuration(twoDaysAgo)).toMatch(/d /)
    const oneHourAgo = new Date(Date.now() - 90 * 60000).toISOString()
    expect(wrapper.vm.formatDuration(oneHourAgo)).toMatch(/h /)
  })

  it('sets error and clears loading when getConnection rejects', async () => {
    getConnection.mockRejectedValue(new Error('HTTP 500: boom'))
    const router = createRouter({ history: createMemoryHistory(), routes })
    router.push({ name: 'detail', params: { protocol: 'openvpn', id: '9' } })
    await router.isReady()
    const wrapper = mount(UnifiedConnectionDetail, {
      global: { plugins: [router], stubs: { AppTooltip: { template: '<span><slot /></span>' } } },
    })
    await flushPromises()
    expect(wrapper.vm.error).toBe('boom')
    expect(wrapper.vm.loading).toBe(false)
  })
})
