// @vitest-environment jsdom
/**
 * PortalDevices — unit tests
 *
 * Logic under test (read from source):
 *   - loadDevices() GETs /api/v1/self/devices and tolerates failure (empty list)
 *   - subtitle computed reflects loading / empty / singular-plural counts
 *   - confirmDelete() arms the delete target + modal
 *   - deleteDevice() DELETEs and removes the matching (id,type) row
 *   - downloadConfig() GETs the per-device config and builds a Blob download
 *
 * @/config/api is APP-LOCAL and mocked (allowed). Shared libs (@headlessui/vue,
 * vue) are NOT mocked. PortalShell / ProtocolLogo are stubbed mount-scoped.
 * URL.createObjectURL / revokeObjectURL and anchor.click are snapshotted +
 * restored around the download test.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import PortalDevices from './PortalDevices.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

// PortalShell statically imports '/privycs.png', which Vite cannot resolve
// under the coverage run's `--root src/`. Mock this APP-LOCAL component so the
// asset import never enters the transform graph (we render its slot only).
vi.mock('@/components/layout/PortalShell.vue', () => ({
  default: { name: 'PortalShell', template: '<div class="shell-stub"><slot /></div>' }
}))

// jsdom lacks ResizeObserver, which the real Headless-UI Dialog transition
// touches on open. Define it only when absent (idempotent, never overwrites).
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

const stubs = {
  ProtocolLogo: { props: ['protocol'], template: '<span class="logo-stub" />' }
}

const wgDevice = {
  id: 1, type: 'wireguard', name: 'Laptop', interface: 'wg0',
  agent: 'agent-1', allowed_ips: '10.0.0.2/32', is_connected: true
}
const ipsecDevice = {
  id: 2, type: 'ipsec', name: 'Phone', interface: 'ipsec0',
  agent: 'agent-1', allowed_ips: '10.0.0.3/32', is_connected: false
}

async function mountView() {
  const wrapper = mount(PortalDevices, { global: { stubs } })
  await flushPromises()
  return wrapper
}

describe('PortalDevices.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ devices: [wgDevice, ipsecDevice] })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads the self devices list on mount', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/self/devices')
    expect(wrapper.vm.devices).toHaveLength(2)
    expect(wrapper.vm.loading).toBe(false)
  })

  it('shows why the list could not be loaded instead of an empty one', async () => {
    apiRequest.mockReset()
    apiRequest.mockRejectedValueOnce(new Error('nope'))
    const wrapper = await mountView()
    expect(wrapper.text()).toContain('could not be loaded')
    expect(wrapper.text()).toContain('nope')
    expect(wrapper.text()).not.toContain('No devices assigned')
  })

  it('keeps the last list when a refresh fails', async () => {
    const wrapper = await mountView()
    apiRequest.mockRejectedValueOnce(new Error('nope'))
    await wrapper.vm.loadDevices()
    expect(wrapper.findAll('.pdev')).toHaveLength(2)
  })

  it('names the protocol of every device', async () => {
    apiRequest.mockResolvedValue({ devices: [
      { ...wgDevice, obfuscation_enabled: true }, { ...ipsecDevice, id: 3, type: 'openvpn', address: '10.8.0.4' }, ipsecDevice
    ] })
    const wrapper = await mountView()
    const text = wrapper.text()
    expect(text).toContain('AmneziaWG')
    expect(text).toContain('OpenVPN')
    expect(text).toContain('10.8.0.4')
    expect(wrapper.findAll('button.dl')).toHaveLength(3)
  })

  it('keeps the device and shows the reason when it was not removed', async () => {
    const wrapper = await mountView()
    wrapper.vm.confirmDelete(wgDevice)
    apiRequest.mockRejectedValueOnce(new Error('HTTP 502: The device was not removed: the site is offline'))
    await wrapper.vm.deleteDevice()
    expect(wrapper.vm.deleteError).toContain('the site is offline')
    expect(wrapper.vm.devices).toHaveLength(2)
  })

  it('downloads an IPSec profile for the chosen platform', async () => {
    const wrapper = await mountView()
    await wrapper.vm.openConfigModal(ipsecDevice)
    apiRequest.mockRejectedValueOnce(new Error('HTTP 404: Config not found'))
    await wrapper.vm.downloadIPSecProfile('android')
    expect(apiRequest).toHaveBeenLastCalledWith('/api/v1/connect/my-configs/ipsec-2?format=android', { responseType: 'blob' })
    expect(wrapper.vm.configError).toBe('Config not found')
  })

  it('subtitle pluralises the device count', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.subtitle).toContain('2 devices')
  })

  it('subtitle uses the singular form for exactly one device', async () => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValueOnce({ devices: [wgDevice] })
    const wrapper = await mountView()
    expect(wrapper.vm.subtitle).toContain('1 device')
    expect(wrapper.vm.subtitle).not.toContain('1 devices')
  })

  it('subtitle reports no devices for an empty list', async () => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValueOnce({ devices: [] })
    const wrapper = await mountView()
    expect(wrapper.vm.subtitle).toContain('No devices')
  })

  it('confirmDelete arms the modal target', async () => {
    const wrapper = await mountView()
    wrapper.vm.confirmDelete(ipsecDevice)
    expect(wrapper.vm.showDeleteConfirm).toBe(true)
    expect(wrapper.vm.deleteTarget.id).toBe(2)
  })

  it('deleteDevice DELETEs and drops the matching (id,type) row', async () => {
    const wrapper = await mountView()
    wrapper.vm.confirmDelete(wgDevice)
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({})
    await wrapper.vm.deleteDevice()
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/self/devices/1?type=wireguard')
    expect(opts.method).toBe('DELETE')
    expect(wrapper.vm.devices.find(d => d.id === 1)).toBeUndefined()
    expect(wrapper.vm.devices.find(d => d.id === 2)).toBeTruthy()
    expect(wrapper.vm.showDeleteConfirm).toBe(false)
  })

  it('opens the config modal (fetches the per-device config) and downloads it as a blob', async () => {
    const wrapper = await mountView()
    const origCreate = URL.createObjectURL
    const origRevoke = URL.revokeObjectURL
    URL.createObjectURL = vi.fn(() => 'blob:fake')
    URL.revokeObjectURL = vi.fn()
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    try {
      apiRequest.mockClear()
      apiRequest.mockResolvedValueOnce({ config: '[Interface]\nPrivateKey=x' })
      // Open modal -> fetches the config into configText (QR render is a no-op
      // in jsdom: the teleported canvas ref is null so renderDeviceQR bails).
      await wrapper.vm.openConfigModal(wgDevice)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/self/devices/1/config?type=wireguard')
      expect(wrapper.vm.configText).toContain('[Interface]')
      // Download button blob-downloads the fetched config.
      wrapper.vm.downloadConfigFile()
      expect(URL.createObjectURL).toHaveBeenCalled()
      expect(clickSpy).toHaveBeenCalled()
      expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:fake')
    } finally {
      URL.createObjectURL = origCreate
      URL.revokeObjectURL = origRevoke
      clickSpy.mockRestore()
    }
  })
})
