// @vitest-environment jsdom
/**
 * ApiKeysTab — unit tests
 *
 * Exercises the real pure logic of the tab: the stat computeds
 * (activeCount / totalRequests / uniqueUsers), the expiry + selected-user
 * label computeds, the formatRelative() humanizer across its branch ladder,
 * and the onMounted fetch wiring (fetchKeys + fetchUsers) which hydrates the
 * key/user lists from the API.
 *
 * `@/config/api` (apiRequest) is the only APP-LOCAL mock; per-call returns are
 * set inside each test and reset in afterEach. Heavy/shared children
 * (@headlessui/vue, @heroicons/*, app child components) are stubbed via
 * mount-scoped global.stubs — never vi.mock'd.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args),
}))

import ApiKeysTab from './ApiKeysTab.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const stub = (name) => ({ name, template: '<div><slot /></div>' })

function mountTab() {
  return mount(ApiKeysTab, {
    global: {
      stubs: {
        ConfirmationModal: stub('ConfirmationModal'),
        AppCheckboxGroup: stub('AppCheckboxGroup'),
        TransitionRoot: stub('TransitionRoot'),
        TransitionChild: stub('TransitionChild'),
        Dialog: stub('Dialog'),
        DialogPanel: stub('DialogPanel'),
        DialogTitle: stub('DialogTitle'),
        Listbox: stub('Listbox'),
        ListboxButton: stub('ListboxButton'),
        ListboxOptions: stub('ListboxOptions'),
        ListboxOption: stub('ListboxOption'),
        KeyIcon: stub('KeyIcon'),
        PlusIcon: stub('PlusIcon'),
        TrashIcon: stub('TrashIcon'),
        UsersIcon: stub('UsersIcon'),
        UserIcon: stub('UserIcon'),
        CheckCircleIcon: stub('CheckCircleIcon'),
        CheckIcon: stub('CheckIcon'),
        ChevronUpDownIcon: stub('ChevronUpDownIcon'),
        CommandLineIcon: stub('CommandLineIcon'),
        XMarkIcon: stub('XMarkIcon'),
      },
    },
  })
}

const FUTURE = new Date(Date.now() + 1000 * 60 * 60 * 24 * 365).toISOString()
const PAST = new Date(Date.now() - 1000 * 60 * 60 * 24 * 365).toISOString()

describe('ApiKeysTab', () => {
  beforeEach(() => {
    apiRequest.mockResolvedValue({ keys: [], users: [] })
  })

  afterEach(() => {
    vi.restoreAllMocks()
    apiRequest.mockReset()
  })

  it('fetches keys and users on mount', async () => {
    mountTab()
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/auth/api-keys')
    // Paged like every user list (the server caps a page at 100)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/users?page=1&page_size=100')
  })

  it('counts only non-revoked, non-expired keys as active', async () => {
    apiRequest.mockImplementation((url) => {
      if (url === '/api/v1/auth/api-keys') {
        return Promise.resolve({
          keys: [
            { id: '1', user_id: 'u1', request_count: 5 },                 // active (no expiry)
            { id: '2', user_id: 'u2', expires_at: FUTURE, request_count: 3 }, // active (future)
            { id: '3', user_id: 'u3', expires_at: PAST, request_count: 10 },  // expired
            { id: '4', user_id: 'u4', revoked_at: PAST, request_count: 7 },   // revoked
          ],
        })
      }
      return Promise.resolve({ users: [] })
    })
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.vm.activeCount).toBe(2)
  })

  it('sums request_count across all keys (missing counts treated as 0)', async () => {
    apiRequest.mockImplementation((url) =>
      url === '/api/v1/auth/api-keys'
        ? Promise.resolve({
            keys: [
              { id: '1', user_id: 'u1', request_count: 5 },
              { id: '2', user_id: 'u2', request_count: 3 },
              { id: '3', user_id: 'u3' }, // no request_count
            ],
          })
        : Promise.resolve({ users: [] })
    )
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.vm.totalRequests).toBe(8)
  })

  it('counts unique user_ids among non-revoked keys', async () => {
    apiRequest.mockImplementation((url) =>
      url === '/api/v1/auth/api-keys'
        ? Promise.resolve({
            keys: [
              { id: '1', user_id: 'u1' },
              { id: '2', user_id: 'u1' }, // duplicate user
              { id: '3', user_id: 'u2' },
              { id: '4', user_id: 'u3', revoked_at: PAST }, // revoked, excluded
            ],
          })
        : Promise.resolve({ users: [] })
    )
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.vm.uniqueUsers).toBe(2)
  })

  it('filters inactive users and sorts the rest by email', async () => {
    apiRequest.mockImplementation((url) =>
      url.startsWith('/api/v1/users?')
        ? Promise.resolve({
            users: [
              { id: 'b', email: 'zoe@x.io', is_active: true },
              { id: 'c', email: 'inactive@x.io', is_active: false },
              { id: 'a', email: 'amy@x.io', is_active: true },
            ],
          })
        : Promise.resolve({ keys: [] })
    )
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.vm.allUsers.map((u) => u.email)).toEqual(['amy@x.io', 'zoe@x.io'])
  })

  it('maps expiryDays to the matching label, falling back to "Never expires"', async () => {
    const wrapper = mountTab()
    await flushPromises()
    wrapper.vm.form.expiryDays = 90
    expect(wrapper.vm.expiryLabel).toBe('90 days')
    wrapper.vm.form.expiryDays = 9999 // no matching option
    expect(wrapper.vm.expiryLabel).toBe('Never expires')
  })

  it('resolves selectedUserLabel from userId, with placeholder + raw-id fallbacks', async () => {
    apiRequest.mockImplementation((url) =>
      url.startsWith('/api/v1/users?')
        ? Promise.resolve({ users: [{ id: 'a', email: 'amy@x.io', is_active: true }] })
        : Promise.resolve({ keys: [] })
    )
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.vm.selectedUserLabel).toBe('Select a user...')
    wrapper.vm.form.userId = 'a'
    expect(wrapper.vm.selectedUserLabel).toBe('amy@x.io')
    wrapper.vm.form.userId = 'missing'
    expect(wrapper.vm.selectedUserLabel).toBe('missing')
  })

  it('humanizes dates across past/future branches via formatRelative', async () => {
    const wrapper = mountTab()
    await flushPromises()
    const fmt = wrapper.vm.formatRelative
    expect(fmt('')).toBe('')
    expect(fmt(new Date(Date.now() - 30 * 1000).toISOString())).toBe('just now')
    expect(fmt(new Date(Date.now() - 5 * 60 * 1000).toISOString())).toBe('5m ago')
    expect(fmt(new Date(Date.now() - 3 * 60 * 60 * 1000).toISOString())).toBe('3h ago')
    expect(fmt(new Date(Date.now() - 4 * 24 * 60 * 60 * 1000).toISOString())).toBe('4d ago')
    // Future date within a month -> "in Nd"
    expect(fmt(new Date(Date.now() + 5 * 24 * 60 * 60 * 1000).toISOString())).toMatch(/^in \d+d$/)
  })
})
