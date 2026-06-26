// @vitest-environment jsdom
/**
 * BypassNetworkSelector — unit tests
 *
 * v-model (CIDR string) editor backed by a networks API. Logic under test (all
 * in the script):
 *   - parseNetworksInput: splits/trims a comma list; matches known networks by
 *     CIDR, else builds a 'Custom' ad-hoc entry; empty input -> []
 *   - networksToString: joins the selected CIDRs back to a ', '-separated string
 *   - availableNetworks computed: all loaded networks minus the selected CIDRs
 *   - onMounted loadNetworks() populates allNetworks (and re-parses modelValue)
 *   - addNetwork / removeNetwork mutate the selection and emit update:modelValue
 *   - the modelValue watcher re-parses on external change
 *
 * `@/config/api.js` is the APP-LOCAL networks transport → vi.mock'd (only the
 * apiRequest export the component uses) and reset per-test. Heroicons are
 * pass-through stubs via mount-scoped global.stubs so nothing can leak.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import BypassNetworkSelector from './BypassNetworkSelector.vue'

const apiRequest = vi.fn()

vi.mock('@/config/api.js', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))

const KNOWN = [
  { id: 1, network_name: 'LAN', network_cidr: '10.0.0.0/24' },
  { id: 2, network_name: 'DMZ', network_cidr: '10.0.1.0/24' },
]

const iconStub = (name) => ({ name, render: () => h('span', { class: name }) })

function mountSel(props = {}) {
  return mount(BypassNetworkSelector, {
    props,
    global: {
      stubs: {
        NoSymbolIcon: iconStub('NoSymbolIcon'),
        PlusIcon: iconStub('PlusIcon'),
        PlusCircleIcon: iconStub('PlusCircleIcon'),
        XMarkIcon: iconStub('XMarkIcon'),
      },
    },
  })
}

beforeEach(() => {
  apiRequest.mockReset()
  apiRequest.mockResolvedValue({ networks: KNOWN })
})

afterEach(() => {
  vi.clearAllMocks()
})

describe('BypassNetworkSelector', () => {
  it('loads networks on mount and parses the initial modelValue (known match)', async () => {
    const wrapper = mountSel({ modelValue: '10.0.0.0/24' })
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/networks', { method: 'GET' })
    expect(wrapper.vm.selectedNetworks).toHaveLength(1)
    expect(wrapper.vm.selectedNetworks[0].network_name).toBe('LAN')
  })

  it('parseNetworksInput builds a Custom ad-hoc entry for unknown CIDRs', async () => {
    const wrapper = mountSel({ modelValue: '' })
    await flushPromises()
    const parsed = wrapper.vm.parseNetworksInput('192.168.5.0/24')
    expect(parsed).toEqual([{ id: 'custom-192.168.5.0/24', network_name: 'Custom', network_cidr: '192.168.5.0/24' }])
  })

  it('parseNetworksInput trims, drops empties and returns [] for blank input', async () => {
    const wrapper = mountSel({ modelValue: '' })
    await flushPromises()
    expect(wrapper.vm.parseNetworksInput('')).toEqual([])
    const parsed = wrapper.vm.parseNetworksInput(' 10.0.0.0/24 , , 10.0.1.0/24 ')
    expect(parsed.map(n => n.network_cidr)).toEqual(['10.0.0.0/24', '10.0.1.0/24'])
  })

  it('networksToString joins selected CIDRs and returns "" for empty', async () => {
    const wrapper = mountSel({ modelValue: '' })
    await flushPromises()
    expect(wrapper.vm.networksToString([])).toBe('')
    expect(wrapper.vm.networksToString(KNOWN)).toBe('10.0.0.0/24, 10.0.1.0/24')
  })

  it('availableNetworks excludes already-selected CIDRs', async () => {
    const wrapper = mountSel({ modelValue: '10.0.0.0/24' })
    await flushPromises()
    expect(wrapper.vm.availableNetworks.map(n => n.network_cidr)).toEqual(['10.0.1.0/24'])
  })

  it('addNetwork pushes the network and emits the joined CIDR string', async () => {
    const wrapper = mountSel({ modelValue: '' })
    await flushPromises()
    wrapper.vm.addNetwork(KNOWN[0])
    expect(wrapper.emitted('update:modelValue').pop()).toEqual(['10.0.0.0/24'])
    wrapper.vm.addNetwork(KNOWN[1])
    expect(wrapper.emitted('update:modelValue').pop()).toEqual(['10.0.0.0/24, 10.0.1.0/24'])
  })

  it('removeNetwork filters by CIDR and emits the remaining string', async () => {
    const wrapper = mountSel({ modelValue: '10.0.0.0/24, 10.0.1.0/24' })
    await flushPromises()
    expect(wrapper.vm.selectedNetworks).toHaveLength(2)
    wrapper.vm.removeNetwork(KNOWN[0])
    expect(wrapper.emitted('update:modelValue').pop()).toEqual(['10.0.1.0/24'])
    expect(wrapper.vm.selectedNetworks).toHaveLength(1)
  })

  it('re-parses when the modelValue prop changes externally', async () => {
    const wrapper = mountSel({ modelValue: '' })
    await flushPromises()
    expect(wrapper.vm.selectedNetworks).toHaveLength(0)
    await wrapper.setProps({ modelValue: '10.0.1.0/24' })
    expect(wrapper.vm.selectedNetworks).toHaveLength(1)
    expect(wrapper.vm.selectedNetworks[0].network_name).toBe('DMZ')
  })

  it('swallows a load error and leaves allNetworks empty', async () => {
    apiRequest.mockReset()
    apiRequest.mockRejectedValue(new Error('boom'))
    const wrapper = mountSel({ modelValue: '' })
    await flushPromises()
    expect(wrapper.vm.allNetworks).toEqual([])
    expect(wrapper.vm.loading).toBe(false)
  })
})
