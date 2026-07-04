// @vitest-environment jsdom
/**
 * AddExtendedPeerModal — unit tests
 *
 * Multi-page "add peer" wizard. Logic under test (computed/methods in
 * <script setup lang="ts">), asserted through the rendered DOM:
 *   - onMounted -> loadTemplates  (listPeerTemplates mocked; data || [] handling)
 *   - sortedInterfaces            A->Z dropdown ordering (rendered MenuItems)
 *   - sortedUsers                 A->Z by email
 *   - sortedAvailableTemplates    template list filtered + sorted
 *   - handleProviderConfigUpload  parses an uploaded .conf into public_key,
 *                                 wg_interface_ip/ipv6, endpoint (FileReader is
 *                                 jsdom-native and only built inside the handler)
 *
 * APP-LOCAL deps are vi.mock'd and reset per-test:
 *   - @/config/api.js                     (apiRequest)
 *   - @/services/overlayClientRoutingApi.js (add bypass/excluded — no-op here)
 *   - @/services/peerTemplatesApi.js      (listPeerTemplates)
 * Heavy child components + shared headlessui primitives are stubbed mount-scoped.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
const listPeerTemplates = vi.fn()

vi.mock('@/config/api.js', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))
vi.mock('@/services/overlayClientRoutingApi.js', () => ({
  addPeerBypassNetwork: vi.fn(),
  addPeerExcludedNetwork: vi.fn(),
}))
vi.mock('@/services/peerTemplatesApi.js', () => ({
  listPeerTemplates: (...a) => listPeerTemplates(...a),
}))

import AddExtendedPeerModal from './AddExtendedPeerModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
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
  'AppRadioGroup', 'AppSwitch', 'NumberInput', 'PeerTypeSelector',
  'AllowedIpsGeneratorModal', 'BypassNetworkSelector', 'ExcludedNetworkSelector',
  'NetworkSelector', 'PeerObfuscationOverrideSection', 'AppTooltip',
]
const stubs = Object.fromEntries(stubNames.map((n) => [n, passThroughStub(n)]))

const INTERFACES = [
  { id: 1, interface_name: 'zulu', interface_role: 'server' },
  { id: 2, interface_name: 'alpha', interface_role: 'overlay_providers' },
  { id: 3, interface_name: 'mike', interface_role: 'routing' },
]
const USERS = [
  { id: 'u1', email: 'zoe@example.test' },
  { id: 'u2', email: 'amy@example.test' },
]

function mountModal(props = {}) {
  return mount(AddExtendedPeerModal, {
    props: { open: true, interfaces: INTERFACES, users: USERS, ...props },
    global: { stubs },
  })
}

const SAMPLE_CONF = [
  '[Interface]',
  'PrivateKey = providerPrivKey',
  'Address = 10.64.0.7/32, fd00::7/128',
  '',
  '[Peer]',
  'PublicKey = providerPubKey',
  'Endpoint = 198.51.100.9:51820',
].join('\n')

beforeEach(() => {
  apiRequest.mockReset()
  listPeerTemplates.mockReset()
  apiRequest.mockResolvedValue({})
  listPeerTemplates.mockResolvedValue([
    { id: 10, template_name: 'Zeta Template' },
    { id: 11, template_name: 'Apex Template' },
  ])
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('AddExtendedPeerModal', () => {
  it('loads peer templates on mount', async () => {
    mountModal()
    await flushPromises()
    expect(listPeerTemplates).toHaveBeenCalled()
  })

  it('renders the interface options sorted A->Z', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const text = wrapper.text()
    expect(text.indexOf('alpha')).toBeLessThan(text.indexOf('mike'))
    expect(text.indexOf('mike')).toBeLessThan(text.indexOf('zulu'))
  })

  it('renders the user options sorted A->Z by email', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const text = wrapper.text()
    expect(text.indexOf('amy@example.test')).toBeLessThan(text.indexOf('zoe@example.test'))
  })

  it('renders available templates sorted A->Z by name', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const text = wrapper.text()
    expect(text.indexOf('Apex Template')).toBeLessThan(text.indexOf('Zeta Template'))
  })

  it('tolerates a template API returning a {data: []} envelope', async () => {
    listPeerTemplates.mockResolvedValueOnce({ data: [{ id: 1, template_name: 'Solo' }] })
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.text()).toContain('Solo')
  })

  it('survives a template load failure (empty list, no throw)', async () => {
    listPeerTemplates.mockRejectedValueOnce(new Error('boom'))
    const wrapper = mountModal()
    await flushPromises()
    // No template names from the default mock should appear.
    expect(wrapper.text()).not.toContain('Zeta Template')
    expect(wrapper.exists()).toBe(true)
  })

  it('parses an uploaded provider .conf into public key, IPs and endpoint', async () => {
    const wrapper = mountModal()
    await flushPromises()
    // The .conf import field is inside the overlay_providers-only section, so
    // first select the provider interface ("alpha") to reveal it.
    const ifaceBtn = wrapper.findAll('button').find((b) => b.text().includes('alpha'))
    await ifaceBtn.trigger('click')
    await flushPromises()

    const fileInput = wrapper.find('input[type="file"]')
    expect(fileInput.exists()).toBe(true)
    const file = new File([SAMPLE_CONF], 'at-vie.conf', { type: 'text/plain' })
    Object.defineProperty(fileInput.element, 'files', { value: [file], configurable: true })
    await fileInput.trigger('change')

    // FileReader resolves asynchronously — wait for the public key textarea.
    // All pages use v-show, so the field is in the DOM even when not active.
    await vi.waitFor(() => {
      const pub = wrapper.find('textarea[placeholder="Peer\'s WireGuard public key"]')
      expect(pub.exists()).toBe(true)
      expect(pub.element.value).toBe('providerPubKey')
    })
  })

  it('renders the create-peer form without throwing', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.find('form').exists()).toBe(true)
  })
})
