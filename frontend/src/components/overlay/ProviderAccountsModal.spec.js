// @vitest-environment jsdom
/**
 * ProviderAccountsModal — unit tests
 *
 * Read-only device lists of provider accounts. Logic under test:
 *   - load: GET accounts + providers on open
 *   - add: POST with trimmed label, clears the number afterwards, reloads
 *   - read now: POST .../{id}/sync
 *   - remove: needs a second click, then DELETE
 *   - errors are shown, not thrown
 *   - exit load pill per key against the limit
 *
 * `@/config/api.js` (apiRequest) is APP-LOCAL -> vi.mock'd per test.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))

import ProviderAccountsModal from './ProviderAccountsModal.vue'

if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}

const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({}) : [])
  },
})

const listResponse = () => ({
  providers: ['mullvad'],
  accounts: [{
    id: 4, provider: 'mullvad', label: '17X', account_hint: '3456', expiry: '2028-05-01T00:00:00Z',
    last_sync_at: '2026-12-08T10:00:00Z', last_error: '', max_devices: 5,
    devices: [{ name: 'fine alpaca', public_key: 'PUB1', key_prefix: 'PUB1...', ipv4_address: '10.64.1.2/32', active_exits: 15 }],
  }],
})

function mountModal() {
  return mount(ProviderAccountsModal, {
    props: { isOpen: true },
    global: {
      stubs: {
        Listbox: passthrough('Listbox'),
        ListboxButton: passthrough('ListboxButton'),
        ListboxOption: passthrough('ListboxOption'),
        ListboxOptions: passthrough('ListboxOptions'),
      },
    },
  })
}

beforeEach(() => {
  apiRequest.mockReset()
})

describe('ProviderAccountsModal', () => {
  it('loads accounts and providers', async () => {
    apiRequest.mockResolvedValueOnce(listResponse())
    const wrapper = mountModal()
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/providers/accounts')
    expect(wrapper.vm.accounts).toHaveLength(1)
    expect(wrapper.vm.providerOptions).toEqual([{ value: 'mullvad', label: 'Mullvad' }])
    // The dialog renders into document.body (headlessui portal).
    expect(document.body.textContent).toContain('fine alpaca')
    expect(document.body.textContent).toContain('...3456')
  })

  it('adds an account and clears the number', async () => {
    apiRequest.mockResolvedValueOnce({ providers: ['mullvad'], accounts: [] })
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.canAdd).toBe(false)
    Object.assign(wrapper.vm.form, { label: ' 17X ', account_number: '1234 5678 9012 3456' })
    expect(wrapper.vm.canAdd).toBe(true)
    apiRequest.mockResolvedValueOnce({ id: 4 })
    apiRequest.mockResolvedValueOnce(listResponse())
    await wrapper.vm.addAccount()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/providers/accounts', {
      method: 'POST', data: { provider: 'mullvad', label: '17X', account_number: '1234 5678 9012 3456' },
    })
    expect(wrapper.vm.form.account_number).toBe('')
    expect(wrapper.vm.accounts).toHaveLength(1)
  })

  it('shows add errors and keeps the form', async () => {
    apiRequest.mockResolvedValueOnce({ providers: ['mullvad'], accounts: [] })
    const wrapper = mountModal()
    await flushPromises()
    Object.assign(wrapper.vm.form, { label: '17X', account_number: '1' })
    apiRequest.mockRejectedValueOnce(new Error('invalid account number'))
    await wrapper.vm.addAccount()
    expect(wrapper.vm.error).toBe('invalid account number')
    expect(wrapper.vm.form.account_number).toBe('1')
  })

  it('reads an account now and removes it only after confirmation', async () => {
    apiRequest.mockResolvedValueOnce(listResponse())
    const wrapper = mountModal()
    await flushPromises()
    const acc = wrapper.vm.accounts[0]
    apiRequest.mockResolvedValueOnce({ scheduled: true })
    apiRequest.mockResolvedValueOnce(listResponse())
    await wrapper.vm.syncAccount(acc)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/providers/accounts/4/sync', { method: 'POST' })

    const calls = apiRequest.mock.calls.length
    await wrapper.vm.removeAccount(acc)
    expect(apiRequest.mock.calls.length).toBe(calls)
    expect(wrapper.vm.confirmRemoveId).toBe(4)
    apiRequest.mockResolvedValueOnce({ deleted: true })
    apiRequest.mockResolvedValueOnce({ providers: ['mullvad'], accounts: [] })
    await wrapper.vm.removeAccount(acc)
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/providers/accounts/4', { method: 'DELETE' })
    expect(wrapper.vm.accounts).toHaveLength(0)

    apiRequest.mockRejectedValueOnce(new Error('denied'))
    await wrapper.vm.syncAccount(acc)
    expect(wrapper.vm.error).toBe('denied')
    expect(wrapper.vm.busyId).toBe(null)
  })

  it('shows load errors and maps helpers', async () => {
    apiRequest.mockRejectedValueOnce(new Error('boom'))
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.error).toBe('boom')
    expect(wrapper.vm.exitLoadClass(16)).toBe('off')
    expect(wrapper.vm.exitLoadClass(15)).toBe('warn')
    expect(wrapper.vm.exitLoadClass(3)).toBe('on')
    expect(wrapper.vm.formatDate('')).toBe('')
    expect(wrapper.vm.formatTime('')).toBe('')
    expect(wrapper.vm.providerLabel('other')).toBe('other')
  })

  it('switches to the first offered provider', async () => {
    apiRequest.mockResolvedValueOnce({ providers: ['other'], accounts: [] })
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.form.provider).toBe('other')
  })
})
