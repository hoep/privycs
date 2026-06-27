// @vitest-environment jsdom
/**
 * APIAccessView — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - token computed prefers authStore.token, else localStorage 'auth-token', else ''
 *   - copyToken() writes the token (clipboard path or execCommand fallback),
 *     flips `copied` true then back to false after the 2s timeout
 *   - logout() calls authStore.logout() then router.push('/login')
 *
 * SHARED libs (pinia, vue-router, @heroicons) are NOT mocked. A REAL Pinia
 * and a REAL memory router are installed via global.plugins. The auth store
 * is the real store; we drive it through its public surface and stub logout.
 * navigator.clipboard / document.execCommand are snapshotted + restored.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { createPinia, setActivePinia } from 'pinia'
import { useAuthStore } from '@/stores/auth'
import APIAccessView from './APIAccessView.vue'

function makeRouter() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: { template: '<div />' } },
      { path: '/login', component: { template: '<div />' } },
    ],
  })
  return router
}

async function mountView() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(APIAccessView, {
    global: { plugins: [pinia, router] },
  })
  return { wrapper, router }
}

describe('APIAccessView', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    localStorage.clear()
  })
  afterEach(() => {
    vi.runOnlyPendingTimers()
    vi.useRealTimers()
    localStorage.clear()
    vi.restoreAllMocks()
  })

  it('token computed falls back to the empty string with no source', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.token).toBe('')
  })

  it('token computed reads from localStorage when the store has no token', async () => {
    localStorage.setItem('auth-token', 'ls-token-123')
    const { wrapper } = await mountView()
    expect(wrapper.vm.token).toBe('ls-token-123')
  })

  it('token computed prefers the auth store over localStorage', async () => {
    localStorage.setItem('auth-token', 'ls-token')
    const { wrapper } = await mountView()
    const store = useAuthStore()
    store.token = 'store-token'
    await flushPromises()
    expect(wrapper.vm.token).toBe('store-token')
  })

  it('renders the static Bearer-token panel and example usage', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.text()).toContain('API Access Only')
    expect(wrapper.text()).toContain('Bearer Token')
    expect(wrapper.text()).toContain('Authorization: Bearer')
  })

  it('copyToken flips copied true then resets it after the timeout', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    const clipboardDesc = Object.getOwnPropertyDescriptor(navigator, 'clipboard')
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    const secureDesc = Object.getOwnPropertyDescriptor(window, 'isSecureContext')
    Object.defineProperty(window, 'isSecureContext', { value: true, configurable: true })

    localStorage.setItem('auth-token', 'copyme')
    const { wrapper } = await mountView()
    wrapper.vm.copyToken()
    expect(wrapper.vm.copied).toBe(true)
    expect(writeText).toHaveBeenCalledWith('copyme')
    vi.advanceTimersByTime(2000)
    expect(wrapper.vm.copied).toBe(false)

    if (clipboardDesc) Object.defineProperty(navigator, 'clipboard', clipboardDesc)
    if (secureDesc) Object.defineProperty(window, 'isSecureContext', secureDesc)
  })

  it('copyToken uses the execCommand fallback when clipboard is unavailable', async () => {
    const clipboardDesc = Object.getOwnPropertyDescriptor(navigator, 'clipboard')
    Object.defineProperty(navigator, 'clipboard', { value: undefined, configurable: true })
    const execSpy = vi.fn().mockReturnValue(true)
    const prevExec = document.execCommand
    document.execCommand = execSpy

    localStorage.setItem('auth-token', 'fallback-token')
    const { wrapper } = await mountView()
    wrapper.vm.copyToken()
    expect(execSpy).toHaveBeenCalledWith('copy')
    expect(wrapper.vm.copied).toBe(true)

    document.execCommand = prevExec
    if (clipboardDesc) Object.defineProperty(navigator, 'clipboard', clipboardDesc)
  })

  it('logout calls the store logout and routes to /login', async () => {
    const { wrapper, router } = await mountView()
    const store = useAuthStore()
    const logoutSpy = vi.spyOn(store, 'logout').mockImplementation(() => {})
    const pushSpy = vi.spyOn(router, 'push')
    wrapper.vm.logout()
    expect(logoutSpy).toHaveBeenCalledOnce()
    expect(pushSpy).toHaveBeenCalledWith('/login')
  })
})
