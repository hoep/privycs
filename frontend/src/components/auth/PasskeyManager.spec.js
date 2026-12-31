// @vitest-environment jsdom
/**
 * PasskeyManager — unit tests
 *
 * Account passkey management card. All side effects go through the app-local
 * `passkeyApi` singleton + the `useToast` composable, both vi.mock'd and reset
 * per-test. Heroicons render as real svgs (NOT mocked — they are a SHARED lib).
 *
 * Logic under test:
 *   - loadPasskeys (onMounted): maps via formatPasskeyForDisplay, clears loading
 *   - isWebAuthnSupported / browserInfo come from the API
 *   - openAddPasskey / closeAddPasskey reset modal state
 *   - addPasskey name validation guards (empty / <2 / >50) skip the API
 *   - addPasskey happy path registers, closes, reloads
 *   - addPasskey maps a "cancelled by user" error to a friendly message
 *   - deletePasskey -> confirmDelete deletes then reloads
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const { api, addToast } = vi.hoisted(() => ({
  api: {
    isWebAuthnSupported: vi.fn(),
    getBrowserCompatibility: vi.fn(),
    listPasskeys: vi.fn(),
    formatPasskeyForDisplay: vi.fn(),
    registerPasskey: vi.fn(),
    deletePasskey: vi.fn(),
  },
  addToast: vi.fn(),
}))

vi.mock('../../services/passkeyApi.js', () => ({ passkeyApi: api }))
vi.mock('@/config/api', () => ({ apiRequest: vi.fn().mockResolvedValue({ profile: { password_change_allowed: true } }) }))
vi.mock('../../composables/useToast.js', () => ({ useToast: () => ({ addToast }) }))

import PasskeyManager from './PasskeyManager.vue'

function displayRow(pk) {
  return {
    id: pk.id,
    name: pk.name,
    createdAt: '2026-01-01',
    lastUsed: 'Never',
    deviceType: { icon: 'key', label: 'Security Key' },
  }
}

async function mountManager() {
  const wrapper = mount(PasskeyManager)
  await flushPromises()
  return wrapper
}

describe('PasskeyManager', () => {
  beforeEach(() => {
    api.isWebAuthnSupported.mockReturnValue(true)
    api.getBrowserCompatibility.mockReturnValue({ isSupported: true, browserInfo: 'Chrome 120', platform: 'Linux' })
    api.listPasskeys.mockResolvedValue({ success: true, passkeys: [{ id: 'pk1', name: 'YubiKey' }] })
    api.formatPasskeyForDisplay.mockImplementation(displayRow)
    api.registerPasskey.mockResolvedValue({ success: true })
    api.deletePasskey.mockResolvedValue({ success: true })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads and formats passkeys on mount, clearing loading', async () => {
    const wrapper = await mountManager()
    expect(api.listPasskeys).toHaveBeenCalledTimes(1)
    expect(api.formatPasskeyForDisplay).toHaveBeenCalledTimes(1)
    expect(wrapper.vm.passkeys).toHaveLength(1)
    expect(wrapper.vm.passkeys[0].name).toBe('YubiKey')
    expect(wrapper.vm.loading).toBe(false)
  })

  it('exposes WebAuthn support + browser info from the API', async () => {
    api.isWebAuthnSupported.mockReturnValue(false)
    const wrapper = await mountManager()
    expect(wrapper.vm.isWebAuthnSupported).toBe(false)
    expect(wrapper.vm.browserInfo.browserInfo).toBe('Chrome 120')
  })

  it('openAddPasskey opens a clean modal; closeAddPasskey resets it', async () => {
    const wrapper = await mountManager()
    wrapper.vm.newPasskeyName = 'leftover'
    wrapper.vm.registrationError = 'old'
    wrapper.vm.openAddPasskey()
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.showAddPasskey).toBe(true)
    expect(wrapper.vm.newPasskeyName).toBe('')
    expect(wrapper.vm.registrationError).toBe('')
    wrapper.vm.closeAddPasskey()
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.showAddPasskey).toBe(false)
  })

  it('addPasskey rejects a too-short name without calling the API', async () => {
    const wrapper = await mountManager()
    wrapper.vm.newPasskeyName = 'a'
    await wrapper.vm.addPasskey()
    expect(api.registerPasskey).not.toHaveBeenCalled()
    expect(wrapper.vm.registrationError).toContain('at least 2 characters')
  })

  it('addPasskey rejects a too-long name without calling the API', async () => {
    const wrapper = await mountManager()
    wrapper.vm.newPasskeyName = 'x'.repeat(51)
    await wrapper.vm.addPasskey()
    expect(api.registerPasskey).not.toHaveBeenCalled()
    expect(wrapper.vm.registrationError).toContain('less than 50 characters')
  })

  it('addPasskey happy path registers, closes the modal and reloads', async () => {
    const wrapper = await mountManager()
    api.listPasskeys.mockClear()
    wrapper.vm.openAddPasskey()
    wrapper.vm.newPasskeyName = 'My iPhone'
    await flushPromises()
    await wrapper.find('#passkey-password').setValue('my-password')
    await wrapper.vm.addPasskey()
    await flushPromises()
    expect(api.registerPasskey).toHaveBeenCalledWith('My iPhone', { current_password: 'my-password' })
    expect(wrapper.vm.showAddPasskey).toBe(false)
    expect(api.listPasskeys).toHaveBeenCalledTimes(1)
    expect(addToast).toHaveBeenCalledWith(expect.objectContaining({ type: 'success' }))
  })

  it('addPasskey maps a "cancelled by user" error to a friendly message', async () => {
    api.registerPasskey.mockRejectedValueOnce(new Error('Operation cancelled by user'))
    const wrapper = await mountManager()
    wrapper.vm.newPasskeyName = 'Key'
    await wrapper.vm.addPasskey()
    await flushPromises()
    expect(wrapper.vm.registrationError).toContain('was cancelled')
    expect(wrapper.vm.registering).toBe(false)
  })

  it('deletePasskey -> confirmDelete deletes the target then reloads', async () => {
    const wrapper = await mountManager()
    api.listPasskeys.mockClear()
    const target = wrapper.vm.passkeys[0]
    wrapper.vm.deletePasskey(target)
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.passkeyToDelete).toEqual(target)
    await wrapper.vm.confirmDelete()
    await flushPromises()
    expect(api.deletePasskey).toHaveBeenCalledWith('pk1')
    expect(wrapper.vm.passkeyToDelete).toBeNull()
    expect(api.listPasskeys).toHaveBeenCalledTimes(1)
  })
})
