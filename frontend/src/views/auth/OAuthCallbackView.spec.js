// @vitest-environment jsdom
/**
 * OAuthCallbackView — unit tests
 *
 * Logic under test (script-side, read from source onMounted handler):
 *   - error query param 'pending_approval' clears auth state + shows the
 *     pending-approval panel (no redirect, no token write)
 *   - any other error query param surfaces the decoded message as an error
 *   - a missing token (no ?token, no #token) produces the "no token" error
 *   - a valid ?token sets the auth-method hint, calls loadUserFromToken (which
 *     hydrates the user from the httpOnly cookie via /api/v1/auth/me) and flips
 *     success true; the validated redirect target is pushed after the timer
 *   - an open-redirect attempt (//evil) is rejected -> falls back to /dashboard
 *   - redirectToLogin() pushes /login
 *
 * REAL Pinia + REAL memory router are installed (shared libs never mocked).
 * The auth store is the real store; loadUserFromToken is spied so no network
 * is hit. localStorage is cleared per test; window.location.hash snapshotted.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { createPinia, setActivePinia } from 'pinia'
import { useAuthStore } from '@/stores/auth'
import OAuthCallbackView from './OAuthCallbackView.vue'

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: { template: '<div />' } },
      { path: '/login', component: { template: '<div />' } },
      { path: '/dashboard', component: { template: '<div />' } },
      { path: '/oauth/callback', component: { template: '<div />' } },
    ],
  })
}

// Mount after navigating to a target so useRoute().query is populated before
// the component's onMounted runs.
async function mountAt(fullPath) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = makeRouter()
  router.push(fullPath)
  await router.isReady()
  const store = useAuthStore()
  const loadSpy = vi
    .spyOn(store, 'loadUserFromToken')
    .mockResolvedValue(undefined)
  const pushSpy = vi.spyOn(router, 'push')
  const wrapper = mount(OAuthCallbackView, {
    global: { plugins: [pinia, router] },
  })
  await flushPromises()
  return { wrapper, router, store, loadSpy, pushSpy }
}

describe('OAuthCallbackView', () => {
  let origHash
  beforeEach(() => {
    vi.useFakeTimers()
    localStorage.clear()
    origHash = window.location.hash
    window.location.hash = ''
  })

  afterEach(() => {
    vi.runOnlyPendingTimers()
    vi.useRealTimers()
    window.location.hash = origHash
    vi.restoreAllMocks()
    localStorage.clear()
  })

  it('pending_approval clears auth state and shows the approval panel', async () => {
    const { wrapper, store, pushSpy } = await mountAt(
      '/oauth/callback?error=pending_approval'
    )
    expect(wrapper.vm.pendingApproval).toBe(true)
    expect(wrapper.vm.isLoading).toBe(false)
    expect(store.user).toBeNull()
    expect(store.token).toBeNull()
    expect(localStorage.getItem('auth-token')).toBeNull()
    // No redirect happened on the pending path.
    expect(pushSpy).not.toHaveBeenCalled()
  })

  it('surfaces a decoded error query param as an error message', async () => {
    const { wrapper } = await mountAt(
      '/oauth/callback?error=' + encodeURIComponent('access denied')
    )
    expect(wrapper.vm.error).toBe('access denied')
    expect(wrapper.vm.success).toBe(false)
    expect(wrapper.vm.isLoading).toBe(false)
  })

  it('errors when no token is present in query or hash', async () => {
    const { wrapper, loadSpy } = await mountAt('/oauth/callback')
    expect(wrapper.vm.error).toMatch(/no authentication token/i)
    expect(loadSpy).not.toHaveBeenCalled()
  })

  it('hydrates the user from the cookie via loadUserFromToken and flips success', async () => {
    const { wrapper, loadSpy } = await mountAt(
      '/oauth/callback?token=abc123&auth_method=oauth'
    )
    // The JWT is NOT written to localStorage; the httpOnly cookie carries auth
    // and loadUserFromToken() hydrates the user from /api/v1/auth/me.
    expect(loadSpy).toHaveBeenCalledTimes(1)
    // Nothing auth-related is written to localStorage anymore -- auth lives
    // entirely in the httpOnly cookie (auth-token) set by the backend callback.
    expect(localStorage.getItem('auth-token')).toBeNull()
    expect(localStorage.getItem('auth-method')).toBeNull()
    expect(wrapper.vm.success).toBe(true)
    expect(wrapper.vm.isLoading).toBe(false)
  })

  it('pushes the validated relative redirect after the timer', async () => {
    const { pushSpy } = await mountAt(
      '/oauth/callback?token=abc123&redirect=' + encodeURIComponent('/analytics')
    )
    pushSpy.mockClear()
    vi.advanceTimersByTime(1500)
    expect(pushSpy).toHaveBeenCalledWith('/analytics')
  })

  it('rejects an open-redirect target and falls back to /dashboard', async () => {
    const { pushSpy } = await mountAt(
      '/oauth/callback?token=abc123&redirect=' + encodeURIComponent('//evil.example')
    )
    pushSpy.mockClear()
    vi.advanceTimersByTime(1500)
    expect(pushSpy).toHaveBeenCalledWith('/dashboard')
  })

  it('redirectToLogin pushes /login', async () => {
    const { wrapper, pushSpy } = await mountAt(
      '/oauth/callback?error=' + encodeURIComponent('boom')
    )
    pushSpy.mockClear()
    wrapper.vm.redirectToLogin()
    expect(pushSpy).toHaveBeenCalledWith('/login')
  })
})
