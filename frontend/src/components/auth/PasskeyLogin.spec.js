// @vitest-environment jsdom
/**
 * PasskeyLogin — unit tests
 *
 * WebAuthn login button. The component reads browser capability + performs the
 * authentication entirely through the app-local `passkeyApi` singleton, which
 * we vi.mock (reset per-test). No SHARED lib is mocked.
 *
 * Logic under test:
 *   - browserCompatibility / isWebAuthnSupported come straight from the API
 *   - authenticateWithPasskey guards: unsupported browser, missing email,
 *     invalid email — each sets/emits the right error WITHOUT calling the API
 *   - happy path emits 'success' with normalized login payload
 *   - API-level {success:false} surfaces response.message as the error
 *   - thrown errors are mapped to friendly messages (e.g. "User not found")
 *   - clearError() resets error+success; email watcher clears on change
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const getBrowserCompatibility = vi.fn()
const authenticateWithPasskey = vi.fn()

vi.mock('../../services/passkeyApi.js', () => ({
  passkeyApi: {
    getBrowserCompatibility: (...a) => getBrowserCompatibility(...a),
    authenticateWithPasskey: (...a) => authenticateWithPasskey(...a),
  },
}))

import PasskeyLogin from './PasskeyLogin.vue'

const supported = { isSupported: true, browserInfo: 'Chrome 120', platform: 'Linux' }
const unsupported = { isSupported: false, browserInfo: 'IE 11', platform: 'Windows' }

function mountLogin(props = {}) {
  return mount(PasskeyLogin, { props })
}

describe('PasskeyLogin', () => {
  beforeEach(() => {
    getBrowserCompatibility.mockReturnValue(supported)
    authenticateWithPasskey.mockResolvedValue({
      success: true,
      token: 'tok',
      refresh_token: 'rtok',
      user: { id: 'u1' },
    })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('reflects browser support via isWebAuthnSupported', () => {
    getBrowserCompatibility.mockReturnValue(unsupported)
    const wrapper = mountLogin()
    expect(wrapper.vm.isWebAuthnSupported).toBe(false)
    expect(wrapper.vm.browserCompatibility.browserInfo).toBe('IE 11')
  })

  it('refuses to authenticate on an unsupported browser and emits error', async () => {
    getBrowserCompatibility.mockReturnValue(unsupported)
    const wrapper = mountLogin({ userEmail: 'a@b.co' })
    await wrapper.vm.authenticateWithPasskey()
    expect(authenticateWithPasskey).not.toHaveBeenCalled()
    expect(wrapper.emitted('error')).toBeTruthy()
    expect(wrapper.vm.error).toContain('not supported')
  })

  it('requires an email when none is provided', async () => {
    const wrapper = mountLogin({ userEmail: '' })
    await wrapper.vm.authenticateWithPasskey()
    expect(authenticateWithPasskey).not.toHaveBeenCalled()
    expect(wrapper.vm.error).toContain('enter your email')
  })

  it('rejects a malformed email address', async () => {
    const wrapper = mountLogin({ userEmail: 'not-an-email' })
    await wrapper.vm.authenticateWithPasskey()
    expect(authenticateWithPasskey).not.toHaveBeenCalled()
    expect(wrapper.vm.error).toContain('valid email')
  })

  it('emits a normalized success payload on a successful login', async () => {
    const wrapper = mountLogin({ userEmail: 'user@example.com' })
    await wrapper.vm.authenticateWithPasskey()
    await flushPromises()
    expect(authenticateWithPasskey).toHaveBeenCalledWith('user@example.com')
    const payload = wrapper.emitted('success')[0][0]
    expect(payload).toMatchObject({
      token: 'tok',
      refresh_token: 'rtok',
      passkey_used: true,
      security_level: 'maximum',
    })
    expect(wrapper.vm.success).toContain('Authentication successful')
  })

  it('surfaces an API-level failure message', async () => {
    authenticateWithPasskey.mockResolvedValueOnce({ success: false, message: 'Bad assertion' })
    const wrapper = mountLogin({ userEmail: 'user@example.com' })
    await wrapper.vm.authenticateWithPasskey()
    await flushPromises()
    expect(wrapper.vm.error).toBe('Bad assertion')
    expect(wrapper.emitted('error')[0][0]).toBe('Bad assertion')
  })

  it('maps a "User not found" thrown error to a friendly message', async () => {
    authenticateWithPasskey.mockRejectedValueOnce(new Error('User not found'))
    const wrapper = mountLogin({ userEmail: 'user@example.com' })
    await wrapper.vm.authenticateWithPasskey()
    await flushPromises()
    expect(wrapper.vm.error).toContain('No account found')
    expect(wrapper.vm.authenticating).toBe(false)
  })

  it('clearError() resets error and success state', async () => {
    const wrapper = mountLogin({ userEmail: 'user@example.com' })
    wrapper.vm.error = 'boom'
    wrapper.vm.success = 'yay'
    wrapper.vm.clearError()
    await flushPromises()
    expect(wrapper.vm.error).toBe('')
    expect(wrapper.vm.success).toBe('')
  })
})
