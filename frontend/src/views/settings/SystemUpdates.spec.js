// @vitest-environment jsdom
/**
 * SystemUpdates — unit tests
 *
 * Logic under test (read from source, src/views/settings/SystemUpdates.vue):
 *   - loadPersistedState() runs at setup time and hydrates lastCheckTime/osInfo/packages
 *   - checkForUpdates() POSTs /api/v1/system/updates/check, sets lastCheckTime, osInfo,
 *     upgradablePackages and persists to localStorage
 *   - checkForUpdates() failure path leaves packages untouched and clears the spinner
 *   - formatRelativeTime() bucketises a Date into Just now / Nm ago / Nh ago / date
 *   - clearOutput() empties the upgrade terminal buffer
 *
 * Only the app-local @/config/api module is mocked (never a shared lib). A REAL memory
 * vue-router is installed. The real useToast composable is harmless (no DOM side-effects).
 * Heroicons render fine; nothing is stubbed because the template has no heavy children.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

import SystemUpdates from './SystemUpdates.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', name: 'home', component: { template: '<div />' } }]
})

async function mountView() {
  const wrapper = mount(SystemUpdates, { global: { plugins: [router] } })
  await flushPromises()
  return wrapper
}

describe('SystemUpdates.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    localStorage.clear()
  })

  afterEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
  })

  it('starts with an empty state when nothing is persisted', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.upgradablePackages).toEqual([])
    expect(wrapper.vm.lastCheckTime).toBeNull()
    expect(wrapper.vm.osInfo).toBe('')
  })

  it('hydrates persisted state from localStorage on setup', async () => {
    const iso = '2026-01-01T00:00:00.000Z'
    localStorage.setItem('updates-gateway', JSON.stringify({
      lastCheckTime: iso,
      osInfo: 'Debian 12',
      packages: [{ name: 'curl', currentVersion: '1', newVersion: '2', arch: 'amd64' }]
    }))
    const wrapper = await mountView()
    expect(wrapper.vm.osInfo).toBe('Debian 12')
    expect(wrapper.vm.upgradablePackages).toHaveLength(1)
    expect(wrapper.vm.lastCheckTime instanceof Date).toBe(true)
    expect(wrapper.vm.lastCheckTime.toISOString()).toBe(iso)
  })

  it('checkForUpdates posts to the check endpoint and stores results', async () => {
    apiRequest.mockResolvedValue({
      os_info: 'Ubuntu 24.04',
      packages: [
        { name: 'openssl', currentVersion: '3.0', newVersion: '3.1', arch: 'amd64' },
        { name: 'nginx', currentVersion: '1.24', newVersion: '1.26', arch: 'amd64' }
      ]
    })
    const wrapper = await mountView()
    await wrapper.vm.checkForUpdates()
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/system/updates/check', { method: 'POST' })
    expect(wrapper.vm.upgradablePackages).toHaveLength(2)
    expect(wrapper.vm.osInfo).toBe('Ubuntu 24.04')
    expect(wrapper.vm.lastCheckTime instanceof Date).toBe(true)
    expect(wrapper.vm.isCheckingUpdates).toBe(false)
  })

  it('checkForUpdates persists the new result to localStorage', async () => {
    apiRequest.mockResolvedValue({ os_info: 'Debian', packages: [] })
    const wrapper = await mountView()
    await wrapper.vm.checkForUpdates()
    await flushPromises()
    const saved = JSON.parse(localStorage.getItem('updates-gateway'))
    expect(saved.osInfo).toBe('Debian')
    expect(saved.packages).toEqual([])
    expect(typeof saved.lastCheckTime).toBe('string')
  })

  it('checkForUpdates failure clears the spinner and leaves packages empty', async () => {
    apiRequest.mockRejectedValue(new Error('boom'))
    const wrapper = await mountView()
    await wrapper.vm.checkForUpdates()
    await flushPromises()
    expect(wrapper.vm.isCheckingUpdates).toBe(false)
    expect(wrapper.vm.upgradablePackages).toEqual([])
  })

  it('formatRelativeTime buckets recent / minutes / hours correctly', async () => {
    const wrapper = await mountView()
    const now = Date.now()
    expect(wrapper.vm.formatRelativeTime(new Date(now - 10 * 1000))).toBe('Just now')
    expect(wrapper.vm.formatRelativeTime(new Date(now - 5 * 60 * 1000))).toBe('5m ago')
    expect(wrapper.vm.formatRelativeTime(new Date(now - 3 * 60 * 60 * 1000))).toBe('3h ago')
  })

  it('clearOutput empties the upgrade terminal buffer', async () => {
    const wrapper = await mountView()
    wrapper.vm.upgradeOutput.push({ text: 'line', type: 'info' })
    expect(wrapper.vm.upgradeOutput).toHaveLength(1)
    wrapper.vm.clearOutput()
    expect(wrapper.vm.upgradeOutput).toEqual([])
  })
})
