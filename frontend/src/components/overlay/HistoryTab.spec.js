// @vitest-environment jsdom
/**
 * HistoryTab — unit tests
 *
 * The tab loads an overlay event feed on mount and renders a timeline that
 * drives several pure presentational helpers off each event: a per-type icon
 * map, a fixed icon/badge accent class, a human label for the event type, and a
 * relative-time formatter (date-fns). The empty state shows "No events"; the
 * timeline draws a connector line for every row except the last.
 *
 * We mock ONLY the app-local @/config/api module so loadHistory resolves with
 * controllable data; the shared @heroicons/* and date-fns are real, and the
 * AppListbox child is stubbed via mount-scoped global.stubs (never vi.mock).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const apiState = vi.hoisted(() => ({ resolve: null, reject: null }))
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => {
    if (apiState.reject) return Promise.reject(apiState.reject)
    return Promise.resolve(apiState.resolve ?? { events: [] })
  },
}))

import HistoryTab from './HistoryTab.vue'

function ev(over = {}) {
  return {
    id: `e-${Math.random()}`,
    event_type: 'activated',
    provider_name: 'Acme Exit',
    details: 'now live',
    created_at: new Date(Date.now() - 8000).toISOString(),
    ...over,
  }
}

async function mountTab(events = [], over = {}) {
  apiState.resolve = over.resolve ?? { events }
  apiState.reject = over.reject ?? null
  const wrapper = mount(HistoryTab, {
    global: { stubs: { AppListbox: { template: '<div class="stub-listbox" />' } } },
  })
  await flushPromises()
  return wrapper
}

describe('HistoryTab', () => {
  beforeEach(() => { apiState.resolve = null; apiState.reject = null })
  afterEach(() => { vi.restoreAllMocks() })

  it('renders the empty state when the feed has no events', async () => {
    const wrapper = await mountTab([])
    expect(wrapper.text()).toContain('No events')
    expect(wrapper.text()).toContain('Events will appear here')
  })

  it('renders one timeline row per event with provider name and details', async () => {
    const wrapper = await mountTab([ev({ provider_name: 'Berlin', details: 'health up' })])
    expect(wrapper.findAll('li').length).toBe(1)
    expect(wrapper.text()).toContain('Berlin')
    expect(wrapper.text()).toContain('health up')
  })

  it('falls back to peer_name then "Unknown Provider" when provider_name is absent', async () => {
    const wrapper = await mountTab([
      ev({ provider_name: '', peer_name: 'peer-7' }),
      ev({ provider_name: '', peer_name: '' }),
    ])
    expect(wrapper.text()).toContain('peer-7')
    expect(wrapper.text()).toContain('Unknown Provider')
  })

  it('humanizes known event types and passes unknown types through verbatim', async () => {
    const wrapper = await mountTab([
      ev({ event_type: 'health_change' }),
      ev({ event_type: 'something_custom' }),
    ])
    expect(wrapper.text()).toContain('Health Change')
    expect(wrapper.text()).toContain('something_custom')
  })

  it('draws a connector line for every row except the last', async () => {
    const threeRows = await mountTab([ev(), ev(), ev()])
    // index !== last -> connector span rendered; expect rows-1 connectors.
    expect(threeRows.findAll('span.absolute').length).toBe(2)

    const oneRow = await mountTab([ev()])
    expect(oneRow.findAll('span.absolute').length).toBe(0)
  })

  it('renders an icon svg inside each event marker', async () => {
    const wrapper = await mountTab([ev({ event_type: 'rotated' })])
    expect(wrapper.find('li svg').exists()).toBe(true)
  })

  it('formats a recent created_at as a relative "... ago" label', async () => {
    const wrapper = await mountTab([ev({ created_at: new Date(Date.now() - 9000).toISOString() })])
    expect(wrapper.text()).toMatch(/ago/)
  })

  it('shows the empty state (not a crash) when the API rejects', async () => {
    const wrapper = await mountTab([], { reject: new Error('boom') })
    expect(wrapper.text()).toContain('No events')
  })
})
