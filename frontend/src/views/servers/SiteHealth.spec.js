// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import SiteHealth from './SiteHealth.vue'

// app-local module -- safe to vi.mock and reset each test.
const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'home', component: { template: '<div/>' } }]
  })
}

const childStubs = {
  AppListbox: { props: ['modelValue', 'options'], template: '<div class="stub-listbox" />' },
  AppTooltip: { template: '<div><slot /></div>' },
  AdaptiveTableBadge: { props: ['metadata'], template: '<div class="stub-badge" />' },
  SiteHealthRanking: { props: ['rankings', 'isLoading'], template: '<div class="stub-rank" />' },
  SiteLatencyChart: { props: ['history', 'timeRange'], template: '<div class="stub-chart" />' }
}

const rankingResponse = {
  agents: [
    { agent_id: 'agent-a', id: 'host-a', status: 'optimal', gateway_id: 'gw-1', latency_ms: 12.5 },
    { agent_id: 'agent-b', id: 'host-b', status: 'degraded', gateway_id: 'gw-1' }
  ]
}

async function mountView() {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(SiteHealth, {
    global: { plugins: [router], stubs: childStubs }
  })
  await flushPromises()
  return wrapper
}

describe('SiteHealth.vue', () => {
  beforeEach(() => {
    localStorage.clear()
    apiRequest.mockReset()
    apiRequest.mockImplementation((url) => {
      if (url.includes('/sites/health/ranking/all')) return Promise.resolve(rankingResponse)
      if (url.includes('/sites/latency/history')) {
        return Promise.resolve({ data_points: [{ ts: 1, latency_ms: 10 }], table_used: 'site_gateway_latency_1min' })
      }
      return Promise.resolve({})
    })
  })

  afterEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
  })

  it('loads the all-agents ranking on mount and defaults selection to "all"', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith(expect.stringContaining('/sites/health/ranking/all'))
    expect(wrapper.vm.allAgentsRanking).toHaveLength(2)
    expect(wrapper.vm.selectedAgent).toBe('all')
  })

  it('builds the agents dropdown list from the ranking response', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.agents.map(a => a.agent_id)).toEqual(['agent-a', 'agent-b'])
  })

  it('formatLatency renders microseconds, milliseconds, seconds and N/A', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatLatency(null)).toBe('N/A')
    expect(wrapper.vm.formatLatency(0.5)).toBe('500μs')
    expect(wrapper.vm.formatLatency(12.34)).toBe('12.3ms')
    expect(wrapper.vm.formatLatency(2500)).toBe('2.50s')
  })

  it('formatPercent renders one decimal place and N/A', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatPercent(undefined)).toBe('N/A')
    expect(wrapper.vm.formatPercent(42.567)).toBe('42.6%')
  })

  it('getTimeRangeMs maps known ranges and defaults to 1h', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.getTimeRangeMs('6h')).toBe(6 * 60 * 60 * 1000)
    expect(wrapper.vm.getTimeRangeMs('1w')).toBe(7 * 24 * 60 * 60 * 1000)
    expect(wrapper.vm.getTimeRangeMs('xx')).toBe(60 * 60 * 1000)
  })

  it('adaptiveMetadata derives the table type from the table used', async () => {
    const wrapper = await mountView()
    wrapper.vm.selectAgent('agent-a')
    await flushPromises()
    expect(wrapper.vm.adaptiveMetadata).toMatchObject({
      table_type: '1min',
      table_name: 'site_gateway_latency_1min'
    })
  })

  it('selectAgent loads that agent stats and latency history', async () => {
    const wrapper = await mountView()
    wrapper.vm.selectAgent('agent-a')
    await flushPromises()
    expect(wrapper.vm.agentStats.agent_id).toBe('agent-a')
    expect(wrapper.vm.latencyHistory).toHaveLength(1)
    expect(apiRequest).toHaveBeenCalledWith(expect.stringContaining('agent_id=agent-a'))
  })

  it('keeps ranking empty and does not throw when the API fails', async () => {
    apiRequest.mockReset()
    apiRequest.mockRejectedValue(new Error('boom'))
    const wrapper = await mountView()
    expect(wrapper.vm.allAgentsRanking).toEqual([])
    expect(wrapper.vm.agents).toEqual([])
  })
})
