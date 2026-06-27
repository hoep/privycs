// @vitest-environment jsdom
/**
 * ExitPoolConfigModal — unit tests
 *
 * The modal resolves the linked overlay PROVIDER's protocol from the CLIENT
 * interface field `overlay_provider_vpn_type` (NOT props.vpnType, and NOT the
 * provider's own interface_type — see the source comments). We assert that the
 * label/total/connected getters read the right fields, and that
 * navigateToProvider routes to the correct per-protocol path and emits close.
 *
 * We mock ONLY the app-local apiRequest (used by the open-watcher) so no real
 * network is hit. vue-router is used through its REAL memory-history API (never
 * module-mocked) so router.push records a deterministic location. The shared
 * @headlessui/* / @heroicons/* and the ExitAssignmentPanel child are stubbed via
 * mount-scoped global.stubs.
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

vi.mock('@/config/api.js', () => ({
  apiRequest: vi.fn(() => Promise.resolve({})),
}))

import ExitPoolConfigModal from './ExitPoolConfigModal.vue'

const headless = ['Dialog', 'DialogPanel', 'DialogTitle', 'TransitionChild', 'TransitionRoot']
const stubs = { ExitAssignmentPanel: { template: '<div class="eap-stub" />' } }
for (const h of headless) stubs[h] = { template: '<div><slot /></div>' }

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: { template: '<div />' } },
      { path: '/vpn/:proto/interfaces/:id', component: { template: '<div />' } },
    ],
  })
}

async function mountModal(props = {}) {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(ExitPoolConfigModal, {
    // isOpen:false so the immediate watcher does not auto-load on mount.
    props: { isOpen: false, interfaceId: null, vpnType: 'wireguard', ...props },
    global: { plugins: [router], stubs },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('ExitPoolConfigModal', () => {
  afterEach(() => { vi.restoreAllMocks() })

  it('getProviderVpnType prefers overlay_provider_vpn_type over props.vpnType', async () => {
    const { wrapper } = await mountModal({ vpnType: 'wireguard' })
    wrapper.vm.interfaceData = { overlay_provider_vpn_type: 'openvpn' }
    expect(wrapper.vm.getProviderVpnType()).toBe('openvpn')
  })

  it('getProviderVpnType falls back to props.vpnType when no override present', async () => {
    const { wrapper } = await mountModal({ vpnType: 'ipsec' })
    wrapper.vm.interfaceData = {}
    expect(wrapper.vm.getProviderVpnType()).toBe('ipsec')
  })

  it('getProviderType returns empty string when no primary provider is loaded', async () => {
    const { wrapper } = await mountModal()
    expect(wrapper.vm.getProviderType()).toBe('')
  })

  it('getProviderType maps the resolved protocol to a display label', async () => {
    const { wrapper } = await mountModal({ vpnType: 'wireguard' })
    wrapper.vm.primaryProvider = { id: 7 }
    wrapper.vm.interfaceData = { overlay_provider_vpn_type: 'openvpn' }
    expect(wrapper.vm.getProviderType()).toBe('OpenVPN')
    wrapper.vm.interfaceData = { overlay_provider_vpn_type: 'ipsec' }
    expect(wrapper.vm.getProviderType()).toBe('IPSec')
    wrapper.vm.interfaceData = { overlay_provider_vpn_type: 'wireguard' }
    expect(wrapper.vm.getProviderType()).toBe('WireGuard')
  })

  it('getTotalExits / getConnectedExits read peer_count first, then client_count', async () => {
    const { wrapper } = await mountModal()
    expect(wrapper.vm.getTotalExits()).toBe(0)
    wrapper.vm.primaryProvider = { peer_count: 5, connected_peers: 2 }
    expect(wrapper.vm.getTotalExits()).toBe(5)
    expect(wrapper.vm.getConnectedExits()).toBe(2)
    wrapper.vm.primaryProvider = { client_count: 9, connected_clients: 3 }
    expect(wrapper.vm.getTotalExits()).toBe(9)
    expect(wrapper.vm.getConnectedExits()).toBe(3)
  })

  it('navigateToProvider routes to the protocol-specific path and emits close', async () => {
    const { wrapper, router } = await mountModal({ vpnType: 'wireguard' })
    wrapper.vm.primaryProvider = { id: 42 }
    wrapper.vm.interfaceData = { overlay_provider_vpn_type: 'openvpn' }
    wrapper.vm.navigateToProvider()
    await flushPromises()
    expect(router.currentRoute.value.fullPath).toBe('/vpn/openvpn/interfaces/42')
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('navigateToProvider is a no-op when no provider id is present', async () => {
    const { wrapper, router } = await mountModal()
    const before = router.currentRoute.value.fullPath
    wrapper.vm.primaryProvider = null
    wrapper.vm.navigateToProvider()
    await flushPromises()
    expect(router.currentRoute.value.fullPath).toBe(before)
    expect(wrapper.emitted('close')).toBeFalsy()
  })
})
