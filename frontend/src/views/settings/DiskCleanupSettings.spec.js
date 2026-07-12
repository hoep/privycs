// @vitest-environment jsdom
/**
 * DiskCleanupSettings — unit tests
 *
 * Logic under test (read from source):
 *   - loadConfig() GETs /api/v1/settings/disk-cleanup and merges config + disk
 *   - diskBarColor computed maps used_percent against the warning threshold
 *   - formatDate() renders dates and returns 'Never' for falsy input
 *   - showMessage() sets message + type
 *   - saveSettings() PUTs the editable fields and reports success/failure
 *   - runCleanupNow() POSTs the run-now endpoint
 *
 * @/config/api is APP-LOCAL and mocked (allowed). Shared libs are not mocked.
 * Heavy child UI components are stubbed mount-scoped.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import DiskCleanupSettings from './DiskCleanupSettings.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

const stubs = {
  AppSwitch: { props: ['modelValue'], template: '<button class="switch-stub" />' },
  AppListbox: { props: ['modelValue', 'options'], template: '<div class="listbox-stub" />' }
}

const sampleConfig = {
  suricata_days: 5,
  openvpn_days: 14,
  postgresql_days: 30,
  web_backups_keep: 5,
  suricata_stats_max_mb: 1000,
  postgresql_max_mb: 300,
  openvpn_max_mb: 200,
  journal_max_mb: 500,
  disk_warning_percent: 75,
  auto_enabled: false,
  auto_hour: 2,
  last_run: '2026-01-01T04:00:00Z',
  last_result: 'freed 2GB'
}

const sampleDisk = { total_gb: 100, used_gb: 50, free_gb: 50, used_percent: 50 }

async function mountView() {
  vi.useFakeTimers()
  const wrapper = mount(DiskCleanupSettings, { global: { stubs } })
  await flushPromises()
  return wrapper
}

describe('DiskCleanupSettings.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ success: true, config: sampleConfig, disk: sampleDisk })
  })

  afterEach(() => {
    vi.runOnlyPendingTimers()
    vi.useRealTimers()
    vi.clearAllMocks()
  })

  it('loads disk cleanup settings on mount and merges config + disk', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/settings/disk-cleanup', { method: 'GET' })
    expect(wrapper.vm.config.suricata_days).toBe(5)
    expect(wrapper.vm.config.disk_warning_percent).toBe(75)
    expect(wrapper.vm.disk.used_percent).toBe(50)
  })

  it('diskBarColor escalates as usage crosses the warning and critical thresholds', async () => {
    const wrapper = await mountView()
    wrapper.vm.disk.used_percent = 50
    await flushPromises()
    const ok = wrapper.vm.diskBarColor
    wrapper.vm.disk.used_percent = 80
    await flushPromises()
    const warn = wrapper.vm.diskBarColor
    wrapper.vm.disk.used_percent = 95
    await flushPromises()
    const crit = wrapper.vm.diskBarColor
    expect(ok).not.toBe(warn)
    expect(warn).not.toBe(crit)
    expect(crit).toContain('error')
  })

  it('formatDate returns Never for falsy input and a string otherwise', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatDate(null)).toBe('Never')
    expect(wrapper.vm.formatDate('')).toBe('Never')
    expect(typeof wrapper.vm.formatDate('2026-01-01T04:00:00Z')).toBe('string')
  })

  it('showMessage sets the message text and type', async () => {
    const wrapper = await mountView()
    wrapper.vm.showMessage('hello there', 'error', 0)
    await flushPromises()
    expect(wrapper.vm.message).toBe('hello there')
    expect(wrapper.vm.messageType).toBe('error')
  })

  it('saveSettings PUTs only the editable fields and shows a success message', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({ success: true })
    await wrapper.vm.saveSettings()
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/settings/disk-cleanup')
    expect(opts.method).toBe('PUT')
    expect(opts.data.suricata_days).toBe(5)
    expect(opts.data.postgresql_max_mb).toBe(300)
    expect(opts.data.openvpn_max_mb).toBe(200)
    expect(opts.data.journal_max_mb).toBe(500)
    expect(opts.data).not.toHaveProperty('last_run')
    expect(opts.data).not.toHaveProperty('last_result')
    expect(wrapper.vm.message).toContain('saved')
    expect(wrapper.vm.messageType).toBe('success')
  })

  it('saveSettings surfaces the thrown error message on a rejection', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockRejectedValueOnce(new Error('write error'))
    await wrapper.vm.saveSettings()
    expect(wrapper.vm.message).toBe('write error')
    expect(wrapper.vm.messageType).toBe('error')
    expect(wrapper.vm.saving).toBe(false)
  })

  it('runCleanupNow POSTs the run-now endpoint and reports a trigger message', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({ success: true })
    await wrapper.vm.runCleanupNow()
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/settings/disk-cleanup/run-now')
    expect(opts.method).toBe('POST')
    expect(wrapper.vm.message).toContain('triggered')
    expect(wrapper.vm.runningCleanup).toBe(false)
  })
})
