// @vitest-environment jsdom
/**
 * DatabaseMaintenance — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted runs refreshData/fetchScheduledConfig/fetchAutovacuumConfig and
 *     starts a 3s setInterval poll (cleared on unmount)
 *   - totalPages / paginatedTables compute from dbHealth.tables + pageSize (20)
 *   - formatNumber / formatDuration / formatRelativeTime pure formatters
 *   - getOperationColors maps an operation+status to a token bundle
 *   - confirmVacuumFull / cancelVacuumFull toggle the modal flag
 *   - executeVacuumFull POSTs the vacuum endpoint with { full: true }
 *
 * @/config/api is APP-LOCAL and mocked (allowed). Real useToast composable.
 * Shared libs (@heroicons, vue) are NOT mocked. Fake timers are used so the
 * polling setInterval never fires real network calls; restored in afterEach.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import DatabaseMaintenance from './DatabaseMaintenance.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

function makeTables(n) {
  return Array.from({ length: n }, (_, i) => ({
    schema_name: 'public',
    table_name: `t${i}`,
    full_table_name: `public.t${i}`,
    total_size_bytes: 1024,
    total_size_human: '1 KB',
    live_tuples: 10,
    dead_tuples: 1,
    bloat_percent: 2,
    last_vacuum: null,
    last_autovacuum: null,
    last_analyze: null,
    last_autoanalyze: null
  }))
}

async function mountView() {
  const wrapper = mount(DatabaseMaintenance)
  await flushPromises()
  return wrapper
}

describe('DatabaseMaintenance.vue', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    apiRequest.mockReset()
    // generic resolver satisfies health/operations/scheduled/autovacuum shapes
    apiRequest.mockResolvedValue({ operations: {} })
  })

  afterEach(() => {
    vi.runOnlyPendingTimers()
    vi.useRealTimers()
    vi.clearAllMocks()
  })

  it('loads health, scheduled config and autovacuum on mount', async () => {
    await mountView()
    const urls = apiRequest.mock.calls.map(c => c[0])
    expect(urls).toContain('/api/v1/maintenance/db/health')
    expect(urls).toContain('/api/v1/maintenance/db/operations')
    expect(urls).toContain('/api/v1/maintenance/db/scheduled')
    expect(urls).toContain('/api/v1/maintenance/db/autovacuum')
  })

  it('paginates tables in pages of 20', async () => {
    const wrapper = await mountView()
    wrapper.vm.dbHealth = { tables: makeTables(45) }
    await flushPromises()
    expect(wrapper.vm.totalPages).toBe(3)
    expect(wrapper.vm.paginatedTables).toHaveLength(20)
    wrapper.vm.currentPage = 3
    await flushPromises()
    expect(wrapper.vm.paginatedTables).toHaveLength(5)
  })

  it('totalPages defaults to 1 and paginatedTables to [] without health data', async () => {
    const wrapper = await mountView()
    wrapper.vm.dbHealth = null
    await flushPromises()
    expect(wrapper.vm.totalPages).toBe(1)
    expect(wrapper.vm.paginatedTables).toEqual([])
  })

  it('formatDuration renders ms/seconds/minutes/hours buckets', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatDuration(null)).toBe('N/A')
    expect(wrapper.vm.formatDuration(500)).toBe('500ms')
    expect(wrapper.vm.formatDuration(5000)).toBe('5s')
    expect(wrapper.vm.formatDuration(65000)).toBe('1m 5s')
    expect(wrapper.vm.formatDuration(3_725_000)).toBe('1h 2m 5s')
  })

  it('formatRelativeTime handles past, future and just-now', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatRelativeTime('')).toBe('')
    const now = Date.now()
    expect(wrapper.vm.formatRelativeTime(new Date(now - 5 * 60000).toISOString())).toBe('5m ago')
    expect(wrapper.vm.formatRelativeTime(new Date(now - 3 * 3600000).toISOString())).toBe('3h ago')
    expect(wrapper.vm.formatRelativeTime(new Date(now + 30 * 60000).toISOString())).toBe('In 30m')
  })

  it('formatNumber uses Intl grouping', async () => {
    const wrapper = await mountView()
    // grouping separator varies by locale; assert the digits survive and a separator exists
    const out = wrapper.vm.formatNumber(1234567)
    expect(out.replace(/\D/g, '')).toBe('1234567')
    expect(out).not.toBe('1234567')
  })

  it('getOperationColors returns a known bundle and falls back to vacuum', async () => {
    const wrapper = await mountView()
    const vac = wrapper.vm.getOperationColors('vacuum', 'running')
    expect(vac).toHaveProperty('bg')
    expect(vac).toHaveProperty('text')
    expect(vac).toHaveProperty('spinner')
    const unknown = wrapper.vm.getOperationColors('does-not-exist', 'completed')
    expect(unknown).toEqual(wrapper.vm.getOperationColors('vacuum', 'completed'))
  })

  it('confirmVacuumFull / cancelVacuumFull toggle the modal and executeVacuumFull POSTs full', async () => {
    const wrapper = await mountView()
    wrapper.vm.confirmVacuumFull()
    expect(wrapper.vm.showVacuumFullConfirm).toBe(true)
    wrapper.vm.cancelVacuumFull()
    expect(wrapper.vm.showVacuumFullConfirm).toBe(false)

    apiRequest.mockClear()
    wrapper.vm.confirmVacuumFull()
    await wrapper.vm.executeVacuumFull()
    await flushPromises()
    expect(wrapper.vm.showVacuumFullConfirm).toBe(false)
    const vacuumCall = apiRequest.mock.calls.find(c => c[0] === '/api/v1/maintenance/db/vacuum')
    expect(vacuumCall).toBeTruthy()
    expect(JSON.parse(vacuumCall[1].body)).toMatchObject({ full: true })
  })
})
