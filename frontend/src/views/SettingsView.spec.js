// @vitest-environment jsdom
/**
 * SettingsView — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted loadSmtpConfiguration() merges the returned config into smtpConfig
 *   - the static option arrays (language/timezone/sessionTimeout/encryption) and
 *     the settingsTabs descriptor are exposed and well-formed
 *   - activeTab is reactive (tab switching swaps the rendered card)
 *   - saveSmtpConfiguration() POSTs and sets a success/error message + type
 *   - testSmtpConfiguration() POSTs to the test endpoint and reports the result
 *
 * A REAL memory vue-router + REAL Pinia are installed (the auth store and the
 * uiTheme store both want a router/Pinia). Only the app-local @/config/api module
 * is vi.mock'd. Heavy children (SSLConfiguration + UI atoms) are stubbed.
 * vi.useFakeTimers drives the 5s message-clear setTimeout deterministically.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { createPinia, setActivePinia } from 'pinia'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

import SettingsView from './SettingsView.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', name: 'home', component: { template: '<div />' } }]
})

const stubs = {
  SSLConfiguration: true,
  ThemedSelect: true,
  NumberInput: true,
  AppSwitch: true
}

async function mountView() {
  const wrapper = mount(SettingsView, { global: { plugins: [router], stubs } })
  await flushPromises()
  return wrapper
}

let originalMatchMedia

describe('SettingsView.vue', () => {
  beforeEach(() => {
    // The uiTheme store (reached via useTheme) calls window.matchMedia, which
    // jsdom does not implement. Snapshot + install a minimal stub.
    originalMatchMedia = window.matchMedia
    window.matchMedia = vi.fn().mockReturnValue({
      matches: false,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn()
    })
    setActivePinia(createPinia())
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ success: true, config: { host: 'smtp.example.com', port: 465, enabled: true } })
  })

  afterEach(() => {
    window.matchMedia = originalMatchMedia
    vi.clearAllMocks()
    vi.useRealTimers()
  })

  it('merges the loaded SMTP config into smtpConfig on mount', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/email/config')
    expect(wrapper.vm.smtpConfig.host).toBe('smtp.example.com')
    expect(wrapper.vm.smtpConfig.port).toBe(465)
    expect(wrapper.vm.smtpConfig.enabled).toBe(true)
  })

  it('exposes well-formed static option arrays', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.languageOptions.map(o => o.value)).toContain('en')
    expect(wrapper.vm.timezoneOptions.some(o => o.value === 'UTC')).toBe(true)
    expect(wrapper.vm.encryptionOptions.map(o => o.value)).toEqual(['TLS', 'SSL', 'NONE'])
    expect(wrapper.vm.sessionTimeoutOptions.length).toBeGreaterThan(0)
  })

  it('defines the six settings tabs with ids and icons', async () => {
    const wrapper = await mountView()
    const ids = wrapper.vm.settingsTabs.map(t => t.id)
    expect(ids).toEqual(['general', 'account', 'security', 'ssl', 'email', 'notifications'])
    expect(wrapper.vm.settingsTabs.every(t => t.name && t.icon)).toBe(true)
  })

  it('starts on the general tab and switches when activeTab changes', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.activeTab).toBe('general')
    expect(wrapper.text()).toContain('General Settings')
    wrapper.vm.activeTab = 'account'
    await flushPromises()
    expect(wrapper.text()).toContain('Account Settings')
  })

  it('saveSmtpConfiguration POSTs and reports a success message', async () => {
    vi.useFakeTimers()
    const wrapper = await mountView()
    apiRequest.mockResolvedValueOnce({ success: true })
    await wrapper.vm.saveSmtpConfiguration()
    expect(apiRequest).toHaveBeenLastCalledWith('/api/v1/email/config', expect.objectContaining({ method: 'POST' }))
    expect(wrapper.vm.smtpMessageType).toBe('success')
    expect(wrapper.vm.smtpMessage).toMatch(/saved successfully/i)
    expect(wrapper.vm.smtpLoading).toBe(false)
  })

  it('saveSmtpConfiguration surfaces an error message when the API rejects', async () => {
    vi.useFakeTimers()
    const wrapper = await mountView()
    apiRequest.mockResolvedValueOnce({ success: false, message: 'boom' })
    await wrapper.vm.saveSmtpConfiguration()
    expect(wrapper.vm.smtpMessageType).toBe('error')
    expect(wrapper.vm.smtpMessage).toBe('boom')
  })

  it('testSmtpConfiguration hits the test endpoint and reports success', async () => {
    vi.useFakeTimers()
    const wrapper = await mountView()
    apiRequest.mockResolvedValueOnce({ success: true })
    await wrapper.vm.testSmtpConfiguration()
    expect(apiRequest).toHaveBeenLastCalledWith('/api/v1/email/test', expect.objectContaining({ method: 'POST' }))
    expect(wrapper.vm.smtpMessageType).toBe('success')
    expect(wrapper.vm.smtpTestLoading).toBe(false)
  })
})
