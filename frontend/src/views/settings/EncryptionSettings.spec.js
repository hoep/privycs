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

const showConfirm = vi.fn()
vi.mock('@/composables/useDialog', () => ({
  useDialog: () => ({ showConfirm: (...a) => showConfirm(...a) })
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

  it('shows the fingerprint and never a key', async () => {
    apiRequest.mockResolvedValueOnce({ key_fingerprint: '0123456789abcdef', key_source: 'secrets.env (persistent)' })
    const wrapper = await mountView()
    expect(wrapper.text()).toContain('0123456789abcdef')
    expect(wrapper.find('input').exists()).toBe(false)
  })

  it('rotateMasterKey does nothing when the confirmation is cancelled', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    showConfirm.mockResolvedValueOnce(false)
    await wrapper.vm.rotateMasterKey()
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('rotateMasterKey asks the server to generate the key and reloads status', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    showConfirm.mockResolvedValueOnce(true)
    apiRequest
      .mockResolvedValueOnce({ success: true, reencrypted: 12 }) // PUT master-key
      .mockResolvedValueOnce({ key_fingerprint: 'fedcba9876543210' }) // reload status
    await wrapper.vm.rotateMasterKey()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/settings/encryption/master-key', {
      method: 'PUT',
      data: { generate: true }
    })
    expect(wrapper.vm.keyResult).toEqual({ success: true, reencrypted: 12 })
    expect(wrapper.vm.status.key_fingerprint).toBe('fedcba9876543210')
    expect(wrapper.vm.changingKey).toBe(false)
  })

  it('rotateMasterKey surfaces the error message and clears changingKey', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    showConfirm.mockResolvedValueOnce(true)
    apiRequest.mockRejectedValueOnce(new Error('rotation failed'))
    await wrapper.vm.rotateMasterKey()
    expect(wrapper.vm.keyError).toBe('rotation failed')
    expect(wrapper.vm.changingKey).toBe(false)
  })
})
