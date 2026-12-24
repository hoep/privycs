// @vitest-environment jsdom
/**
 * PortalSecurity — unit tests
 *
 * Logic under test (read from source):
 *   - strength computed scores password length / charclass mix (0..4)
 *   - strengthLabel maps that score to a human label
 *   - externalIdentityNote varies for LDAP vs OAuth identities
 *   - shortAgent() parses a user-agent into "Browser on OS"
 *   - changePassword() validates mismatch + min length before PUTting
 *   - loadProfile() maps capability flags from /api/v1/self/profile
 *   - revokeSession() DELETEs and prunes the session list
 *
 * @/config/api and @/services/passkeyApi are APP-LOCAL and mocked (allowed).
 * Shared libs (pinia, @headlessui/vue, vue) are NOT mocked: a REAL Pinia is
 * installed and the real auth store is driven through its public surface.
 * PortalShell / AppSwitch are stubbed mount-scoped.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { useAuthStore } from '@/stores/auth'
import PortalSecurity from './PortalSecurity.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

vi.mock('@/services/passkeyApi', () => ({
  default: { registerPasskey: vi.fn(), listPasskeys: vi.fn().mockResolvedValue({ passkeys: [] }) }
}))

// PortalShell statically imports '/privycs.png', which Vite cannot resolve
// under the coverage run's `--root src/`. Mock this APP-LOCAL component so the
// asset import never enters the transform graph (we render its slot only).
vi.mock('@/components/layout/PortalShell.vue', () => ({
  default: { name: 'PortalShell', template: '<div class="shell-stub"><slot /></div>' }
}))

// jsdom lacks ResizeObserver, which the real Headless-UI Dialog transition
// touches on open. Define it only when absent (idempotent, never overwrites).
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

const stubs = {
  AppSwitch: { props: ['modelValue'], template: '<button class="switch-stub" />' },
  RouterLink: { template: '<a><slot /></a>' }
}

function routeDefaults(url) {
  if (url === '/api/v1/self/profile') {
    return Promise.resolve({ profile: { password_change_allowed: true } })
  }
  if (url === '/api/v1/self/sessions') {
    return Promise.resolve({ sessions: [] })
  }
  return Promise.resolve({})
}

async function mountView() {
  const pinia = createPinia()
  setActivePinia(pinia)
  apiRequest.mockImplementation(routeDefaults)
  const wrapper = mount(PortalSecurity, { global: { plugins: [pinia], stubs } })
  await flushPromises()
  return wrapper
}

describe('PortalSecurity.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads the profile and sessions on mount', async () => {
    await mountView()
    const urls = apiRequest.mock.calls.map(c => c[0])
    expect(urls).toContain('/api/v1/self/profile')
    expect(urls).toContain('/api/v1/self/sessions')
  })

  it('strength + strengthLabel escalate as the password gets stronger', async () => {
    const wrapper = await mountView()
    wrapper.vm.passwordForm.newPassword = 'abc'
    await flushPromises()
    expect(wrapper.vm.strength).toBe(0)
    expect(wrapper.vm.strengthLabel).toBe('—')
    wrapper.vm.passwordForm.newPassword = 'Abcdefgh1!longpw'
    await flushPromises()
    expect(wrapper.vm.strength).toBe(4)
    expect(wrapper.vm.strengthLabel).toBe('Strong')
  })

  it('externalIdentityNote differs for LDAP and OAuth identities', async () => {
    const wrapper = await mountView()
    wrapper.vm.isLdap = true
    wrapper.vm.isOauth = false
    await flushPromises()
    expect(wrapper.vm.externalIdentityNote).toMatch(/LDAP|directory/i)
    wrapper.vm.isLdap = false
    wrapper.vm.isOauth = true
    await flushPromises()
    expect(wrapper.vm.externalIdentityNote).toMatch(/OAuth|single sign-on/i)
  })

  it('shortAgent parses a user-agent into Browser on OS', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.shortAgent('Mozilla/5.0 (Windows NT) Chrome/120'))
      .toBe('Chrome on Windows')
    expect(wrapper.vm.shortAgent('')).toBe('Unknown device')
  })

  it('changePassword rejects a mismatch without calling the API', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    wrapper.vm.passwordForm.newPassword = 'longenough12'
    wrapper.vm.passwordForm.confirm = 'different12'
    await wrapper.vm.changePassword()
    expect(wrapper.vm.passwordError).toBe('Passwords do not match')
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('shows the reason of the server when the password is refused', async () => {
    const wrapper = await mountView()
    apiRequest.mockRejectedValueOnce(new Error('HTTP 400: Password must contain a number'))
    wrapper.vm.passwordForm.newPassword = 'short'
    wrapper.vm.passwordForm.confirm = 'short'
    await wrapper.vm.changePassword()
    expect(wrapper.vm.passwordError).toBe('Password must contain a number')
  })

  it('marks the session in use, which cannot be revoked here', async () => {
    const wrapper = await mountView()
    apiRequest.mockResolvedValueOnce({ sessions: [
      { id: 'a', user_agent: 'Firefox', current: true }, { id: 'b', user_agent: 'Chrome', current: false }
    ] })
    await wrapper.vm.loadSessions()
    expect(wrapper.text()).toContain('This device')
    expect(wrapper.findAll('.revoke')).toHaveLength(1)
  })

  it('does not take sessions that cannot be loaded for none', async () => {
    const wrapper = await mountView()
    apiRequest.mockRejectedValueOnce(new Error('HTTP 500: Failed to load sessions'))
    await wrapper.vm.loadSessions()
    expect(wrapper.text()).toContain('Failed to load sessions')
    expect(wrapper.text()).not.toContain('No active sessions')
  })

  it('changePassword PUTs and resets the form on success', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({})
    wrapper.vm.passwordForm.current = 'oldpw1234567'
    wrapper.vm.passwordForm.newPassword = 'newpw1234567'
    wrapper.vm.passwordForm.confirm = 'newpw1234567'
    await wrapper.vm.changePassword()
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/self/password')
    expect(opts.method).toBe('PUT')
    expect(opts.data.new_password).toBe('newpw1234567')
    expect(wrapper.vm.passwordSuccess).toContain('changed')
    expect(wrapper.vm.passwordForm.newPassword).toBe('')
  })

  it('loadProfile maps capability flags from the profile payload', async () => {
    apiRequest.mockReset()
    apiRequest.mockImplementation((url) => {
      if (url === '/api/v1/self/profile') {
        return Promise.resolve({
          profile: {
            password_change_allowed: false,
            ldap_source: 'corp-ad',
            totp_enabled: true,
            passkey_enabled: true
          }
        })
      }
      return Promise.resolve({ sessions: [] })
    })
    const pinia = createPinia()
    setActivePinia(pinia)
    const wrapper = mount(PortalSecurity, { global: { plugins: [pinia], stubs } })
    await flushPromises()
    expect(wrapper.vm.passwordChangeAllowed).toBe(false)
    expect(wrapper.vm.isLdap).toBe(true)
    expect(wrapper.vm.totpEnabled).toBe(true)
    expect(wrapper.vm.passkeyEnabled).toBe(true)
  })

  it('revokeSession DELETEs and prunes the matching session', async () => {
    apiRequest.mockReset()
    apiRequest.mockImplementation((url) => {
      if (url === '/api/v1/self/profile') return Promise.resolve({ profile: {} })
      if (url === '/api/v1/self/sessions') {
        return Promise.resolve({ sessions: [{ id: 'a' }, { id: 'b' }] })
      }
      return Promise.resolve({})
    })
    const pinia = createPinia()
    setActivePinia(pinia)
    const wrapper = mount(PortalSecurity, { global: { plugins: [pinia], stubs } })
    await flushPromises()
    expect(wrapper.vm.sessions).toHaveLength(2)
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({})
    await wrapper.vm.revokeSession('a')
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/self/sessions/a')
    expect(opts.method).toBe('DELETE')
    expect(wrapper.vm.sessions).toEqual([{ id: 'b' }])
  })
})
