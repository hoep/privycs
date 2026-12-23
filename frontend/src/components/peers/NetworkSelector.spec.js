// @vitest-environment jsdom
/**
 * NetworkSelector — unit tests
 *
 * Dual server/peer network picker driven by two comma-separated CIDR strings.
 * The script logic under test:
 *   - onMounted loads the catalogue (apiRequest) then seeds the selected chips
 *     from props via parseNetworksInput (string-CIDR -> matching objects)
 *   - availableServerNetworks / availablePeerNetworks computed filter the
 *     already-selected ids out of the picker
 *   - add/remove*Network mutate the selection and emit networksToString(...)
 *   - hidePeerSection hides the second half entirely
 *   - watch(props) re-parses on external change
 *
 * The only external dep is the APP-LOCAL `@/config/api.js` apiRequest — safe to
 * vi.mock and reset per-test. Heroicons render fine in jsdom (not mocked).
 * onMounted is async, so we flushPromises after mount before asserting.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import NetworkSelector from './NetworkSelector.vue'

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
  const wrapper = mount(NetworkSelector, { props })
  await flushPromises()
  return wrapper
}

function findToggle(wrapper, label) {
  return wrapper.findAll('button').find((b) => b.text().includes(label))
}

beforeEach(() => {
  apiRequest.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('NetworkSelector', () => {
  it('renders both labels and required markers when required is set', async () => {
    const wrapper = await mountSelector({ required: true })
    expect(wrapper.text()).toContain('Server Networks')
    expect(wrapper.text()).toContain('Networks Behind Peer')
    // Two required asterisks (one per section).
    expect(wrapper.findAll('span.text-error-500').length).toBe(2)
  })

  it('parses serverNetworks string into known-name chips after mount', async () => {
    const wrapper = await mountSelector({ serverNetworks: '10.0.0.0/24, 192.168.50.0/24' })
    expect(wrapper.text()).toContain('Office LAN')
    expect(wrapper.text()).toContain('Guest WiFi')
  })

  it('hides the peer section entirely when hidePeerSection is true', async () => {
    const wrapper = await mountSelector({ hidePeerSection: true })
    expect(wrapper.text()).toContain('Server Networks')
    expect(wrapper.text()).not.toContain('Networks Behind Peer')
  })

  it('opens the server picker and lists only not-yet-selected networks (availableServerNetworks)', async () => {
    const wrapper = await mountSelector({ serverNetworks: '10.0.0.0/24' })
    await findToggle(wrapper, 'Add Networks').trigger('click')
    // Already-selected Office LAN must not be a pickable option; the others appear.
    const picker = wrapper.find('.max-h-64')
    expect(picker.text()).toContain('192.168.50.0/24')
    expect(picker.text()).toContain('10.100.121.0/24')
    expect(picker.text()).not.toContain('10.0.0.0/24')
  })

  it('emits update:serverNetworks with the serialised CIDR string on add', async () => {
    const wrapper = await mountSelector({ serverNetworks: '' })
    await findToggle(wrapper, 'Add Networks').trigger('click')
    const option = wrapper.findAll('.max-h-64 button').find((b) => b.text().includes('Office LAN'))
    await option.trigger('click')
    const events = wrapper.emitted('update:serverNetworks')
    expect(events).toBeTruthy()
    expect(events[events.length - 1]).toEqual(['10.0.0.0/24'])
  })

  it('removes a server chip and emits the remaining CIDR string', async () => {
    const wrapper = await mountSelector({ serverNetworks: '10.0.0.0/24, 192.168.50.0/24' })
    const removeBtns = wrapper.findAll('span.inline-flex button')
    await removeBtns[0].trigger('click')
    const events = wrapper.emitted('update:serverNetworks')
    expect(events[events.length - 1]).toEqual(['192.168.50.0/24'])
  })

  it('emits update:peerNetworks independently from the peer picker', async () => {
    const wrapper = await mountSelector({ peerNetworks: '' })
    // The 2nd "Add Networks" toggle belongs to the peer section.
    const toggles = wrapper.findAll('button').filter((b) => b.text().includes('Add Networks'))
    await toggles[1].trigger('click')
    const pickers = wrapper.findAll('.max-h-64')
    const option = pickers[pickers.length - 1].findAll('button').find((b) => b.text().includes('Guest WiFi'))
    await option.trigger('click')
    const events = wrapper.emitted('update:peerNetworks')
    expect(events[events.length - 1]).toEqual(['192.168.50.0/24'])
    // Server side untouched.
    expect(wrapper.emitted('update:serverNetworks')).toBeFalsy()
  })

  it('reacts to an external serverNetworks change by re-rendering the chips', async () => {
    const wrapper = await mountSelector({ serverNetworks: '' })
    expect(wrapper.text()).toContain('No networks selected')
    await wrapper.setProps({ serverNetworks: '10.100.121.0/24' })
    expect(wrapper.text()).toContain('Lab')
  })

  it('keeps a network that is not in the catalogue when another one is added', async () => {
    const wrapper = await mountSelector({ serverNetworks: '10.99.0.0/16\n10.0.0.0/24' })
    expect(wrapper.text()).toContain('10.99.0.0/16')
    await findToggle(wrapper, 'Add Networks').trigger('click')
    await wrapper.findAll('.max-h-64 button').find((b) => b.text().includes('Lab')).trigger('click')
    const events = wrapper.emitted('update:serverNetworks')
    expect(events[events.length - 1]).toEqual(['10.99.0.0/16,10.0.0.0/24,10.100.121.0/24'])
  })

  it('keeps the selection when the catalogue cannot be loaded', async () => {
    apiRequest.mockRejectedValue(new Error('boom'))
    const wrapper = mount(NetworkSelector, { props: { serverNetworks: '10.0.0.0/24' } })
    await flushPromises()
    expect(wrapper.text()).toContain('10.0.0.0/24')
  })
})
