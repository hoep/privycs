// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import LoggingConfig from './LoggingConfig.vue'

// app-local API module is mockable per anti-flake rules (not a shared lib)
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

async function mountView(serverId = 'agent-42') {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(LoggingConfig, {
    props: { serverId },
    global: {
      plugins: [router],
      stubs: {
        AppListbox: { props: ['modelValue', 'options'], template: '<div class="stub-listbox" />' },
        AppSwitch: { props: ['modelValue'], template: '<div class="stub-switch" />' }
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('LoggingConfig.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ global_level: 'info', enable_remote_logging: true })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads log config on mount with the agent id in the query', async () => {
    apiRequest.mockResolvedValueOnce({ global_level: 'warning', enable_remote_logging: false })
    await mountView('agent-99')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/admin/agent/log-config?agent_id=agent-99')
  })

  it('maps loaded fields into reactive config', async () => {
    apiRequest.mockResolvedValueOnce({ global_level: 'error', enable_remote_logging: false })
    const wrapper = await mountView()
    expect(wrapper.vm.config.level).toBe('error')
    expect(wrapper.vm.config.enableRemote).toBe(false)
  })

  it('falls back to defaults when the API returns no level', async () => {
    apiRequest.mockResolvedValueOnce({})
    const wrapper = await mountView()
    expect(wrapper.vm.config.level).toBe('info')
    expect(wrapper.vm.config.enableRemote).toBe(true)
  })

  it('logLevelOptions exposes the four level values', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.logLevelOptions.map(o => o.value)).toEqual(['debug', 'info', 'warning', 'error'])
  })

  it('selectedLevelLabel reflects the current level', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.level = 'warning'
    await flushPromises()
    expect(wrapper.vm.selectedLevelLabel).toBe('Warning')
  })

  it('save POSTs the current config and toggles the saved flag', async () => {
    const wrapper = await mountView('agent-7')
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({})
    await wrapper.vm.save()
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/admin/agent/log-config')
    expect(opts.method).toBe('POST')
    expect(JSON.parse(opts.body)).toMatchObject({ agent_id: 'agent-7', global_level: 'info' })
    expect(wrapper.vm.saved).toBe(true)
    expect(wrapper.vm.saving).toBe(false)
  })

  it('clears the saving flag even when save rejects', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockRejectedValueOnce(new Error('boom'))
    await wrapper.vm.save()
    expect(wrapper.vm.saving).toBe(false)
    expect(wrapper.vm.saved).toBe(false)
  })

  it('shows the reason when save fails', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockRejectedValueOnce(new Error('HTTP 409: Site is offline'))
    await wrapper.vm.save()
    await wrapper.vm.$nextTick()
    expect(wrapper.find('[data-test="log-config-error"]').text()).toBe('Site is offline')
  })
})
