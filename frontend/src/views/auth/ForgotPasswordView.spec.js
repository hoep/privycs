// @vitest-environment jsdom
/**
 * ForgotPasswordView — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - email / isLoading / emailSent refs start empty/false
 *   - handleSubmit toggles isLoading true then false, and sets emailSent
 *   - the success block (emailSent) renders the entered email back to the user
 *   - the submit button label/disabled track isLoading
 *
 * No SHARED lib is vi.mock'd. A REAL memory router is installed so the
 * <router-link to="/login"> resolves. Timers are faked deterministically
 * (the view awaits a setTimeout) and restored in afterEach.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import ForgotPasswordView from './ForgotPasswordView.vue'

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
  const wrapper = mount(ForgotPasswordView, {
    global: { plugins: [router] },
  })
  return wrapper
}

describe('ForgotPasswordView', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })
  afterEach(() => {
    vi.runOnlyPendingTimers()
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  it('renders the heading and the disabled-by-default-free submit button', async () => {
    const wrapper = await mountView()
    expect(wrapper.text()).toContain('Forgot your password?')
    const btn = wrapper.get('button[type="submit"]')
    expect(btn.text()).toBe('Send Reset Link')
    expect(btn.attributes('disabled')).toBeUndefined()
  })

  it('does not show the success block before submitting', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.emailSent).toBe(false)
    expect(wrapper.text()).not.toContain("We've sent a password reset link")
  })

  it('binds the email input to the email ref', async () => {
    const wrapper = await mountView()
    await wrapper.get('#email').setValue('user@example.com')
    expect(wrapper.vm.email).toBe('user@example.com')
  })

  it('sets isLoading during submit and clears it after the mock delay', async () => {
    const wrapper = await mountView()
    const promise = wrapper.vm.handleSubmit()
    expect(wrapper.vm.isLoading).toBe(true)
    await vi.advanceTimersByTimeAsync(1000)
    await promise
    expect(wrapper.vm.isLoading).toBe(false)
  })

  it('marks emailSent true after a successful submit', async () => {
    const wrapper = await mountView()
    await wrapper.get('#email').setValue('reset@example.com')
    const promise = wrapper.vm.handleSubmit()
    await vi.advanceTimersByTimeAsync(1000)
    await promise
    await flushPromises()
    expect(wrapper.vm.emailSent).toBe(true)
  })

  it('renders the submitted email back inside the success block', async () => {
    const wrapper = await mountView()
    await wrapper.get('#email').setValue('shown@example.com')
    const promise = wrapper.vm.handleSubmit()
    await vi.advanceTimersByTimeAsync(1000)
    await promise
    await flushPromises()
    expect(wrapper.text()).toContain("We've sent a password reset link")
    expect(wrapper.text()).toContain('shown@example.com')
  })

  it('shows the loading label while submitting', async () => {
    const wrapper = await mountView()
    const promise = wrapper.vm.handleSubmit()
    await flushPromises()
    expect(wrapper.get('button[type="submit"]').text()).toBe('Sending...')
    await vi.advanceTimersByTimeAsync(1000)
    await promise
  })
})
