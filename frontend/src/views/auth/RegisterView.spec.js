// @vitest-environment jsdom
/**
 * RegisterView — unit tests
 *
 * Logic under test (read from source):
 *   - validatePassword() flips the per-rule requirements booleans
 *   - isFormValid computed gates on rules + matching passwords + terms + names
 *   - validateConfirmPassword() sets confirmPasswordError on mismatch
 *   - getProviderButtonClass() branches by provider_type (theme tokens only)
 *   - onMounted fetchOAuthProviders() keeps only enabled providers
 *   - handleSubmit() short-circuits when the form is invalid
 *
 * A REAL memory vue-router is installed (vue-router is NOT mocked). global.fetch
 * is snapshotted + restored around the suite. No shared lib is mocked.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import RegisterView from './RegisterView.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/', name: 'home', component: { template: '<div />' } },
    { path: '/login', name: 'login', component: { template: '<div />' } },
    { path: '/register', name: 'register', component: RegisterView }
  ]
})

let originalFetch

async function mountView() {
  const wrapper = mount(RegisterView, { global: { plugins: [router] } })
  await flushPromises()
  return wrapper
}

describe('RegisterView.vue', () => {
  beforeEach(() => {
    originalFetch = global.fetch
    global.fetch = vi.fn(() =>
      Promise.resolve({
        ok: true,
        json: () => Promise.resolve({ providers: [
          { id: 'g', name: 'Google', provider_type: 'google', icon_url: '', enabled: true },
          { id: 'd', name: 'Disabled', provider_type: 'github', icon_url: '', enabled: false }
        ] })
      })
    )
  })

  afterEach(() => {
    global.fetch = originalFetch
    vi.clearAllMocks()
  })

  it('fetches OAuth providers on mount and keeps only enabled ones', async () => {
    const wrapper = await mountView()
    expect(global.fetch).toHaveBeenCalledWith('/api/v1/oauth/providers')
    expect(wrapper.vm.oauthProviders).toHaveLength(1)
    expect(wrapper.vm.oauthProviders[0].id).toBe('g')
  })

  it('validatePassword flips each requirement flag for a strong password', async () => {
    const wrapper = await mountView()
    wrapper.vm.form.password = 'Str0ng!Passphrase'
    wrapper.vm.validatePassword()
    expect(wrapper.vm.requirements.length).toBe(true)
    expect(wrapper.vm.requirements.uppercase).toBe(true)
    expect(wrapper.vm.requirements.lowercase).toBe(true)
    expect(wrapper.vm.requirements.number).toBe(true)
    expect(wrapper.vm.requirements.special).toBe(true)
  })

  it('validatePassword leaves flags false for a weak password', async () => {
    const wrapper = await mountView()
    wrapper.vm.form.password = 'abc'
    wrapper.vm.validatePassword()
    expect(wrapper.vm.requirements.length).toBe(false)
    expect(wrapper.vm.requirements.uppercase).toBe(false)
    expect(wrapper.vm.requirements.number).toBe(false)
  })

  it('isFormValid is false until every gate passes', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.isFormValid).toBe(false)
    const f = wrapper.vm.form
    f.email = 'a@b.com'
    f.firstName = 'A'
    f.lastName = 'B'
    f.password = 'Str0ng!Passphrase'
    f.confirmPassword = 'Str0ng!Passphrase'
    f.terms = true
    wrapper.vm.validatePassword()
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBeTruthy()
  })

  it('validateConfirmPassword flags a password mismatch', async () => {
    const wrapper = await mountView()
    wrapper.vm.form.password = 'Str0ng!Passphrase'
    wrapper.vm.form.confirmPassword = 'different'
    wrapper.vm.validateConfirmPassword()
    expect(wrapper.vm.confirmPasswordError).toBe('Passwords do not match')
  })

  it('getProviderButtonClass returns theme-token classes that vary by provider type', async () => {
    const wrapper = await mountView()
    const google = wrapper.vm.getProviderButtonClass({ provider_type: 'google' })
    const github = wrapper.vm.getProviderButtonClass({ provider_type: 'github' })
    expect(google).not.toBe(github)
    expect(google).toContain('bg-surface')
  })

  it('handleSubmit short-circuits with an error when the form is invalid', async () => {
    const wrapper = await mountView()
    global.fetch.mockClear()
    await wrapper.vm.handleSubmit()
    expect(wrapper.vm.error).toContain('fix the errors')
    expect(global.fetch).not.toHaveBeenCalled()
  })
})
