// @vitest-environment jsdom
/**
 * InterfaceLinkingTab — unit tests
 *
 * Lists overlay_clients interfaces across WireGuard + OpenVPN, tagging each row
 * with its protocol. Behaviour under test: loadInterfaces merges both protocol
 * lists (and survives an OpenVPN fetch failure by keeping just the WireGuard
 * rows), the empty-state renders when nothing loads, unlinkProvider is gated on
 * a confirm dialog before calling the unlink endpoint, and updateRoutingPolicy
 * PUTs the iface's policy.
 *
 * We mock ONLY app-local modules: @/config/api (apiRequest) and the
 * @/composables/useDialog + useToast composables (so showConfirm resolves
 * deterministically). Shared @heroicons/* + AppListbox/AppTooltip are stubbed
 * via mount-scoped global.stubs. All app-local mocks reset in afterEach.
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

const showConfirm = vi.fn(() => Promise.resolve(true))
const showToast = vi.fn()
vi.mock('@/composables/useDialog', () => ({ useDialog: () => ({ showConfirm }) }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast }) }))

import InterfaceLinkingTab from './InterfaceLinkingTab.vue'

const stubs = {
  AppListbox: { template: '<div><slot /></div>' },
  AppTooltip: { template: '<div><slot /></div>' },
}

async function mountTab() {
  const wrapper = mount(InterfaceLinkingTab, { global: { stubs } })
  await flushPromises()
  return wrapper
}

describe('InterfaceLinkingTab', () => {
  afterEach(() => {
    apiRequest.mockReset()
    showConfirm.mockReset()
    showConfirm.mockResolvedValue(true)
    showToast.mockReset()
    vi.restoreAllMocks()
  })

  it('loadInterfaces merges WireGuard and OpenVPN rows tagged with their protocol', async () => {
    apiRequest
      .mockResolvedValueOnce({ interfaces: [{ id: 1, interface_name: 'wg0' }] })
      .mockResolvedValueOnce({ interfaces: [{ id: 2, interface_name: 'ovpn0' }] })
    const wrapper = await mountTab()
    const rows = wrapper.vm.interfaces
    expect(rows).toHaveLength(2)
    expect(rows.find(i => i.id === 1).protocol).toBe('wireguard')
    expect(rows.find(i => i.id === 2).protocol).toBe('openvpn')
  })

  it('keeps the WireGuard rows when the OpenVPN fetch rejects', async () => {
    apiRequest
      .mockResolvedValueOnce({ interfaces: [{ id: 1, interface_name: 'wg0' }] })
      .mockRejectedValueOnce(new Error('ovpn filter unsupported'))
    const wrapper = await mountTab()
    expect(wrapper.vm.interfaces).toHaveLength(1)
    expect(wrapper.vm.interfaces[0].protocol).toBe('wireguard')
  })

  it('clears the list and stops loading if the WireGuard fetch fails', async () => {
    apiRequest.mockRejectedValueOnce(new Error('boom'))
    const wrapper = await mountTab()
    expect(wrapper.vm.interfaces).toEqual([])
    expect(wrapper.vm.loading).toBe(false)
  })

  it('renders the empty state when no interfaces load', async () => {
    apiRequest.mockResolvedValue({ interfaces: [] })
    const wrapper = await mountTab()
    expect(wrapper.text()).toContain('No interfaces')
  })

  it('unlinkProvider asks for confirmation before hitting the unlink endpoint', async () => {
    apiRequest.mockResolvedValue({ interfaces: [] })
    const wrapper = await mountTab()
    apiRequest.mockClear()
    await wrapper.vm.unlinkProvider({ id: 7 })
    await flushPromises()
    expect(showConfirm).toHaveBeenCalled()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/interfaces/7/unlink', { method: 'POST' })
  })

  it('unlinkProvider does nothing when the confirm dialog is cancelled', async () => {
    apiRequest.mockResolvedValue({ interfaces: [] })
    const wrapper = await mountTab()
    apiRequest.mockClear()
    showConfirm.mockResolvedValueOnce(false)
    await wrapper.vm.unlinkProvider({ id: 7 })
    await flushPromises()
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('updateRoutingPolicy PUTs the interface routing policy', async () => {
    apiRequest.mockResolvedValue({ interfaces: [] })
    const wrapper = await mountTab()
    apiRequest.mockClear()
    await wrapper.vm.updateRoutingPolicy({ id: 3, routing_policy: 'failover' })
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith(
      '/api/v1/overlay/interfaces/3/routing-policy',
      { method: 'PUT', body: JSON.stringify({ policy: 'failover' }) },
    )
  })
})
