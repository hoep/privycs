// @vitest-environment jsdom
/**
 * SecurityEventsCard — unit tests
 *
 * The card loads a unified security-events feed and renders each event with a
 * severity-driven icon/badge class, a human reason (mapping raw system
 * event_types to labels), and a relative timestamp. The visible list is gated
 * by the selected time-range (`filteredEvents`). We mock only APP-LOCAL modules
 * (@/config/api and @/composables/useWebSocket) — never shared libraries — and
 * drive behavior through the rendered feed.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

// useWebSocket is an app-local composable: stub `on` to a no-op unsubscribe.
const wsOn = vi.fn(() => () => {})
vi.mock('@/composables/useWebSocket.js', () => ({
  useWebSocket: () => ({ on: wsOn }),
}))

import SecurityEventsCard from './SecurityEventsCard.vue'

function makeEvent(over = {}) {
  return {
    id: `e-${Math.random()}`,
    source: 'crowdsec',
    event_type: 'ban_created',
    ip: '203.0.113.5',
    severity: 'high',
    title: 'CrowdSec ban',
    timestamp: new Date().toISOString(),
    agent_id: 'agent-1',
    ...over,
  }
}

async function mountCard(events = []) {
  apiRequest.mockResolvedValue({ events })
  const wrapper = mount(SecurityEventsCard, {
    global: { stubs: { ShieldExclamationIcon: true, CheckCircleIcon: true } },
  })
  await flushPromises()
  return wrapper
}

describe('SecurityEventsCard', () => {
  beforeEach(() => {
    // Fake timers so the 30s auto-refresh interval never leaks into other files.
    vi.useFakeTimers({ shouldAdvanceTime: true })
    apiRequest.mockReset()
    wsOn.mockClear()
    localStorage.clear()
  })
  afterEach(() => {
    vi.clearAllTimers()
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  it('renders the empty state when the feed returns no events', async () => {
    const wrapper = await mountCard([])
    expect(wrapper.text()).toContain('No security events')
  })

  it('renders one feed row per event with its ip and severity label', async () => {
    const wrapper = await mountCard([
      makeEvent({ ip: '198.51.100.7', severity: 'critical' }),
    ])
    expect(wrapper.findAll('.dx-ev').length).toBe(1)
    expect(wrapper.text()).toContain('198.51.100.7')
    expect(wrapper.text()).toContain('critical')
  })

  it('maps critical/high severity to the "bad" icon class', async () => {
    const wrapper = await mountCard([makeEvent({ severity: 'high' })])
    expect(wrapper.find('.ei').classes()).toContain('bad')
    expect(wrapper.find('.sev').classes()).toContain('high')
  })

  it('maps medium severity to the "warn" class and low to "ok"/"low"', async () => {
    const med = await mountCard([makeEvent({ severity: 'medium' })])
    expect(med.find('.ei').classes()).toContain('warn')
    expect(med.find('.sev').classes()).toContain('warn')

    apiRequest.mockReset()
    const low = await mountCard([makeEvent({ severity: 'low' })])
    expect(low.find('.ei').classes()).toContain('ok')
    expect(low.find('.sev').classes()).toContain('low')
  })

  it('humanizes a system event_type via the SYSTEM_EVENT_LABELS map', async () => {
    const wrapper = await mountCard([
      makeEvent({ source: 'system', event_type: 'security_ban_created', title: 'raw_title' }),
    ])
    // reasonFor() maps the known system event_type to a friendly label.
    expect(wrapper.text()).toContain('IP banned')
    expect(wrapper.text()).not.toContain('raw_title')
  })

  it('falls back to the title for an unknown system event_type', async () => {
    const wrapper = await mountCard([
      makeEvent({ source: 'system', event_type: 'totally_unknown', title: 'Fallback Title' }),
    ])
    expect(wrapper.text()).toContain('Fallback Title')
  })

  it('filters out events outside the selected 1h range', async () => {
    const old = makeEvent({ ip: '10.0.0.9', timestamp: new Date(Date.now() - 2 * 3600000).toISOString() })
    const recent = makeEvent({ ip: '10.0.0.10', timestamp: new Date().toISOString() })
    const wrapper = await mountCard([old, recent])
    // Default range is 1h: only the recent event survives the filter.
    const text = wrapper.text()
    expect(text).toContain('10.0.0.10')
    expect(text).not.toContain('10.0.0.9')
  })

  it('renders a relative-time label for each event', async () => {
    const wrapper = await mountCard([
      makeEvent({ timestamp: new Date(Date.now() - 5000).toISOString() }),
    ])
    expect(wrapper.find('.when').text()).toMatch(/\d+s ago/)
  })

  it('says that the events could not be loaded when the API call rejects', async () => {
    apiRequest.mockRejectedValueOnce(new Error('boom'))
    const wrapper = mount(SecurityEventsCard, {
      global: { stubs: { ShieldExclamationIcon: true, CheckCircleIcon: true } },
    })
    await flushPromises()
    expect(wrapper.text()).toContain('could not be loaded')
    expect(wrapper.text()).not.toContain('No security events')
  })
})
