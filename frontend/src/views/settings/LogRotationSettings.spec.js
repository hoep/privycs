// @vitest-environment jsdom
/**
 * LogRotationSettings — unit tests
 *
 * Logic under test (read from source):
 *   - loadConfig() GETs /api/v1/settings/log-rotation, maps config into the
 *     reactive form with sane defaults, and snapshots originalForm
 *   - hasChanges computed compares JSON.stringify(form) vs originalForm
 *   - saveConfig() PUTs the form, re-snapshots, toasts on success/failure
 *   - load failure surfaces an error toast
 *
 * @/config/api and @/composables/useToast are APP-LOCAL modules and are mocked
 * (allowed). Shared libs (@heroicons, vue) are NOT mocked. Heavy child UI
 * components are stubbed mount-scoped.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import LogRotationSettings from './LogRotationSettings.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast })
}))

const stubs = {
  NumberInput: { props: ['modelValue'], template: '<input class="num-stub" />' },
  AppSwitch: { props: ['modelValue'], template: '<button class="switch-stub" />' }
}

async function mountView() {
  const wrapper = mount(LogRotationSettings, { global: { stubs } })
  await flushPromises()
  return wrapper
}

const sampleConfig = {
  enabled: false,
  frequency: 'weekly',
  retention_days: 30,
  max_size_mb: 100,
  compress: false,
  current_sizes: { gateway_log_human: '12 MB', rotated_files: 4 }
}

describe('LogRotationSettings.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    showToast.mockReset()
    apiRequest.mockResolvedValue({ success: true, config: sampleConfig })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads the rotation config from the settings endpoint on mount', async () => {
    await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/settings/log-rotation')
  })

  it('maps the loaded config into the form', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.form.enabled).toBe(false)
    expect(wrapper.vm.form.frequency).toBe('weekly')
    expect(wrapper.vm.form.retention_days).toBe(30)
    expect(wrapper.vm.form.max_size_mb).toBe(100)
    expect(wrapper.vm.form.compress).toBe(false)
  })

  it('applies defaults when the config omits fields', async () => {
    apiRequest.mockResolvedValueOnce({ success: true, config: {} })
    const wrapper = await mountView()
    expect(wrapper.vm.form.enabled).toBe(true)
    expect(wrapper.vm.form.frequency).toBe('daily')
    expect(wrapper.vm.form.retention_days).toBe(14)
    expect(wrapper.vm.form.max_size_mb).toBe(50)
    expect(wrapper.vm.form.compress).toBe(true)
  })

  it('hasChanges is false right after load and true after a mutation', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.hasChanges).toBe(false)
    wrapper.vm.form.retention_days = 99
    await flushPromises()
    expect(wrapper.vm.hasChanges).toBe(true)
  })

  it('surfaces an error toast when loading fails', async () => {
    apiRequest.mockReset()
    apiRequest.mockRejectedValueOnce(new Error('boom'))
    await mountView()
    expect(showToast).toHaveBeenCalledWith(
      'Failed to load log rotation configuration', 'error'
    )
  })

  it('saveConfig PUTs the form, re-snapshots, and toasts success', async () => {
    const wrapper = await mountView()
    wrapper.vm.form.max_size_mb = 256
    await flushPromises()
    expect(wrapper.vm.hasChanges).toBe(true)
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({ success: true, config: { ...sampleConfig } })
    await wrapper.vm.saveConfig()
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/settings/log-rotation')
    expect(opts.method).toBe('PUT')
    expect(opts.data.max_size_mb).toBe(256)
    expect(showToast).toHaveBeenCalledWith('Log rotation configuration saved', 'success')
    expect(wrapper.vm.hasChanges).toBe(false)
  })

  it('saveConfig warns when the config was saved but not applied', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({
      success: true,
      applied: false,
      message: 'Configuration saved, but logrotate file generation failed: x',
      config: { ...sampleConfig }
    })
    await wrapper.vm.saveConfig()
    expect(showToast).toHaveBeenCalledWith(
      'Configuration saved, but logrotate file generation failed: x',
      'warning'
    )
    expect(showToast).not.toHaveBeenCalledWith('Log rotation configuration saved', 'success')
  })

  it('saveConfig surfaces the backend message on a non-success response', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({ success: false, message: 'disk full' })
    await wrapper.vm.saveConfig()
    expect(showToast).toHaveBeenCalledWith('disk full', 'error')
  })

  it('saveConfig surfaces the thrown error message on a rejection', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockRejectedValueOnce(new Error('network down'))
    await wrapper.vm.saveConfig()
    expect(showToast).toHaveBeenCalledWith('network down', 'error')
    expect(wrapper.vm.saving).toBe(false)
  })
})
