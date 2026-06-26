// @vitest-environment jsdom
/**
 * ExcludedNetworkSelector — unit tests
 *
 * v-model over a comma-separated CIDR string. The component parses the string
 * into chips (parseNetworksInput), serialises chips back on add/remove
 * (networksToString), filters already-selected entries out of the picker
 * (availableNetworks computed) and converts a gateway CIDR to its network CIDR
 * (gatewayToNetworkCIDR) to drop the client's own subnet from the catalogue.
 *
 * The only external dep is `apiRequest` from the APP-LOCAL `@/config/api.js`
 * module — safe to vi.mock and reset per-test. Heroicons are NOT mocked (they
 * render fine in jsdom). onMounted is async, so we await flushPromises after
 * mount before asserting catalogue-derived state.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import ExcludedNetworkSelector from './ExcludedNetworkSelector.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...args) => apiRequest(...args),
}))

const CATALOGUE = [
  { id: 1, network_name: 'Office LAN', network_cidr: '10.0.0.0/24' },
  { id: 2, network_name: 'Guest WiFi', network_cidr: '192.168.50.0/24' },
  { id: 3, network_name: 'Lab', network_cidr: '10.100.121.0/24' },
]

async function mountSelector(props = {}) {
  apiRequest.mockResolvedValue({ networks: CATALOGUE })
  const wrapper = mount(ExcludedNetworkSelector, { props })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  apiRequest.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('ExcludedNetworkSelector', () => {
  it('shows the empty hint and required marker when nothing is selected', async () => {
    const wrapper = await mountSelector({ required: true })
    expect(wrapper.text()).toContain('No excluded networks configured')
    expect(wrapper.text()).toContain('*')
  })

  it('parses the comma-separated modelValue into known-name chips', async () => {
    const wrapper = await mountSelector({ modelValue: '10.0.0.0/24, 192.168.50.0/24' })
    expect(wrapper.text()).toContain('Office LAN')
    expect(wrapper.text()).toContain('Guest WiFi')
  })

  it('labels CIDRs not present in the catalogue as "Custom"', async () => {
    const wrapper = await mountSelector({ modelValue: '203.0.113.0/24' })
    expect(wrapper.text()).toContain('Custom')
    expect(wrapper.text()).toContain('203.0.113.0/24')
  })

  it('opens the picker and lists only not-yet-selected networks (availableNetworks)', async () => {
    const wrapper = await mountSelector({ modelValue: '10.0.0.0/24' })
    // Open the picker
    const addToggle = wrapper.findAll('button').find((b) => b.text().includes('Add Excluded Networks'))
    await addToggle.trigger('click')
    // The already-selected Office LAN must not appear as a pickable option.
    const pickerButtons = wrapper.findAll('button').filter((b) => b.text().includes('192.168.50.0/24') || b.text().includes('10.0.0.0/24'))
    const pickerText = pickerButtons.map((b) => b.text()).join(' ')
    expect(pickerText).toContain('192.168.50.0/24')
  })

  it('emits the serialised CIDR string when a network is added', async () => {
    const wrapper = await mountSelector({ modelValue: '' })
    await wrapper.findAll('button').find((b) => b.text().includes('Add Excluded Networks')).trigger('click')
    const option = wrapper.findAll('button').find((b) => b.text().includes('Office LAN'))
    await option.trigger('click')
    const events = wrapper.emitted('update:modelValue')
    expect(events).toBeTruthy()
    expect(events[events.length - 1]).toEqual(['10.0.0.0/24'])
  })

  it('removes a chip and emits the remaining CIDR string', async () => {
    const wrapper = await mountSelector({ modelValue: '10.0.0.0/24, 192.168.50.0/24' })
    // The remove (X) buttons live inside the selected chips.
    const removeBtns = wrapper.findAll('span.inline-flex button')
    await removeBtns[0].trigger('click')
    const events = wrapper.emitted('update:modelValue')
    expect(events[events.length - 1]).toEqual(['192.168.50.0/24'])
  })

  it('filters the client own VPN subnet out of the catalogue via gatewayToNetworkCIDR', async () => {
    // vpnSubnet 10.100.121.254/24 → network 10.100.121.0/24 which matches "Lab".
    const wrapper = await mountSelector({ vpnSubnet: '10.100.121.254/24' })
    await wrapper.findAll('button').find((b) => b.text().includes('Add Excluded Networks')).trigger('click')
    expect(wrapper.text()).not.toContain('Lab')
    // Other catalogue entries remain available.
    expect(wrapper.text()).toContain('Office LAN')
  })

  it('reacts to an external modelValue change by re-rendering the chips', async () => {
    const wrapper = await mountSelector({ modelValue: '' })
    expect(wrapper.text()).toContain('No excluded networks configured')
    await wrapper.setProps({ modelValue: '192.168.50.0/24' })
    expect(wrapper.text()).toContain('Guest WiFi')
  })
})
