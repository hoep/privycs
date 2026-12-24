// @vitest-environment jsdom
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import NotificationsView from './NotificationsView.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...args) => apiRequest(...args) }))

const alert = { id: 1, severity: 'critical', category: 'vpn_changes', title: 'Interface down', message: 'wg0', resolved: false, created_at: '2026-12-24T10:00:00Z' }
const counts = [
  { severity: 'critical', category: 'vpn_changes', count: 70 },
  { severity: 'info', category: 'maintenance', count: 5 }
]
const deliveries = [
  { id: 'a', status: 'failed', channel: 'telegram', title: 'T1', message: 'm', error: 'timeout', user_email: 'a@example.org', created_at: '2026-12-24T10:00:00Z' },
  { id: 'b', status: 'sent', channel: 'pushover', title: 'T2', message: '<b>Site</b><br>back <script>x</script>', user_id: 'u2', created_at: '2026-12-24T10:00:00Z' }
]
const stubs = { AppListbox: { props: ['modelValue', 'options'], template: '<div class="pick" />' } }
const urls = () => apiRequest.mock.calls.map((c) => c[0])

async function open() {
  const w = mount(NotificationsView, { global: { stubs } })
  await flushPromises()
  return w
}

describe('NotificationsView', () => {
  beforeEach(() => {
    localStorage.clear()
    apiRequest.mockReset()
    apiRequest.mockImplementation((url) => {
      if (url.includes('/counts')) return Promise.resolve({ counts })
      if (url.includes('/deliveries')) return Promise.resolve({ deliveries, total: 2 })
      return Promise.resolve({ alerts: [alert] })
    })
  })

  it('lists the alerts and counts the pages over all of them', async () => {
    const w = await open()
    expect(w.text()).toContain('Interface down')
    expect(w.text()).toContain('VPN changes')
    expect(w.text()).toContain('of 75')
    await w.find('[aria-label="Older entries"]').trigger('click')
    await flushPromises()
    expect(urls().some((u) => u.includes('offset=50'))).toBe(true)
  })

  it('starts at the first page when the selection changes', async () => {
    const w = await open()
    await w.find('[aria-label="Older entries"]').trigger('click')
    await flushPromises()
    w.vm.severity = 'info'
    await flushPromises()
    expect(w.vm.offset).toBe(0)
    expect(w.vm.total).toBe(5)
    expect(urls().filter((u) => u.includes('/history?')).at(-1)).toContain('severity=info')
  })

  it('shows deliveries with the reason of a failure and without markup', async () => {
    const w = await open()
    await w.findAll('[role="tab"]')[1].trigger('click')
    await flushPromises()
    expect(w.text()).toContain('timeout')
    expect(w.text()).toContain('a@example.org')
    expect(w.text()).toContain('Site back')
    expect(w.text()).not.toContain('<b>')
    expect(w.find('td script').exists()).toBe(false)
  })

  it('does not present a failure as an empty list', async () => {
    apiRequest.mockRejectedValue(new Error('no answer'))
    const w = await open()
    expect(w.text()).toContain('could not be loaded')
    expect(w.text()).not.toContain('No alerts')
  })

  it('ignores a late answer to an older selection', async () => {
    const w = await open()
    let late
    apiRequest.mockImplementationOnce(() => new Promise((resolve) => { late = resolve }))
    w.vm.hours = 24
    await flushPromises()
    await w.findAll('[role="tab"]')[1].trigger('click')
    await flushPromises()
    late({ alerts: [alert] })
    await flushPromises()
    expect(w.text()).toContain('T1')
    expect(w.text()).not.toContain('Interface down')
  })
})
