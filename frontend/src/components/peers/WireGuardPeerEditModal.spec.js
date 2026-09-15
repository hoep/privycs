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
})
