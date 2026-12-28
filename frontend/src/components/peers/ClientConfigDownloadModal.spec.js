// @vitest-environment jsdom
/**
 * ClientConfigDownloadModal — unit tests
 *
 * Modal that downloads / previews a client's WireGuard .conf. Logic under test
 * (computed/methods in <script setup>), asserted through the rendered DOM:
 *   - watch(isOpen)        fetches config on open (apiRequest mocked)
 *   - configContent        renders the .conf, including conditional
 *                          DNS/MTU/PSK/keepalive lines and Linux endpoint route
 *   - isObfuscatedConfig   the server's obfuscation_enabled flag
 *   - hasObfuscationOverride banner sub-line gate
 *   - error branch         "private key not available" shows the import options
 *
 * The default platform is "linux", so the QR-code watcher (the only path that
 * touches `qrcode`/canvas) never fires — qrcode/DOMPurify stay real (jsdom-safe)
 * and are NOT mocked. APP-LOCAL @/config/api + @/composables/useToast are mocked
 * and reset per-test. Headlessui + AmneziaWGIcon are stubbed mount-scoped.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
const showToast = vi.fn()

vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast }),
}))

import ClientConfigDownloadModal from './ClientConfigDownloadModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passThroughStub = (name) => ({
  name,
  render() {
    const slot = this.$slots.default
    return h('div', slot ? slot({}) : [])
  },
})

const stubs = {
  TransitionRoot: passThroughStub('TransitionRoot'),
  TransitionChild: passThroughStub('TransitionChild'),
  Dialog: passThroughStub('Dialog'),
  DialogPanel: passThroughStub('DialogPanel'),
  DialogTitle: passThroughStub('DialogTitle'),
  AmneziaWGIcon: passThroughStub('AmneziaWGIcon'),
  AppTooltip: passThroughStub('AppTooltip'),
}

function mountModal(peer = { id: 3, peer_name: 'box' }) {
  return mount(ClientConfigDownloadModal, {
    props: { isOpen: true, peer },
    global: { stubs },
  })
}

const BASE_CONFIG = {
  peer_name: 'box',
  peer_private_key: 'PRIV',
  peer_address: '10.0.0.5/32',
  dns: '10.0.0.1',
  mtu: 1420,
  server_public_key: 'PUB',
  preshared_key: 'PSK',
  allowed_ips: '0.0.0.0/0',
  server_endpoint: 'vpn.example.test',
  server_port: 51820,
  persistent_keepalive: 25,
}

beforeEach(() => {
  apiRequest.mockReset()
  showToast.mockReset()
  apiRequest.mockResolvedValue({ config: { ...BASE_CONFIG } })
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('ClientConfigDownloadModal', () => {
  it('fetches config on open and renders a complete .conf preview', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledTimes(1)
    const text = wrapper.text()
    expect(text).toContain('[Interface]')
    expect(text).toContain('PrivateKey = PRIV')
    expect(text).toContain('DNS = 10.0.0.1')
    expect(text).toContain('MTU = 1420')
    expect(text).toContain('PresharedKey = PSK')
    expect(text).toContain('Endpoint = vpn.example.test:51820')
    expect(text).toContain('PersistentKeepalive = 25')
  })

  it('omits optional lines when the config fields are absent/zero', async () => {
    apiRequest.mockResolvedValueOnce({
      config: {
        peer_name: 'min', peer_private_key: 'PRIV', peer_address: '',
        mtu: 0, server_public_key: 'PUB', allowed_ips: '10.0.0.0/24',
        server_endpoint: 'h', server_port: 1, persistent_keepalive: 0,
      },
    })
    const wrapper = mountModal()
    await flushPromises()
    const text = wrapper.text()
    expect(text).not.toContain('DNS =')
    expect(text).not.toContain('MTU =')
    expect(text).not.toContain('PresharedKey =')
    expect(text).not.toContain('PersistentKeepalive =')
  })

  it('adds the Linux endpoint route PostUp/PreDown when endpoint_route_ip is set', async () => {
    apiRequest.mockResolvedValueOnce({
      config: { ...BASE_CONFIG, endpoint_route_ip: '203.0.113.7' },
    })
    const wrapper = mountModal()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('PostUp = ip route add 203.0.113.7/32')
    expect(text).toContain('PreDown = ip route del 203.0.113.7/32')
  })

  it('brackets an IPv6 endpoint and routes it with ip -6 and /128', async () => {
    apiRequest.mockResolvedValueOnce({
      config: { ...BASE_CONFIG, server_endpoint: '2001:db8::1', server_port: 51820, endpoint_route_ip: '2001:db8::1' },
    })
    const wrapper = mountModal()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('Endpoint = [2001:db8::1]:51820')
    expect(text).toContain('PostUp = ip -6 route add 2001:db8::1/128 $(ip -6 route show default')
    expect(text).toContain('PreDown = ip -6 route del 2001:db8::1/128')
    expect(text).not.toContain('2001:db8::1/32')
  })

  // Field names as ClientConfigData in wireguard_client_config.go sends them.
  const AWG_CONFIG = {
    ...BASE_CONFIG,
    obfuscation_enabled: true,
    obfuscation_config_lines: 'Jc = 7\nJmin = 16\nJmax = 80\n',
  }

  it('names the AmneziaWG client, not WireGuard, for an AmneziaWG interface', async () => {
    apiRequest.mockResolvedValueOnce({ config: AWG_CONFIG })
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.text()).toContain('AmneziaWG obfuscation')
    expect(wrapper.text()).not.toContain('Custom junk profile applied')
    expect(wrapper.text()).toContain('awg-quick up awg0')
    expect(wrapper.text()).not.toContain('apt install wireguard')

    await wrapper.findAll('button').find((b) => b.text() === 'Windows').trigger('click')
    expect(wrapper.text()).toContain('amneziawg-windows-client')
    expect(wrapper.text()).not.toContain('wireguard.com/install')
  })

  it('does not show the AmneziaWG banner for a vanilla config', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.text()).not.toContain('AmneziaWG obfuscation')
  })

  it('shows the override sub-line only when the peer has an obfuscation override', async () => {
    apiRequest.mockResolvedValueOnce({ config: { ...AWG_CONFIG, obfuscation_overridden: true } })
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.text()).toContain('Custom junk profile applied')
  })

  it('renders the private-key-not-available recovery options on that error', async () => {
    apiRequest.mockResolvedValueOnce({
      success: false,
      error: 'private key not available for this peer',
    })
    const wrapper = mountModal()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('Private Key Not Stored')
    expect(text).toContain('Import Private Key')
    // Non-expected toast suppressed for the private-key case.
    expect(showToast).not.toHaveBeenCalled()
  })

  it('renders the four platform selector buttons', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('Linux')
    expect(text).toContain('Windows')
    expect(text).toContain('Android')
    expect(text).toContain('iOS')
  })
})
