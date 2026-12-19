// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import ServerLogsTab from './ServerLogsTab.vue'

// app-local API module is mockable (not a shared lib)
const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...a) => apiRequest(...a)
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'home', component: { template: '<div/>' } }]
  })
}

function makeLogs(n, level = 'INFO') {
  return Array.from({ length: n }, (_, i) => ({
    timestamp: '2026-01-01T10:00:00Z',
    level,
    message: `message ${i}`,
    component: 'comp',
    source: 'src'
  }))
}

let wrapper

async function mountView(serverId = 'agent-7') {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  wrapper = mount(ServerLogsTab, {
    props: { serverId, serverData: {} },
    global: {
      plugins: [router],
      stubs: {
        AppListbox: { props: ['modelValue', 'options'], template: '<div class="stub-listbox" />' }
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('ServerLogsTab.vue', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ logs: makeLogs(3) })
  })

  afterEach(() => {
    if (wrapper) wrapper.unmount()
    wrapper = null
    vi.clearAllTimers()
    vi.useRealTimers()
    vi.clearAllMocks()
  })

  it('loads logs on mount with agent id and time range params', async () => {
    const w = await mountView('agent-42')
    const url = apiRequest.mock.calls[0][0]
    expect(url).toContain('/api/v1/agents/logs?')
    expect(url).toContain('agent_id=agent-42')
    expect(url).toContain('time_range=1h')
    expect(w.vm.logs).toHaveLength(3)
    expect(w.vm.loading).toBe(false)
  })

  it('builds the level filter options including an All Levels entry', async () => {
    const w = await mountView()
    expect(w.vm.levelFilterOptions[0]).toEqual({ value: '', label: 'All Levels' })
    expect(w.vm.levelFilterOptions.map(o => o.value)).toContain('ERROR')
  })

  it('search goes to the server after a typing pause, from page 1', async () => {
    const w = await mountView()
    apiRequest.mockClear()
    w.vm.currentPage = 3
    w.vm.searchQuery = 'auth'
    w.vm.onSearchInput()
    expect(apiRequest).not.toHaveBeenCalled()
    vi.advanceTimersByTime(400)
    await flushPromises()
    const url = apiRequest.mock.calls[0][0]
    expect(url).toContain('search=auth')
    expect(url).toContain('offset=0')
    expect(w.vm.currentPage).toBe(1)
  })

  it('pages are fetched from the server with limit and offset', async () => {
    apiRequest.mockResolvedValue({ logs: makeLogs(50), total_count: 120 })
    const w = await mountView()
    expect(w.vm.totalPages).toBe(3)
    expect(w.vm.paginatedLogs).toHaveLength(50)
    apiRequest.mockClear()
    w.vm.goToPage(3)
    await flushPromises()
    expect(apiRequest.mock.calls[0][0]).toContain('limit=50')
    expect(apiRequest.mock.calls[0][0]).toContain('offset=100')
  })

  it('paginationRange inserts ellipsis for large page counts', async () => {
    apiRequest.mockResolvedValue({ logs: makeLogs(50), total_count: 500 })
    const w = await mountView()
    expect(w.vm.totalPages).toBe(10)
    w.vm.goToPage(5)
    await flushPromises()
    const range = w.vm.paginationRange
    expect(range[0]).toBe(1)
    expect(range.at(-1)).toBe(10)
    expect(range).toContain('...')
  })

  it('nextPage / prevPage / goToPage clamp to valid bounds', async () => {
    apiRequest.mockResolvedValue({ logs: makeLogs(50), total_count: 120 })
    const w = await mountView()
    w.vm.prevPage()
    expect(w.vm.currentPage).toBe(1)
    w.vm.nextPage()
    expect(w.vm.currentPage).toBe(2)
    w.vm.goToPage(99)
    expect(w.vm.currentPage).toBe(2)
    w.vm.goToPage(0)
    expect(w.vm.currentPage).toBe(2)
  })

  it('level counts and a capped total come from the server', async () => {
    apiRequest.mockResolvedValue({
      logs: makeLogs(50), total_count: 10000, total_capped: true,
      level_counts: { ERROR: 12, INFO: 9988 }
    })
    const w = await mountView()
    expect(w.vm.getLogCountByLevel('ERROR')).toBe(12)
    expect(w.vm.getLogCountByLevel('DEBUG')).toBe(0)
    expect(w.vm.rangeLabel).toContain('more than')
  })

  it('live refresh pauses on a later page and during a search', async () => {
    apiRequest.mockResolvedValue({ logs: makeLogs(50), total_count: 120 })
    const w = await mountView()
    w.vm.goToPage(2)
    await flushPromises()
    apiRequest.mockClear()
    vi.advanceTimersByTime(5000)
    await flushPromises()
    expect(apiRequest).not.toHaveBeenCalled()
    expect(w.vm.currentPage).toBe(2)
  })

  it('padLevel and level helpers produce stable aligned output', async () => {
    const w = await mountView()
    expect(w.vm.padLevel('INFO')).toBe('INFO   ')
    expect(w.vm.padLevel('')).toBe('       ')
    expect(w.vm.getLevelClass('ERROR')).toContain('error')
    expect(w.vm.getLevelColor('WARNING')).toBe('var(--warn-fg)')
    expect(w.vm.getLevelColor('INFO')).toBe('var(--fg-3)')
  })
})
