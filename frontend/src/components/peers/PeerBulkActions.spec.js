// @vitest-environment jsdom
/**
 * PeerBulkActions — unit tests
 *
 * The bulk-operations toolbar for selected peers. We exercise the deterministic,
 * network-free branches:
 *   - root v-if hides the whole bar when nothing is selected
 *   - the selection-count label pluralises ("1 peer" vs "N peers")
 *   - confirmBulkDelete opens the delete-confirmation dialog (which echoes the
 *     same pluralised count and a destructive warning)
 *   - updateKeepAlive resets keepAliveValue to the 25s default and opens the
 *     keep-alive modal
 *   - clearSelection emits 'clear-selection'
 *
 * The actual delete/export/keep-alive *execution* goes through `axios` (a SHARED
 * lib we must NOT vi.mock), so those network paths are intentionally not driven
 * here. APP-LOCAL `buildApiUrl` and the `useToast` composable are vi.mock'd;
 * the massDelete Pinia store is real (fresh per test). Headlessui Menu/Dialog
 * and NumberInput are stubbed mount-scoped via global.stubs.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import { setActivePinia, createPinia } from 'pinia'

const showToast = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn(),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast }),
}))

import { apiRequest } from '@/config/api'
import PeerBulkActions from './PeerBulkActions.vue'

const slotScopeStub = (name) => ({
  name,
  render() {
    const slot = this.$slots.default
    return h('div', slot ? slot({ active: false, open: true }) : [])
  },
})

const stubs = {
  TransitionRoot: slotScopeStub('TransitionRoot'),
  TransitionChild: slotScopeStub('TransitionChild'),
  Dialog: slotScopeStub('Dialog'),
  DialogPanel: slotScopeStub('DialogPanel'),
  DialogTitle: slotScopeStub('DialogTitle'),
  Menu: slotScopeStub('Menu'),
  MenuButton: slotScopeStub('MenuButton'),
  MenuItems: slotScopeStub('MenuItems'),
  MenuItem: slotScopeStub('MenuItem'),
  NumberInput: {
    name: 'NumberInput',
    props: ['modelValue'],
    template: '<input type="number" :value="modelValue" />',
  },
}

function mountBar(props = {}) {
  return mount(PeerBulkActions, {
    props: { interfaceId: 5, selectedPeers: [], ...props },
    global: { stubs },
  })
}

function btnByText(wrapper, text) {
  return wrapper.findAll('button').find((b) => b.text().includes(text))
}

beforeEach(() => {
  setActivePinia(createPinia())
  showToast.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('PeerBulkActions', () => {
  it('renders nothing when no peers are selected', () => {
    const wrapper = mountBar({ selectedPeers: [] })
    expect(wrapper.text()).not.toContain('selected')
    expect(wrapper.find('button').exists()).toBe(false)
  })

  it('shows a singular count label for exactly one selected peer', () => {
    const wrapper = mountBar({ selectedPeers: [{ id: 1, peer_name: 'a' }] })
    expect(wrapper.text()).toContain('1 peer selected')
  })

  it('pluralises the count label for multiple selected peers', () => {
    const wrapper = mountBar({ selectedPeers: [{ id: 1 }, { id: 2 }, { id: 3 }] })
    expect(wrapper.text()).toContain('3 peers selected')
  })

  it('opens the delete confirmation with the destructive warning on confirmBulkDelete', async () => {
    const wrapper = mountBar({ selectedPeers: [{ id: 1 }, { id: 2 }] })
    await btnByText(wrapper, 'Delete').trigger('click')
    expect(wrapper.text()).toContain('Delete 2 peers')
    expect(wrapper.text()).toContain('This action cannot be undone')
  })

  it('opens the keep-alive modal and resets the interval to the 25s default', async () => {
    const wrapper = mountBar({ selectedPeers: [{ id: 1 }] })
    await btnByText(wrapper, 'Update Keep-Alive').trigger('click')
    expect(wrapper.text()).toContain('Update Persistent Keep-Alive')
    const numberInput = wrapper.find('input[type="number"]')
    expect(numberInput.element.value).toBe('25')
  })

  it('emits clear-selection when the clear button is clicked', async () => {
    const wrapper = mountBar({ selectedPeers: [{ id: 1 }] })
    await btnByText(wrapper, 'Clear').trigger('click')
    expect(wrapper.emitted('clear-selection')).toBeTruthy()
  })

  it('exposes both the Export and Keep-Alive actions in the more-actions menu', () => {
    const wrapper = mountBar({ selectedPeers: [{ id: 1 }] })
    expect(wrapper.text()).toContain('Export Configurations')
    expect(wrapper.text()).toContain('Update Keep-Alive')
  })

  it('sends the deletion as JSON data and names the peers that failed', async () => {
    apiRequest.mockResolvedValue({
      total_count: 2, success_count: 1, failure_count: 1, duration_ms: 5,
      results: [{ peer_id: 1, peer_name: 'a', success: true }, { peer_id: 2, peer_name: 'b', success: false, error: 'the site is offline' }],
    })
    const wrapper = mountBar({ selectedPeers: [{ id: 1 }, { id: 2 }] })
    await wrapper.vm.executeBulkDelete()
    expect(apiRequest.mock.calls[0][1]).toEqual({ method: 'POST', data: { type: 'remove', peers: [{ id: 1 }, { id: 2 }] } })
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('b: the site is offline')
  })

  it('reports a keep-alive update that failed for every peer as failed', async () => {
    apiRequest.mockResolvedValue({ total_count: 1, success_count: 0, failure_count: 1, duration_ms: 1, results: [{ peer_id: 1, success: false, error: 'refused' }] })
    const wrapper = mountBar({ selectedPeers: [{ id: 1, interface_id: 7 }] })
    await wrapper.vm.executeKeepAliveUpdate()
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('Success: 0 / 1')
    expect(wrapper.text()).toContain('refused')
  })
})
