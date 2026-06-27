// @vitest-environment jsdom
/**
 * ConnectClientsView — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - connectPeers computed filters peers to peer_type === 'connect_client'
 *   - stats computed reports total / connected / disconnected
 *   - loadData fans out 3 apiRequest calls (Promise.allSettled), normalising
 *     array | {peers} | {data} | {tokens} response shapes, and toggles `loading`
 *   - loadConfig reads frontend.api_base_url into gatewayUrl
 *   - loadData survives a rejected request without throwing (allSettled)
 *
 * `@/config/api` (apiRequest) and `@/composables/useGeolocation` are APP-LOCAL
 * → vi.mock'd and reset per-test. The heavy ConnectClientsTab / GeolocationTooltip
 * children are pass-through stubs. No SHARED lib is mocked.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
const checkGeolocationStatus = vi.fn().mockResolvedValue(false)
const batchLookupIPs = vi.fn().mockResolvedValue(new Map())
const geolocationAvailable = { value: false }

vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))
vi.mock('@/composables/useGeolocation', () => ({
  useGeolocation: () => ({
    geolocationAvailable,
    checkGeolocationStatus: (...a) => checkGeolocationStatus(...a),
    batchLookupIPs: (...a) => batchLookupIPs(...a),
  }),
}))

import ConnectClientsView from './ConnectClientsView.vue'

const childStubs = {
  ConnectClientsTab: { name: 'ConnectClientsTab', template: '<div class="stub-tab" />' },
  GeolocationTooltip: { name: 'GeolocationTooltip', template: '<div class="stub-tooltip" />' },
}

// Default: every endpoint resolves to a benign empty-ish payload so the
// onMounted chain never throws.
function defaultApi(url) {
  if (url.includes('/peers')) return Promise.resolve([])
  if (url.includes('/interfaces')) return Promise.resolve([])
  if (url.includes('/enrollment-tokens')) return Promise.resolve({ tokens: [] })
  if (url.includes('/config/privycs')) return Promise.resolve({})
  return Promise.resolve({})
}

async function mountView() {
  const wrapper = mount(ConnectClientsView, {
    global: { stubs: childStubs },
  })
  await flushPromises()
  return wrapper
}

describe('ConnectClientsView', () => {
  beforeEach(() => {
    geolocationAvailable.value = false
    apiRequest.mockImplementation(defaultApi)
  })
  afterEach(() => {
    vi.clearAllMocks()
  })

  it('mounts and renders the header without throwing', async () => {
    const wrapper = await mountView()
    expect(wrapper.text()).toContain('Connect Clients')
    expect(wrapper.find('.stub-tab').exists()).toBe(true)
  })

  it('connectPeers filters peers down to connect_client type', async () => {
    apiRequest.mockImplementation((url) => {
      if (url.includes('/peers')) {
        return Promise.resolve([
          { id: 1, peer_type: 'connect_client', is_connected: true },
          { id: 2, peer_type: 'regular', is_connected: true },
          { id: 3, peer_type: 'connect_client', is_connected: false },
        ])
      }
      return defaultApi(url)
    })
    const wrapper = await mountView()
    expect(wrapper.vm.connectPeers.map((p) => p.id)).toEqual([1, 3])
  })

  it('stats computed reports total / connected / disconnected', async () => {
    apiRequest.mockImplementation((url) => {
      if (url.includes('/peers')) {
        return Promise.resolve([
          { id: 1, peer_type: 'connect_client', is_connected: true },
          { id: 2, peer_type: 'connect_client', is_connected: true },
          { id: 3, peer_type: 'connect_client', is_connected: false },
        ])
      }
      return defaultApi(url)
    })
    const wrapper = await mountView()
    expect(wrapper.vm.stats).toEqual({ total: 3, connected: 2, disconnected: 1 })
  })

  it('normalises a {peers}/{interfaces} object response shape', async () => {
    apiRequest.mockImplementation((url) => {
      if (url.includes('/peers')) {
        return Promise.resolve({ peers: [{ id: 9, peer_type: 'connect_client', is_connected: true }] })
      }
      if (url.includes('/interfaces')) {
        return Promise.resolve({ interfaces: [{ id: 'if0' }] })
      }
      return defaultApi(url)
    })
    const wrapper = await mountView()
    expect(wrapper.vm.connectPeers).toHaveLength(1)
    expect(wrapper.vm.interfaces).toEqual([{ id: 'if0' }])
  })

  it('loadConfig reads frontend.api_base_url into gatewayUrl', async () => {
    apiRequest.mockImplementation((url) => {
      if (url.includes('/config/privycs')) {
        return Promise.resolve({ frontend: { api_base_url: 'https://gw.example' } })
      }
      return defaultApi(url)
    })
    const wrapper = await mountView()
    expect(wrapper.vm.gatewayUrl).toBe('https://gw.example')
  })

  it('survives a rejected request without throwing and clears loading', async () => {
    apiRequest.mockImplementation((url) => {
      if (url.includes('/peers')) return Promise.reject(new Error('boom'))
      return defaultApi(url)
    })
    const wrapper = await mountView()
    expect(wrapper.vm.loading).toBe(false)
    // peers stayed empty -> stats are all zero, no crash
    expect(wrapper.vm.stats).toEqual({ total: 0, connected: 0, disconnected: 0 })
  })

  it('refreshData re-invokes the peers endpoint', async () => {
    const wrapper = await mountView()
    apiRequest.mockClear()
    await wrapper.vm.refreshData()
    await flushPromises()
    const calledPeers = apiRequest.mock.calls.some(([u]) => String(u).includes('/peers'))
    expect(calledPeers).toBe(true)
  })
})
