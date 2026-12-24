// @vitest-environment jsdom
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { flushPromises, shallowMount } from '@vue/test-utils'

const apiRequest = vi.fn()
const chart = { setOption: vi.fn(), dispose: vi.fn(), resize: vi.fn() }
vi.mock('echarts', () => ({ init: () => chart, registerMap: vi.fn() }))
vi.mock('@/config/api', () => ({ apiRequest: (...args) => apiRequest(...args) }))
vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { useTheme: () => ({ isDark: ref(false) }) }
})
vi.mock('@/composables/useChartTheme', async () => {
  const { ref } = await import('vue')
  return { useChartTheme: () => ({ tooltipColors: ref({}) }) }
})
vi.mock('@/stores/chartTheme', () => ({ useChartThemeStore: () => ({ getSemanticColor: () => '#000000' }) }))
vi.mock('@/composables/useGeolocation', () => ({
  useGeolocation: () => ({
    batchLookupIPs: async (ips) => new Map(ips.map((ip, n) => [ip, { longitude: n, latitude: n }]))
  })
}))

import GeoMap from './GeoMap.vue'

const observers = []
let map, wrapper
beforeEach(async () => {
  observers.length = 0
  Object.values(chart).forEach(f => f.mockReset())
  vi.stubGlobal('ResizeObserver', class {
    constructor (callback) { observers.push(callback) }
    observe () {}
    disconnect () {}
  })
  vi.stubGlobal('fetch', async () => ({ ok: true, json: async () => ({}) }))
  map = [{ country: 'Japan', country_code: 'JP', latitude: 35, longitude: 139, count: 7, unique_ips: 2, agents: { b: 7 } }]
  apiRequest.mockReset().mockImplementation(async (url) => {
    if (url === '/api/servers') return [{ id: 'a', public_ip: '192.0.2.1' }, { id: 'b', public_ip: '192.0.2.2' }]
    if (map instanceof Error) throw map
    return { locations: map }
  })
  wrapper = shallowMount(GeoMap)
  await flushPromises()
})
afterEach(() => {
  wrapper.unmount()
  vi.unstubAllGlobals()
})

it('draws once the tab gives it a size, with vectors to the attacked site only', () => {
  expect(chart.setOption).not.toHaveBeenCalled()
  const element = wrapper.find('.geo-map').element
  Object.defineProperties(element, { offsetWidth: { value: 800 }, offsetHeight: { value: 500 } })
  observers[0]()
  const series = chart.setOption.mock.calls[0][0].series
  expect(series[1].data).toEqual([{ coords: [[139, 35], [1, 1]] }])
  expect([wrapper.vm.totalBans, wrapper.vm.uniqueIPs]).toEqual([7, 2])
})

it('asks the server for the range and the site', async () => {
  await wrapper.setProps({ selectedAgentId: 'b' })
  await wrapper.vm.selectDataType('alerts')
  await wrapper.vm.selectTimeRange('1y')
  expect(apiRequest.mock.calls.map(([url]) => url)).toContain('/api/v1/admin/security/attack-map?kind=alerts&range=1y&agent_id=b')
})

it('shows the reason when the map cannot be loaded', async () => {
  map = new Error('HTTP 503: The geolocation database is not installed')
  await wrapper.vm.selectTimeRange('1d')
  expect(wrapper.text()).toContain('The geolocation database is not installed')
})
