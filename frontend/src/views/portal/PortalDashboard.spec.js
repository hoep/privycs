// @vitest-environment jsdom
/**
 * PortalDashboard — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - onMounted fans out to /self/devices, /self/sessions, /self/activity and
 *     tolerates each failing independently (falls back to empty lists)
 *   - firstName prefers firstName, then first_name, then the email local part,
 *     else the literal 'there'
 *   - totalDevices / connectedCount / sessionCount derive from the loaded data
 *   - actionLabel maps known action keys, humanises unknown ones
 *   - relTime buckets a timestamp into now / m / h / d / date
 *
 * @/config/api is APP-LOCAL and mocked (allowed). PortalShell is APP-LOCAL and
 * stubbed via vi.mock so its '/privycs.png' template + store wiring never enter
 * the run. REAL Pinia hosts the real auth store, driven through its user ref.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { useAuthStore } from '@/stores/auth'
import PortalDashboard from './PortalDashboard.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args),
}))

vi.mock('@/components/layout/PortalShell.vue', () => ({
  default: { name: 'PortalShell', template: '<div class="shell-stub"><slot /></div>' },
}))

async function mountView() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const store = useAuthStore()
  const wrapper = mount(PortalDashboard, { global: { plugins: [pinia] } })
  await flushPromises()
  return { wrapper, store }
}

const devices = [
  { id: 1, is_connected: true },
  { id: 2, is_connected: false },
  { id: 3, is_connected: true },
]
const sessions = [{ id: 'a' }, { id: 'b' }]
const activity = [
  { action: 'login', ip_address: '1.2.3.4', success: true, created_at: new Date().toISOString() },
]

describe('PortalDashboard', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockImplementation((url) => {
      if (url.includes('/self/devices')) return Promise.resolve({ devices })
      if (url.includes('/self/sessions')) return Promise.resolve({ sessions })
      if (url.includes('/self/activity')) return Promise.resolve({ activity })
      return Promise.resolve({})
    })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads devices, sessions and activity on mount', async () => {
    const { wrapper } = await mountView()
    const urls = apiRequest.mock.calls.map((c) => c[0])
    expect(urls).toContain('/api/v1/self/devices')
    expect(urls).toContain('/api/v1/self/sessions')
    expect(urls).toContain('/api/v1/self/activity')
    expect(wrapper.vm.devices).toHaveLength(3)
    expect(wrapper.vm.connectedCount).toBe(2)
    expect(wrapper.vm.sessions).toHaveLength(2)
  })

  it('says what could not be loaded instead of showing zero', async () => {
    apiRequest.mockReset()
    apiRequest.mockImplementation((url) => {
      if (url.includes('/self/devices')) return Promise.reject(new Error('down'))
      if (url.includes('/self/sessions')) return Promise.resolve({ sessions })
      return Promise.resolve({ activity: [] })
    })
    const { wrapper } = await mountView()
    expect(wrapper.text()).toContain('could not be loaded: down')
    expect(wrapper.findAll('.pstat .v').map(v => v.text())).toEqual(['–', '–', '2'])
  })

  it('firstName prefers the explicit name fields then falls back', async () => {
    const { wrapper, store } = await mountView()
    store.user = { firstName: 'Ada' }
    await flushPromises()
    expect(wrapper.vm.firstName).toBe('Ada')

    store.user = { first_name: 'Grace' }
    await flushPromises()
    expect(wrapper.vm.firstName).toBe('Grace')

    store.user = { email: 'bob@example.com' }
    await flushPromises()
    expect(wrapper.vm.firstName).toBe('bob')

    store.user = null
    await flushPromises()
    expect(wrapper.vm.firstName).toBe('there')
  })

  it('actionLabel maps known keys', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.actionLabel({ action: 'login' })).toBe('Signed in')
    expect(wrapper.vm.actionLabel({ action: 'failed_login' })).toBe('Failed sign-in attempt')
    expect(wrapper.vm.actionLabel({ action: 'mfa_verified' })).toBe('Two-factor verified')
  })

  it('actionLabel humanises unknown keys and defaults empty action', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.actionLabel({ action: 'some_weird_thing' })).toBe('some weird thing')
    expect(wrapper.vm.actionLabel({})).toBe('Activity')
  })

  it('relTime buckets timestamps by recency', async () => {
    const { wrapper } = await mountView()
    const now = Date.now()
    expect(wrapper.vm.relTime(new Date(now - 10 * 1000).toISOString())).toBe('now')
    expect(wrapper.vm.relTime(new Date(now - 5 * 60 * 1000).toISOString())).toBe('5m ago')
    expect(wrapper.vm.relTime(new Date(now - 3 * 3600 * 1000).toISOString())).toBe('3h ago')
    expect(wrapper.vm.relTime(new Date(now - 2 * 86400 * 1000).toISOString())).toBe('2d ago')
  })

  it('relTime returns empty string for missing or invalid input', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.relTime('')).toBe('')
    expect(wrapper.vm.relTime(null)).toBe('')
    expect(wrapper.vm.relTime('not-a-date')).toBe('')
  })
})
