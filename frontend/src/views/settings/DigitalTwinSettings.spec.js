// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import DigitalTwinSettings from './DigitalTwinSettings.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args)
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
  const wrapper = mount(DigitalTwinSettings, {
    global: {
      plugins: [router],
      stubs: { AppSwitch: true, AppListbox: true }
    }
  })
  await flushPromises()
  return wrapper
}

describe('DigitalTwinSettings.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ success: true, settings: {} })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads settings on mount via GET and clears loading', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/interfaces/twin/settings', { method: 'GET' })
    expect(wrapper.vm.loading).toBe(false)
  })

  it('merges loaded settings into config while keeping untouched defaults', async () => {
    apiRequest.mockResolvedValueOnce({ success: true, settings: { backstop_interval_min: 30, max_per_tick: 50 } })
    const wrapper = await mountView()
    expect(wrapper.vm.config.backstop_interval_min).toBe(30)
    expect(wrapper.vm.config.max_per_tick).toBe(50)
    expect(wrapper.vm.config.event_debounce_s).toBe(10)
  })

  it('shows an error message when loading reports failure', async () => {
    apiRequest.mockResolvedValueOnce({ success: false })
    const wrapper = await mountView()
    expect(wrapper.vm.message).toContain('Failed to load')
    expect(wrapper.vm.messageType).toBe('error')
  })

  it('builds option lists with value/label pairs', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.debounceOptions[0]).toEqual({ value: 2, label: '2 s' })
    expect(wrapper.vm.intervalOptions.at(-1)).toEqual({ value: 60, label: '60 min' })
    expect(wrapper.vm.maxPerTickOptions.map(o => o.value)).toContain(100)
    expect(wrapper.vm.deleteConfirmOptions).toHaveLength(3)
  })

  it('messageStyle computed varies with messageType', async () => {
    const wrapper = await mountView()
    wrapper.vm.messageType = 'success'
    await flushPromises()
    const ok = wrapper.vm.messageStyle
    wrapper.vm.messageType = 'error'
    await flushPromises()
    expect(wrapper.vm.messageStyle).not.toBe(ok)
    expect(wrapper.vm.messageStyle).toContain('--danger-fg')
  })

  it('saveSettings PUTs config and echoes clamped settings back on success', async () => {
    const wrapper = await mountView()
    apiRequest.mockReset()
    apiRequest.mockResolvedValueOnce({ success: true, settings: { max_per_tick: 25 } })
    await wrapper.vm.saveSettings()
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/interfaces/twin/settings')
    expect(opts.method).toBe('PUT')
    expect(wrapper.vm.message).toContain('saved')
    expect(wrapper.vm.saving).toBe(false)
  })

  it('saveSettings surfaces the API error message on failure', async () => {
    const wrapper = await mountView()
    apiRequest.mockReset()
    apiRequest.mockResolvedValueOnce({ success: false, message: 'clamp rejected' })
    await wrapper.vm.saveSettings()
    expect(wrapper.vm.message).toBe('clamp rejected')
    expect(wrapper.vm.messageType).toBe('error')
    expect(wrapper.vm.saving).toBe(false)
  })

  it('describes delete propagation as active and shows the minimum delay', async () => {
    apiRequest.mockResolvedValueOnce({ success: true, settings: { backstop_enabled: true, backstop_interval_min: 15, delete_confirm_passes: 2 } })
    const wrapper = await mountView()
    const text = wrapper.text()
    expect(text).toContain('ACTIVE')
    expect(text).toContain('30 min with these settings')
    expect(text).not.toContain('not yet propagated')
  })

  it('says when an environment variable holds a switch off', async () => {
    apiRequest.mockResolvedValueOnce({ success: true, settings: {}, env_forced_off: ['backstop'] })
    const wrapper = await mountView()
    expect(wrapper.text()).toContain('PRIVYCS_TWIN_BACKSTOP_ENABLED')
  })
})
