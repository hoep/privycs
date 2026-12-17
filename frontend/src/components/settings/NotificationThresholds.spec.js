// @vitest-environment jsdom
/**
 * NotificationThresholds — unit tests
 *
 * Collapsible threshold editor backed by the notifications API. Logic under
 * test (all in the script):
 *   - onMounted loadThresholds() GETs and merges the server payload; isLoading
 *     flips false; a fetch error surfaces an error toast and still clears loading
 *   - formatDuration: seconds -> '..h' / '..m' / '..s' buckets
 *   - toggleSection flips the openSections flag for a section
 *   - saveThresholds PUTs the current thresholds and toasts success
 *   - applyPreset POSTs the preset name and merges the response
 *   - resetToDefaults POSTs the reset endpoint and merges the response
 *
 * `@/composables/useToast` is APP-LOCAL → vi.mock'd (showToast spy), reset per
 * test. `global.fetch` is stubbed per-test (not a module). The AppSlider /
 * AppSwitch / AppListbox children and heroicons are pass-through stubs via
 * mount-scoped global.stubs so nothing can leak.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import NotificationThresholds from './NotificationThresholds.vue'

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast }),
}))

const childStub = (name) => ({
  name,
  props: ['modelValue', 'options', 'min', 'max', 'step', 'size', 'placeholder'],
  emits: ['update:modelValue'],
  render() {
    return h('div', { class: name })
  },
})

const iconStub = (name) => ({ name, render: () => h('span', { class: name }) })
const ICONS = [
  'AdjustmentsHorizontalIcon', 'ChevronDownIcon', 'ServerIcon', 'GlobeAltIcon',
  'ShieldCheckIcon', 'CpuChipIcon', 'Cog6ToothIcon', 'MoonIcon', 'ScaleIcon',
  'BellAlertIcon', 'InformationCircleIcon', 'ExclamationTriangleIcon', 'ExclamationCircleIcon',
]

function mountNT() {
  const stubs = {
    AppSlider: childStub('AppSlider'),
    AppSwitch: childStub('AppSwitch'),
    AppListbox: childStub('AppListbox'),
  }
  for (const i of ICONS) stubs[i] = iconStub(i)
  return mount(NotificationThresholds, { global: { stubs } })
}

const okJson = (data) => ({ ok: true, status: 200, json: async () => data })

// Snapshot the originals so we fully restore global state after every test —
// `global.fetch` is an assignment (not a spy), so vi.restoreAllMocks() alone
// would leave our stub installed and leak into other suites.
const originalFetch = global.fetch

beforeEach(() => {
  showToast.mockReset()
  // Default: loadThresholds() succeeds with an empty merge
  global.fetch = vi.fn().mockResolvedValue(okJson({}))
})

afterEach(() => {
  vi.restoreAllMocks()
  global.fetch = originalFetch
  localStorage.clear()
})

describe('NotificationThresholds', () => {
  it('GETs the thresholds on mount, merges them, and clears loading', async () => {
    global.fetch = vi.fn().mockResolvedValue(okJson({ cert_warning_days: 99, preset_name: 'aggressive' }))
    const wrapper = mountNT()
    await flushPromises()
    const [url] = global.fetch.mock.calls[0]
    expect(url).toContain('/api/v1/user/notifications/thresholds')
    expect(wrapper.vm.isLoading).toBe(false)
    expect(wrapper.vm.thresholds.cert_warning_days).toBe(99)
    expect(wrapper.vm.thresholds.preset_name).toBe('aggressive')
  })

  it('toasts an error and still clears loading when the load fails', async () => {
    global.fetch = vi.fn().mockResolvedValue({ ok: false, status: 500, json: async () => ({}) })
    const wrapper = mountNT()
    await flushPromises()
    expect(wrapper.vm.isLoading).toBe(false)
    expect(showToast).toHaveBeenCalledWith('Failed to load notification thresholds', 'error')
  })

  // The critical levels and the escalation tiers take effect, so they can be
  // set; the tiers only while escalation is on.
  it('offers the critical levels and the escalation tiers', async () => {
    global.fetch = vi.fn().mockResolvedValue(okJson({ escalation_enabled: true }))
    const wrapper = mountNT()
    await flushPromises()
    const html = wrapper.html()
    for (const label of ['CPU Critical', 'Memory Critical', 'Disk Critical', 'One level up after', 'Critical after', 'Within (minutes)']) {
      expect(html).toContain(label)
    }
    wrapper.vm.thresholds.escalation_enabled = false
    await flushPromises()
    expect(wrapper.html()).not.toContain('One level up after')
  })

  it('formatDuration buckets seconds into h / m / s', async () => {
    const wrapper = mountNT()
    await flushPromises()
    expect(wrapper.vm.formatDuration(7200)).toBe('2h')
    expect(wrapper.vm.formatDuration(3600)).toBe('1h')
    expect(wrapper.vm.formatDuration(180)).toBe('3m')
    expect(wrapper.vm.formatDuration(45)).toBe('45s')
  })

  it('toggleSection flips a section open/closed', async () => {
    const wrapper = mountNT()
    await flushPromises()
    expect(wrapper.vm.openSections.agent).toBe(false)
    wrapper.vm.toggleSection('agent')
    expect(wrapper.vm.openSections.agent).toBe(true)
    wrapper.vm.toggleSection('agent')
    expect(wrapper.vm.openSections.agent).toBe(false)
  })

  it('saveThresholds PUTs the thresholds and toasts success', async () => {
    const wrapper = mountNT()
    await flushPromises()
    global.fetch = vi.fn().mockResolvedValue(okJson({ cert_critical_days: 3 }))
    await wrapper.vm.saveThresholds()
    await flushPromises()
    const [url, opts] = global.fetch.mock.calls[0]
    expect(url).toContain('/api/v1/user/notifications/thresholds')
    expect(opts.method).toBe('PUT')
    expect(wrapper.vm.thresholds.cert_critical_days).toBe(3)
    expect(showToast).toHaveBeenCalledWith('Notification thresholds saved', 'success')
    expect(wrapper.vm.isSaving).toBe(false)
  })

  it('applyPreset POSTs the preset and merges the response', async () => {
    const wrapper = mountNT()
    await flushPromises()
    global.fetch = vi.fn().mockResolvedValue(okJson({ preset_name: 'relaxed' }))
    await wrapper.vm.applyPreset('relaxed')
    await flushPromises()
    const [url, opts] = global.fetch.mock.calls[0]
    expect(url).toContain('/api/v1/user/notifications/thresholds/apply-preset')
    expect(opts.method).toBe('POST')
    expect(JSON.parse(opts.body)).toEqual({ preset: 'relaxed' })
    expect(wrapper.vm.thresholds.preset_name).toBe('relaxed')
    expect(showToast).toHaveBeenCalledWith('Applied "relaxed" preset', 'success')
  })

  it('resetToDefaults POSTs the reset endpoint and merges the response', async () => {
    const wrapper = mountNT()
    await flushPromises()
    global.fetch = vi.fn().mockResolvedValue(okJson({ cert_warning_days: 30 }))
    await wrapper.vm.resetToDefaults()
    await flushPromises()
    const [url, opts] = global.fetch.mock.calls[0]
    expect(url).toContain('/api/v1/user/notifications/thresholds/reset')
    expect(opts.method).toBe('POST')
    expect(showToast).toHaveBeenCalledWith('Thresholds reset to defaults', 'success')
    expect(wrapper.vm.isSaving).toBe(false)
  })

  it('toasts a failure (and does not throw) when applyPreset errors', async () => {
    const wrapper = mountNT()
    await flushPromises()
    global.fetch = vi.fn().mockRejectedValue(new Error('net down'))
    await wrapper.vm.applyPreset('balanced')
    await flushPromises()
    expect(showToast).toHaveBeenCalledWith('Failed to apply preset', 'error')
    expect(wrapper.vm.isApplyingPreset).toBe(false)
  })
})
