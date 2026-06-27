// @vitest-environment jsdom
/**
 * ProviderPoolTab — unit tests
 *
 * The tab merges WireGuard + OpenVPN providers into one list, then exposes
 * pure derived state (allProviders/filteredProviders/stats) plus a set of
 * presentation helpers (country-flag emoji, latency/health class maps,
 * relative "last check" formatting). We exercise that real wired behaviour
 * against the component instance.
 *
 * We mock ONLY the app-local API modules (@/services/overlayApi and the
 * apiRequest used in onMounted) so the network-free pure paths run in
 * isolation. The shared @headlessui/* / @heroicons/* and the echarts-backed
 * child are stubbed via mount-scoped global.stubs — never module-mocked.
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('@/services/overlayApi', () => ({
  default: {
    getProviders: vi.fn(() => Promise.resolve({ providers: [] })),
    activateProvider: vi.fn(() => Promise.resolve({})),
    healthCheckProvider: vi.fn(() => Promise.resolve({})),
    deleteProvider: vi.fn(() => Promise.resolve({})),
  },
}))

vi.mock('@/config/api', () => ({
  apiRequest: vi.fn(() => Promise.resolve({ providers: [] })),
}))

import ProviderPoolTab from './ProviderPoolTab.vue'

const stubs = {
  OverlayExitPointsGeoGraph: { template: '<div class="geo-stub" />' },
  AppListbox: { template: '<div><slot /></div>' },
  AppTooltip: { template: '<div><slot /></div>' },
  GlobeAltIcon: true,
  ShieldCheckIcon: true,
}

// Mount, then flush the onMounted loadProviders() promise so its empty-result
// assignment cannot clobber the data we seed afterwards.
async function mountTab() {
  const wrapper = mount(ProviderPoolTab, { global: { stubs } })
  await flushPromises()
  return wrapper
}

function seed(wrapper, { wg = [], ovpn = [] } = {}) {
  wrapper.vm.wireGuardProviders = wg
  wrapper.vm.openVPNProviders = ovpn
}

describe('ProviderPoolTab', () => {
  afterEach(() => { vi.restoreAllMocks() })

  it('tags each provider with its protocol type in allProviders', async () => {
    const wrapper = await mountTab()
    seed(wrapper, { wg: [{ id: 1, name: 'wg-a' }], ovpn: [{ id: 2, name: 'ov-a' }] })
    await wrapper.vm.$nextTick()
    const types = wrapper.vm.allProviders.map(p => p.type).sort()
    expect(types).toEqual(['openvpn', 'wireguard'])
  })

  it('filteredProviders matches a search term across name/endpoint fields', async () => {
    const wrapper = await mountTab()
    seed(wrapper, {
      wg: [{ id: 1, name: 'Berlin', endpoint: 'de.example' }],
      ovpn: [{ id: 2, name: 'Tokyo', server_hostname: 'jp.example' }],
    })
    wrapper.vm.filters.search = 'tokyo'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.filteredProviders.map(p => p.id)).toEqual([2])
  })

  it('filteredProviders narrows by protocol and health status filters', async () => {
    const wrapper = await mountTab()
    seed(wrapper, {
      wg: [{ id: 1, name: 'a', health_status: 'healthy' }],
      ovpn: [{ id: 2, name: 'b', health_status: 'degraded' }],
    })
    wrapper.vm.filters.protocol = 'wireguard'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.filteredProviders.map(p => p.id)).toEqual([1])

    wrapper.vm.filters.protocol = 'all'
    wrapper.vm.filters.status = 'degraded'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.filteredProviders.map(p => p.id)).toEqual([2])
  })

  it('stats aggregates totals, healthy counts and average latency', async () => {
    const wrapper = await mountTab()
    seed(wrapper, {
      wg: [{ id: 1, health_status: 'healthy', latency_ms: 40 }],
      ovpn: [
        { id: 2, health_status: 'healthy', latency_ms: 60 },
        { id: 3, health_status: 'degraded', latency_ms: 0 },
      ],
    })
    await wrapper.vm.$nextTick()
    const s = wrapper.vm.stats
    expect(s.total).toBe(3)
    expect(s.wireguard).toBe(1)
    expect(s.openvpn).toBe(2)
    expect(s.healthy).toBe(2)
    expect(s.wgHealthy).toBe(1)
    expect(s.ovpnHealthy).toBe(1)
    // Only the two providers with latency > 0 count: (40 + 60) / 2 = 50
    expect(s.avgLatency).toBe(50)
  })

  it('getCountryFlag converts a 2-letter ISO code to regional-indicator emoji', async () => {
    const wrapper = await mountTab()
    // US -> U+1F1FA U+1F1F8
    expect(wrapper.vm.getCountryFlag('us')).toBe('\u{1F1FA}\u{1F1F8}')
    expect(wrapper.vm.getCountryFlag('')).toBe('')
    expect(wrapper.vm.getCountryFlag('XYZ')).toBe('')
  })

  it('getLatencyColor buckets by threshold (medium token class for 150ms)', async () => {
    const wrapper = await mountTab()
    expect(wrapper.vm.getLatencyColor(40)).toContain('font-medium')
    expect(wrapper.vm.getLatencyColor(150)).toContain('warning')
    expect(wrapper.vm.getLatencyColor(300)).toContain('error')
  })

  it('health class helpers fall back to neutral surface tokens for unknown status', async () => {
    const wrapper = await mountTab()
    expect(wrapper.vm.getHealthClass('healthy')).toContain('success')
    expect(wrapper.vm.getHealthClass('mystery')).toContain('surface-tertiary')
    expect(wrapper.vm.getHealthDotClass('unhealthy')).toContain('error')
    expect(wrapper.vm.getHealthDotClass('mystery')).toContain('text-tertiary')
  })

  it('formatLastCheck renders relative buckets and "Never" for missing timestamps', async () => {
    const wrapper = await mountTab()
    expect(wrapper.vm.formatLastCheck(null)).toBe('Never')
    const now = Date.now()
    expect(wrapper.vm.formatLastCheck(new Date(now - 30 * 1000).toISOString())).toBe('Just now')
    expect(wrapper.vm.formatLastCheck(new Date(now - 5 * 60 * 1000).toISOString())).toBe('5m ago')
    expect(wrapper.vm.formatLastCheck(new Date(now - 3 * 3600 * 1000).toISOString())).toBe('3h ago')
    expect(wrapper.vm.formatLastCheck(new Date(now - 2 * 86400 * 1000).toISOString())).toBe('2d ago')
  })
})
