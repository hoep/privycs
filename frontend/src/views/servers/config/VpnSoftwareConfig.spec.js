// @vitest-environment jsdom
/**
 * VpnSoftwareConfig — unit tests
 *
 * Logic under test (read from source, src/views/servers/config/VpnSoftwareConfig.vue):
 *   - onMounted refreshStatus() GETs the vpn-software/status endpoint and stores it
 *   - container detection (is_container) forces kernelModule install options off
 *   - formatVersion() extracts the version token per VPN type (wireguard/openvpn/strongswan)
 *   - installSoftware() POSTs install, appends terminal output, refreshes on success
 *   - installSoftware() failure surfaces an error and clears the per-software installing flag
 *   - enableService() / disableService() POST the matching endpoint and refresh on success
 *   - kernelInstallCmds expose ready-to-copy host install snippets
 *
 * Only the app-local @/config/api module is mocked (never a shared lib). A REAL memory
 * vue-router is installed. The real useToast composable is harmless. ProtocolLogo /
 * AppSwitch children are shallow-stubbed.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

import VpnSoftwareConfig from './VpnSoftwareConfig.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', name: 'home', component: { template: '<div />' } }]
})

const stubs = { ProtocolLogo: true, AppSwitch: true }

const STATUS = {
  is_container: false,
  wireguard: { installed: true, version: 'wireguard-tools v1.0.20210914', kernel_module: true, tools: true, service_running: true },
  amneziawg: { installed: false, kernel_module: false, tools: false },
  openvpn: { installed: true, version: 'OpenVPN 2.6.3 x86_64', service_running: false, service_enabled: false },
  strongswan: { installed: false, version: 'U5.9.6/K6.1', core: false }
}

async function mountView(status = STATUS) {
  apiRequest.mockResolvedValueOnce(status) // initial refreshStatus()
  const wrapper = mount(VpnSoftwareConfig, {
    props: { serverId: 'agent-9' },
    global: { plugins: [router], stubs }
  })
  await flushPromises()
  return wrapper
}

describe('VpnSoftwareConfig.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('fetches software status on mount', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith(
      '/api/v1/admin/agent/agent-9/vpn-software/status',
      { method: 'GET' }
    )
    expect(wrapper.vm.softwareStatus.openvpn.installed).toBe(true)
    expect(wrapper.vm.loading).toBe(false)
  })

  it('forces kernel-module options off when the agent is a container', async () => {
    const wrapper = await mountView({ ...STATUS, is_container: true })
    expect(wrapper.vm.installOptions.wireguard.kernelModule).toBe(false)
    expect(wrapper.vm.installOptions.amneziawg.kernelModule).toBe(false)
  })

  it('formatVersion extracts the version token per VPN type', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatVersion('wireguard-tools v1.0.20210914 - x', 'wireguard')).toBe('v1.0.20210914')
    expect(wrapper.vm.formatVersion('OpenVPN 2.6.3 x86_64', 'openvpn')).toBe('2.6.3')
    expect(wrapper.vm.formatVersion('U5.9.6/K6.1', 'strongswan')).toBe('U5.9.6')
    expect(wrapper.vm.formatVersion('', 'wireguard')).toBe('')
  })

  it('installSoftware posts, appends terminal output and refreshes on success', async () => {
    const wrapper = await mountView()
    apiRequest.mockReset()
    apiRequest.mockResolvedValueOnce({ success: true, output: 'done\n' }) // install
    apiRequest.mockResolvedValueOnce(STATUS)                              // refreshStatus
    await wrapper.vm.installSoftware('amneziawg')
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith(
      '/api/v1/admin/agent/agent-9/vpn-software/install',
      expect.objectContaining({ method: 'POST' })
    )
    expect(wrapper.vm.terminalOutput).toContain('done')
    expect(wrapper.vm.installing.amneziawg).toBe(false)
  })

  it('installSoftware failure surfaces an error and clears the installing flag', async () => {
    const wrapper = await mountView()
    apiRequest.mockReset()
    apiRequest.mockRejectedValueOnce(new Error('apt locked'))
    await wrapper.vm.installSoftware('openvpn')
    await flushPromises()
    expect(wrapper.vm.error).toBe('apt locked')
    expect(wrapper.vm.installing.openvpn).toBe(false)
  })

  it('enableService posts the enable endpoint and refreshes on success', async () => {
    const wrapper = await mountView()
    apiRequest.mockReset()
    apiRequest.mockResolvedValueOnce({ success: true }) // enable
    apiRequest.mockResolvedValueOnce(STATUS)            // refreshStatus
    await wrapper.vm.enableService('openvpn')
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith(
      '/api/v1/admin/agent/agent-9/vpn-software/enable',
      expect.objectContaining({ method: 'POST', data: { software: 'openvpn' } })
    )
    expect(wrapper.vm.enabling.openvpn).toBe(false)
  })

  it('disableService posts the disable endpoint', async () => {
    const wrapper = await mountView()
    apiRequest.mockReset()
    apiRequest.mockResolvedValueOnce({ success: true })
    apiRequest.mockResolvedValueOnce(STATUS)
    await wrapper.vm.disableService('strongswan')
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith(
      '/api/v1/admin/agent/agent-9/vpn-software/disable',
      expect.objectContaining({ method: 'POST', data: { software: 'strongswan' } })
    )
  })

  it('kernelInstallCmds expose host install snippets for both WG variants', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.kernelInstallCmds.wireguard).toContain('modprobe wireguard')
    expect(wrapper.vm.kernelInstallCmds.amneziawg).toContain('amneziawg-dkms')
  })
})
