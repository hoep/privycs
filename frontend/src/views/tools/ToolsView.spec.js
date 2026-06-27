// @vitest-environment jsdom
/**
 * ToolsView — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - activeTab initialises from route.params.tab, defaulting to 'subnet-calculator'
 *   - clicking a tab button updates activeTab and v-show toggles the panes
 *   - the watch(activeTab) drives router.replace('/tools/<tab>')
 *   - the watch(route.params.tab) syncs an external route change back into activeTab
 *
 * No SHARED lib is mocked. A REAL memory router is installed; the two heavy
 * async tab children (SubnetCalculator / MTUDiscovery) are pass-through stubs
 * so nothing async loads. route params are driven via router.push.
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import ToolsView from './ToolsView.vue'

const childStubs = {
  SubnetCalculatorContent: { name: 'SubnetCalculatorContent', template: '<div class="stub-subnet" />' },
  MTUDiscoveryView: { name: 'MTUDiscoveryView', template: '<div class="stub-mtu" />' },
}

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/tools/:tab?', name: 'tools', component: { template: '<div />' } },
    ],
  })
}

async function mountView(tab) {
  const router = makeRouter()
  router.push(tab ? `/tools/${tab}` : '/tools')
  await router.isReady()
  const wrapper = mount(ToolsView, {
    global: { plugins: [router], stubs: childStubs },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('ToolsView', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('defaults activeTab to subnet-calculator when no route param', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.activeTab).toBe('subnet-calculator')
  })

  it('initialises activeTab from the route param', async () => {
    const { wrapper } = await mountView('mtu-discovery')
    expect(wrapper.vm.activeTab).toBe('mtu-discovery')
  })

  it('renders both tab buttons in the nav', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.text()).toContain('Subnet Calculator')
    expect(wrapper.text()).toContain('MTU Discovery')
  })

  it('clicking the MTU tab switches activeTab', async () => {
    const { wrapper } = await mountView()
    const buttons = wrapper.findAll('button.tab')
    await buttons[1].trigger('click')
    expect(wrapper.vm.activeTab).toBe('mtu-discovery')
  })

  it('changing activeTab calls router.replace with the new path', async () => {
    const { wrapper, router } = await mountView()
    const replaceSpy = vi.spyOn(router, 'replace')
    wrapper.vm.activeTab = 'mtu-discovery'
    await flushPromises()
    expect(replaceSpy).toHaveBeenCalledWith('/tools/mtu-discovery')
  })

  it('an external route change syncs back into activeTab', async () => {
    const { wrapper, router } = await mountView()
    expect(wrapper.vm.activeTab).toBe('subnet-calculator')
    await router.push('/tools/mtu-discovery')
    await flushPromises()
    expect(wrapper.vm.activeTab).toBe('mtu-discovery')
  })

  it('marks the active tab button with the active class', async () => {
    const { wrapper } = await mountView('mtu-discovery')
    const buttons = wrapper.findAll('button.tab')
    expect(buttons[1].classes()).toContain('active')
    expect(buttons[0].classes()).not.toContain('active')
  })
})
