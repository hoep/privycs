// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import ComplianceReporting from './ComplianceReporting.vue'

// app-local service modules are mockable (not shared libs)
const getComplianceSummary = vi.fn()
const listPolicies = vi.fn()
const setPostureInterval = vi.fn()
const getPostureInterval = vi.fn()
vi.mock('@/services/postureApi', () => ({
  getComplianceSummary: (...a) => getComplianceSummary(...a),
  listPolicies: (...a) => listPolicies(...a),
  setPostureInterval: (...a) => setPostureInterval(...a),
  getPostureInterval: (...a) => getPostureInterval(...a)
}))

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a)
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'home', component: { template: '<div/>' } }]
  })
}

async function mountView() {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(ComplianceReporting, {
    global: { plugins: [router] }
  })
  await flushPromises()
  return wrapper
}

describe('ComplianceReporting.vue', () => {
  beforeEach(() => {
    getComplianceSummary.mockReset()
    listPolicies.mockReset()
    setPostureInterval.mockReset()
    apiRequest.mockReset()
    getPostureInterval.mockReset().mockResolvedValue(300)
    getComplianceSummary.mockResolvedValue({ compliant: 3, non_compliant: 1, unknown: 0, total: 4 })
    listPolicies.mockResolvedValue([
      { id: 1, name: 'block-pol', action: 'block' },
      { id: 2, name: 'warn-pol', action: 'warn' }
    ])
    setPostureInterval.mockResolvedValue(undefined)
    apiRequest.mockResolvedValue({})
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads compliance summary and policies on mount', async () => {
    const wrapper = await mountView()
    expect(getComplianceSummary).toHaveBeenCalledTimes(1)
    expect(listPolicies).toHaveBeenCalledTimes(1)
    expect(wrapper.vm.summary.total).toBe(4)
    expect(wrapper.vm.policies).toHaveLength(2)
    expect(wrapper.vm.refreshing).toBe(false)
  })

  it('formatIntervalDisplay converts seconds to the right unit magnitude', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatIntervalDisplay(45)).toBe('45')
    expect(wrapper.vm.formatIntervalDisplay(300)).toBe('5')
    expect(wrapper.vm.formatIntervalDisplay(7200)).toBe('2')
  })

  it('postureIntervalUnit and trafficIntervalUnit reflect the current interval scale', async () => {
    const wrapper = await mountView()
    wrapper.vm.postureInterval = 300
    wrapper.vm.trafficInterval = 30
    await flushPromises()
    expect(wrapper.vm.postureIntervalUnit).toBe('minutes')
    expect(wrapper.vm.trafficIntervalUnit).toBe('seconds')
    wrapper.vm.postureInterval = 3600
    await flushPromises()
    expect(wrapper.vm.postureIntervalUnit).toBe('hours')
  })

  it('actionBadgeClass returns distinct classes per action', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.actionBadgeClass('warn')).toContain('warning')
    expect(wrapper.vm.actionBadgeClass('block')).toContain('error')
    expect(wrapper.vm.actionBadgeClass('quarantine')).toContain('primary')
    expect(wrapper.vm.actionBadgeClass('other')).toContain('text-text-secondary')
  })

  it('setPostureInterval updates reactive interval on success', async () => {
    const wrapper = await mountView()
    setPostureInterval.mockResolvedValueOnce(undefined)
    await wrapper.vm.setPostureInterval(600)
    expect(setPostureInterval).toHaveBeenLastCalledWith(600)
    expect(wrapper.vm.postureInterval).toBe(600)
    expect(wrapper.vm.customPosture).toBe(600)
  })

  it('setPostureInterval leaves the interval unchanged when the API rejects', async () => {
    const wrapper = await mountView()
    const before = wrapper.vm.postureInterval
    setPostureInterval.mockRejectedValueOnce(new Error('nope'))
    await wrapper.vm.setPostureInterval(1800)
    expect(wrapper.vm.postureInterval).toBe(before)
  })

  it('setTrafficInterval PUTs the interval and updates state', async () => {
    const wrapper = await mountView()
    apiRequest.mockResolvedValueOnce({})
    await wrapper.vm.setTrafficInterval(120)
    const [url, opts] = apiRequest.mock.calls.at(-1)
    expect(url).toBe('/api/v1/traffic-flows/config/interval')
    expect(opts.method).toBe('PUT')
    expect(JSON.parse(opts.body)).toEqual({ interval_seconds: 120 })
    expect(wrapper.vm.trafficInterval).toBe(120)
  })

  it('fetchData toggles refreshing and repopulates summary + policies', async () => {
    const wrapper = await mountView()
    getComplianceSummary.mockResolvedValueOnce({ compliant: 9, non_compliant: 0, unknown: 1, total: 10 })
    listPolicies.mockResolvedValueOnce([{ id: 5, name: 'x', action: 'quarantine' }])
    await wrapper.vm.fetchData()
    expect(wrapper.vm.summary.total).toBe(10)
    expect(wrapper.vm.policies).toHaveLength(1)
    expect(wrapper.vm.refreshing).toBe(false)
  })

  it('shows the stored intervals, not the built-in defaults', async () => {
    getPostureInterval.mockResolvedValueOnce(1800)
    apiRequest.mockImplementation(async (url) => url === '/api/v1/traffic-flows/config/interval' ? { interval: 120 } : {})
    const wrapper = await mountView()
    expect(wrapper.vm.postureInterval).toBe(1800)
    expect(wrapper.vm.customPosture).toBe(1800)
    expect(wrapper.vm.trafficInterval).toBe(120)
  })

  it('keeps the compliance status when the intervals cannot be loaded', async () => {
    getPostureInterval.mockRejectedValueOnce(new Error('boom'))
    const wrapper = await mountView()
    expect(wrapper.vm.summary.total).toBe(4)
  })
})
