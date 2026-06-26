// @vitest-environment jsdom
/**
 * LiveActivityCard — unit tests
 *
 * The card loads an activity feed and renders each row with a human message
 * (getActivityMessage), a severity/event-driven icon color class
 * (getActivityColor -> ok/bad/warn), an interface display (getInterfaceDisplay)
 * and a relative timestamp (getRelativeTime). We mock only APP-LOCAL modules
 * (@/config/api, @/composables/useWebSocket) — never shared libraries — and
 * drive the pure display logic through the rendered feed.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({ apiRequest: (...a) => apiRequest(...a) }))

const wsOn = vi.fn(() => () => {})
vi.mock('@/composables/useWebSocket.js', () => ({
  useWebSocket: () => ({ connected: { value: false }, connect: vi.fn(), disconnect: vi.fn(), on: wsOn }),
}))

import LiveActivityCard from './LiveActivityCard.vue'

function makeEvent(over = {}) {
  return {
    id: `db-${Math.random()}`,
    type: 'system',
    event_type: 'gateway_started',
    interface_name: '',
    timestamp: new Date().toISOString(),
    ...over,
  }
}

async function mountCard(events = []) {
  apiRequest.mockResolvedValue({ status: 'success', events })
  const wrapper = mount(LiveActivityCard, {
    global: { stubs: { PeerAvatar: true } },
  })
  await flushPromises()
  return wrapper
}

describe('LiveActivityCard', () => {
  beforeEach(() => {
    // Fake timers prevent any setInterval/setTimeout from leaking across files.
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

  it('renders the empty state when there are no activities', async () => {
    const wrapper = await mountCard([])
    expect(wrapper.text()).toContain('No recent activity')
  })

  it('renders one feed row per loaded activity', async () => {
    const wrapper = await mountCard([
      makeEvent({ event_type: 'gateway_started' }),
      makeEvent({ event_type: 'gateway_stopped' }),
    ])
    expect(wrapper.findAll('.dx-ev').length).toBe(2)
  })

  it('produces a human message for a known system event_type', async () => {
    const wrapper = await mountCard([makeEvent({ event_type: 'gateway_started' })])
    expect(wrapper.find('.et').text()).toBe('Gateway started')
  })

  it('appends the target name to user-management messages', async () => {
    const wrapper = await mountCard([
      makeEvent({ event_type: 'user_created', target_name: 'alice' }),
    ])
    expect(wrapper.find('.et').text()).toBe('User created: alice')
  })

  it('colors success-type system events with the "ok" icon class', async () => {
    const wrapper = await mountCard([makeEvent({ event_type: 'gateway_started' })])
    // getActivityColor returns a success class -> the row icon gets "ok".
    expect(wrapper.find('.ei').classes()).toContain('ok')
  })

  it('colors stop/disconnect events with the "bad" icon class', async () => {
    const wrapper = await mountCard([makeEvent({ event_type: 'gateway_stopped' })])
    expect(wrapper.find('.ei').classes()).toContain('bad')
  })

  it('colors warning-severity events with the "warn" icon class', async () => {
    const wrapper = await mountCard([
      makeEvent({ event_type: 'some_unknown_event', severity: 'warning' }),
    ])
    expect(wrapper.find('.ei').classes()).toContain('warn')
  })

  it('falls back to "OpenVPN" interface display when no interface name is present', async () => {
    const wrapper = await mountCard([
      makeEvent({ type: 'openvpn_client', event_type: 'openvpn_client_connected', interface_name: '' }),
    ])
    expect(wrapper.find('.em').text()).toContain('OpenVPN')
  })

  it('renders a relative-time label for each activity', async () => {
    const wrapper = await mountCard([
      makeEvent({ timestamp: new Date(Date.now() - 5 * 60000).toISOString() }),
    ])
    // 5 minutes ago -> "5m ago"
    expect(wrapper.find('.when').text()).toBe('5m ago')
  })
})
