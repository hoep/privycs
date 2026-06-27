// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import HistoryConfig from './HistoryConfig.vue'

// app-local API module is mockable (not a shared lib)
const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a)
}))

// app-local composable mocked to a spy
const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast })
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'home', component: { template: '<div/>' } }]
  })
}

const sampleDrift = [
  { id: 1, drift_type: 'removed', resolved_at: '2026-01-01T10:00:00Z', resolution: 'auto_resolved' },
  { id: 2, drift_type: 'modified', resolved_at: null, resolution: '' },
  { id: 3, drift_type: 'added', resolved_at: '2026-01-02T10:00:00Z', resolution: 'reverted' }
]

async function mountView(serverId = 'agent-7') {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(HistoryConfig, {
    props: { serverId },
    global: {
      plugins: [router],
      stubs: {
        AppSwitch: { props: ['modelValue'], template: '<div class="stub-switch" />' }
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('HistoryConfig.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    showToast.mockReset()
    apiRequest.mockResolvedValue({ drift_items: sampleDrift })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads drift history on mount with include_resolved and the server id', async () => {
    const wrapper = await mountView('agent-99')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/admin/agent/agent-99/drift?include_resolved=true')
    expect(wrapper.vm.driftHistory).toHaveLength(3)
    expect(wrapper.vm.isLoading).toBe(false)
  })

  it('computes resolved / active / auto-resolved counts', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.resolvedCount).toBe(2)
    expect(wrapper.vm.activeCount).toBe(1)
    expect(wrapper.vm.autoResolvedCount).toBe(1)
  })

  it('filteredDriftHistory respects showResolved and showActive toggles', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.filteredDriftHistory).toHaveLength(3)
    wrapper.vm.showResolved = false
    await flushPromises()
    expect(wrapper.vm.filteredDriftHistory.map(d => d.id)).toEqual([2])
    wrapper.vm.showResolved = true
    wrapper.vm.showActive = false
    await flushPromises()
    expect(wrapper.vm.filteredDriftHistory.map(d => d.id)).toEqual([1, 3])
  })

  it('formatJSON handles null, strings and objects', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatJSON(null)).toBe('(none)')
    expect(wrapper.vm.formatJSON(undefined)).toBe('(none)')
    expect(wrapper.vm.formatJSON('plain')).toBe('plain')
    expect(wrapper.vm.formatJSON({ a: 1 })).toBe(JSON.stringify({ a: 1 }, null, 2))
  })

  it('formatDate returns Unknown for empty and a formatted string otherwise', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatDate('')).toBe('Unknown')
    expect(typeof wrapper.vm.formatDate('2026-01-01T10:00:00Z')).toBe('string')
    expect(wrapper.vm.formatDate('2026-01-01T10:00:00Z').length).toBeGreaterThan(0)
  })

  it('formatResolution and getResolutionClass map known keys and fall back', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatResolution('auto_resolved')).toBe('Auto-Resolved')
    expect(wrapper.vm.formatResolution('mystery')).toBe('mystery')
    expect(wrapper.vm.getResolutionClass('reverted')).toBe('hc-res-teal')
    expect(wrapper.vm.getResolutionClass('ignored')).toBe('hc-muted')
    expect(wrapper.vm.getResolutionClass('mystery')).toBe('hc-muted')
  })

  it('driftTypeClass distinguishes removed / modified / added', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.driftTypeClass('removed')).toBe('hc-type-removed')
    expect(wrapper.vm.driftTypeClass('modified')).toBe('hc-type-modified')
    expect(wrapper.vm.driftTypeClass('added')).toBe('hc-type-added')
  })

  it('viewDriftDetails selects a drift and refreshHistory reloads + toasts', async () => {
    const wrapper = await mountView()
    wrapper.vm.viewDriftDetails(sampleDrift[0])
    expect(wrapper.vm.selectedDrift).toEqual(sampleDrift[0])
    apiRequest.mockClear()
    await wrapper.vm.refreshHistory()
    expect(apiRequest).toHaveBeenCalledTimes(1)
    expect(showToast).toHaveBeenCalledWith('Drift history refreshed', 'info')
  })
})
