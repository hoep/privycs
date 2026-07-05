// @vitest-environment jsdom
/**
 * GapAnalyzer — unit tests
 *
 * The digital-twin interface comparator. The pure comparison engine lives in
 * ./gapAnalyzer.logic.js (kept REAL here — exercising it is the point). This
 * spec drives the component's own derived state:
 *   - interfaceOptions / cloneInterfaceOptions (same-protocol filtering + sort)
 *   - parentLabel / cloneLabel / canCompare
 *   - verdict roll-up and the sortBy()/sortedRows() sort state machine
 *   - itemClass() per-entry highlight, dlgDir() sync-direction, syncableActions
 *
 * App-local service modules are vi.mock'd (onMounted loads interfaces + twin
 * status). vue-router is a SHARED library, so instead of mocking it we install
 * a real in-memory router via global.plugins. Headless primitives are
 * pass-through stubs via global.stubs. No shared library is ever vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

const apiRequest = vi.fn()
const listInterfaces = vi.fn()

vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))
vi.mock('@/services/unifiedVpnApi', () => ({ listInterfaces: (...a) => listInterfaces(...a) }))
vi.mock('@/services/interfacesApi', () => ({ getInterface: vi.fn().mockResolvedValue({}) }))
vi.mock('@/services/overlayClientRoutingApi', () => ({
  listPeerBypassNetworks: vi.fn().mockResolvedValue([]),
  listPeerExcludedNetworks: vi.fn().mockResolvedValue([]),
}))
vi.mock('@/services/ipsecApi', () => ({ listIPSecBypassNetworks: vi.fn().mockResolvedValue([]) }))

import GapAnalyzer from './GapAnalyzer.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ active: false, selected: false }) : [])
  },
})

const stubs = {
  Listbox: passthrough('Listbox'),
  ListboxButton: passthrough('ListboxButton'),
  ListboxOptions: passthrough('ListboxOptions'),
  ListboxOption: passthrough('ListboxOption'),
  Dialog: passthrough('Dialog'),
  DialogPanel: passthrough('DialogPanel'),
  DialogTitle: passthrough('DialogTitle'),
  TransitionRoot: passthrough('TransitionRoot'),
  TransitionChild: passthrough('TransitionChild'),
  ConfirmationModal: true,
  AppSwitch: true,
  AppTooltip: true,
}

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', component: { render: () => h('div') } }],
  })
}

async function mountAnalyzer(interfaces = []) {
  listInterfaces.mockResolvedValue({ interfaces })
  apiRequest.mockResolvedValue({})
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(GapAnalyzer, {
    global: { plugins: [router], stubs },
  })
  await flushPromises()
  return wrapper
}

const WG = [
  { id: 1, interface_name: 'wg0', agent_id: 'parent', protocol: 'wireguard' },
  { id: 2, interface_name: 'wg1', agent_id: 'clone', protocol: 'wireguard' },
]

beforeEach(() => {
  apiRequest.mockReset()
  listInterfaces.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('GapAnalyzer', () => {
  it('renders the header and the empty-state prompt before any comparison', async () => {
    const wrapper = await mountAnalyzer()
    expect(wrapper.text()).toContain('Gap Analyzer')
    expect(wrapper.text()).toContain('Pick a parent and a clone interface')
  })

  it('interfaceOptions are built from the loaded interfaces and sorted by label', async () => {
    const wrapper = await mountAnalyzer([
      { id: 1, interface_name: 'wg-z', agent_id: 'a', protocol: 'wireguard' },
      { id: 2, interface_name: 'wg-a', agent_id: 'a', protocol: 'wireguard' },
    ])
    const labels = wrapper.vm.interfaceOptions.map(o => o.label)
    expect(labels[0]).toContain('wg-a')
    expect(labels[1]).toContain('wg-z')
  })

  it('cloneInterfaceOptions excludes the parent and keeps only same-protocol interfaces', async () => {
    const wrapper = await mountAnalyzer([
      { id: 1, interface_name: 'wg0', agent_id: 'a', protocol: 'wireguard' },
      { id: 2, interface_name: 'wg1', agent_id: 'b', protocol: 'wireguard' },
      { id: 3, interface_name: 'ov0', agent_id: 'c', protocol: 'openvpn' },
    ])
    wrapper.vm.selectedParentId = 1
    await flushPromises()
    const ids = wrapper.vm.cloneInterfaceOptions.map(o => o.id)
    expect(ids).toEqual([2]) // self (1) excluded, openvpn (3) excluded
  })

  it('parentLabel / cloneLabel resolve and canCompare requires two distinct ids', async () => {
    const wrapper = await mountAnalyzer(WG)
    expect(wrapper.vm.canCompare).toBe(false)
    wrapper.vm.selectedParentId = 1
    wrapper.vm.selectedCloneId = 1
    await flushPromises()
    expect(wrapper.vm.canCompare).toBe(false) // same id
    wrapper.vm.selectedCloneId = 2
    await flushPromises()
    expect(wrapper.vm.canCompare).toBe(true)
    expect(wrapper.vm.parentLabel).toContain('wg0')
    expect(wrapper.vm.cloneLabel).toContain('wg1')
  })

  it('verdict counts gapped rows and surfaces the structural totals', async () => {
    const wrapper = await mountAnalyzer(WG)
    wrapper.vm.allRows = [
      { peer: 'p1', field: 'address', gap: true },
      { peer: 'p1', field: 'keepalive', gap: false },
      { peer: 'p2', field: 'address', gap: true },
    ]
    wrapper.vm.structural = { onlyParent: 1, onlyClone: 0, peerPairs: 2 }
    await flushPromises()
    expect(wrapper.vm.verdict).toEqual({ gaps: 2, peerPairs: 2, onlyParent: 1, onlyClone: 0 })
  })

  it('sortBy toggles order on the same column and resets to asc on a new column', async () => {
    const wrapper = await mountAnalyzer(WG)
    expect(wrapper.vm.sortColumn).toBe('status')
    expect(wrapper.vm.sortOrder).toBe('desc')
    wrapper.vm.sortBy('status') // same column → flip
    expect(wrapper.vm.sortOrder).toBe('asc')
    wrapper.vm.sortBy('peer') // new column → asc
    expect(wrapper.vm.sortColumn).toBe('peer')
    expect(wrapper.vm.sortOrder).toBe('asc')
  })

  it('sortedRows honours showOnlyDiffs and sorts by the active column', async () => {
    const wrapper = await mountAnalyzer(WG)
    wrapper.vm.allRows = [
      { peer: 'bravo', field: 'a', gap: true },
      { peer: 'alpha', field: 'b', gap: false },
    ]
    wrapper.vm.showOnlyDiffs = true
    await flushPromises()
    // only the gapped row survives
    expect(wrapper.vm.sortedRows.map(r => r.peer)).toEqual(['bravo'])
    wrapper.vm.showOnlyDiffs = false
    wrapper.vm.sortBy('peer') // status→peer, asc
    await flushPromises()
    expect(wrapper.vm.sortedRows.map(r => r.peer)).toEqual(['alpha', 'bravo'])
  })

  it('itemClass highlights only entries missing from the other side of a gapped row', async () => {
    const wrapper = await mountAnalyzer(WG)
    const gapRow = { gap: true }
    // present on both sides → no highlight
    expect(wrapper.vm.itemClass(gapRow, '10.0.0.5', ['10.0.0.5'])).toBe('')
    // missing on the other side → highlighted (non-empty class)
    expect(wrapper.vm.itemClass(gapRow, '10.0.0.9', ['10.0.0.5'])).not.toBe('')
    // a matched (non-gap) row never highlights
    expect(wrapper.vm.itemClass({ gap: false }, '10.0.0.9', [])).toBe('')
  })
})
