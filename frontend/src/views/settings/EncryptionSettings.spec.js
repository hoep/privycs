// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import EncryptionSettings from './EncryptionSettings.vue'

// app-local config module is mockable.
const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a)
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'home', component: { template: '<div/>' } }]
  })
}

async function mountView() {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(EncryptionSettings, {
    global: { plugins: [router] }
  })
  await flushPromises()
  return wrapper
}

describe('EncryptionSettings.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({})
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads encryption status on mount', async () => {
    apiRequest.mockResolvedValueOnce({ algorithm: 'AES-256-GCM', key_rotated_at: '2026-01-01' })
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/settings/encryption')
    expect(wrapper.vm.status.algorithm).toBe('AES-256-GCM')
    expect(wrapper.vm.loading).toBe(false)
  })

  it('keeps loading false even when status load throws', async () => {
    apiRequest.mockRejectedValueOnce(new Error('nope'))
    const wrapper = await mountView()
    expect(wrapper.vm.loading).toBe(false)
  })

  it('generateKey stores the returned key and clears the generating flag', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({ key: 'a'.repeat(44) })
    await wrapper.vm.generateKey()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/settings/encryption/generate-key', { method: 'POST' })
    expect(wrapper.vm.newKey).toBe('a'.repeat(44))
    expect(wrapper.vm.generating).toBe(false)
  })

  it('generateKey leaves newKey untouched when the response omits a key', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({})
    await wrapper.vm.generateKey()
    expect(wrapper.vm.newKey).toBe('')
    expect(wrapper.vm.generating).toBe(false)
  })

  it('changeMasterKey is a no-op when the key is shorter than 32 chars', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    wrapper.vm.newKey = 'too-short'
    await wrapper.vm.changeMasterKey()
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('changeMasterKey sends the new key, resets input and reloads status', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    const longKey = 'k'.repeat(40)
    wrapper.vm.newKey = longKey
    apiRequest
      .mockResolvedValueOnce({ rotated: true }) // PUT master-key
      .mockResolvedValueOnce({ algorithm: 'AES-256-GCM' }) // reload status
    await wrapper.vm.changeMasterKey()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/settings/encryption/master-key', {
      method: 'PUT',
      data: { new_key: longKey }
    })
    expect(wrapper.vm.keyResult).toEqual({ rotated: true })
    expect(wrapper.vm.newKey).toBe('')
    expect(wrapper.vm.changingKey).toBe(false)
  })

  it('changeMasterKey surfaces the error message and clears changingKey', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    wrapper.vm.newKey = 'k'.repeat(40)
    apiRequest.mockRejectedValueOnce(new Error('rotation failed'))
    await wrapper.vm.changeMasterKey()
    expect(wrapper.vm.keyError).toBe('rotation failed')
    expect(wrapper.vm.changingKey).toBe(false)
  })
})
