// @vitest-environment jsdom
/**
 * Unit tests for ServerDetailView.vue (agent detail shell: header, KPI strip,
 * tab nav, decommission/delete lifecycle actions).
 *
 * Real memory router + real Pinia. App-local modules (@/config/api,
 * @/composables/useToast) are mocked; shared libs are NOT. The router-view
 * child and ConfirmationModal are stubbed so the test stays deterministic.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { createPinia } from 'pinia'

const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

const addToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ addToast })
}))

import ServerDetailView from './ServerDetailView.vue'

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/sites', name: 'sites', component: { template: '<div/>' } },
      {
        path: '/sites/:serverId/:tab?/:section?',
        name: 'detail',
        component: { template: '<div/>' }
      }
    ]
  })
}

const stubs = {
  ConfirmationModal: {
    props: ['isOpen', 'title', 'message', 'confirmText', 'cancelText', 'variant'],
    emits: ['confirm', 'cancel'],
    template: '<div class="stub-confirm" :data-open="isOpen" />'
  },
  RouterView: { template: '<div class="stub-rv" />' }
}

async function mountView(path = '/sites/agent-77/overview') {
  const router = makeRouter()
  router.push(path)
  await router.isReady()
  const wrapper = mount(ServerDetailView, {
    global: { plugins: [router, createPinia()], stubs }
  })
  await flushPromises()
  return { wrapper, router }
}

describe('ServerDetailView.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    addToast.mockReset()
    apiRequest.mockResolvedValue({
      agent: {
        agent_id: 'agent-77',
        agent_hostname: 'edge-node',
        public_ipv4: '203.0.113.7',
        public_ipv6: '2001:db8::7',
        public_fqdn: 'edge.example.test',
        endpoint_preference: 'ipv4',
        status: 'active'
      }
    })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('marks only Configuration on the IP rules page (/config/routing)', async () => {
    const { wrapper } = await mountView('/sites/agent-77/config/routing')
    expect(wrapper.findAll('.ag-tab.on').map(t => t.text())).toEqual(['Configuration'])
  })

  it('derives serverId from the route param and loads config on mount', async () => {
    const { wrapper } = await mountView('/sites/agent-77/overview')
    expect(wrapper.vm.serverId).toBe('agent-77')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/admin/agent/agent-77/config')
    expect(wrapper.vm.serverData.agent_hostname).toBe('edge-node')
    expect(wrapper.vm.loading).toBe(false)
  })

  it('renders the loaded hostname and KPI values', async () => {
    const { wrapper } = await mountView()
    const text = wrapper.text()
    expect(text).toContain('edge-node')
    expect(text).toContain('203.0.113.7')
    expect(text).toContain('edge.example.test')
  })

  it('keeps default serverData and stays unloaded when the API errors', async () => {
    apiRequest.mockRejectedValueOnce(new Error('boom'))
    const { wrapper } = await mountView()
    expect(wrapper.vm.serverData.agent_hostname).toBe('')
    expect(wrapper.vm.loading).toBe(false)
  })

  it('confirmDecommission posts and surfaces a success toast', async () => {
    const { wrapper } = await mountView()
    apiRequest.mockReset()
    apiRequest
      .mockResolvedValueOnce({ remaining_interfaces: { wireguard: 0, openvpn: 0, ipsec: 0 } })
      .mockResolvedValueOnce({ agent: { agent_hostname: 'edge-node', status: 'decommissioned' } })
    await wrapper.vm.confirmDecommission()
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith(
      '/api/v1/admin/agents/agent-77/decommission',
      { method: 'POST' }
    )
    expect(addToast).toHaveBeenCalledWith('Agent decommissioned successfully.', 'success')
    expect(wrapper.vm.showDecommissionConfirm).toBe(false)
    expect(wrapper.vm.actionLoading).toBe(false)
  })

  it('decommission warns when interfaces still remain', async () => {
    const { wrapper } = await mountView()
    apiRequest.mockReset()
    apiRequest
      .mockResolvedValueOnce({ remaining_interfaces: { wireguard: 1, openvpn: 2, ipsec: 0 } })
      .mockResolvedValueOnce({ agent: {} })
    await wrapper.vm.confirmDecommission()
    await flushPromises()
    expect(addToast).toHaveBeenCalledWith(
      expect.stringContaining('still owns 3 interface(s)'),
      'success'
    )
  })

  it('confirmDelete navigates back to /sites on success', async () => {
    const { wrapper, router } = await mountView()
    const push = vi.spyOn(router, 'push')
    apiRequest.mockReset()
    apiRequest.mockResolvedValueOnce({})
    await wrapper.vm.confirmDelete()
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/admin/agents/agent-77', { method: 'DELETE' })
    expect(addToast).toHaveBeenCalledWith('Agent deleted successfully.', 'success')
    expect(push).toHaveBeenCalledWith('/sites')
  })

  it('confirmDelete surfaces an error toast and does not navigate on failure', async () => {
    const { wrapper, router } = await mountView()
    const push = vi.spyOn(router, 'push')
    apiRequest.mockReset()
    apiRequest.mockRejectedValueOnce(new Error('still owns interfaces'))
    await wrapper.vm.confirmDelete()
    await flushPromises()
    expect(addToast).toHaveBeenCalledWith(
      expect.stringContaining('still owns interfaces'),
      'error'
    )
    expect(push).not.toHaveBeenCalled()
    expect(wrapper.vm.actionLoading).toBe(false)
  })

  it('handleEndpointConfigUpdate merges matching agent updates into serverData', async () => {
    const { wrapper } = await mountView()
    window.dispatchEvent(new CustomEvent('endpoint-config-updated', {
      detail: {
        agentId: 'agent-77',
        public_ipv4: '198.51.100.9',
        public_ipv6: '2001:db8::99',
        public_fqdn: 'new.example.test',
        endpoint_preference: 'ipv6'
      }
    }))
    await flushPromises()
    expect(wrapper.vm.serverData.public_ipv4).toBe('198.51.100.9')
    expect(wrapper.vm.serverData.endpoint_preference).toBe('ipv6')
    // hostname is preserved (merge, not replace)
    expect(wrapper.vm.serverData.agent_hostname).toBe('edge-node')
  })
})
