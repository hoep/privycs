// @vitest-environment jsdom
/**
 * ActivityStateBadge — unit tests
 *
 * Pure computed-state badge. State derives from isConnected +
 * lastByteDeltaAt age:
 *   disconnected (not connected), stale (connected, no delta or >10m),
 *   active (<60s), idle (<10m). We freeze the clock with fake timers so
 *   the age math is deterministic, then assert label, dot/badge classes,
 *   tooltip text and compact mode.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import ActivityStateBadge from './ActivityStateBadge.vue'

const NOW = new Date('2026-06-26T12:00:00.000Z')

function isoAgo(seconds) {
  return new Date(NOW.getTime() - seconds * 1000).toISOString()
}

function mountBadge(props = {}) {
  return mount(ActivityStateBadge, { props })
}

describe('ActivityStateBadge', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(NOW)
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it('shows Offline (disconnected) when not connected', () => {
    const wrapper = mountBadge({ isConnected: false, lastByteDeltaAt: isoAgo(5) })
    expect(wrapper.text()).toContain('Offline')
    expect(wrapper.find('span.bg-text-tertiary').exists()).toBe(true)
    expect(wrapper.get('span').attributes('title')).toContain('Disconnected')
  })

  it('shows Active when a byte delta occurred under 60s ago', () => {
    const wrapper = mountBadge({ isConnected: true, lastByteDeltaAt: isoAgo(10) })
    expect(wrapper.text()).toContain('Active')
    expect(wrapper.find('span.bg-success-500').exists()).toBe(true)
    expect(wrapper.get('span').attributes('title')).toContain('Active')
  })

  it('shows Idle when the byte delta is between 60s and 10m', () => {
    const wrapper = mountBadge({ isConnected: true, lastByteDeltaAt: isoAgo(120) })
    expect(wrapper.text()).toContain('Idle')
    expect(wrapper.find('span.bg-warning-500').exists()).toBe(true)
  })

  it('shows Stale when the byte delta is older than 10m', () => {
    const wrapper = mountBadge({ isConnected: true, lastByteDeltaAt: isoAgo(900) })
    expect(wrapper.text()).toContain('Stale')
    expect(wrapper.find('span.bg-error-500').exists()).toBe(true)
  })

  it('treats a connected entry with no lastByteDeltaAt as Stale', () => {
    const wrapper = mountBadge({ isConnected: true, lastByteDeltaAt: null })
    expect(wrapper.text()).toContain('Stale')
    expect(wrapper.get('span').attributes('title')).toContain('no byte-counter delta')
  })

  it('treats an invalid date string as Stale (age unknown)', () => {
    const wrapper = mountBadge({ isConnected: true, lastByteDeltaAt: 'not-a-date' })
    expect(wrapper.text()).toContain('Stale')
  })

  it('accepts a Date object for lastByteDeltaAt', () => {
    const wrapper = mountBadge({ isConnected: true, lastByteDeltaAt: new Date(NOW.getTime() - 5000) })
    expect(wrapper.text()).toContain('Active')
  })

  it('hides the label text in compact mode but keeps the dot', () => {
    const wrapper = mountBadge({ isConnected: true, lastByteDeltaAt: isoAgo(10), compact: true })
    expect(wrapper.text().trim()).toBe('')
    expect(wrapper.find('span.bg-success-500').exists()).toBe(true)
  })

  it('formats the tooltip age with minutes for an idle entry', () => {
    const wrapper = mountBadge({ isConnected: true, lastByteDeltaAt: isoAgo(120) })
    expect(wrapper.get('span').attributes('title')).toContain('2m ago')
  })
})
