// @vitest-environment jsdom
/**
 * AutoUpdateSettings — unit tests
 *
 * Logic under test (read from source):
 *   - loadConfig() GETs the auto-update config and maps it into the form,
 *     loadConnectedAgents() GETs the binary-update status (non-fatal)
 *   - canaryOptions computed always prepends the empty "no canary" sentinel
 *   - hasChanges computed diffs every editable field vs the loaded config
 *   - saveConfig() PUTs the form (JSON body) and toasts success
 *   - executeTriggerRollout() POSTs the trigger endpoint
 *   - formatTime() renders a timestamp and tolerates falsy/invalid input
 *
 * @/config/api and @/composables/useToast are APP-LOCAL and mocked (allowed).
 * Shared libs are not mocked. Heavy child UI components are stubbed.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import AutoUpdateSettings from './AutoUpdateSettings.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

const showSuccess = vi.fn()
const showError = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showSuccess, showError })
}))

const stubs = {
  ConfirmationModal: { props: ['isOpen'], template: '<div class="confirm-stub" />' },
  AppListbox: { props: ['modelValue', 'options'], template: '<div class="listbox-stub" />' },
  AppSwitch: { props: ['modelValue'], template: '<button class="switch-stub" />' },
  NumberInput: { props: ['modelValue'], template: '<input class="num-stub" />' }
}

const sampleConfig = {
  enabled: true,
  canary_agent_id: 'agent-A',
  canary_timeout_seconds: 120,
  stagger_seconds: 15,
  stop_on_failure: false,
  interval_seconds: 600,
  last_rollout_at: '2026-01-01T08:00:00Z',
  last_rollout_version: 'v0.9.0.16',
  last_rollout_succeeded: 3,
  last_rollout_failed: 0,
  last_rollout_skipped: 1,
  last_skipped_agent_ids: ['agent-X']
}

function routeConfig(url) {
  if (url === '/api/v1/admin/auto-update/config') {
    return Promise.resolve({ ...sampleConfig })
  }
  if (url === '/api/v1/admin/agents/binary-update/status') {
    return Promise.resolve({ agents: [{ agent_id: 'agent-B', agent_version: 'v1' }] })
  }
  return Promise.resolve({})
}

async function mountView() {
  apiRequest.mockImplementation(routeConfig)
  const wrapper = mount(AutoUpdateSettings, { global: { stubs } })
  await flushPromises()
  return wrapper
}

describe('AutoUpdateSettings.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    showSuccess.mockReset()
    showError.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads both the config and the connected-agents status on mount', async () => {
    await mountView()
    const urls = apiRequest.mock.calls.map(c => c[0])
    expect(urls).toContain('/api/v1/admin/auto-update/config')
    expect(urls).toContain('/api/v1/admin/agents/binary-update/status')
  })

  it('maps the loaded config into the form', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.form.enabled).toBe(true)
    expect(wrapper.vm.form.canary_agent_id).toBe('agent-A')
    expect(wrapper.vm.form.canary_timeout_seconds).toBe(120)
    expect(wrapper.vm.form.stagger_seconds).toBe(15)
    expect(wrapper.vm.form.stop_on_failure).toBe(false)
    expect(wrapper.vm.form.interval_seconds).toBe(600)
  })

  it('canaryOptions prepends the empty no-canary sentinel before connected agents', async () => {
    const wrapper = await mountView()
    const opts = wrapper.vm.canaryOptions
    expect(opts[0].value).toBe('')
    expect(opts.some(o => o.value === 'agent-B')).toBe(true)
  })

  it('hasChanges is false right after load and true after editing a field', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.hasChanges).toBe(false)
    wrapper.vm.form.stagger_seconds = 99
    await flushPromises()
    expect(wrapper.vm.hasChanges).toBe(true)
  })

  it('saveConfig PUTs the form as a JSON body and toasts success', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({ ...sampleConfig })
    wrapper.vm.form.enabled = false
    await wrapper.vm.saveConfig()
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/admin/auto-update/config')
    expect(opts.method).toBe('PUT')
    expect(JSON.parse(opts.body).enabled).toBe(false)
    expect(showSuccess).toHaveBeenCalled()
  })

  it('saveConfig surfaces an error toast when the PUT rejects', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockRejectedValueOnce(new Error('save failed'))
    await wrapper.vm.saveConfig()
    expect(showError).toHaveBeenCalledWith(expect.stringContaining('save failed'))
  })

  it('executeTriggerRollout POSTs the trigger endpoint and clears the confirm flag', async () => {
    const wrapper = await mountView()
    wrapper.vm.triggerRollout()
    expect(wrapper.vm.triggerConfirmOpen).toBe(true)
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({})
    await wrapper.vm.executeTriggerRollout()
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/admin/auto-update/trigger')
    expect(opts.method).toBe('POST')
    expect(wrapper.vm.triggerConfirmOpen).toBe(false)
    expect(wrapper.vm.triggering).toBe(false)
  })

  it('formatTime returns a dash for falsy input and a string for a valid timestamp', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatTime(null)).toBe('-')
    expect(typeof wrapper.vm.formatTime('2026-01-01T08:00:00Z')).toBe('string')
    expect(wrapper.vm.formatTime('2026-01-01T08:00:00Z')).not.toBe('-')
  })
})
