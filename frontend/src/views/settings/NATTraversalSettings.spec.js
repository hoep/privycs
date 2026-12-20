// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import NATTraversalSettings from './NATTraversalSettings.vue'

// app-local service module is mockable (not a shared lib)
const api = {
  getConfig: vi.fn(),
  updateConfig: vi.fn(),
  getStatus: vi.fn(),
  getSessions: vi.fn(),
  closeSession: vi.fn()
}
vi.mock('@/services/natTraversalApi', () => ({
  getConfig: (...a) => api.getConfig(...a),
  updateConfig: (...a) => api.updateConfig(...a),
  getStatus: (...a) => api.getStatus(...a),
  getSessions: (...a) => api.getSessions(...a),
  closeSession: (...a) => api.closeSession(...a)
}))

// app-local composable mocked to a spy so we don't assert on global toast state
const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast })
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'home', component: { template: '<div/>' } }]
  })
}

async function mountView() {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(NATTraversalSettings, {
    global: {
      plugins: [router],
      stubs: {
        AppSwitch: { props: ['modelValue'], template: '<div class="stub-switch" />' },
        NumberInput: { props: ['modelValue'], template: '<div class="stub-number" />' }
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('NATTraversalSettings.vue', () => {
  beforeEach(() => {
    Object.values(api).forEach(fn => fn.mockReset())
    showToast.mockReset()
    api.getConfig.mockResolvedValue({ stun_enabled: true, stun_port: 3478, turn_enabled: true })
    api.getStatus.mockResolvedValue({ running: true })
    api.getSessions.mockResolvedValue({ sessions: [{ id: 'sess-1' }, { id: 'sess-2' }] })
    api.updateConfig.mockResolvedValue({ stun_enabled: false, stun_port: 3478 })
    api.closeSession.mockResolvedValue(undefined)
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads config, status and sessions on mount', async () => {
    const wrapper = await mountView()
    expect(api.getConfig).toHaveBeenCalledTimes(1)
    expect(api.getStatus).toHaveBeenCalledTimes(1)
    expect(api.getSessions).toHaveBeenCalledTimes(1)
    expect(wrapper.vm.config.turn_enabled).toBe(true)
    expect(wrapper.vm.sessions).toHaveLength(2)
    expect(wrapper.vm.loading).toBe(false)
  })

  it('formatBytes scales to human-readable units', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatBytes(0)).toBe('0 B')
    expect(wrapper.vm.formatBytes(512)).toBe('512.0 B')
    expect(wrapper.vm.formatBytes(1024)).toBe('1.0 KB')
    expect(wrapper.vm.formatBytes(1048576)).toBe('1.0 MB')
  })

  it('formatUptime renders days/hours/minutes correctly', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatUptime(0)).toBe('-')
    expect(wrapper.vm.formatUptime(90)).toBe('1m')
    expect(wrapper.vm.formatUptime(3700)).toBe('1h 1m')
    expect(wrapper.vm.formatUptime(90000)).toBe('1d 1h')
  })

  it('formatNATType and formatMethod map known keys and fall back', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatNATType('full_cone')).toBe('Full Cone')
    expect(wrapper.vm.formatNATType('weird')).toBe('Unknown')
    expect(wrapper.vm.formatMethod('turn_relay')).toBe('TURN Relay')
    expect(wrapper.vm.formatMethod('')).toBe('-')
  })

  it('badge classes differ per NAT type and method', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.natTypeBadgeClass('full_cone')).toContain('success')
    expect(wrapper.vm.natTypeBadgeClass('symmetric')).toContain('error')
    expect(wrapper.vm.methodBadgeClass('direct')).toContain('success')
    expect(wrapper.vm.methodBadgeClass('tcp_tunnel')).toContain('error')
  })

  it('saveConfig sends mapped payload, applies result and refreshes status', async () => {
    const wrapper = await mountView()
    api.updateConfig.mockClear()
    api.getStatus.mockClear()
    api.updateConfig.mockResolvedValueOnce({ stun_enabled: false, stun_port: 3478, turn_external_ip: null })
    api.getStatus.mockResolvedValueOnce({ running: false })
    await wrapper.vm.saveConfig()
    expect(api.updateConfig).toHaveBeenCalledTimes(1)
    expect(wrapper.vm.config.stun_enabled).toBe(false)
    expect(api.getStatus).toHaveBeenCalledTimes(1)
    expect(showToast).toHaveBeenCalledWith('NAT traversal configuration saved', 'success')
    expect(wrapper.vm.saving).toBe(false)
  })

  it('saveConfig clears saving flag and toasts error on failure', async () => {
    const wrapper = await mountView()
    api.updateConfig.mockRejectedValueOnce(new Error('boom'))
    await wrapper.vm.saveConfig()
    expect(wrapper.vm.saving).toBe(false)
    expect(showToast).toHaveBeenCalledWith('Failed to save configuration', 'boom', 'error')
  })

  it('saveConfig reloads config and status after a failure (settings may be saved)', async () => {
    const wrapper = await mountView()
    api.getConfig.mockClear()
    api.getStatus.mockClear()
    api.updateConfig.mockRejectedValueOnce(new Error('Settings saved, but the STUN/TURN server could not start: port in use'))
    await wrapper.vm.saveConfig()
    expect(api.getConfig).toHaveBeenCalledTimes(1)
    expect(api.getStatus).toHaveBeenCalledTimes(1)
  })

  it('saveConfig shows the server warning and does not keep it in the form', async () => {
    const wrapper = await mountView()
    api.updateConfig.mockResolvedValueOnce({ stun_enabled: true, turn_tls_enabled: true, warning: 'TURN over TLS is not running: no certificate' })
    await wrapper.vm.saveConfig()
    expect(showToast).toHaveBeenCalledWith('Saved with a problem', 'TURN over TLS is not running: no certificate', 'warning')
    expect(wrapper.vm.config.warning).toBeUndefined()
  })

  it('saveConfig sends the TLS hostname and no bandwidth limit', async () => {
    const wrapper = await mountView()
    api.updateConfig.mockClear()
    wrapper.vm.config.turn_tls_hostname = 'turn.example.com'
    api.updateConfig.mockResolvedValueOnce({})
    await wrapper.vm.saveConfig()
    const body = api.updateConfig.mock.calls[0][0]
    expect(body.turn_tls_hostname).toBe('turn.example.com')
    expect('turn_max_relay_bandwidth_mbps' in body).toBe(false)
  })

  it('closeSession removes the session from the list', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.sessions.map(s => s.id)).toEqual(['sess-1', 'sess-2'])
    await wrapper.vm.closeSession('sess-1')
    expect(api.closeSession).toHaveBeenCalledWith('sess-1')
    expect(wrapper.vm.sessions.map(s => s.id)).toEqual(['sess-2'])
  })
})
