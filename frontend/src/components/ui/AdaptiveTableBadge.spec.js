// @vitest-environment jsdom
/**
 * AdaptiveTableBadge — unit tests
 *
 * Asserts the badgeConfig computed: the whole component is gated on a
 * `metadata` object, raw vs aggregated data is decided by table_type, and the
 * tooltip surfaces table_name / granularity / optional reason.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import AdaptiveTableBadge from './AdaptiveTableBadge.vue'

function mountBadge(metadata) {
  return mount(AdaptiveTableBadge, { props: { metadata } })
}

describe('AdaptiveTableBadge', () => {
  it('renders nothing when metadata is null', () => {
    const wrapper = mountBadge(null)
    expect(wrapper.find('span').exists()).toBe(false)
    expect(wrapper.html()).toBe('<!--v-if-->')
  })

  it('labels raw table_type as "Raw Data" with the blue badge classes', () => {
    const wrapper = mountBadge({ table_type: 'raw', table_name: 't_raw', granularity: '1min' })
    expect(wrapper.text()).toContain('Raw Data')
    // raw -> info/blue text utility
    expect(wrapper.html()).toContain('text-info-700')
  })

  it('treats the "1min" table_type as raw data too', () => {
    const wrapper = mountBadge({ table_type: '1min', table_name: 't_1m', granularity: '1min' })
    expect(wrapper.text()).toContain('Raw Data')
  })

  it('labels any other table_type as "Aggregated Data" with the green badge classes', () => {
    const wrapper = mountBadge({ table_type: 'hourly', table_name: 't_h', granularity: 'hourly' })
    expect(wrapper.text()).toContain('Aggregated Data')
    expect(wrapper.html()).toContain('text-success-700')
  })

  it('surfaces table_name and granularity in the tooltip', () => {
    const wrapper = mountBadge({ table_type: 'daily', table_name: 'traffic_daily', granularity: 'daily' })
    expect(wrapper.text()).toContain('traffic_daily')
    expect(wrapper.text()).toContain('daily')
  })

  it('renders the optional reason only when provided', () => {
    const withReason = mountBadge({
      table_type: 'raw',
      table_name: 't',
      granularity: '1min',
      reason: 'window under 24h',
    })
    expect(withReason.text()).toContain('window under 24h')

    const withoutReason = mountBadge({ table_type: 'raw', table_name: 't', granularity: '1min' })
    expect(withoutReason.text()).not.toContain('window under 24h')
  })
})
