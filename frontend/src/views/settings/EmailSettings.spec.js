// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import EmailSettings from './EmailSettings.vue'

// app-local config module is mockable. We keep the real-shaped endpoint
// constants the component imports alongside a spy apiRequest.
const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a),
  API_ENDPOINTS: {
    EMAIL_CONFIG: '/api/v1/email/config',
    EMAIL_TEST: '/api/v1/email/test'
  }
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
  const wrapper = mount(EmailSettings, {
    global: {
      plugins: [router],
      stubs: {
        AppSwitch: { props: ['modelValue'], template: '<div class="stub-switch" />' },
        AppListbox: { props: ['modelValue', 'options'], template: '<div class="stub-listbox" />' },
        NumberInput: { props: ['modelValue'], template: '<div class="stub-number" />' }
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('EmailSettings.vue', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ success: true })
  })

  afterEach(() => {
    vi.runOnlyPendingTimers()
    vi.useRealTimers()
    vi.clearAllMocks()
  })

  it('loads SMTP configuration on mount and assigns returned config', async () => {
    apiRequest.mockResolvedValueOnce({
      success: true,
      config: { enabled: true, host: 'smtp.example.test', port: 2525, encryption: 'SSL', fromEmail: 'a@b.test' }
    })
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/email/config', { method: 'GET' })
    expect(wrapper.vm.config.enabled).toBe(true)
    expect(wrapper.vm.config.host).toBe('smtp.example.test')
    expect(wrapper.vm.config.port).toBe(2525)
    expect(wrapper.vm.config.encryption).toBe('SSL')
  })

  it('keeps default config when load response lacks success/config', async () => {
    apiRequest.mockResolvedValueOnce({ success: false })
    const wrapper = await mountView()
    expect(wrapper.vm.config.host).toBe('')
    expect(wrapper.vm.config.port).toBe(587)
    expect(wrapper.vm.config.encryption).toBe('TLS')
  })

  it('exposes the encryption options for the listbox', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.encryptionOptions.map(o => o.value)).toEqual(['TLS', 'SSL', 'NONE'])
  })

  it('testConfiguration posts current config and shows a success message', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({ success: true })
    await wrapper.vm.testConfiguration()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/email/test', { method: 'POST', data: wrapper.vm.config })
    expect(wrapper.vm.message).toContain('SMTP test successful')
    expect(wrapper.vm.messageType).toBe('success')
    expect(wrapper.vm.isTesting).toBe(false)
  })

  it('testConfiguration surfaces an error message on failure', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({ success: false, message: 'auth rejected' })
    await wrapper.vm.testConfiguration()
    expect(wrapper.vm.message).toBe('auth rejected')
    expect(wrapper.vm.messageType).toBe('error')
    expect(wrapper.vm.isTesting).toBe(false)
  })

  it('saveConfiguration posts config and reports success', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({ success: true })
    await wrapper.vm.saveConfiguration()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/email/config', { method: 'POST', data: wrapper.vm.config })
    expect(wrapper.vm.message).toContain('saved successfully')
    expect(wrapper.vm.messageType).toBe('success')
    expect(wrapper.vm.isLoading).toBe(false)
  })

  it('saveConfiguration clears loading flag and reports rejection message', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockRejectedValueOnce(new Error('disk full'))
    await wrapper.vm.saveConfiguration()
    expect(wrapper.vm.message).toBe('disk full')
    expect(wrapper.vm.messageType).toBe('error')
    expect(wrapper.vm.isLoading).toBe(false)
  })

  it('auto-clears the message after the timeout window', async () => {
    const wrapper = await mountView()
    apiRequest.mockResolvedValueOnce({ success: true })
    await wrapper.vm.saveConfiguration()
    expect(wrapper.vm.message).not.toBe('')
    vi.advanceTimersByTime(5000)
    expect(wrapper.vm.message).toBe('')
  })
})
