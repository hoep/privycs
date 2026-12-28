// @vitest-environment jsdom
/**
 * PeerRoutingConfig — unit tests
 *
 * The modal exposes several pure helpers driving its routing UI: a flag-emoji
 * builder from a 2-letter country code, a compact duration formatter, a legacy
 * policy normalizer (geo -> geo_nearest), string/object network CIDR + name
 * accessors, and two computeds — `sortedFilteredExits` (sort by country then
 * name + free-text filter) and `availableNetworksToAdd` (networks not yet added
 * as bypass).
 *
 * Mounted with isOpen=false so the on-open loadData watcher never fires; we mock
 * ONLY the app-local @/services/overlayClientRoutingApi and @/config/api so no
 * network is touched. Shared @headlessui/vue + @heroicons/* and NumberInput are
 * stubbed via mount-scoped global.stubs.
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@/services/overlayClientRoutingApi', () => ({
  listAvailableExits: vi.fn(() => Promise.resolve({ exits: [] })),
  listAvailableRegions: vi.fn(() => Promise.resolve({ regions: [] })),
  getPeerRouting: vi.fn(() => Promise.resolve({ configured: false })),
  setPeerExit: vi.fn(() => Promise.resolve({})),
  setRoundRobin: vi.fn(() => Promise.resolve({})),
  selectExit: vi.fn(() => Promise.resolve({})),
  getRoutingPolicyName: (p) => p,
  getRegionName: (r) => `region:${r}`,
  listPeerBypassNetworks: vi.fn(() => Promise.resolve({ networks: [] })),
  addPeerBypassNetwork: vi.fn(() => Promise.resolve({})),
  deletePeerBypassNetwork: vi.fn(() => Promise.resolve({})),
}))
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn(() => Promise.resolve({ networks: [] })),
}))

import PeerRoutingConfig from './PeerRoutingConfig.vue'
import * as routingApi from '@/services/overlayClientRoutingApi'

const headless = ['Dialog', 'DialogPanel', 'DialogTitle', 'TransitionChild', 'TransitionRoot',
  'RadioGroup', 'RadioGroupOption', 'Listbox', 'ListboxButton', 'ListboxOptions', 'ListboxOption']
const stubs = { NumberInput: { template: '<input />' } }
for (const h of headless) stubs[h] = { template: '<div><slot /></div>' }

function mountConfig(props = {}) {
  return mount(PeerRoutingConfig, {
    props: { isOpen: false, peer: { id: 7 }, clientProtocol: 'wireguard', ...props },
    global: { stubs },
  })
}

describe('PeerRoutingConfig', () => {
  afterEach(() => { vi.restoreAllMocks() })

  // Connection 92 can be an IPSec connection and an OpenVPN client at once; the
  // dialog used to load and save the wrong one.
  it('passes the client protocol to every request', async () => {
    const wrapper = mountConfig({ isOpen: true, peer: { id: 92 }, clientProtocol: 'ipsec', providerInterfaceId: 3, serverInterfaceId: 27 })
    await vi.waitFor(() => expect(routingApi.listPeerBypassNetworks).toHaveBeenCalledWith(92, 'ipsec'))
    expect(routingApi.getPeerRouting).toHaveBeenCalledWith(92, 'ipsec')
    await vi.waitFor(() => expect(wrapper.vm.loading).toBe(false))

    wrapper.vm.selectedPolicy = 'lowest_latency'
    await wrapper.vm.saveRouting()
    expect(routingApi.selectExit).toHaveBeenCalledWith(92, 'lowest_latency', 3, 27, 'ipsec')

    await wrapper.vm.addBypassNetworkFromPicker({ network_cidr: '10.0.0.0/24' })
    expect(routingApi.addPeerBypassNetwork).toHaveBeenCalledWith(92, 'ipsec', '10.0.0.0/24')
    await wrapper.vm.removeBypassNetwork('10.0.0.0/24')
    expect(routingApi.deletePeerBypassNetwork).toHaveBeenCalledWith(92, 'ipsec', '10.0.0.0/24')
  })

  it('offers and saves the exits of the provider the device uses, not the one the page found', async () => {
    routingApi.getPeerRouting.mockResolvedValueOnce({ configured: false, provider_interface_id: 8 })
    const wrapper = mountConfig({ isOpen: true, peer: { id: 92 }, clientProtocol: 'openvpn', providerInterfaceId: 3, serverInterfaceId: 27 })
    await vi.waitFor(() => expect(routingApi.listAvailableExits).toHaveBeenCalledWith(8))
    expect(routingApi.listAvailableRegions).toHaveBeenCalledWith(8)
    await vi.waitFor(() => expect(wrapper.vm.loading).toBe(false))

    wrapper.vm.selectedPolicy = 'manual'
    wrapper.vm.selectedExit = { exit_peer_id: 55 }
    await wrapper.vm.saveRouting()
    expect(routingApi.setPeerExit).toHaveBeenCalledWith(92, 55, 27, 'openvpn')
    wrapper.vm.selectedPolicy = 'round_robin'
    await wrapper.vm.saveRouting()
    expect(routingApi.setRoundRobin).toHaveBeenCalledWith(92, 27, 'europe', 300, 'openvpn')
  })

  it('builds a flag emoji from a valid 2-letter country code', () => {
    const vm = mountConfig().vm
    // DE -> regional indicators D(1F1E9) E(1F1EA)
    expect(vm.getCountryFlag('de')).toBe('\u{1F1E9}\u{1F1EA}')
    expect(vm.getCountryFlag('US')).toBe('\u{1F1FA}\u{1F1F8}')
  })

  it('returns an empty flag for missing or malformed country codes', () => {
    const vm = mountConfig().vm
    expect(vm.getCountryFlag('')).toBe('')
    expect(vm.getCountryFlag('DEU')).toBe('')
    expect(vm.getCountryFlag(null)).toBe('')
  })

  it('formats durations as seconds, minutes, or hours+minutes', () => {
    const vm = mountConfig().vm
    expect(vm.formatDuration(45)).toBe('45s')
    expect(vm.formatDuration(300)).toBe('5m')
    expect(vm.formatDuration(3900)).toBe('1h 5m')
  })

  it('normalizes the legacy "geo" policy to "geo_nearest" and leaves others intact', () => {
    const vm = mountConfig().vm
    expect(vm.normalizePolicy('geo')).toBe('geo_nearest')
    expect(vm.normalizePolicy('lowest_latency')).toBe('lowest_latency')
  })

  it('reads CIDR + name from both string and object network shapes', () => {
    const vm = mountConfig().vm
    expect(vm.getNetworkCidr('10.0.0.0/24')).toBe('10.0.0.0/24')
    expect(vm.getNetworkCidr({ network: '192.168.1.0/24', network_name: 'LAN' })).toBe('192.168.1.0/24')
    expect(vm.getNetworkName('10.0.0.0/24')).toBe('')
    expect(vm.getNetworkName({ network: '192.168.1.0/24', network_name: 'LAN' })).toBe('LAN')
  })

  it('sortedFilteredExits orders by country code then peer name', async () => {
    const wrapper = mountConfig()
    wrapper.vm.availableExits = [
      { exit_peer_id: 1, exit_country_code: 'US', exit_peer_name: 'Zeta' },
      { exit_peer_id: 2, exit_country_code: 'DE', exit_peer_name: 'Beta' },
      { exit_peer_id: 3, exit_country_code: 'DE', exit_peer_name: 'Alpha' },
    ]
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.sortedFilteredExits.map(e => e.exit_peer_name)).toEqual(['Alpha', 'Beta', 'Zeta'])
  })

  it('sortedFilteredExits applies the case-insensitive search query', async () => {
    const wrapper = mountConfig()
    wrapper.vm.availableExits = [
      { exit_peer_id: 1, exit_country_code: 'DE', exit_peer_name: 'Berlin', exit_city: 'Berlin' },
      { exit_peer_id: 2, exit_country_code: 'JP', exit_peer_name: 'Tokyo', exit_city: 'Tokyo' },
    ]
    wrapper.vm.exitSearchQuery = 'toky'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.sortedFilteredExits.map(e => e.exit_peer_name)).toEqual(['Tokyo'])
  })

  it('availableNetworksToAdd excludes networks already present as bypass', async () => {
    const wrapper = mountConfig()
    wrapper.vm.allNetworks = [
      { network_cidr: '10.0.0.0/24', network_name: 'A' },
      { network_cidr: '10.0.1.0/24', network_name: 'B' },
    ]
    wrapper.vm.bypassNetworks = ['10.0.0.0/24']
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.availableNetworksToAdd.map(n => n.network_cidr)).toEqual(['10.0.1.0/24'])
  })
})
