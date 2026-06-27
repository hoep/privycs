// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import AccessControlView from './AccessControlView.vue'

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'home', component: { template: '<div/>' } },
      { path: '/access-control/:tab?', name: 'acl', component: { template: '<div/>' } }
    ]
  })
}

// Heavy app-local tab children are stubbed at mount scope (not vi.mock'd).
const childStubs = {
  NetworkAccessMatrix: { template: '<div class="stub-nam" />' },
  FirewallRulesView: { template: '<div class="stub-fw" />' },
  AccessTopologyView: { template: '<div class="stub-topo" />' },
  DevicePostureTab: { template: '<div class="stub-dp" />' },
  TrafficFlowsTab: { template: '<div class="stub-tf" />' },
  ApiKeysTab: { template: '<div class="stub-ak" />' }
}

async function mountView(path = '/access-control/network-access') {
  const router = makeRouter()
  router.push(path)
  await router.isReady()
  const wrapper = mount(AccessControlView, {
    global: { plugins: [router], stubs: childStubs }
  })
  await flushPromises()
  return { wrapper, router }
}

describe('AccessControlView.vue', () => {
  beforeEach(() => {})
  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders the header and the six access tabs', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.text()).toContain('Access Control')
    expect(wrapper.vm.accessTabs).toHaveLength(6)
    const ids = wrapper.vm.accessTabs.map(t => t.id)
    expect(ids).toContain('firewall-rules')
    expect(ids).toContain('api-keys')
  })

  it('derives the active tab from the route path segment', async () => {
    const { wrapper } = await mountView('/access-control/firewall-rules')
    expect(wrapper.vm.activeTab).toBe('firewall-rules')
  })

  it('falls back to network-access for an unknown path segment', async () => {
    const { wrapper } = await mountView('/access-control/bogus')
    expect(wrapper.vm.activeTab).toBe('network-access')
  })

  it('navigates the router when activeTab changes', async () => {
    const { wrapper, router } = await mountView()
    wrapper.vm.activeTab = 'device-posture'
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/access-control/device-posture')
  })

  it('syncs activeTab back when the route path changes externally', async () => {
    const { wrapper, router } = await mountView()
    router.replace('/access-control/api-keys')
    await flushPromises()
    expect(wrapper.vm.activeTab).toBe('api-keys')
  })

  it('refreshAll toggles the isRefreshing flag around the async work', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.isRefreshing).toBe(false)
    const p = wrapper.vm.refreshAll()
    expect(wrapper.vm.isRefreshing).toBe(true)
    await p
    expect(wrapper.vm.isRefreshing).toBe(false)
  })

  it('clears the loading flag and mounts the active tab child after the load delay', async () => {
    const { wrapper } = await mountView()
    // onMounted awaits a short setTimeout before clearing isLoading; wait it out.
    await new Promise(resolve => setTimeout(resolve, 150))
    await flushPromises()
    expect(wrapper.vm.isLoading).toBe(false)
    expect(wrapper.find('.stub-nam').exists()).toBe(true)
  })
})
