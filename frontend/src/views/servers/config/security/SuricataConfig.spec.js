// @vitest-environment jsdom
/**
 * SuricataConfig — unit tests
 *
 * Logic under test (read from source, src/views/servers/config/security/SuricataConfig.vue):
 *   - onMounted fetchStatus() pulls getSuricataStatus and merges status + config
 *   - updateTime computed bridges auto_update_hour/minute to a HH:MM string and clamps on set
 *   - serviceControl() calls controlSuricataService and clears the controlling flag
 *   - saveConfiguration() / saveAutoUpdate() persist via updateSuricataConfig
 *   - openDeploymentModal()/handleDeployed() drive the deployment-modal state
 *   - incrementThresholdCount/decrementThresholdCount/validateThresholdCount clamp 1..100
 *
 * Only the app-local @/services/suricataApi + @/composables/useWebSocket modules are mocked
 * (never a shared lib). A REAL memory vue-router is installed (the view calls useRoute()).
 * The WS `on` returns an unsubscribe fn. Heavy child components are shallow-stubbed.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

const getSuricataStatus = vi.fn()
const controlSuricataService = vi.fn()
const updateSuricataConfig = vi.fn()
vi.mock('@/services/suricataApi', () => ({
  getSuricataStatus: (...a) => getSuricataStatus(...a),
  controlSuricataService: (...a) => controlSuricataService(...a),
  updateSuricataConfig: (...a) => updateSuricataConfig(...a)
}))

const wsOn = vi.fn(() => () => {})
vi.mock('@/composables/useWebSocket', () => ({
  useWebSocket: () => ({ on: wsOn, connected: { value: false }, connect: vi.fn(), disconnect: vi.fn() })
}))

// apiRequest is used by a couple of update-check paths we don't exercise here.
const apiRequest = vi.fn(() => Promise.resolve({}))
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

import SuricataConfig from './SuricataConfig.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', name: 'home', component: { template: '<div />' } }]
})

const stubs = {
  SuricataMetricCard: true, SuricataDeploymentModal: true, AppSwitch: true, AppTooltip: true
}

async function mountView(data = {}) {
  getSuricataStatus.mockResolvedValue({ status: 'success', data: { installed: true, mode: 'ips', ...data } })
  const wrapper = mount(SuricataConfig, {
    props: { serverId: 'agent-3' },
    global: { plugins: [router], stubs }
  })
  await flushPromises()
  return wrapper
}

describe('SuricataConfig.vue', () => {
  beforeEach(() => {
    getSuricataStatus.mockReset()
    controlSuricataService.mockReset()
    updateSuricataConfig.mockReset()
    wsOn.mockClear()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('fetches and merges Suricata status on mount', async () => {
    const wrapper = await mountView({ packets_per_second: 42 })
    expect(getSuricataStatus).toHaveBeenCalledWith('agent-3')
    expect(wrapper.vm.status.installed).toBe(true)
    expect(wrapper.vm.status.mode).toBe('ips')
    expect(wrapper.vm.status.packets_per_second).toBe(42)
    expect(wrapper.vm.isLoading).toBe(false)
  })

  it('merges a backend config block into the local config when present', async () => {
    const wrapper = await mountView({ config: { auto_ban_enabled: true, threshold_count: 7 } })
    expect(wrapper.vm.config.auto_ban_enabled).toBe(true)
    expect(wrapper.vm.config.threshold_count).toBe(7)
  })

  it('shows the excluded categories the backend returns, one per line', async () => {
    const wrapper = await mountView({ config: { auto_ban_excluded_categories: ['Misc activity', 'Not Suspicious Traffic'] } })
    expect(wrapper.vm.excludedCategoriesText).toBe('Misc activity\nNot Suspicious Traffic')
  })

  it('edits to the excluded categories reach the saved config as a trimmed list', async () => {
    const wrapper = await mountView()
    wrapper.vm.excludedCategoriesText = '  Misc activity \n\nNot Suspicious Traffic\n'
    await flushPromises()
    expect(wrapper.vm.config.auto_ban_excluded_categories).toEqual(['Misc activity', 'Not Suspicious Traffic'])

    updateSuricataConfig.mockResolvedValue({ status: 'success' })
    await wrapper.vm.saveConfiguration()
    expect(updateSuricataConfig).toHaveBeenCalledWith('agent-3', expect.objectContaining({
      auto_ban_excluded_categories: ['Misc activity', 'Not Suspicious Traffic']
    }))
  })

  it('clearing the excluded categories saves an empty list, not the defaults', async () => {
    const wrapper = await mountView()
    wrapper.vm.excludedCategoriesText = ''
    await flushPromises()
    expect(wrapper.vm.config.auto_ban_excluded_categories).toEqual([])
  })

  it('updateTime getter zero-pads hour and minute', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.auto_update_hour = 3
    wrapper.vm.config.auto_update_minute = 5
    await flushPromises()
    expect(wrapper.vm.updateTime).toBe('03:05')
  })

  it('updateTime setter parses and clamps HH:MM into hour/minute ints', async () => {
    const wrapper = await mountView()
    wrapper.vm.updateTime = '99:88'
    await flushPromises()
    expect(wrapper.vm.config.auto_update_hour).toBe(23)
    expect(wrapper.vm.config.auto_update_minute).toBe(59)
  })

  it('serviceControl calls the service API and clears the controlling flag', async () => {
    const wrapper = await mountView()
    controlSuricataService.mockResolvedValue({ status: 'success' })
    await wrapper.vm.serviceControl('restart')
    await flushPromises()
    expect(controlSuricataService).toHaveBeenCalledWith('agent-3', 'restart')
    expect(wrapper.vm.isControlling).toBe(false)
  })

  it('saveConfiguration / saveAutoUpdate persist via updateSuricataConfig', async () => {
    const wrapper = await mountView()
    updateSuricataConfig.mockResolvedValue({ status: 'success' })
    await wrapper.vm.saveConfiguration()
    await flushPromises()
    expect(updateSuricataConfig).toHaveBeenCalledWith('agent-3', wrapper.vm.config)
    expect(wrapper.vm.isSaving).toBe(false)

    updateSuricataConfig.mockClear()
    await wrapper.vm.saveAutoUpdate()
    await flushPromises()
    expect(updateSuricataConfig).toHaveBeenCalledWith('agent-3', expect.objectContaining({
      auto_update_enabled: expect.anything(),
      auto_update_hour: expect.anything()
    }))
    expect(wrapper.vm.isSavingAutoUpdate).toBe(false)
  })

  it('openDeploymentModal / handleDeployed toggle the deployment-modal flag', async () => {
    const wrapper = await mountView()
    wrapper.vm.openDeploymentModal()
    expect(wrapper.vm.showDeploymentModal).toBe(true)
    wrapper.vm.handleDeployed()
    expect(wrapper.vm.showDeploymentModal).toBe(false)
  })

  it('threshold count helpers clamp between 1 and 100', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.threshold_count = 100
    wrapper.vm.incrementThresholdCount()
    expect(wrapper.vm.config.threshold_count).toBe(100) // capped
    wrapper.vm.config.threshold_count = 1
    wrapper.vm.decrementThresholdCount()
    expect(wrapper.vm.config.threshold_count).toBe(1)   // floored
    wrapper.vm.validateThresholdCount({ target: { value: '250' } })
    expect(wrapper.vm.config.threshold_count).toBe(100)
    wrapper.vm.validateThresholdCount({ target: { value: '-4' } })
    expect(wrapper.vm.config.threshold_count).toBe(1)
  })
})
