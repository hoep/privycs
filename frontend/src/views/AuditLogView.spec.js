// @vitest-environment jsdom
/**
 * AuditLogView — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - loadData() GETs /audit/log + /audit/stats in parallel and populates
 *     events/total/stats; event types come from stats.by_event_type
 *   - sortedEventTypes sorts distinct types case-insensitively
 *   - totalPages derives from total / limit
 *   - toggleSort flips order on the same column, resets to DESC on a new one
 *   - prevPage / nextPage move the offset (clamped at zero)
 *   - formatUserDisplay compresses long emails to head…@domain
 *   - formatTime buckets timestamps into just now / m / h / absolute
 *   - the selected time range is persisted to localStorage
 *
 * @/config/api is APP-LOCAL and mocked (allowed). @headlessui/vue and
 * @heroicons are SHARED libs and NOT mocked. localStorage cleared per test.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import AuditLogView from './AuditLogView.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args),
}))

if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

const logResponse = {
  events: [
    { id: 1, action: 'login', email: 'a@b.com', success: true, created_at: new Date().toISOString() },
    { id: 2, action: 'failed_login', email: 'c@d.com', success: false, created_at: new Date().toISOString() },
  ],
  total: 45,
}
const statsResponse = {
  by_event_type: { login: 10, failed_login: 3, Logout: 2 },
}

async function mountView() {
  const wrapper = mount(AuditLogView)
  await flushPromises()
  return wrapper
}

describe('AuditLogView', () => {
  beforeEach(() => {
    localStorage.clear()
    apiRequest.mockReset()
    apiRequest.mockImplementation((url) => {
      if (url.includes('/audit/log')) return Promise.resolve(logResponse)
      if (url.includes('/audit/stats')) return Promise.resolve(statsResponse)
      return Promise.resolve({})
    })
  })

  afterEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
  })

  it('loads events and stats on mount', async () => {
    const wrapper = await mountView()
    const urls = apiRequest.mock.calls.map((c) => c[0])
    expect(urls.some((u) => u.startsWith('/api/v1/audit/log?'))).toBe(true)
    expect(urls.some((u) => u.startsWith('/api/v1/audit/stats?'))).toBe(true)
    expect(wrapper.vm.events).toHaveLength(2)
    expect(wrapper.vm.total).toBe(45)
    expect(wrapper.vm.loading).toBe(false)
  })

  it('sortedEventTypes orders distinct types case-insensitively', async () => {
    const wrapper = await mountView()
    // event types are taken from stats.by_event_type keys
    expect(wrapper.vm.sortedEventTypes).toEqual(['failed_login', 'login', 'Logout'])
  })

  it('totalPages derives from total and page limit', async () => {
    const wrapper = await mountView()
    // total 45 / limit 20 -> 3 pages
    expect(wrapper.vm.totalPages).toBe(3)
  })

  it('toggleSort flips order on the same column and resets on a new one', async () => {
    const wrapper = await mountView()
    wrapper.vm.filters.sort_by = 'created_at'
    wrapper.vm.filters.sort_order = 'DESC'
    wrapper.vm.toggleSort('created_at')
    expect(wrapper.vm.filters.sort_order).toBe('ASC')
    wrapper.vm.toggleSort('created_at')
    expect(wrapper.vm.filters.sort_order).toBe('DESC')
    wrapper.vm.toggleSort('email')
    expect(wrapper.vm.filters.sort_by).toBe('email')
    expect(wrapper.vm.filters.sort_order).toBe('DESC')
  })

  it('prevPage and nextPage move the offset and clamp at zero', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.filters.offset).toBe(0)
    wrapper.vm.nextPage()
    expect(wrapper.vm.filters.offset).toBe(20)
    wrapper.vm.prevPage()
    expect(wrapper.vm.filters.offset).toBe(0)
    wrapper.vm.prevPage()
    expect(wrapper.vm.filters.offset).toBe(0)
  })

  it('formatUserDisplay compresses long emails and passes short ones through', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatUserDisplay({ email: 'a@b.com' })).toBe('a@b.com')
    expect(wrapper.vm.formatUserDisplay({})).toBe('-')
    const long = wrapper.vm.formatUserDisplay({
      email: 'a-very-long-local-part-indeed@example.com',
    })
    expect(long).toContain('…')
    expect(long.endsWith('@example.com')).toBe(true)
  })

  it('formatTime buckets recent timestamps and absolutes old ones', async () => {
    const wrapper = await mountView()
    const now = Date.now()
    expect(wrapper.vm.formatTime('')).toBe('-')
    expect(wrapper.vm.formatTime(new Date(now - 10 * 1000).toISOString())).toBe('just now')
    expect(wrapper.vm.formatTime(new Date(now - 5 * 60 * 1000).toISOString())).toBe('5m ago')
    expect(wrapper.vm.formatTime(new Date(now - 2 * 3600 * 1000).toISOString())).toBe('2h ago')
  })

  it('KPI cards filter by success and toggle back off', async () => {
    const wrapper = await mountView()
    const cards = wrapper.findAll('.dx-kpi.is-clickable')
    // Event Types counts distinct categories, not rows, so it stays inert.
    expect(cards).toHaveLength(3)

    await cards[1].trigger('click')
    expect(wrapper.vm.filters.success).toBe('true')
    expect(cards[1].attributes('aria-pressed')).toBe('true')
    expect(cards[1].classes()).toContain('is-active')

    await cards[1].trigger('click')
    expect(wrapper.vm.filters.success).toBe('')
    expect(cards[1].attributes('aria-pressed')).toBe('false')
  })

  it('KPI cards rewind the offset and refetch server-side', async () => {
    const wrapper = await mountView()
    const cards = wrapper.findAll('.dx-kpi.is-clickable')

    wrapper.vm.filters.offset = 20
    apiRequest.mockClear()
    await cards[2].trigger('click')
    await flushPromises()

    expect(wrapper.vm.filters.success).toBe('false')
    expect(wrapper.vm.filters.offset).toBe(0)
    const logUrl = apiRequest.mock.calls.map((c) => c[0]).find((u) => u.startsWith('/api/v1/audit/log?'))
    expect(logUrl).toContain('success=false')
    expect(logUrl).toContain('offset=0')

    // The total card is the all-sentinel: it clears the status filter again.
    await cards[0].trigger('click')
    expect(wrapper.vm.filters.success).toBe('')
    expect(cards[0].attributes('aria-pressed')).toBe('true')
  })

  it('persists the selected time range to localStorage', async () => {
    const wrapper = await mountView()
    wrapper.vm.filters.range = '30d'
    await flushPromises()
    expect(JSON.parse(localStorage.getItem('privycs:audit-time-range'))).toBe('30d')
  })
})
