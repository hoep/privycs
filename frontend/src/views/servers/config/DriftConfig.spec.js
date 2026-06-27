// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import DriftConfig from './DriftConfig.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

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

const sampleDrift = {
  id: 5,
  drift_type: 'modified',
  resource_type: 'firewall_rule',
  resource_path: '/chains/INPUT/3',
  detected_at: '2026-01-01T10:00:00Z',
  expected_value: { port: 443 },
  actual_value: { port: 8443 },
  resolved_at: null
}

async function mountView(serverId = 'agent-1') {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(DriftConfig, {
    props: { serverId },
    global: {
      plugins: [router],
      stubs: {
        AppTooltip: { template: '<div><slot /></div>' }
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('DriftConfig.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    showToast.mockReset()
    apiRequest.mockResolvedValue({ drift_items: [] })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads drift items on mount with the agent id in the path', async () => {
    await mountView('agent-77')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/admin/agent/agent-77/drift')
  })

  it('filters out already-resolved drift items', async () => {
    apiRequest.mockResolvedValueOnce({
      drift_items: [sampleDrift, { ...sampleDrift, id: 6, resolved_at: '2026-01-02T00:00:00Z' }]
    })
    const wrapper = await mountView()
    expect(wrapper.vm.driftItems).toHaveLength(1)
    expect(wrapper.vm.driftItems[0].id).toBe(5)
  })

  it('surfaces a toast when loading fails', async () => {
    apiRequest.mockRejectedValueOnce(new Error('network down'))
    await mountView()
    expect(showToast).toHaveBeenCalledWith(expect.stringContaining('network down'), 'error')
  })

  it('driftTagLabel uppercases the type and defaults to MODIFIED', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.driftTagLabel('removed')).toBe('REMOVED')
    expect(wrapper.vm.driftTagLabel('')).toBe('MODIFIED')
  })

  it('formatJSON renders objects, strings and null', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatJSON({ a: 1 })).toContain('"a": 1')
    expect(wrapper.vm.formatJSON('hello')).toBe('hello')
    expect(wrapper.vm.formatJSON(null)).toBe('(none)')
  })

  it('formatDate handles empty and valid dates', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatDate('')).toBe('Unknown')
    expect(wrapper.vm.formatDate('2026-01-01T10:00:00Z')).not.toBe('Unknown')
  })

  it('resolveDrift POSTs the resolution then reloads and toasts success', async () => {
    apiRequest.mockResolvedValueOnce({ drift_items: [sampleDrift] })
    const wrapper = await mountView('agent-3')
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({}) // resolve call
    apiRequest.mockResolvedValueOnce({ drift_items: [] }) // reload
    await wrapper.vm.resolveDrift(5, 'reverted')
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/admin/agent/agent-3/drift/5/resolve')
    expect(opts.method).toBe('POST')
    expect(opts.data.resolution).toBe('reverted')
    expect(showToast).toHaveBeenCalledWith(expect.stringContaining('reverted'), 'success')
    expect(wrapper.vm.isResolving).toBeNull()
  })

  it('refreshDriftItems reloads and emits an info toast', async () => {
    const wrapper = await mountView()
    showToast.mockClear()
    await wrapper.vm.refreshDriftItems()
    expect(showToast).toHaveBeenCalledWith('Drift detection refreshed', 'info')
  })
})
