// @vitest-environment jsdom
/**
 * OpenVPNPKI — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - onMounted calls getOpenVPNCAs() and clears `loading`
 *   - loadCAs handles both { cas: [...] } and bare-array responses
 *   - stats computed sums certificates_issued / certificates_revoked and counts total
 *   - sortBy cycles asc -> desc -> cleared on the same column, asc on a new column
 *   - sortedCAs sorts by the active column/order (string + numeric)
 *   - openCreateModal opens the modal and pulls agents; closeCreateModal resets the form
 *   - loadAvailableAgents derives a sorted unique agent set from interfaces
 *   - selectedKeySize get/set maps the option object <-> formData.key_size
 *
 * App-local modules ('@/services/openvpnApi', '@/composables/useToast') are
 * mocked (NOT shared libs). Heavy/headless children stubbed mount-scoped.
 * A real memory router is installed; no vi.mock of vue-router.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { apiRequest } from '@/config/api'
import { createRouter, createMemoryHistory } from 'vue-router'

vi.mock('@/services/openvpnApi', () => ({
  getOpenVPNCAs: vi.fn(),
  createOpenVPNCA: vi.fn(),
  getOpenVPNInterfaces: vi.fn(),
  getOpenVPNClients: vi.fn(),
}))

vi.mock('@/config/api', () => ({ apiRequest: vi.fn() }))

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast }),
}))

import {
  getOpenVPNCAs,
  createOpenVPNCA,
  getOpenVPNInterfaces,
  getOpenVPNClients,
} from '@/services/openvpnApi'
import OpenVPNPKI from './OpenVPNPKI.vue'

function makeCA(over = {}) {
  return {
    id: 1,
    name: 'ca-default',
    certificates_issued: 0,
    certificates_revoked: 0,
    created_at: '2026-01-01T00:00:00Z',
    ...over,
  }
}

const stubChildren = {
  NumberInput: { template: '<input class="num-stub" />' },
  AppTooltip: { template: '<span><slot /></span>' },
  AppListbox: { template: '<div class="listbox-stub" />' },
  Dialog: { template: '<div><slot /></div>' },
  DialogPanel: { template: '<div><slot /></div>' },
  DialogTitle: { template: '<div><slot /></div>' },
  TransitionChild: { template: '<div><slot /></div>' },
  TransitionRoot: { template: '<div><slot /></div>' },
}

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/', component: { template: '<div />' } },
    { path: '/vpn/openvpn/pki', component: OpenVPNPKI },
  ],
})

async function mountView(caResponse = { cas: [] }) {
  getOpenVPNCAs.mockResolvedValue(caResponse)
  getOpenVPNInterfaces.mockResolvedValue({ data: [] })
  getOpenVPNClients.mockResolvedValue({ clients: [] })
  router.push('/vpn/openvpn/pki')
  await router.isReady()
  const wrapper = mount(OpenVPNPKI, {
    global: { plugins: [router], stubs: stubChildren },
  })
  await flushPromises()
  return wrapper
}

describe('OpenVPNPKI', () => {
  beforeEach(() => {
    getOpenVPNCAs.mockReset()
    createOpenVPNCA.mockReset()
    getOpenVPNInterfaces.mockReset()
    getOpenVPNClients.mockReset()
    showToast.mockReset()
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('loads CAs on mount and clears loading', async () => {
    const wrapper = await mountView({ cas: [makeCA({ name: 'alpha' })] })
    expect(getOpenVPNCAs).toHaveBeenCalledTimes(1)
    expect(wrapper.vm.loading).toBe(false)
    expect(wrapper.vm.cas).toHaveLength(1)
  })

  it('loadCAs accepts a bare-array response shape', async () => {
    const wrapper = await mountView([makeCA({ name: 'a' }), makeCA({ id: 2, name: 'b' })])
    expect(wrapper.vm.cas).toHaveLength(2)
  })

  it('stats sums issued/revoked and counts total', async () => {
    const wrapper = await mountView({
      cas: [
        makeCA({ id: 1, certificates_issued: 3, certificates_revoked: 1 }),
        makeCA({ id: 2, certificates_issued: 2, certificates_revoked: 0 }),
      ],
    })
    expect(wrapper.vm.stats).toEqual({ total: 2, issued: 5, revoked: 1 })
  })

  it('sortBy cycles asc -> desc -> cleared on the same column', async () => {
    const wrapper = await mountView({ cas: [makeCA()] })
    wrapper.vm.sortBy('name')
    expect([wrapper.vm.sortColumn, wrapper.vm.sortOrder]).toEqual(['name', 'asc'])
    wrapper.vm.sortBy('name')
    expect(wrapper.vm.sortOrder).toBe('desc')
    wrapper.vm.sortBy('name')
    expect([wrapper.vm.sortColumn, wrapper.vm.sortOrder]).toEqual([null, null])
  })

  it('sortedCAs orders by the active column ascending', async () => {
    const wrapper = await mountView({
      cas: [makeCA({ name: 'Zulu' }), makeCA({ name: 'alpha' }), makeCA({ name: 'Mike' })],
    })
    wrapper.vm.sortBy('name')
    await flushPromises()
    expect(wrapper.vm.sortedCAs.map((c) => c.name)).toEqual(['alpha', 'Mike', 'Zulu'])
  })

  it('openCreateModal opens the modal and loads available agents', async () => {
    const wrapper = await mountView({ cas: [] })
    // The real shape of GET /api/v1/agents: the connected sites as a list.
    // The old version mocked getOpenVPNInterfaces with { data: [...] }, a
    // shape that endpoint never returns, so the empty list went unnoticed.
    apiRequest.mockResolvedValue([{ id: 'agent-b', status: 'connected' }, { id: 'agent-a', status: 'connected' }])
    wrapper.vm.openCreateModal()
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents')
    expect(wrapper.vm.showCreateModal).toBe(true)
    expect(wrapper.vm.availableAgents).toEqual(['agent-a', 'agent-b'])
  })

  it('closeCreateModal hides modal and resets the form', async () => {
    const wrapper = await mountView({ cas: [] })
    wrapper.vm.showCreateModal = true
    wrapper.vm.formData.name = 'mutated'
    wrapper.vm.closeCreateModal()
    expect(wrapper.vm.showCreateModal).toBe(false)
    expect(wrapper.vm.formData.name).toBe('')
    expect(wrapper.vm.formData.key_size).toBe(4096)
  })

  it('selectedKeySize get/set maps option object to formData.key_size', async () => {
    const wrapper = await mountView({ cas: [] })
    expect(wrapper.vm.selectedKeySize.value).toBe(4096)
    wrapper.vm.selectedKeySize = { value: 2048, label: '2048 bit' }
    expect(wrapper.vm.formData.key_size).toBe(2048)
    expect(wrapper.vm.selectedKeySize.value).toBe(2048)
  })
})
