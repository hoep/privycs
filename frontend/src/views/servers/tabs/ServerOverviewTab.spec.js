// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { ref } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import ServerOverviewTab from './ServerOverviewTab.vue'

// app-local module -- safe to vi.mock and reset each test.
const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

// useTheme is app-local; mocking it avoids pulling in the uiTheme Pinia store
// (which reaches for window.matchMedia on setup). The tab only reads isDark.
vi.mock('@/composables/useTheme', () => ({
  useTheme: () => ({ isDark: ref(false) })
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'home', component: { template: '<div/>' } }]
  })
}

// Chart children use echarts internally -> stub at mount scope.
const childStubs = {
  AgentSysChart: { props: ['cpu', 'memory'], template: '<div class="stub-sys" />' },
  AgentTrafficChart: { props: ['rx', 'tx'], template: '<div class="stub-traffic" />' }
}

const sysHistory = {
  success: true,
  data: [
    {
      cpu_usage_percent: 11.1, memory_used_percent: 22.2,
      system_uptime_seconds: 90061, system_load_avg_1m: 0.5, system_load_avg_5m: 0.6,
      system_load_avg_15m: 0.7, system_processes: 120, os_name: 'Ubuntu', os_version: '24.04',
      kernel_version: '6.8.0', architecture: 'x86_64', cpu_model: 'Xeon', cpu_cores: 4,
      cpu_threads: 8, primary_interface: 'eth0', root_disk_usage_gb: 10, root_disk_total_gb: 50,
      disk_usage_percent: 20
    }
  ]
}
const netHistory = {
  success: true,
  data: [{ rx_bytes_per_sec: 2048, tx_bytes_per_sec: 1024 }]
}

async function mountView(serverId = 'agent-1', serverData = {}) {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(ServerOverviewTab, {
    props: { serverId, serverData },
    global: { plugins: [router], stubs: childStubs }
  })
  await flushPromises()
  return wrapper
}

describe('ServerOverviewTab.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockImplementation((url) => {
      if (url.includes('/system/history')) return Promise.resolve(sysHistory)
      if (url.includes('/network/history')) return Promise.resolve(netHistory)
      return Promise.resolve({})
    })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads system and network history on mount using the server id', async () => {
    await mountView('agent-77')
    expect(apiRequest).toHaveBeenCalledWith(expect.stringContaining('/api/v1/agents/agent-77/system/history'))
    expect(apiRequest).toHaveBeenCalledWith(expect.stringContaining('/api/v1/agents/agent-77/network/history'))
  })

  it('populates the cpu/memory and rx/tx history arrays from the API', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.cpuHistory).toEqual([11.1])
    expect(wrapper.vm.memoryHistory).toEqual([22.2])
    expect(wrapper.vm.rxHistory).toEqual([2048])
    expect(wrapper.vm.txHistory).toEqual([1024])
    expect(wrapper.vm.loading).toBe(false)
  })

  it('maps the latest datapoint into systemMetrics for display', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.systemMetrics.os_name).toBe('Ubuntu')
    expect(wrapper.vm.systemMetrics.cpu_cores).toBe(4)
    expect(wrapper.vm.systemMetrics.primary_interface).toBe('eth0')
  })

  it('formatNumber formats with one decimal place', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatNumber(12)).toBe('12.0')
    expect(wrapper.vm.formatNumber(3.456)).toBe('3.5')
  })

  it('formatBytesPerSec scales units and handles zero', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatBytesPerSec(0)).toBe('0 B/s')
    expect(wrapper.vm.formatBytesPerSec(2048)).toBe('2.0 KB/s')
    expect(wrapper.vm.formatBytesPerSec(1024 * 1024)).toBe('1.0 MB/s')
  })

  it('formatUptime renders days/hours/minutes and N/A', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatUptime(0)).toBe('N/A')
    expect(wrapper.vm.formatUptime(90061)).toBe('1d 1h 1m')
    expect(wrapper.vm.formatUptime(3720)).toBe('1h 2m')
    expect(wrapper.vm.formatUptime(180)).toBe('3m')
  })

  it('rxHistoryNegative mirrors the rx history below zero', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.rxHistoryNegative).toEqual([-2048])
  })

  it('mounts the system and traffic chart stubs after load', async () => {
    const wrapper = await mountView()
    expect(wrapper.find('.stub-sys').exists()).toBe(true)
    expect(wrapper.find('.stub-traffic').exists()).toBe(true)
  })
})
