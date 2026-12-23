// @vitest-environment jsdom
/**
 * AddSimplePeerModal: the simple "add client" path must be completable
 * without guesswork:
 *   - a key pair is generated when the modal opens (client interfaces only)
 *   - the next free tunnel IP is suggested from the interface address
 *   - a disabled "Create Peer" says what is still missing
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()

vi.mock('@/config/api.js', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))
vi.mock('@/services/overlayClientRoutingApi.js', () => ({
  addPeerBypassNetworksBatch: vi.fn(),
  addPeerExcludedNetworksBatch: vi.fn(),
}))
vi.mock('@/services/peerTemplatesApi.js', () => ({
  listPeerTemplates: vi.fn().mockResolvedValue({ data: [] }),
}))

import AddSimplePeerModal from './AddSimplePeerModal.vue'

if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}

const passThroughStub = (name) => ({
  name,
  render() {
    const slot = this.$slots.default
    return h('div', slot ? slot({ active: false, open: true }) : [])
  },
})
const stubNames = [
  'TransitionRoot', 'TransitionChild', 'Dialog', 'DialogPanel', 'DialogTitle',
  'Menu', 'MenuButton', 'MenuItems', 'MenuItem',
  'AppRadioGroup', 'AppSwitch', 'PeerTypeSelector', 'AllowedIpsGeneratorModal',
  'BypassNetworkSelector', 'ExcludedNetworkSelector', 'PeerObfuscationOverrideSection', 'AppTooltip',
]
const stubs = Object.fromEntries(stubNames.map((n) => [n, passThroughStub(n)]))

const INTERFACES = [
  { id: 1, interface_name: 'wg1', interface_role: 'server', address: ['10.9.0.1/24'] },
  { id: 2, interface_name: 'prov', interface_role: 'overlay_providers', address: ['10.64.0.1/24'] },
  { id: 3, interface_name: 'bare', interface_role: 'server' },
]

function routeApi() {
  apiRequest.mockImplementation(async (url) => {
    if (url === '/api/v1/wireguard/generate-keypair') {
      return { private_key: 'AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA=', public_key: 'ISIjJCUmJygpKissLS4vMDEyMzQ1Njc4OTo7PD0+P0A=' }
    }
    if (url === '/api/v1/wireguard/generate-psk') return { preshared_key: 'QUJDREVGR0hJSktMTU5PUFFSU1RVVldYWVpbXF1eX2A=' }
    if (url === '/api/v1/interfaces/1/next-free-ip') return { ipv4: '10.9.0.3/32', ipv6: 'fd09::3/128' }
    return []
  })
}

function mountModal(props = {}) {
  return mount(AddSimplePeerModal, {
    props: { open: true, interfaces: INTERFACES, users: [], ...props },
    global: { stubs },
  })
}

const keypairCalls = () =>
  apiRequest.mock.calls.filter(([u]) => u === '/api/v1/wireguard/generate-keypair').length

describe('AddSimplePeerModal', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    routeApi()
  })

  it('generates a key pair and suggests the next free tunnel IP', async () => {
    const w = mountModal({ defaultInterfaceId: 1 })
    await flushPromises()
    expect(w.vm.formData.public_key).toBe('ISIjJCUmJygpKissLS4vMDEyMzQ1Njc4OTo7PD0+P0A=')
    expect(w.vm.formData.wg_interface_ip).toBe('10.9.0.3/32')
    expect(w.vm.isFormValid).toBe(true)
  })

  it('does not generate keys for a provider interface', async () => {
    const w = mountModal({ defaultInterfaceId: 2 })
    await flushPromises()
    expect(keypairCalls()).toBe(0)
    expect(w.vm.formData.public_key).toBe('')
  })

  it('drops the auto-generated pair when switching to a provider interface', async () => {
    const w = mountModal({ defaultInterfaceId: 1 })
    await flushPromises()
    w.vm.formData.interface_id = '2'
    await flushPromises()
    expect(w.vm.formData.public_key).toBe('')
  })

  it('names what is missing when Create Peer is disabled', async () => {
    const w = mountModal({ defaultInterfaceId: 3 })
    await flushPromises()
    w.vm.page = 3
    await flushPromises()
    const hint = w.find('[data-testid="create-peer-missing"]')
    expect(hint.exists()).toBe(true)
    expect(hint.text()).toContain('tunnel IPv4 address')
    expect(hint.text()).not.toContain('public key')
  })

  it('sends the networks from Allowed IPs as the client networks', async () => {
    const w = mountModal({ defaultInterfaceId: 1 })
    await flushPromises()
    w.vm.formData.allowed_ips = '10.1.0.0/16'
    await flushPromises()
    expect(w.vm.formData.tunnel_type).toBe('split')
    await w.vm.savePeer()
    const post = apiRequest.mock.calls.find(([u]) => u === '/api/interfaces/1/peers')
    expect(JSON.parse(post[1].body)).toMatchObject({ tunnel_type: 'split', server_networks: '10.1.0.0/16', wg_interface_ip: '10.9.0.3/32' })
  })

  it('shows the reason the gateway gives', async () => {
    const w = mountModal({ defaultInterfaceId: 1 })
    await flushPromises()
    apiRequest.mockRejectedValue(new Error('10.9.0.3 is already used by peer laptop'))
    await w.vm.savePeer()
    expect(w.vm.formError).toContain('already used by peer laptop')
  })
})
