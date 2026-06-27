// @vitest-environment jsdom
/**
 * LoginView — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted loads OAuth providers via apiRequest (falls back to []  on error)
 *   - validateForm() drives the per-field `errors` (required/format/length)
 *   - handleSubmit() short-circuits when the form is invalid (no store.login)
 *   - isAccountDisabled / isAccountLocked computeds branch on authStore.error text
 *   - resetLogin() clears the MFA challenge state on the auth store
 *   - handleOAuthLogin() flips oauthLoading and navigates to the start endpoint
 *
 * A REAL memory vue-router + REAL Pinia are installed (neither is mocked — the
 * auth store calls useRouter() internally, so a router MUST be present). Only the
 * app-local @/config/api module is vi.mock'd. window.location is snapshotted +
 * restored around the suite so the OAuth redirect assertion is safe.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { createPinia, setActivePinia } from 'pinia'

const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({ apiRequest: (...a) => apiRequest(...a) }))

import LoginView from './LoginView.vue'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/', name: 'home', component: { template: '<div />' } },
    { path: '/login', name: 'login', component: LoginView },
    { path: '/register', name: 'register', component: { template: '<div />' } },
    { path: '/forgot-password', name: 'forgot', component: { template: '<div />' } },
    { path: '/dashboard', name: 'dashboard', component: { template: '<div />' } }
  ]
})

const stubs = {
  MFAChallenge: true,
  AppCheckbox: true,
  Dialog: true,
  DialogPanel: true,
  DialogTitle: true,
  TransitionChild: true,
  TransitionRoot: true
}

let locationSpy

async function mountView() {
  const wrapper = mount(LoginView, { global: { plugins: [router], stubs } })
  await flushPromises()
  return wrapper
}

describe('LoginView.vue', () => {
  beforeEach(async () => {
    setActivePinia(createPinia())
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({
      success: true,
      providers: [
        { id: 'gh', name: 'GitHub', provider_type: 'github' },
        { id: 'go', name: 'Google', provider_type: 'google' }
      ]
    })
    // Snapshot + replace window.location with a writable assign-tracking stub
    locationSpy = vi.fn()
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: { href: '', origin: 'https://app.privycs.com', hostname: 'app.privycs.com', assign: locationSpy, replace: vi.fn() }
    })
    // jsdom does not implement window.focus; the onMounted setTimeout calls it.
    vi.spyOn(window, 'focus').mockImplementation(() => {})
    vi.spyOn(document.body, 'focus').mockImplementation(() => {})
    router.push('/login')
    await router.isReady()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads OAuth providers on mount from apiRequest', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/oauth/providers?enabled_only=true')
    expect(wrapper.vm.oauthProviders).toHaveLength(2)
    expect(wrapper.vm.oauthProviders[0].id).toBe('gh')
  })

  it('falls back to empty providers when the request rejects', async () => {
    apiRequest.mockRejectedValueOnce(new Error('nope'))
    const wrapper = await mountView()
    expect(wrapper.vm.oauthProviders).toEqual([])
  })

  it('validateForm reports a required email then an invalid-format email', async () => {
    const wrapper = await mountView()
    wrapper.vm.form.email = ''
    expect(wrapper.vm.validateForm()).toBe(false)
    expect(wrapper.vm.errors.email).toBe('Email is required')

    wrapper.vm.form.email = 'not-an-email'
    wrapper.vm.form.password = 'longenough'
    expect(wrapper.vm.validateForm()).toBe(false)
    expect(wrapper.vm.errors.email).toMatch(/valid email/i)
  })

  it('validateForm enforces password presence and minimum length', async () => {
    const wrapper = await mountView()
    wrapper.vm.form.email = 'user@example.com'
    wrapper.vm.form.password = ''
    expect(wrapper.vm.validateForm()).toBe(false)
    expect(wrapper.vm.errors.password).toBe('Password is required')

    wrapper.vm.form.password = 'short'
    expect(wrapper.vm.validateForm()).toBe(false)
    expect(wrapper.vm.errors.password).toMatch(/at least 8/i)
  })

  it('validateForm passes for a well-formed credential pair', async () => {
    const wrapper = await mountView()
    wrapper.vm.form.email = 'user@example.com'
    wrapper.vm.form.password = 'longenough'
    expect(wrapper.vm.validateForm()).toBe(true)
    expect(wrapper.vm.errors.email).toBe('')
    expect(wrapper.vm.errors.password).toBe('')
  })

  it('handleSubmit short-circuits without calling store.login when invalid', async () => {
    const wrapper = await mountView()
    const auth = useAuthStore()
    const loginSpy = vi.spyOn(auth, 'login').mockResolvedValue(undefined)
    wrapper.vm.form.email = ''
    await wrapper.vm.handleSubmit()
    expect(loginSpy).not.toHaveBeenCalled()
  })

  it('isAccountDisabled / isAccountLocked computeds branch on the store error text', async () => {
    const wrapper = await mountView()
    const auth = useAuthStore()
    auth.error = 'Your account has been disabled'
    await flushPromises()
    expect(wrapper.vm.isAccountDisabled).toBe(true)
    expect(wrapper.vm.isAccountLocked).toBe(false)

    auth.error = 'Account locked due to too many attempts'
    expect(wrapper.vm.isAccountLocked).toBe(true)
  })

  it('resetLogin clears the MFA challenge state on the auth store', async () => {
    const wrapper = await mountView()
    const auth = useAuthStore()
    auth.requiresMFA = true
    auth.availableMFAMethods = ['totp']
    auth.error = 'x'
    wrapper.vm.resetLogin()
    expect(auth.requiresMFA).toBe(false)
    expect(auth.availableMFAMethods).toEqual([])
    expect(auth.error).toBeNull()
  })

  it('handleOAuthLogin flips loading and points the browser at the start endpoint', async () => {
    const wrapper = await mountView()
    wrapper.vm.handleOAuthLogin('gh')
    expect(wrapper.vm.oauthLoading).toBe(true)
    expect(window.location.href).toBe('/api/v1/oauth/start/gh')
  })
})
