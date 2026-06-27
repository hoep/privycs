// @vitest-environment jsdom
/**
 * ConnectClientSetupModal — unit tests
 *
 * Modal that shows a peer how to connect via the privycs-connect binary.
 * Logic under test (pure computed/methods in <script setup>), asserted through
 * the RENDERED DOM (script-setup bindings are not exposed on vm):
 *   - connectCommand   assembles the multi-line privycs-connect invocation
 *   - tokenPreview     masks the auth token (first 20 + ... + last 8)
 *   - configContent    renders a WireGuard .conf string from configData,
 *                      including conditional DNS/MTU/PresharedKey/keepalive lines
 *   - peerFilename     used in the privycs-connect usage hint
 *   - watch(isOpen)    fetches config on open (apiRequest mocked)
 *
 * APP-LOCAL deps are vi.mock'd and reset per-test:
 *   - @/config/api          (apiRequest)
 *   - @/composables/useToast (showToast spy)
 * The shared @headlessui/vue Dialog/Transition primitives are stubbed
 * mount-scoped via global.stubs — never vi.mock'd.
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

import ConnectClientSetupModal from './ConnectClientSetupModal.vue'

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
  AppTooltip: passThroughStub('AppTooltip'),
}

function mountModal(peer = { id: 42, peer_name: 'My Laptop' }, isOpen = true) {
  return mount(ConnectClientSetupModal, {
    props: { isOpen, peer },
    global: { stubs },
  })
}

const FULL_CONFIG = {
  config: {
    peer_private_key: 'PRIV',
    peer_address: '10.0.0.2/32',
    dns: '10.0.0.1',
    mtu: 1420,
    server_public_key: 'PUB',
    preshared_key: 'PSK',
    allowed_ips: '0.0.0.0/0',
    server_endpoint: 'vpn.example.test',
    server_port: 51820,
    persistent_keepalive: 25,
  },
}

beforeEach(() => {
  apiRequest.mockReset()
  showToast.mockReset()
  apiRequest.mockResolvedValue({})
  localStorage.clear()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('ConnectClientSetupModal', () => {
  it('renders without throwing and fetches config on open', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledTimes(1)
    expect(apiRequest.mock.calls[0][0]).toContain('/client-config')
    expect(wrapper.find('pre').exists()).toBe(true)
  })

  it('builds the connect command embedding token and peer id', async () => {
    localStorage.setItem('auth-token', 'TOKENVALUE')
    const wrapper = mountModal({ id: 7, peer_name: 'box' })
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('-token "TOKENVALUE"')
    expect(text).toContain('-peer 7')
  })

  it('previews "not authenticated" when no token is stored', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.text()).toContain('not authenticated')
  })

  it('masks a long auth token in the preview (first 20 + ... + last 8)', async () => {
    const token = 'abcdefghijklmnopqrstuvwxyz0123456789ZZZZ'
    localStorage.setItem('auth-token', token)
    const wrapper = mountModal()
    await flushPromises()
    const expected = token.substring(0, 20) + '...' + token.substring(token.length - 8)
    expect(wrapper.text()).toContain(expected)
  })

  it('renders a complete WireGuard config from fetched config data', async () => {
    apiRequest.mockResolvedValueOnce(FULL_CONFIG)
    const wrapper = mountModal({ id: 9, peer_name: 'box' })
    await flushPromises()
    // Switch to the config tab so the config <pre> renders.
    const tabButtons = wrapper.findAll('nav button')
    await tabButtons[2].trigger('click')
    const text = wrapper.text()
    expect(text).toContain('[Interface]')
    expect(text).toContain('PrivateKey = PRIV')
    expect(text).toContain('DNS = 10.0.0.1')
    expect(text).toContain('MTU = 1420')
    expect(text).toContain('PresharedKey = PSK')
    expect(text).toContain('Endpoint = vpn.example.test:51820')
    expect(text).toContain('PersistentKeepalive = 25')
  })

  it('omits optional lines (DNS/MTU/PSK/keepalive) when absent from config', async () => {
    apiRequest.mockResolvedValueOnce({
      config: {
        peer_private_key: 'PRIV',
        peer_address: '',
        mtu: 0,
        server_public_key: 'PUB',
        allowed_ips: '10.0.0.0/24',
        server_endpoint: 'h',
        server_port: 1,
        persistent_keepalive: 0,
      },
    })
    const wrapper = mountModal()
    await flushPromises()
    const tabButtons = wrapper.findAll('nav button')
    await tabButtons[2].trigger('click')
    const text = wrapper.text()
    expect(text).not.toContain('DNS =')
    expect(text).not.toContain('MTU =')
    expect(text).not.toContain('PresharedKey =')
    expect(text).not.toContain('PersistentKeepalive =')
  })

  it('shows the config-unavailable hint when no config is returned', async () => {
    apiRequest.mockResolvedValueOnce({})
    const wrapper = mountModal()
    await flushPromises()
    const tabButtons = wrapper.findAll('nav button')
    await tabButtons[2].trigger('click')
    expect(wrapper.text()).toContain('Config data not available')
  })

  it('emits close when the footer Close button is clicked', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const closeBtn = wrapper.findAll('button').find((b) => b.text() === 'Close')
    await closeBtn.trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
  })
})
