// @vitest-environment jsdom
/**
 * NetworkAccessMatrix — unit tests
 *
 * Network access-grant matrix. Logic under test (script-side):
 *   - stats computed: total/active/expiring/networks counts
 *   - sortedUsers/sortedNetworks/... locale-aware sorts
 *   - selectedGrant*Label computeds resolve form selections to labels
 *   - filteredGrants: user/network/access_type/search filter + subject sort
 *   - sortBy(): toggles asc/desc and switches columns
 *   - formatAccessType label map; openGrantModal/closeGrantModal reset form
 *   - saveGrant builds the access-control payload; revokeAccess confirm flow
 *
 * `@/config/api`, `@/composables/useDialog`, `@/composables/useToast` are
 * APP-LOCAL → vi.mock'd, reset per-test. @headlessui Menu/* children are
 * pass-through stubs via global.stubs (no SHARED lib vi.mock'd).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
const buildApiUrl = vi.fn((p) => p)
const showConfirm = vi.fn()
const showToast = vi.fn()

vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a),
  buildApiUrl: (...a) => buildApiUrl(...a),
}))
vi.mock('@/composables/useDialog', () => ({
  useDialog: () => ({ showConfirm: (...a) => showConfirm(...a) }),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast: (...a) => showToast(...a) }),
}))

import NetworkAccessMatrix from './NetworkAccessMatrix.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ active: false }) : [])
  },
})

function mountMatrix() {
  return mount(NetworkAccessMatrix, {
    global: {
      stubs: {
        Menu: passthrough('Menu'),
        MenuButton: passthrough('MenuButton'),
        MenuItems: passthrough('MenuItems'),
        MenuItem: passthrough('MenuItem'),
      },
    },
  })
}

beforeEach(() => {
  // onMounted → fetchData (5 parallel apiRequest calls). Resolve benignly.
  apiRequest.mockReset().mockResolvedValue({ data: [] })
  buildApiUrl.mockClear()
  showConfirm.mockReset()
  showToast.mockReset()
})

afterEach(() => {
  vi.clearAllMocks()
})

describe('NetworkAccessMatrix', () => {
  it('mounts and runs fetchData on mount without unhandled errors', async () => {
    const wrapper = mountMatrix()
    await flushPromises()
    expect(wrapper.exists()).toBe(true)
    expect(apiRequest).toHaveBeenCalled()
  })

  it('stats counts total / active / networks from grants', async () => {
    const wrapper = mountMatrix()
    await flushPromises()
    wrapper.vm.grants = [
      { network_id: 'n1', is_active: true },
      { network_id: 'n2', is_active: false },
      { network_id: 'n1', is_active: true },
    ]
    await flushPromises()
    expect(wrapper.vm.stats.total).toBe(3)
    expect(wrapper.vm.stats.active).toBe(2)
    expect(wrapper.vm.stats.networks).toBe(2)
  })

  it('selectedGrantAccessTypeLabel resolves the access-type option label', async () => {
    const wrapper = mountMatrix()
    await flushPromises()
    wrapper.vm.grantForm.access_type = 'ssh_only'
    await flushPromises()
    expect(wrapper.vm.selectedGrantAccessTypeLabel).toBe('SSH Only')
  })

  it('filteredGrants filters by access_type and sorts by subject', async () => {
    const wrapper = mountMatrix()
    await flushPromises()
    wrapper.vm.grants = [
      { user_email: 'zoe@x.io', grant_source: 'user', access_type: 'full' },
      { user_email: 'amy@x.io', grant_source: 'user', access_type: 'full' },
      { user_email: 'bob@x.io', grant_source: 'user', access_type: 'deny' },
    ]
    wrapper.vm.sortColumn = 'subject'
    wrapper.vm.sortOrder = 'asc'
    wrapper.vm.filters.access_type = 'full'
    await flushPromises()
    const emails = wrapper.vm.filteredGrants.map(g => g.user_email)
    expect(emails).toEqual(['amy@x.io', 'zoe@x.io'])
  })

  it('sortBy toggles order and switches columns', async () => {
    const wrapper = mountMatrix()
    await flushPromises()
    wrapper.vm.sortBy('subject') // same as default column
    expect(wrapper.vm.sortOrder).toBe('desc')
    wrapper.vm.sortBy('priority')
    expect(wrapper.vm.sortColumn).toBe('priority')
    expect(wrapper.vm.sortOrder).toBe('asc')
  })

  it('formatAccessType maps known types and passes through unknown', async () => {
    const wrapper = mountMatrix()
    await flushPromises()
    expect(wrapper.vm.formatAccessType('web_only')).toBe('Web Only')
    expect(wrapper.vm.formatAccessType('mystery')).toBe('mystery')
  })

  it('openGrantModal opens with defaults; closeGrantModal resets and closes', async () => {
    const wrapper = mountMatrix()
    await flushPromises()
    wrapper.vm.openGrantModal()
    expect(wrapper.vm.showGrantModal).toBe(true)
    expect(wrapper.vm.grantForm.grant_type).toBe('user')
    // Opening used to drop network_target_type: the dialog showed "Select
    // target type" with the network-group field and saved no network.
    expect(wrapper.vm.grantForm.network_target_type).toBe('network')
    expect(wrapper.vm.selectedNetworkTargetTypeLabel).toBe('Individual Network')
    expect(wrapper.vm.grantForm.network_id).toBe('')
    wrapper.vm.closeGrantModal()
    expect(wrapper.vm.showGrantModal).toBe(false)
    expect(wrapper.vm.grantForm.network_target_type).toBe('network')
    expect(wrapper.vm.grantForm.network_id).toBe('')
  })

  it('a grant made right after opening carries the chosen network', async () => {
    const wrapper = mountMatrix()
    await flushPromises()
    wrapper.vm.openGrantModal()
    wrapper.vm.grantForm.user_id = 'user-9'
    wrapper.vm.grantForm.network_id = 'net-7'
    await wrapper.vm.saveGrant()
    const post = apiRequest.mock.calls.find(([, opts]) => opts?.method === 'POST')
    const body = JSON.parse(post[1].body)
    expect(body.network_id).toBe('net-7')
    expect(body).not.toHaveProperty('network_group_id')
  })

  it('saveGrant POSTs an access-control payload then reloads', async () => {
    const wrapper = mountMatrix()
    await flushPromises()
    wrapper.vm.grantForm.grant_type = 'user'
    wrapper.vm.grantForm.user_id = 'user-9'
    wrapper.vm.grantForm.network_target_type = 'network'
    wrapper.vm.grantForm.network_id = 'all'
    wrapper.vm.grantForm.access_type = 'full'
    apiRequest.mockClear()
    await wrapper.vm.saveGrant()
    await flushPromises()
    const post = apiRequest.mock.calls.find(c => c[1] && c[1].method === 'POST')
    expect(post).toBeTruthy()
    const body = JSON.parse(post[1].body)
    expect(body.user_id).toBe('user-9')
    expect(body.applies_to_all_networks).toBe(true)
    expect(body.access_type).toBe('full')
  })

  it('revokeAccess aborts when the confirm dialog is cancelled', async () => {
    const wrapper = mountMatrix()
    await flushPromises()
    showConfirm.mockResolvedValue(false)
    apiRequest.mockClear()
    await wrapper.vm.revokeAccess({ id: 5, network_name: 'n', user_email: 'u' })
    await flushPromises()
    const del = apiRequest.mock.calls.find(c => c[1] && c[1].method === 'DELETE')
    expect(del).toBeUndefined()
  })
})
