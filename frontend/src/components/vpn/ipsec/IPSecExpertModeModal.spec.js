// @vitest-environment jsdom
/**
 * IPSecExpertModeModal — unit tests
 *
 * The expert (single-view) strongSwan interface builder. The logic under test
 * lives in the <script setup>:
 *   - tab navigation (goToNextTab / goToPreviousTab clamp at the ends)
 *   - per-tab validation isTabValid() and the canCreate gate
 *   - the live swanctl.conf preview (swanctlHtml) + previewFileName/previewMeta
 *   - suggestedV6Pool deriving an ULA /112 from the IPv4 server address
 *   - the agentOptions / interfaceType-driven option lists
 *
 * App-local service modules are vi.mock'd (they fire on the open-watch and
 * would otherwise hit the network). Headless Dialog/Transition primitives are
 * pass-through stubs via global.stubs so nothing teleports across files.
 * Shared libraries (@headlessui/vue, @heroicons/*) are never vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const getIPSecCAs = vi.fn()
const getIPSecCertificates = vi.fn()
const getProviderInterfaces = vi.fn()

vi.mock('@/services/ipsecApi', () => ({
  createIPSecInterface: vi.fn(),
  getIPSecCAs: (...a) => getIPSecCAs(...a),
  getIPSecCertificates: (...a) => getIPSecCertificates(...a),
  issueIPSecCertificate: vi.fn(),
}))
vi.mock('@/services/overlayApi', () => ({
  getProviderInterfaces: (...a) => getProviderInterfaces(...a),
}))

import IPSecExpertModeModal from './IPSecExpertModeModal.vue'

const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ open: true }) : [])
  },
})

const stubs = {
  TransitionRoot: passthrough('TransitionRoot'),
  TransitionChild: passthrough('TransitionChild'),
  Dialog: passthrough('Dialog'),
  DialogPanel: passthrough('DialogPanel'),
  ThemedSelect: true,
  NumberInput: true,
  StrongSwanIcon: true,
}

async function mountModal(props = {}) {
  getIPSecCAs.mockResolvedValue({ cas: [] })
  getIPSecCertificates.mockResolvedValue({ certificates: [] })
  getProviderInterfaces.mockResolvedValue({ interfaces: [] })
  const wrapper = mount(IPSecExpertModeModal, {
    props: { open: true, agents: [], existingInterfaces: [], ...props },
    global: { stubs },
  })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  getIPSecCAs.mockReset()
  getIPSecCertificates.mockReset()
  getProviderInterfaces.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('IPSecExpertModeModal', () => {
  it('renders the expert header and the four page tabs', async () => {
    const wrapper = await mountModal()
    expect(wrapper.text()).toContain('Create IPSec/IKEv2 Interface')
    const tabNames = wrapper.findAll('.tabs2 button').map(b => b.text())
    expect(tabNames).toEqual(['Basic & Identity', 'Network', 'Authentication', 'Security & Options'])
    expect(wrapper.vm.activeTab).toBe('basic')
  })

  it('goToNextTab / goToPreviousTab walk the tabs and clamp at the ends', async () => {
    const wrapper = await mountModal()
    wrapper.vm.goToPreviousTab()
    expect(wrapper.vm.activeTab).toBe('basic') // already first → no change
    wrapper.vm.goToNextTab()
    expect(wrapper.vm.activeTab).toBe('network')
    wrapper.vm.activeTab = 'security'
    wrapper.vm.goToNextTab()
    expect(wrapper.vm.activeTab).toBe('security') // already last → no change
  })

  it('builds agentOptions from the agents prop', async () => {
    const wrapper = await mountModal({ agents: [{ agent_id: 'site-b' }, { id: 'site-a' }] })
    expect(wrapper.vm.agentOptions).toEqual([
      { value: 'site-b', label: 'site-b' },
      { value: 'site-a', label: 'site-a' },
    ])
  })

  it('canCreate stays false until basic/network/auth requirements are met', async () => {
    const wrapper = await mountModal()
    expect(wrapper.vm.canCreate).toBe(false)
    // Basic: agent + name + local_id; Network: remote_addrs; Auth: psk
    Object.assign(wrapper.vm.formData, {
      agent_id: 'a1',
      interface_name: 'vpn0',
      local_id: 'me@example.com',
      remote_addrs: '%any',
      auth_method: 'psk',
      psk: 'super-secret-shared-key',
    })
    await flushPromises()
    expect(wrapper.vm.canCreate).toBe(true)
  })

  it('overlay_clients requires a provider link, pubkey requires a cert or CA', async () => {
    const wrapper = await mountModal()
    Object.assign(wrapper.vm.formData, {
      agent_id: 'a1',
      interface_name: 'ovc0',
      local_id: 'me@example.com',
      interface_type: 'overlay_clients',
      remote_addrs: '%any',
      auth_method: 'pubkey',
    })
    await flushPromises()
    // missing provider link AND missing cert/ca → invalid
    expect(wrapper.vm.canCreate).toBe(false)
    wrapper.vm.formData.overlay_provider_interface_id = 7
    wrapper.vm.formData.ca_cert_id = 3
    await flushPromises()
    expect(wrapper.vm.canCreate).toBe(true)
  })

  it('suggestedV6Pool derives an ULA /112 from the IPv4 server address', async () => {
    const wrapper = await mountModal()
    expect(wrapper.vm.suggestedV6Pool).toBe('')
    wrapper.vm.formData.address = '10.100.126.0/24'
    await flushPromises()
    // hex octets: 10->0a, 100->64, 126->7e
    expect(wrapper.vm.suggestedV6Pool).toBe('fd0a:647e:0000::/112')
  })

  it('previewFileName and swanctlHtml reflect the current form data', async () => {
    const wrapper = await mountModal()
    Object.assign(wrapper.vm.formData, {
      interface_name: 'mobile-users',
      ike_version: 2,
      local_id: 'gw@privycs',
      mobike: true,
    })
    await flushPromises()
    expect(wrapper.vm.previewFileName).toBe('mobile-users.conf')
    const html = wrapper.vm.swanctlHtml
    expect(html).toContain('connections {')
    expect(html).toContain('mobile-users {')
    expect(html).toContain('gw@privycs')
    expect(html).toContain('mobike')
  })

  it('previewMeta surfaces ike/auth/mobike/pq flags', async () => {
    const wrapper = await mountModal()
    wrapper.vm.formData.ike_version = 1
    wrapper.vm.formData.auth_method = 'eap-mschapv2'
    wrapper.vm.formData.mobike = false
    wrapper.vm.formData.pq_safe = true
    await flushPromises()
    const meta = Object.fromEntries(wrapper.vm.previewMeta.map(m => [m.k, m.v]))
    expect(meta).toEqual({ ike: 'ikev1', auth: 'eap-mschapv2', mobike: 'off', pq: 'on' })
  })

  it('emits close and resets the active tab when the modal closes', async () => {
    const wrapper = await mountModal()
    wrapper.vm.activeTab = 'security'
    wrapper.vm.closeModal()
    await flushPromises()
    expect(wrapper.emitted('close')).toBeTruthy()
    expect(wrapper.vm.activeTab).toBe('basic')
  })
})
