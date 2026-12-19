// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { ref } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import ThreatIntelSettings from './ThreatIntelSettings.vue'

// app-local composable mocked to spies + a status ref the component reads.
const threatIntelStatus = ref({ configured: true, cache_size: 3 })
const ti = {
  getSettings: vi.fn(),
  updateSettings: vi.fn(),
  testConnection: vi.fn(),
  clearServerCache: vi.fn(),
  getRiskLevelClass: vi.fn(() => 'risk-low'),
  checkThreatIntelStatus: vi.fn()
}
vi.mock('@/composables/useThreatIntel', () => ({
  useThreatIntel: () => ({
    getSettings: (...a) => ti.getSettings(...a),
    updateSettings: (...a) => ti.updateSettings(...a),
    testConnection: (...a) => ti.testConnection(...a),
    clearServerCache: (...a) => ti.clearServerCache(...a),
    getRiskLevelClass: (...a) => ti.getRiskLevelClass(...a),
    checkThreatIntelStatus: (...a) => ti.checkThreatIntelStatus(...a),
    threatIntelStatus
  })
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
  const wrapper = mount(ThreatIntelSettings, {
    global: {
      plugins: [router],
      stubs: {
        AppSwitch: { props: ['modelValue'], template: '<div class="stub-switch" />' },
        AppSlider: { props: ['modelValue'], template: '<div class="stub-slider" />' }
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('ThreatIntelSettings.vue', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    threatIntelStatus.value = { configured: true, cache_size: 3 }
    Object.values(ti).forEach(fn => fn.mockReset())
    ti.getRiskLevelClass.mockReturnValue('risk-low')
    ti.getSettings.mockResolvedValue({
      // The gateway's real (redacted) shape: keys are write-only.
      abuseipdb_api_key_set: true,
      abuseipdb_api_key_hint: '...buse',
      abuseipdb_enabled: true,
      greynoise_api_key: '',
      greynoise_enabled: false,
      otx_api_key: 'k-otx',
      otx_enabled: true,
      cache_ttl_hours: 48
    })
    ti.updateSettings.mockResolvedValue(true)
    ti.testConnection.mockResolvedValue({ success: true })
    ti.clearServerCache.mockResolvedValue(true)
    ti.checkThreatIntelStatus.mockResolvedValue(true)
  })

  afterEach(() => {
    vi.runOnlyPendingTimers()
    vi.useRealTimers()
    vi.clearAllMocks()
  })

  it('loads settings and status on mount', async () => {
    const wrapper = await mountView()
    expect(ti.getSettings).toHaveBeenCalledTimes(1)
    expect(ti.checkThreatIntelStatus).toHaveBeenCalledTimes(1)
    // The key field stays empty; the stored key shows only as "set".
    expect(wrapper.vm.config.abuseipdb_api_key).toBe('')
    expect(wrapper.vm.hasKey({ keyField: 'abuseipdb_api_key' })).toBe(true)
    expect(wrapper.vm.keyPlaceholder({ keyField: 'abuseipdb_api_key', name: 'AbuseIPDB' })).toContain('...buse')
    expect(wrapper.vm.config.cache_ttl_hours).toBe(48)
    expect(wrapper.vm.status.cache_size).toBe(3)
    expect(wrapper.vm.isLoading).toBe(false)
  })

  it('defaults cache_ttl_hours to 24 when settings omit it', async () => {
    ti.getSettings.mockResolvedValueOnce({
      abuseipdb_enabled: false, greynoise_enabled: false, otx_enabled: false, cache_ttl_hours: 0
    })
    const wrapper = await mountView()
    expect(wrapper.vm.config.cache_ttl_hours).toBe(24)
  })

  it('hasAnyEnabled reflects provider toggles', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.hasAnyEnabled).toBe(true)
    wrapper.vm.config.abuseipdb_enabled = false
    wrapper.vm.config.otx_enabled = false
    await flushPromises()
    expect(wrapper.vm.hasAnyEnabled).toBe(false)
  })

  it('formatServiceName maps known providers and falls back to the raw key', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatServiceName('abuseipdb')).toBe('AbuseIPDB')
    expect(wrapper.vm.formatServiceName('greynoise')).toBe('GreyNoise')
    expect(wrapper.vm.formatServiceName('otx')).toBe('OTX AlienVault')
    expect(wrapper.vm.formatServiceName('mystery')).toBe('mystery')
  })

  it('saveSettings forwards optional keys and reloads on success', async () => {
    const wrapper = await mountView()
    ti.updateSettings.mockClear()
    ti.getSettings.mockClear()
    ti.updateSettings.mockResolvedValueOnce(true)
    wrapper.vm.config.abuseipdb_api_key = 'k-new' // a newly typed key is sent
    await wrapper.vm.saveSettings()
    expect(ti.updateSettings).toHaveBeenCalledTimes(1)
    const payload = ti.updateSettings.mock.calls[0][0]
    expect(payload.abuseipdb_api_key).toBe('k-new')
    expect(payload.greynoise_api_key).toBeUndefined() // empty -> undefined
    expect(ti.getSettings).toHaveBeenCalledTimes(1) // reload
    expect(wrapper.vm.message).toBe('Settings saved successfully')
    expect(wrapper.vm.isSaving).toBe(false)
  })

  it('saveSettings reports failure when updateSettings returns false', async () => {
    const wrapper = await mountView()
    ti.updateSettings.mockResolvedValueOnce(false)
    await wrapper.vm.saveSettings()
    expect(wrapper.vm.message).toBe('Failed to save settings')
    expect(wrapper.vm.messageType).toBe('error')
    expect(wrapper.vm.isSaving).toBe(false)
  })

  it('testConnection captures result and clears the testing flag', async () => {
    const wrapper = await mountView()
    ti.testConnection.mockResolvedValueOnce({ success: true, risk_level: 'low', risk_score: 5 })
    await wrapper.vm.testConnection()
    expect(wrapper.vm.testResults.risk_score).toBe(5)
    expect(wrapper.vm.isTesting).toBe(false)
  })

  it('clearCache refreshes status and resets the clearing flag', async () => {
    const wrapper = await mountView()
    ti.clearServerCache.mockClear()
    ti.checkThreatIntelStatus.mockClear()
    ti.clearServerCache.mockResolvedValueOnce(true)
    threatIntelStatus.value = { configured: true, cache_size: 0 }
    await wrapper.vm.clearCache()
    expect(ti.clearServerCache).toHaveBeenCalledTimes(1)
    expect(ti.checkThreatIntelStatus).toHaveBeenCalledTimes(1)
    expect(wrapper.vm.isClearingCache).toBe(false)
  })
})
