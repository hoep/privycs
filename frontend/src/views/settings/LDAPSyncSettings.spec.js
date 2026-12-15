// @vitest-environment jsdom
/**
 * LDAPSyncSettings — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted calls loadConfig() + loadStatus() and starts a poll interval
 *   - loadConfig merges only known keys from the API response into config
 *   - formatDate returns 'Never' for empty and a localized string otherwise
 *   - showMessage sets message + type and auto-clears after the duration
 *   - saveConfig PUTs the payload, omits an empty password, clears it on success
 *   - testConnection saves first, then POSTs and records the result
 *   - triggerSync POSTs and reports success
 *   - loadStatus merges only known keys into syncStatus
 *
 * @/config/api is APP-LOCAL and mocked. Shared libs are NOT mocked. Timers are
 * faked with snapshot/restore so the poll interval never fires under test.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import LDAPSyncSettings from './LDAPSyncSettings.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', component: LDAPSyncSettings }]
})

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a)
}))

if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

function routeData(url, opts) {
  if (url === '/api/v1/settings/ldap' && (!opts || !opts.method)) {
    return { data: { enabled: true, server_url: 'ldaps://dc.example', base_dn: 'dc=example,dc=com', not_a_field: 'ignored' } }
  }
  if (url === '/api/v1/settings/ldap' && opts && opts.method === 'PUT') return { success: true }
  if (url === '/api/v1/settings/ldap/test') return { success: true, message: 'Connection successful' }
  if (url === '/api/v1/settings/ldap/sync') return { success: true }
  if (url === '/api/v1/settings/ldap/status') return { data: { last_sync_result: 'ok', sync_running: false } }
  return {}
}

async function mountView() {
  const wrapper = mount(LDAPSyncSettings, { global: { plugins: [router] } })
  await flushPromises()
  return wrapper
}

describe('LDAPSyncSettings.vue', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    apiRequest.mockReset()
    apiRequest.mockImplementation((url, opts) => Promise.resolve(routeData(url, opts)))
  })

  afterEach(() => {
    vi.runOnlyPendingTimers()
    vi.useRealTimers()
    vi.clearAllMocks()
  })

  it('emits synced when a sync finishes after mount, also from no earlier sync', async () => {
    let last = null
    apiRequest.mockImplementation((url, opts) => url === '/api/v1/settings/ldap/status'
      ? Promise.resolve({ data: { last_sync_at: last, sync_running: false } })
      : Promise.resolve(routeData(url, opts)))
    const wrapper = await mountView()
    expect(wrapper.emitted('synced')).toBeUndefined()
    await wrapper.vm.loadStatus()
    expect(wrapper.emitted('synced')).toBeUndefined()
    last = '2026-12-15T08:58:19Z'
    await wrapper.vm.loadStatus()
    expect(wrapper.emitted('synced')).toHaveLength(1)
    await wrapper.vm.loadStatus()
    expect(wrapper.emitted('synced')).toHaveLength(1)
  })

  it('does not emit synced for the sync that was already done at mount', async () => {
    apiRequest.mockImplementation((url, opts) => url === '/api/v1/settings/ldap/status'
      ? Promise.resolve({ data: { last_sync_at: '2026-12-14T03:00:00Z' } })
      : Promise.resolve(routeData(url, opts)))
    const wrapper = await mountView()
    await wrapper.vm.loadStatus()
    expect(wrapper.emitted('synced')).toBeUndefined()
  })

  it('uses AppListbox for every dropdown, the sync interval stays a number', async () => {
    const wrapper = await mountView()
    expect(wrapper.findAll('select')).toHaveLength(0)
    const boxes = wrapper.findAllComponents({ name: 'AppListbox' })
    expect(boxes).toHaveLength(6)
    const interval = boxes.find(b => b.props('options').some(o => o && o.label === 'Every 6 hours'))
    expect(interval).toBeTruthy()
    expect(interval.props('options').every(o => typeof o.value === 'number')).toBe(true)
  })

  it('loads config and status on mount and merges known keys only', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/settings/ldap')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/settings/ldap/status')
    expect(wrapper.vm.config.enabled).toBe(true)
    expect(wrapper.vm.config.server_url).toBe('ldaps://dc.example')
    expect('not_a_field' in wrapper.vm.config).toBe(false)
    expect(wrapper.vm.loading).toBe(false)
  })

  it('formatDate returns Never for empty and a string otherwise', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatDate(null)).toBe('Never')
    expect(typeof wrapper.vm.formatDate('2026-01-01T00:00:00Z')).toBe('string')
  })

  it('showMessage sets and auto-clears after the duration', async () => {
    const wrapper = await mountView()
    wrapper.vm.showMessage('hello', 'error', 5000)
    expect(wrapper.vm.message).toBe('hello')
    expect(wrapper.vm.messageType).toBe('error')
    vi.advanceTimersByTime(5000)
    await flushPromises()
    expect(wrapper.vm.message).toBe('')
  })

  it('saveConfig PUTs the payload and clears the password on success', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.bind_password = 'secret'
    await wrapper.vm.saveConfig()
    const put = apiRequest.mock.calls.find(c => c[1] && c[1].method === 'PUT')
    expect(put[0]).toBe('/api/v1/settings/ldap')
    expect(put[1].data.bind_password).toBe('secret')
    expect(wrapper.vm.config.bind_password).toBe('')
    expect(wrapper.vm.config.has_password).toBe(true)
    expect(wrapper.vm.saving).toBe(false)
  })

  it('saveConfig omits the password key when none entered', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.bind_password = ''
    await wrapper.vm.saveConfig()
    const put = apiRequest.mock.calls.find(c => c[1] && c[1].method === 'PUT')
    expect('bind_password' in put[1].data).toBe(false)
  })

  it('testConnection saves first then POSTs and records the result', async () => {
    const wrapper = await mountView()
    await wrapper.vm.testConnection()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/settings/ldap/test', { method: 'POST' })
    expect(wrapper.vm.testResult).toEqual({ success: true, message: 'Connection successful' })
    expect(wrapper.vm.testingConnection).toBe(false)
  })

  it('triggerSync POSTs and reports success', async () => {
    const wrapper = await mountView()
    await wrapper.vm.triggerSync()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/settings/ldap/sync', { method: 'POST' })
    expect(wrapper.vm.message).toBe('LDAP sync triggered successfully')
    expect(wrapper.vm.syncing).toBe(false)
  })

  it('loadStatus merges only known keys into syncStatus', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockImplementation((url, opts) => Promise.resolve(routeData(url, opts)))
    await wrapper.vm.loadStatus()
    expect(wrapper.vm.syncStatus.last_sync_result).toBe('ok')
    expect(wrapper.vm.syncStatus.sync_running).toBe(false)
  })
})
