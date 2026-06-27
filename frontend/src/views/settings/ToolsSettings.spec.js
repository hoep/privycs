// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import ToolsSettings from './ToolsSettings.vue'

// app-local modules are mockable.
const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...a) => apiRequest(...a)
}))

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast })
}))

const lookupIP = vi.fn()
vi.mock('@/composables/useGeolocation', () => ({
  useGeolocation: () => ({ lookupIP })
}))

// complete geolocation shape so the result panel renders without TypeErrors
const geoResult = (over = {}) => ({
  ip: '1.2.3.4', country: 'AT', country_code: 'AT', city: 'Vienna',
  latitude: 48.21, longitude: 16.37, asn: 'AS1234', organization: 'Org', value: '', ...over
})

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
  const wrapper = mount(ToolsSettings, {
    global: {
      plugins: [router],
      stubs: {
        FlagIcon: { props: ['code'], template: '<span class="stub-flag" />' }
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('ToolsSettings.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    showToast.mockReset()
    lookupIP.mockReset()
    apiRequest.mockResolvedValue({
      success: true,
      status: { installed: true, version: '20260101', last_update: '2026-01-01T00:00:00Z', file_size: 5242880 }
    })
    lookupIP.mockResolvedValue(geoResult())
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads geolocation status on mount and maps fields', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/admin/geolocation/status', { method: 'GET' })
    expect(wrapper.vm.geolocationStatus.installed).toBe(true)
    expect(wrapper.vm.geolocationStatus.version).toBe('20260101')
    expect(wrapper.vm.geolocationStatus.fileSize).toBe(5242880)
  })

  it('formatFileSize converts bytes to MB and handles empty', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatFileSize(0)).toBe('N/A')
    expect(wrapper.vm.formatFileSize(1048576)).toBe('1.00 MB')
    expect(wrapper.vm.formatFileSize(5242880)).toBe('5.00 MB')
  })

  it('formatDate returns Never for null and a string otherwise', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatDate(null)).toBe('Never')
    expect(typeof wrapper.vm.formatDate('2026-01-01T00:00:00Z')).toBe('string')
    expect(wrapper.vm.formatDateShort(null)).toBe('Never')
  })

  it('checkForUpdates stores update info when an update is available', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({
      success: true, update_available: true, latest_version: '20260201', download_url: 'https://x.test/db'
    })
    await wrapper.vm.checkForUpdates()
    expect(wrapper.vm.updateInfo.updateAvailable).toBe(true)
    expect(wrapper.vm.updateInfo.latestVersion).toBe('20260201')
    expect(wrapper.vm.isCheckingUpdate).toBe(false)
    expect(showToast).toHaveBeenCalled()
  })

  it('deployGeolocation reloads status on success', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    apiRequest
      .mockResolvedValueOnce({ success: true, message: 'deployed' }) // deploy
      .mockResolvedValueOnce({ success: true, status: { installed: true } }) // reload status
    await wrapper.vm.deployGeolocation()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/admin/geolocation/deploy', { method: 'POST' })
    expect(showToast).toHaveBeenCalledWith('Success', 'deployed', 'success', 4000)
    expect(wrapper.vm.isDeploying).toBe(false)
  })

  it('performLookup is a no-op when the input is empty', async () => {
    const wrapper = await mountView()
    lookupIP.mockClear()
    wrapper.vm.lookupIP = ''
    await wrapper.vm.performLookup()
    expect(lookupIP).not.toHaveBeenCalled()
  })

  it('performLookup stores the resolved geolocation result', async () => {
    const wrapper = await mountView()
    wrapper.vm.lookupIP = '1.2.3.4'
    lookupIP.mockResolvedValueOnce(geoResult({ country: 'DE', city: 'Berlin' }))
    await wrapper.vm.performLookup()
    expect(lookupIP).toHaveBeenCalledWith('1.2.3.4')
    expect(wrapper.vm.lookupResult.city).toBe('Berlin')
    expect(wrapper.vm.lookupError).toBe('')
    expect(wrapper.vm.isLookingUp).toBe(false)
  })

  it('performLookup sets an error when no data is found', async () => {
    const wrapper = await mountView()
    wrapper.vm.lookupIP = '9.9.9.9'
    lookupIP.mockResolvedValueOnce(null)
    await wrapper.vm.performLookup()
    expect(wrapper.vm.lookupResult).toBe(null)
    expect(wrapper.vm.lookupError).toContain('Could not find')
  })
})
