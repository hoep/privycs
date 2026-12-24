// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import AnalyticsView from './AnalyticsView.vue'

// app-local module -- safe to vi.mock and reset each test.
const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'home', component: { template: '<div/>' } },
      { path: '/analytics/:tab?', name: 'analytics', component: { template: '<div/>' } }
    ]
  })
}

const childStubs = {
  SecurityAnalyticsTab: { props: ['agents', 'selectedAgent'], template: '<div class="stub-sec" />' },
  NetworkAnalyticsTab: { props: ['agentId', 'agents', 'selectedAgent'], template: '<div class="stub-net" />' },
  VpnAnalyticsTab: { props: ['agentId', 'agents', 'selectedAgent'], template: '<div class="stub-vpn" />' },
  PeerAnalyticsTab: { props: ['agentId', 'agents', 'selectedAgent'], template: '<div class="stub-peer" />' },
  FragmentationAnalyticsTab: { props: ['agentId', 'agents', 'selectedAgent'], template: '<div class="stub-frag" />' }
}

async function mountView(path = '/analytics/security') {
  const router = makeRouter()
  router.push(path)
  await router.isReady()
  const wrapper = mount(AnalyticsView, {
    global: { plugins: [router], stubs: childStubs }
  })
  await flushPromises()
  return { wrapper, router }
}

describe('AnalyticsView.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue([
      { id: 'agent-a', is_system_agent: false },
      { id: 'agent-b', is_system_agent: false }
    ])
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads agents on mount and selects the first one', async () => {
    const { wrapper } = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents')
    expect(wrapper.vm.agents).toHaveLength(2)
    expect(wrapper.vm.selectedAgent).toBe('agent-a')
    expect(wrapper.vm.isLoading).toBe(false)
  })

  it('filters out system pseudo-agents from the agent list', async () => {
    apiRequest.mockResolvedValueOnce([
      { id: 'privycs-system', is_system_agent: true },
      { id: 'system-agent', is_system_agent: false },
      { id: 'real-1', is_system_agent: false }
    ])
    const { wrapper } = await mountView()
    expect(wrapper.vm.agents.map(a => a.id)).toEqual(['real-1'])
  })

  it('derives the active tab from the route path segment', async () => {
    const { wrapper } = await mountView('/analytics/vpn')
    expect(wrapper.vm.activeTab).toBe('vpn')
  })

  it('falls back to security for an unknown path segment', async () => {
    const { wrapper } = await mountView('/analytics/nope')
    expect(wrapper.vm.activeTab).toBe('security')
  })

  it('navigates the router when activeTab changes', async () => {
    const { wrapper, router } = await mountView()
    wrapper.vm.activeTab = 'peers'
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/analytics/peers')
  })

  it('handleAgentChange updates the selected agent', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.handleAgentChange('agent-b')
    expect(wrapper.vm.selectedAgent).toBe('agent-b')
  })

  it('a refresh keeps the selected site and tells the tabs to load', async () => {
    const { wrapper } = await mountView()
    const other = wrapper.vm.agents[wrapper.vm.agents.length - 1].id
    wrapper.vm.handleAgentChange(other)
    const before = wrapper.vm.refreshToken
    await wrapper.vm.refreshData()
    expect(wrapper.vm.selectedAgent).toBe(other)
    expect(wrapper.vm.refreshToken).toBe(before + 1)
  })

  it('refreshData reloads agents and clears the refreshing flag', async () => {
    const { wrapper } = await mountView()
    apiRequest.mockClear()
    await wrapper.vm.refreshData()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents')
    expect(wrapper.vm.isRefreshing).toBe(false)
  })

  it('keeps an empty agent list when the API call fails', async () => {
    apiRequest.mockReset()
    apiRequest.mockRejectedValue(new Error('down'))
    const { wrapper } = await mountView()
    expect(wrapper.vm.agents).toEqual([])
    expect(wrapper.vm.selectedAgent).toBeNull()
  })
})
