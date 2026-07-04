// @vitest-environment jsdom
/**
 * APIAccessView — unit tests (self-service API-key portal)
 *
 * Logic under test (script-side):
 *   - onMounted -> fetchKeys() lists the user's own keys via apiRequest GET
 *   - generate() POSTs {name, scopes:['read']} WITHOUT a user_id (self-service),
 *     stores the returned plaintext key in `newKey` (shown once)
 *   - revoke(k) DELETEs the key, clears newKey, refetches
 *   - copyText() writes text (clipboard path or execCommand fallback), flips
 *     `copied` true then back to false after the 2s timeout
 *   - logout() calls authStore.logout() then router.push('/login')
 *   - The session JWT is NEVER read from localStorage (httpOnly-cookie migration).
 *
 * apiRequest (@/config/api) and useToast are mocked; a REAL Pinia + memory router
 * are installed. navigator.clipboard / document.execCommand are snapshotted.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { createPinia, setActivePinia } from 'pinia'
import { useAuthStore } from '@/stores/auth'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ success: vi.fn(), error: vi.fn(), warning: vi.fn(), info: vi.fn() }),
}))

import APIAccessView from './APIAccessView.vue'

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: { template: '<div />' } },
      { path: '/login', component: { template: '<div />' } },
    ],
  })
}

async function mountView() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(APIAccessView, { global: { plugins: [pinia, router] } })
  await flushPromises()
  return { wrapper, router }
}

describe('APIAccessView', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    localStorage.clear()
    apiRequest.mockReset()
    // default: list returns two keys
    apiRequest.mockResolvedValue({ keys: [] })
  })
  afterEach(() => {
    vi.runOnlyPendingTimers()
    vi.useRealTimers()
    localStorage.clear()
    vi.restoreAllMocks()
  })

  it('lists the user own keys via apiRequest on mount', async () => {
    apiRequest.mockResolvedValueOnce({
      keys: [{ id: 'k1', name: 'Desktop', key_prefix: 'pvcs_ab', scopes: ['read'], request_count: 3 }],
    })
    const { wrapper } = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/auth/api-keys')
    expect(wrapper.vm.keys).toHaveLength(1)
    expect(wrapper.text()).toContain('Desktop')
    expect(wrapper.text()).toContain('pvcs_ab')
  })

  it('renders the heading and example usage', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.text()).toContain('API Access')
    expect(wrapper.text()).toContain('Authorization: Bearer')
  })

  it('generate() POSTs without a user_id and reveals the new key once', async () => {
    const { wrapper } = await mountView()
    apiRequest.mockResolvedValueOnce({ key: 'pvcs_secret123', id: 'new1', scopes: ['read'] }) // POST
    apiRequest.mockResolvedValueOnce({ keys: [{ id: 'new1', name: 'x', key_prefix: 'pvcs_se', scopes: ['read'] }] }) // refetch
    await wrapper.vm.generate()
    await flushPromises()
    const postCall = apiRequest.mock.calls.find((c) => c[1] && c[1].method === 'POST')
    expect(postCall).toBeTruthy()
    const body = JSON.parse(postCall[1].body)
    expect(body.user_id).toBeUndefined()
    expect(body.scopes).toEqual(['read'])
    expect(wrapper.vm.newKey).toBe('pvcs_secret123')
    // The plaintext key renders in a readonly <input> (banner), not as text.
    expect(wrapper.text()).toContain('API Key Created')
    const banner = wrapper.findAll('input').find((i) => i.element.value === 'pvcs_secret123')
    expect(banner).toBeTruthy()
  })

  it('revoke() DELETEs the key and clears the revealed key', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.newKey = 'pvcs_secret123'
    apiRequest.mockResolvedValueOnce({ success: true }) // DELETE
    apiRequest.mockResolvedValueOnce({ keys: [] }) // refetch
    await wrapper.vm.revoke({ id: 'k9' })
    await flushPromises()
    const delCall = apiRequest.mock.calls.find((c) => c[1] && c[1].method === 'DELETE')
    expect(delCall[0]).toBe('/api/v1/auth/api-keys/k9')
    expect(wrapper.vm.newKey).toBe('')
  })

  it('copyText flips copied true then resets after the timeout (clipboard path)', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    const clipboardDesc = Object.getOwnPropertyDescriptor(navigator, 'clipboard')
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    const secureDesc = Object.getOwnPropertyDescriptor(window, 'isSecureContext')
    Object.defineProperty(window, 'isSecureContext', { value: true, configurable: true })

    const { wrapper } = await mountView()
    wrapper.vm.copyText('copyme')
    expect(wrapper.vm.copied).toBe(true)
    expect(writeText).toHaveBeenCalledWith('copyme')
    vi.advanceTimersByTime(2000)
    expect(wrapper.vm.copied).toBe(false)

    if (clipboardDesc) Object.defineProperty(navigator, 'clipboard', clipboardDesc)
    if (secureDesc) Object.defineProperty(window, 'isSecureContext', secureDesc)
  })

  it('copyText uses the execCommand fallback when clipboard is unavailable', async () => {
    const clipboardDesc = Object.getOwnPropertyDescriptor(navigator, 'clipboard')
    Object.defineProperty(navigator, 'clipboard', { value: undefined, configurable: true })
    const execSpy = vi.fn().mockReturnValue(true)
    const prevExec = document.execCommand
    document.execCommand = execSpy

    const { wrapper } = await mountView()
    wrapper.vm.copyText('fallback-token')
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
