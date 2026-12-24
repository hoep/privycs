// @vitest-environment jsdom
/**
 * AlertsView: the server delivers one page and the counts; the page sends the
 * selected filter, ignores late answers and never shows a failed request as an
 * empty feed.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

let live
const unsubscribe = vi.fn()
vi.mock('@/composables/useWebSocket', () => ({
  useWebSocket: () => ({ connect: vi.fn(), on: (type, handler) => { live = handler; return unsubscribe } })
}))
const batchLookupIPs = vi.fn().mockResolvedValue(new Map())
vi.mock('@/composables/useGeolocation', () => ({
  useGeolocation: () => ({
    geolocationAvailable: { value: true }, checkGeolocationStatus: vi.fn().mockResolvedValue(true), batchLookupIPs
  })
}))

import AlertsView from './AlertsView.vue'

const alert = (n, more) => ({
  id: `s${n}`, source: 'suricata', agent_id: 'site-a', ip_address: '192.0.2.1', title: `Signature ${n}`, detail: 'Misc',
  severity: 'high', banned: false, events_count: 1, created_at: new Date().toISOString(), ...more
})
let page, counts
const requests = (kind) => apiRequest.mock.calls.map((c) => c[0]).filter((u) => u.includes('alert-feed') &&
  u.includes('view=counts') === (kind === 'counts')).map((u) => Object.fromEntries(new URL(u, 'http://x').searchParams))
const last = (kind) => requests(kind).at(-1)

let wrapper
const open = async () => {
  wrapper = mount(AlertsView, {
    global: {
      stubs: { Menu: true, MenuButton: true, MenuItem: true, MenuItems: true, FlagIcon: true, GeolocationTooltip: true },
      directives: { scrollHint: {} }
    }
  })
  await flushPromises()
}
const card = (name) => wrapper.findAll('.dx-kpi').find((c) => c.find('.l').text() === name)
const older = () => wrapper.find('[aria-label="Older alerts"]')

beforeEach(() => {
  localStorage.clear()
  vi.clearAllMocks()
  page = () => [alert(1), alert(2, { source: 'crowdsec', title: 'ssh-bf', severity: 'low', banned: true, events_count: 7 })]
  counts = () => ({ critical: 1, high: 60, medium: 1200, low: 5 })
  apiRequest.mockImplementation(async (url) => {
    if (url === '/api/servers') return [{ id: 'site-a' }]
    return url.includes('view=counts') ? { counts: counts() } : { alerts: page() }
  })
})
afterEach(() => {
  wrapper?.unmount()
  vi.useRealTimers()
})

describe('AlertsView', () => {
  it('shows the page and the counts of the server', async () => {
    await open()
    expect(last('page')).toEqual({ time_range: '1h', severity: 'critical,high,medium,low', limit: '50', offset: '0' })
    expect(card('Medium').find('.v').text()).toBe((1200).toLocaleString())
    expect(card('Total').find('.v').text()).toBe((1266).toLocaleString())
    const rows = wrapper.findAll('.ev-row')
    expect(rows).toHaveLength(2)
    expect(rows[0].text()).toContain('Suricata: Signature 1')
    expect(rows[0].find('.ev-blocked').exists()).toBe(false)
    expect(rows[1].text()).toMatch(/Banned.*7 events.*CrowdSec: ssh-bf/)
    expect(batchLookupIPs).toHaveBeenCalledWith(['192.0.2.1'])
  })

  it('goes back to the first page with every filter', async () => {
    await open()
    for (const change of [
      () => card('High').trigger('click'),
      () => wrapper.findAll('.sev-legend i')[2].trigger('click'),
      () => wrapper.findAll('.timeseg button')[2].trigger('click'),
      () => wrapper.vm.selectAgent('site-a')
    ]) {
      await older().trigger('click')
      await flushPromises()
      expect(last('page').offset).toBe('50')
      await change()
      await flushPromises()
      expect(last('page').offset).toBe('0')
    }
    expect(last('page')).toMatchObject({ time_range: '7d', agent_id: 'site-a', severity: 'high,medium' })
    expect(last('counts')).toEqual({ time_range: '7d', agent_id: 'site-a', view: 'counts' })
  })

  it('a card shows only its severity and a second click all again', async () => {
    await open()
    await card('High').trigger('click')
    await flushPromises()
    expect(last('page').severity).toBe('high')
    expect(wrapper.find('.feed-head').text()).toContain('60 Alerts')
    await card('High').trigger('click')
    await flushPromises()
    expect(last('page').severity).toBe('critical,high,medium,low')
  })

  it('switching off the last severity shows all', async () => {
    await open()
    await card('Low').trigger('click')
    await wrapper.findAll('.sev-legend i')[3].trigger('click')
    await flushPromises()
    expect(last('page').severity).toBe('critical,high,medium,low')
  })

  it('stops at the last page', async () => {
    await open()
    await card('High').trigger('click')
    await flushPromises()
    await older().trigger('click')
    await flushPromises()
    expect(older().attributes('disabled')).toBeDefined()
  })

  it('shows a failed request as a failure', async () => {
    page = () => { throw new Error('HTTP 500: database is down') }
    counts = page
    await open()
    expect(wrapper.text()).toContain('The alerts could not be loaded')
    expect(wrapper.text()).toContain('database is down')
    expect(wrapper.text()).not.toContain('No security alerts')
    expect(card('Total').find('.v').text()).toBe('–')
  })

  it('ignores a late answer to an older selection', async () => {
    await open()
    let answer
    apiRequest.mockImplementationOnce(() => new Promise((resolve) => { answer = resolve }))
    const first = wrapper.vm.showPage(2)
    page = () => [alert(9)]
    await card('High').trigger('click')
    await flushPromises()
    answer({ alerts: [alert(1), alert(2), alert(3)] })
    await first
    await flushPromises()
    expect(wrapper.findAll('.ev-row')).toHaveLength(1)
  })

  it('live alerts reload the first page once per pause and only for the selected site', async () => {
    await open()
    vi.useFakeTimers()
    const before = requests('page').length
    for (let i = 0; i < 20; i++) live({ agent_id: 'site-a' })
    await vi.advanceTimersByTimeAsync(5000)
    expect(requests('page').length).toBe(before + 1)
    expect(requests('counts').length).toBe(2)

    await wrapper.vm.selectAgent('site-a')
    live({ agent_id: 'site-b' })
    await vi.advanceTimersByTimeAsync(20000)
    expect(requests('page').length).toBe(before + 2)

    await wrapper.vm.showPage(2)
    live({ agent_id: 'site-a' })
    await vi.advanceTimersByTimeAsync(20000)
    expect(requests('page').length).toBe(before + 3)

    live({ agent_id: 'site-a' })
    wrapper.unmount()
    await vi.advanceTimersByTimeAsync(20000)
    expect(requests('page').length).toBe(before + 3)
    expect(unsubscribe).toHaveBeenCalled()
  })
})
