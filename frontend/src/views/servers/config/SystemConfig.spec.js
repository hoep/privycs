// @vitest-environment jsdom
/**
 * SystemConfig — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted loads /api/v1/admin/agent/{serverId}/config + computes recommendation
 *   - sysctlOkCount / sysctlFailCount derive from parameterStatus
 *   - addSysctlParam / removeSysctlParam / clearSysctlParams mutate the sysctl list
 *   - loadProfileTemplate fills sysctl from the REAL sysctlProfiles util + expands
 *   - watch(expectedUserCount) auto-selects the recommended profile
 *   - resetConfiguration restores from originalConfig
 *
 * @/config/api.js is APP-LOCAL and mocked (allowed). The sysctlProfiles config is
 * NOT mocked — profile math asserted against the real module. Real useToast.
 * Heavy children (AppTooltip, NumberInput) + Teleport stubbed at mount scope.
 * Shared libs (@heroicons, vue) not mocked.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import SystemConfig from './SystemConfig.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

async function mountView() {
  const wrapper = mount(SystemConfig, {
    props: { serverId: 'agent-7' },
    global: {
      stubs: {
        AppTooltip: true,
        NumberInput: true,
        Teleport: true
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('SystemConfig.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ modules: [] })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads agent config on mount for the given serverId', async () => {
    await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/admin/agent/agent-7/config')
  })

  it('hydrates sysctl from system_config and metrics from security_metrics_config', async () => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({
      modules: [{
        module_name: 'system_config',
        desired_state: { sysctl: { 'net.ipv4.ip_forward': '1' } }
      }, {
        // the shape saveSecurityMetricsConfig writes
        module_name: 'security_metrics_config',
        desired_state: { enabled: false, interval_sec: 30 }
      }]
    })
    const wrapper = await mountView()
    expect(wrapper.vm.systemConfigData.sysctl).toEqual([{ key: 'net.ipv4.ip_forward', value: '1' }])
    expect(wrapper.vm.securityMetricsConfig.enabled).toBe(false)
    expect(wrapper.vm.securityMetricsConfig.interval_sec).toBe(30)
  })

  it('addSysctlParam / removeSysctlParam / clearSysctlParams mutate the list', async () => {
    const wrapper = await mountView()
    wrapper.vm.systemConfigData.sysctl = []
    wrapper.vm.addSysctlParam()
    expect(wrapper.vm.systemConfigData.sysctl).toEqual([{ key: '', value: '' }])
    expect(wrapper.vm.sysctlExpanded).toBe(true)
    wrapper.vm.systemConfigData.sysctl.push({ key: 'a', value: 'b' })
    wrapper.vm.removeSysctlParam(0)
    expect(wrapper.vm.systemConfigData.sysctl).toEqual([{ key: 'a', value: 'b' }])
    wrapper.vm.clearSysctlParams()
    expect(wrapper.vm.systemConfigData.sysctl).toEqual([])
  })

  it('sysctlOkCount / sysctlFailCount count parameterStatus entries', async () => {
    const wrapper = await mountView()
    wrapper.vm.parameterStatus = {
      'a': { status: 'success' },
      'b': { status: 'failed', error: 'x' },
      'c': { status: 'success' }
    }
    await flushPromises()
    expect(wrapper.vm.sysctlOkCount).toBe(2)
    expect(wrapper.vm.sysctlFailCount).toBe(1)
  })

  it('loadProfileTemplate fills sysctl from the real profile and expands', async () => {
    const wrapper = await mountView()
    wrapper.vm.selectedProfile = 'medium_scale'
    wrapper.vm.systemConfigData.sysctl = []
    wrapper.vm.sysctlExpanded = false
    wrapper.vm.loadProfileTemplate()
    await flushPromises()
    expect(wrapper.vm.systemConfigData.sysctl.length).toBeGreaterThan(0)
    expect(wrapper.vm.systemConfigData.sysctl[0]).toHaveProperty('key')
    expect(wrapper.vm.systemConfigData.sysctl[0]).toHaveProperty('value')
    expect(wrapper.vm.sysctlExpanded).toBe(true)
  })

  it('watching expectedUserCount auto-selects the recommended profile', async () => {
    const wrapper = await mountView()
    wrapper.vm.expectedUserCount = 50
    await flushPromises()
    expect(wrapper.vm.selectedProfile).toBe('small_scale')
    wrapper.vm.expectedUserCount = 1000
    await flushPromises()
    expect(wrapper.vm.selectedProfile).toBe('large_scale')
  })

  it('saves exactly the edited list, not the profile template', async () => {
    const wrapper = await mountView()
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ modules: [] })
    wrapper.vm.selectedProfile = 'medium_scale'
    wrapper.vm.systemConfigData.sysctl = [
      { key: 'net.ipv4.ip_forward', value: '1' },
      { key: '', value: '' }
    ]
    await wrapper.vm.saveConfiguration()
    const post = apiRequest.mock.calls.find(c => c[1]?.method === 'POST')
    expect(post[0]).toBe('/api/v1/admin/agent/agent-7/config/system_config')
    expect(post[1].data.desired_state.sysctl).toEqual({ 'net.ipv4.ip_forward': '1' })
  })

  it('refuses to save an empty list or a half-filled row', async () => {
    const wrapper = await mountView()
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ modules: [] })
    wrapper.vm.systemConfigData.sysctl = []
    await wrapper.vm.saveConfiguration()
    wrapper.vm.systemConfigData.sysctl = [{ key: 'vm.swappiness', value: '' }]
    await wrapper.vm.saveConfiguration()
    expect(apiRequest.mock.calls.some(c => c[1]?.method === 'POST')).toBe(false)
  })

  it('marks failed keys from a partial apply status message', async () => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({
      modules: [{
        module_name: 'system_config',
        status: 'applied',
        apply_status_message: 'failed to apply some parameters: vm.swappiness: exit status 1 (output: sysctl: permission denied on key "vm.swappiness"\n)',
        desired_state: { sysctl: { 'net.ipv4.ip_forward': '1', 'vm.swappiness': '10' } }
      }]
    })
    const wrapper = await mountView()
    expect(wrapper.vm.parameterStatus['vm.swappiness'].status).toBe('failed')
    expect(wrapper.vm.parameterStatus['net.ipv4.ip_forward'].status).toBe('success')
  })

  it('resetConfiguration does not share rows with originalConfig', async () => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({
      modules: [{ module_name: 'system_config', desired_state: { sysctl: { 'vm.swappiness': '10' } } }]
    })
    const wrapper = await mountView()
    wrapper.vm.systemConfigData.sysctl[0].value = '99'
    wrapper.vm.resetConfiguration()
    expect(wrapper.vm.systemConfigData.sysctl).toEqual([{ key: 'vm.swappiness', value: '10' }])
  })

  it('resetConfiguration restores sysctl + metrics from originalConfig', async () => {
    const wrapper = await mountView()
    wrapper.vm.originalConfig = {
      sysctl: [{ key: 'orig', value: '1' }],
      security_metrics_interval_sec: 15,
      metrics_collection_enabled: true
    }
    wrapper.vm.systemConfigData.sysctl = [{ key: 'dirty', value: '9' }]
    wrapper.vm.resetConfiguration()
    expect(wrapper.vm.systemConfigData.sysctl).toEqual([{ key: 'orig', value: '1' }])
    expect(wrapper.vm.securityMetricsConfig.interval_sec).toBe(15)
    expect(wrapper.vm.securityMetricsConfig.enabled).toBe(true)
  })
})
