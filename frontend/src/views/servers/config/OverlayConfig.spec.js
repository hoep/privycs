// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import OverlayConfig from './OverlayConfig.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'home', component: { template: '<div/>' } },
      { path: '/s/:serverId', name: 'srv', component: { template: '<div/>' } }
    ]
  })
}

async function mountView(serverId = 'agent-1') {
  const router = makeRouter()
  router.push('/s/route-agent')
  await router.isReady()
  const wrapper = mount(OverlayConfig, {
    props: { serverId },
    global: {
      plugins: [router],
      stubs: {
        NumberInput: { props: ['modelValue'], template: '<input class="stub-num" />' }
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('OverlayConfig.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ overlay_config: { overlay_veth_base_subnet: '10.200.0.0/16', overlay_veth_prefix_length: 30 } })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads overlay config on mount using the serverId prop', async () => {
    await mountView('agent-55')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/agent/agent-55/overlay-config', { method: 'GET' })
  })

  it('falls back to the route param when no serverId prop is set', async () => {
    const router = makeRouter()
    router.push('/s/route-agent')
    await router.isReady()
    const wrapper = mount(OverlayConfig, {
      props: { serverId: '' },
      global: {
        plugins: [router],
        stubs: { NumberInput: { props: ['modelValue'], template: '<input/>' } }
      }
    })
    await flushPromises()
    expect(wrapper.vm.agentId).toBe('route-agent')
  })

  it('calculatedSubnets computes 2^(veth-base) subnets', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.overlay_veth_base_subnet = '10.200.0.0/16'
    wrapper.vm.config.overlay_veth_prefix_length = 30
    await flushPromises()
    // 2^(30-16) = 16384
    expect(wrapper.vm.calculatedSubnets).toBe('16,384 subnets')
  })

  it('calculatedSubnets reports invalid configuration when veth <= base', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.overlay_veth_base_subnet = '10.200.0.0/30'
    wrapper.vm.config.overlay_veth_prefix_length = 30
    await flushPromises()
    expect(wrapper.vm.calculatedSubnets).toBe('Invalid configuration')
  })

  it('exampleVethIPs derives the first two host IPs from the base subnet', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.overlay_veth_base_subnet = '10.200.0.0/16'
    await flushPromises()
    expect(wrapper.vm.exampleVethIPs).toBe('10.200.1.1 / 10.200.1.2')
  })

  it('resetConfig restores the default subnet and prefix', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.overlay_veth_base_subnet = '10.99.0.0/16'
    wrapper.vm.config.overlay_veth_prefix_length = 28
    wrapper.vm.resetConfig()
    expect(wrapper.vm.config.overlay_veth_base_subnet).toBe('10.200.0.0/16')
    expect(wrapper.vm.config.overlay_veth_prefix_length).toBe(30)
  })

  it('saveConfig PUTs the current config and clears the saving flag', async () => {
    const wrapper = await mountView('agent-9')
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({})
    await wrapper.vm.saveConfig()
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/agent/agent-9/overlay-config')
    expect(opts.method).toBe('PUT')
    expect(opts.data.overlay_veth_prefix_length).toBe(30)
    expect(wrapper.vm.isSaving).toBe(false)
    expect(wrapper.vm.messageType).toBe('success')
    // Existing exits are not touched by a change (no namespace rebuild).
    expect(wrapper.vm.message).toContain('existing exits keep their subnets')
  })

  it('saveConfig shows an error message when the request rejects', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockRejectedValueOnce(new Error('save failed'))
    await wrapper.vm.saveConfig()
    expect(wrapper.vm.messageType).toBe('error')
    expect(wrapper.vm.message).toBe('save failed')
  })
})
