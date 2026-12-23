// @vitest-environment jsdom
/**
 * OpenVPNClientDetail — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted -> loadClient() calls getOpenVPNClient(id); only a
 *     { status:'success', data } envelope populates `client`
 *   - a load failure leaves client null and clears loadingClient
 *   - disconnectClient / revokeCert respect the showConfirm result (skip on cancel)
 *   - revokeCert / disconnectClient call the API then reload on confirm
 *   - getTrafficPercentage normalizes against the larger of rx/tx
 *   - formatDate returns '-' for empty, a string otherwise
 *   - closeQRCode resets the QR modal state
 *
 * Real memory router (id param pushed before mount). App-local services
 * (openvpnApi / useDialog / useToast) are mocked; the `qrcode` lib is never
 * invoked on mount so it needs no handling.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

vi.mock('@/services/openvpnApi', () => ({
  getOpenVPNClient: vi.fn(),
  downloadOpenVPNClientConfig: vi.fn(),
  disconnectOpenVPNClient: vi.fn(),
  regenerateOpenVPNClientCert: vi.fn(),
  revokeOpenVPNClientCert: vi.fn(),
}))

const showConfirm = vi.fn()
vi.mock('@/composables/useDialog', () => ({
  useDialog: () => ({ showConfirm }),
}))

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast }),
}))

import {
  getOpenVPNClient,
  downloadOpenVPNClientConfig,
  disconnectOpenVPNClient,
  revokeOpenVPNClientCert,
} from '@/services/openvpnApi'
import OpenVPNClientDetail from './OpenVPNClientDetail.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const routes = [
  { path: '/vpn/openvpn/clients', name: 'clients', component: { template: '<div/>' } },
  { path: '/vpn/openvpn/clients/:id', name: 'detail', component: OpenVPNClientDetail },
]

function makeClient(over = {}) {
  return {
    id: 3,
    client_name: 'laptop',
    client_type: 'device',
    is_connected: true,
    certificate_revoked: false,
    certificate_cn: 'laptop',
    bytes_received: 2000,
    bytes_sent: 1000,
    ...over,
  }
}

async function mountView(opts = {}) {
  const client = opts.client ?? makeClient()
  if (opts.reject) {
    getOpenVPNClient.mockRejectedValue(new Error('nope'))
  } else if (opts.envelope === false) {
    getOpenVPNClient.mockResolvedValue({ status: 'error' })
  } else {
    getOpenVPNClient.mockResolvedValue({ status: 'success', data: client })
  }
  const router = createRouter({ history: createMemoryHistory(), routes })
  router.push({ name: 'detail', params: { id: String(client?.id ?? 3) } })
  await router.isReady()
  const wrapper = mount(OpenVPNClientDetail, { global: { plugins: [router] } })
  await flushPromises()
  return { wrapper, router }
}

describe('OpenVPNClientDetail', () => {
  beforeEach(() => {
    getOpenVPNClient.mockReset()
    disconnectOpenVPNClient.mockReset()
    revokeOpenVPNClientCert.mockReset()
    showConfirm.mockReset()
    showToast.mockReset()
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('loads the client on mount from a success envelope', async () => {
    const { wrapper } = await mountView()
    expect(getOpenVPNClient).toHaveBeenCalledWith('3')
    expect(wrapper.vm.client.client_name).toBe('laptop')
    expect(wrapper.vm.loadingClient).toBe(false)
  })

  it('leaves client null when the envelope is not a success', async () => {
    const { wrapper } = await mountView({ envelope: false })
    expect(wrapper.vm.client).toBeNull()
    expect(wrapper.vm.loadingClient).toBe(false)
  })

  it('leaves client null and clears loading when the load rejects', async () => {
    const { wrapper } = await mountView({ reject: true })
    expect(wrapper.vm.client).toBeNull()
    expect(wrapper.vm.loadingClient).toBe(false)
  })

  it('disconnectClient skips the API when the confirm is cancelled', async () => {
    const { wrapper } = await mountView()
    showConfirm.mockResolvedValue(false)
    await wrapper.vm.disconnectClient()
    expect(disconnectOpenVPNClient).not.toHaveBeenCalled()
  })

  it('disconnectClient calls the API then reloads when confirmed', async () => {
    const { wrapper } = await mountView()
    showConfirm.mockResolvedValue(true)
    disconnectOpenVPNClient.mockResolvedValue({})
    getOpenVPNClient.mockResolvedValue({ status: 'success', data: makeClient({ is_connected: false }) })
    getOpenVPNClient.mockClear()
    await wrapper.vm.disconnectClient()
    await flushPromises()
    expect(disconnectOpenVPNClient).toHaveBeenCalledWith('3')
    expect(getOpenVPNClient).toHaveBeenCalled()
    expect(wrapper.vm.loading).toBe(false)
  })

  it('revokeCert calls the revoke API when confirmed', async () => {
    const { wrapper } = await mountView()
    showConfirm.mockResolvedValue(true)
    revokeOpenVPNClientCert.mockResolvedValue({})
    getOpenVPNClient.mockResolvedValue({ status: 'success', data: makeClient({ certificate_revoked: true }) })
    await wrapper.vm.revokeCert()
    await flushPromises()
    expect(revokeOpenVPNClientCert).toHaveBeenCalledWith('3')
  })

  it('getTrafficPercentage normalizes against the larger of rx/tx', async () => {
    const { wrapper } = await mountView({ client: makeClient({ bytes_received: 2000, bytes_sent: 1000 }) })
    expect(wrapper.vm.getTrafficPercentage(2000)).toBe(100)
    expect(wrapper.vm.getTrafficPercentage(1000)).toBe(50)
    expect(wrapper.vm.getTrafficPercentage(0)).toBe(0)
  })

  it('formatDate handles empty + populated input; closeQRCode resets modal state', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.formatDate(null)).toBe('-')
    expect(typeof wrapper.vm.formatDate('2026-01-01T00:00:00Z')).toBe('string')
    wrapper.vm.showQRCode = true
    wrapper.vm.qrCodeDataUrl = 'data:foo'
    wrapper.vm.closeQRCode()
    expect(wrapper.vm.showQRCode).toBe(false)
    expect(wrapper.vm.qrCodeDataUrl).toBeNull()
    expect(wrapper.vm.qrError).toBeNull()
  })
})

describe('OpenVPNClientDetail config download failure', () => {
  it('tells the user why the configuration could not be downloaded', async () => {
    showToast.mockReset()
    downloadOpenVPNClientConfig.mockRejectedValueOnce(
      new Error('HTTP 409: the site has no public address, set it under Sites > the site > Configuration > Endpoints'),
    )
    const { wrapper } = await mountView()
    vi.spyOn(console, 'error').mockImplementation(() => {})

    await wrapper.vm.downloadConfig()

    expect(showToast).toHaveBeenCalledWith(expect.stringContaining('no public address'), 'error')
    expect(wrapper.vm.loading).toBe(false)
  })
})

describe('OpenVPNClientDetail with the real API response', () => {
  // GET /api/v1/openvpn/clients/{id} answers with the client itself, not
  // {status, data}. The page only accepted the envelope, so every client
  // showed "Client not found".
  it('shows the client the API returns directly', async () => {
    const client = makeClient({ client_name: 'laptop-7' })
    const { wrapper } = await mountView({ client })
    wrapper.vm.client = null
    getOpenVPNClient.mockResolvedValue(client)
    await wrapper.vm.loadClient()
    expect(wrapper.vm.client?.client_name).toBe('laptop-7')
  })
})


describe('OpenVPNClientDetail with the configuration text', () => {
  // downloadOpenVPNClientConfig answers with the text of the file.
  it('offers the text as a file', async () => {
    downloadOpenVPNClientConfig.mockResolvedValue('client\nremote vpn.example 1194')
    const { wrapper } = await mountView()
    let file
    window.URL.createObjectURL = vi.fn((f) => { file = f; return 'blob:x' })
    window.URL.revokeObjectURL = vi.fn()
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    await wrapper.vm.downloadConfig()
    expect(file).toBeInstanceOf(Blob)
    expect(click).toHaveBeenCalled()
  })

  it('fills the QR dialog when it is opened', async () => {
    downloadOpenVPNClientConfig.mockResolvedValue('client')
    const { wrapper } = await mountView()
    await wrapper.findAll('button').find(b => b.text().includes('Show QR Code')).trigger('click')
    await vi.waitFor(() => expect(wrapper.vm.qrCodeDataUrl).toContain('data:image'))
    expect(wrapper.vm.qrError).toBeNull()
  })

  it('offers no new certificate for a revoked client', async () => {
    const { wrapper } = await mountView({ client: makeClient({ certificate_revoked: true }) })
    expect(wrapper.text()).not.toContain('Regenerate Certificate')
  })
})
