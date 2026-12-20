// @vitest-environment jsdom
// System Config: General and Network saves send only the editable keys and
// ask before changes that take the console or the agents off the gateway.
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { createPinia, setActivePinia } from 'pinia'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a),
  buildApiUrl: (p) => p
}))
const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: (...a) => showToast(...a) }) }))
const showConfirm = vi.fn()
vi.mock('@/composables/useDialog', () => ({ useDialog: () => ({ showConfirm: (...a) => showConfirm(...a) }) }))
vi.mock('@/composables/useTheme', () => ({ useTheme: () => ({ isDark: { value: false }, toggleTheme: () => {} }) }))

import UnifiedSettingsView from './UnifiedSettingsView.vue'

const stored = {
  system_config: { domain: 'example.com', hostname: 'h1' },
  gateway: { host: '127.0.0.1', port: 8090, cors_origins: ['https://app.example.com'] },
  frontend: { api_base_url: 'https://app.example.com', host: '0.0.0.0', port: 3000 },
  database: {}
}

async function mountView() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/settings/system', component: UnifiedSettingsView, meta: { defaultTab: 'system' } }]
  })
  router.push('/settings/system')
  await router.isReady()
  const wrapper = mount(UnifiedSettingsView, {
    global: {
      plugins: [router],
      stubs: { SSLConfiguration: true, AutoUpdateSettings: true, AppListbox: true, AppSwitch: true, AppColorPicker: true, AppTooltip: true }
    }
  })
  await flushPromises()
  return wrapper
}

function lastCall(url) {
  const calls = apiRequest.mock.calls.filter(([u]) => u === url)
  return calls.length ? JSON.parse(calls[calls.length - 1][1].body) : null
}

describe('UnifiedSettingsView System Config', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    apiRequest.mockReset()
    showToast.mockReset()
    showConfirm.mockReset()
    apiRequest.mockImplementation(async (url) => {
      if (url === '/api/v1/config/privycs') return { success: true, config: JSON.parse(JSON.stringify(stored)) }
      return { success: true }
    })
  })

  it('shows no fields that have no effect', async () => {
    const wrapper = await mountView()
    const text = wrapper.text()
    for (const gone of ['Environment', 'Hostname', 'Production Domain', 'Frontend Port', 'Frontend Host', 'WebSocket URL']) {
      expect(text).not.toContain(gone)
    }
    expect(text).toContain('Domain')
    expect(text).toContain('API Base URL')
  })

  it('a network save without listen-address change sends only the editable keys and asks nothing', async () => {
    const wrapper = await mountView()
    await wrapper.vm.saveNetworkSettings()
    expect(showConfirm).not.toHaveBeenCalled()
    expect(lastCall('/api/v1/config/privycs/network')).toEqual({
      gateway: { host: '127.0.0.1', port: 8090 },
      frontend: { api_base_url: 'https://app.example.com' }
    })
  })

  it('a changed gateway port asks first; cancel sends nothing', async () => {
    const wrapper = await mountView()
    wrapper.vm.systemConfig.gateway.port = 8091
    showConfirm.mockResolvedValueOnce(false)
    await wrapper.vm.saveNetworkSettings()
    expect(showConfirm).toHaveBeenCalledTimes(1)
    expect(lastCall('/api/v1/config/privycs/network')).toBeNull()
  })

  it('a changed domain asks first and sends only the domain', async () => {
    const wrapper = await mountView()
    wrapper.vm.systemConfig.system_config.domain = 'New.example.org'
    showConfirm.mockResolvedValueOnce(true)
    await wrapper.vm.saveSystemSettings()
    expect(showConfirm).toHaveBeenCalledTimes(1)
    expect(lastCall('/api/v1/config/privycs/system')).toEqual({ system_config: { domain: 'new.example.org' } })
  })

  it('shows the server error message', async () => {
    const wrapper = await mountView()
    apiRequest.mockImplementation(async (url) => {
      if (url === '/api/v1/config/privycs/network') throw new Error('gateway port must be between 1 and 65535')
      return { success: true, config: stored }
    })
    await wrapper.vm.saveNetworkSettings()
    expect(showToast).toHaveBeenCalledWith('Save failed', 'gateway port must be between 1 and 65535', 'error')
  })
})
