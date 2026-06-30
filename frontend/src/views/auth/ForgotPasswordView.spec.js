// @vitest-environment jsdom
/**
 * ForgotPasswordView — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - email / isLoading / emailSent / errorMsg refs start empty/false
 *   - handleSubmit POSTs to /api/v1/auth/forgot-password and, on resolve, sets
 *     emailSent (the backend always returns a generic success; no enumeration)
 *   - a rejected request surfaces a generic errorMsg instead
 *   - the submit button label/disabled track isLoading
 *
 * @/config/api is APP-LOCAL → vi.mock'd. A REAL memory router is installed so
 * the <router-link to="/login"> resolves.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import ForgotPasswordView from './ForgotPasswordView.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'home', component: { template: '<div />' } },
      { path: '/login', name: 'login', component: { template: '<div />' } },
    ],
  })
}

async function mountView() {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  return mount(ForgotPasswordView, { global: { plugins: [router] } })
}

describe('ForgotPasswordView', () => {
  beforeEach(() => {
    apiRequest.mockReset().mockResolvedValue({ success: true })
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('renders the heading and an enabled submit button', async () => {
    const wrapper = await mountView()
    expect(wrapper.text()).toContain('Forgot your password?')
    const btn = wrapper.get('button[type="submit"]')
    expect(btn.text()).toBe('Send Reset Link')
    expect(btn.attributes('disabled')).toBeUndefined()
  })

  it('does not show the success block before submitting', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.emailSent).toBe(false)
    expect(wrapper.text()).not.toContain('a password reset link')
  })

  it('binds the email input to the email ref', async () => {
    const wrapper = await mountView()
    await wrapper.get('#email').setValue('user@example.com')
    expect(wrapper.vm.email).toBe('user@example.com')
  })

  it('POSTs the email to the forgot-password endpoint', async () => {
    const wrapper = await mountView()
    await wrapper.get('#email').setValue('reset@example.com')
    await wrapper.vm.handleSubmit()
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/auth/forgot-password', {
      method: 'POST',
      data: { email: 'reset@example.com' },
    })
  })

  it('marks emailSent true and shows the generic success block on resolve', async () => {
    const wrapper = await mountView()
    await wrapper.get('#email').setValue('shown@example.com')
    await wrapper.vm.handleSubmit()
    await flushPromises()
    expect(wrapper.vm.emailSent).toBe(true)
    expect(wrapper.text()).toContain('If an account exists')
    expect(wrapper.text()).toContain('shown@example.com')
  })

  it('surfaces a generic error and keeps emailSent false on a rejected request', async () => {
    apiRequest.mockRejectedValueOnce(new Error('network'))
    const wrapper = await mountView()
    await wrapper.get('#email').setValue('err@example.com')
    await wrapper.vm.handleSubmit()
    await flushPromises()
    expect(wrapper.vm.emailSent).toBe(false)
    expect(wrapper.vm.errorMsg).toBeTruthy()
    expect(wrapper.text()).toContain('Could not send the reset link')
  })

  it('shows the loading label while the request is in flight', async () => {
    let resolveReq
    apiRequest.mockReturnValueOnce(new Promise((res) => { resolveReq = res }))
    const wrapper = await mountView()
    const p = wrapper.vm.handleSubmit()
    await flushPromises()
    expect(wrapper.get('button[type="submit"]').text()).toBe('Sending...')
    resolveReq({ success: true })
    await p
  })
})
