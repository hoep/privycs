// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import MonitoringConfig from './MonitoringConfig.vue'

const apiRequest = vi.fn()
// view imports from '@/config/api.js' explicitly, so mock that exact path
vi.mock('@/config/api.js', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast })
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'home', component: { template: '<div/>' } }]
  })
}

async function mountView(serverId = 'agent-1') {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(MonitoringConfig, {
    props: { serverId },
    global: { plugins: [router] }
  })
  await flushPromises()
  return wrapper
}

describe('MonitoringConfig.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    showToast.mockReset()
    apiRequest.mockResolvedValue({ success: true, intervals: {} })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads intervals on mount via GET', async () => {
    await mountView('agent-22')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/agent/agent-22/intervals', { method: 'GET' })
  })

  it('merges loaded intervals into config', async () => {
    apiRequest.mockResolvedValueOnce({ success: true, intervals: { vpn_monitor_interval: '10s' } })
    const wrapper = await mountView()
    expect(wrapper.vm.config.vpn_monitor_interval).toBe('10s')
    // untouched fields keep their defaults
    expect(wrapper.vm.config.crowdsec_report_interval).toBe('5m')
  })

  it('warns via toast when loading fails', async () => {
    apiRequest.mockRejectedValueOnce(new Error('nope'))
    await mountView()
    expect(showToast).toHaveBeenCalledWith('Load Failed', expect.any(String), 'warning')
  })

  it('exposes six interval fields with model keys matching config', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.intervalFields).toHaveLength(6)
    const models = wrapper.vm.intervalFields.map(f => f.model)
    models.forEach(m => expect(wrapper.vm.config[m]).toBeDefined())
  })

  it('resetToDefaults restores defaults and toasts info', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.vpn_monitor_interval = '60s'
    wrapper.vm.resetToDefaults()
    expect(wrapper.vm.config.vpn_monitor_interval).toBe('2s')
    expect(showToast).toHaveBeenCalledWith('Reset to Defaults', expect.any(String), 'info')
  })

  it('saveConfig PUTs config and reloads on success', async () => {
    const wrapper = await mountView('agent-8')
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({ success: true }) // save
    apiRequest.mockResolvedValueOnce({ success: true, intervals: {} }) // reload
    await wrapper.vm.saveConfig()
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/agent/agent-8/intervals')
    expect(opts.method).toBe('PUT')
    expect(showToast).toHaveBeenCalledWith('Configuration Saved', expect.any(String), 'success')
    expect(wrapper.vm.isSaving).toBe(false)
  })

  it('saveConfig toasts an error when the API reports failure', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({ success: false, message: 'bad' })
    await wrapper.vm.saveConfig()
    expect(showToast).toHaveBeenCalledWith('Save Failed', expect.any(String), 'error')
    expect(wrapper.vm.isSaving).toBe(false)
  })

  it('saveConfig shows the rejected field and range from the gateway', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockRejectedValueOnce(new Error('HTTP 400: metrics_collection_interval: 0s is outside the allowed range 1s to 1m0s'))
    await wrapper.vm.saveConfig()
    expect(showToast).toHaveBeenCalledWith(
      'Save Failed',
      'System Metrics Collection Interval: 0s is outside the allowed range 1s to 1m0s',
      'error'
    )
  })
})
