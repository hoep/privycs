// @vitest-environment jsdom
/**
 * MetricCard (analytics/shared) — unit tests
 *
 * The meat here is formattedValue, which switches on the `format` prop:
 *   - string values pass through untouched
 *   - 'bytes'   -> human-readable byte sizes (1024-based)
 *   - 'percent' -> num.toFixed(2) + '%'
 *   - 'duration'-> ms / s / m / h thresholds
 *   - 'number'  -> K / M / B abbreviations
 * Plus the change block: only rendered when `change` is defined, shows the
 * absolute change to one decimal, and the up/down icon flips on sign.
 *
 * icon is a required Object prop -> we pass a trivial stub render component.
 */
import { describe, it, expect } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import MetricCard from './MetricCard.vue'

const StubIcon = { name: 'StubIcon', render: () => h('svg') }

function mountCard(props = {}) {
  return mount(MetricCard, {
    props: { title: 'Throughput', value: 0, icon: StubIcon, ...props },
  })
}

describe('analytics/shared MetricCard', () => {
  it('passes string values through unchanged', () => {
    expect(mountCard({ value: '—', format: 'number' }).text()).toContain('—')
  })

  it('formats bytes with 1024-based units', () => {
    // 1536 bytes -> 1.50 KB
    expect(mountCard({ value: 1536, format: 'bytes' }).text()).toContain('1.50 KB')
    expect(mountCard({ value: 0, format: 'bytes' }).text()).toContain('0 B')
  })

  it('formats percent to two decimals with a percent sign', () => {
    expect(mountCard({ value: 42.5, format: 'percent' }).text()).toContain('42.50%')
  })

  it('formats durations across ms/s/m/h thresholds', () => {
    expect(mountCard({ value: 500, format: 'duration' }).text()).toContain('500.0ms')
    expect(mountCard({ value: 1500, format: 'duration' }).text()).toContain('1.5s')
    expect(mountCard({ value: 90000, format: 'duration' }).text()).toContain('1.5m')
    expect(mountCard({ value: 7200000, format: 'duration' }).text()).toContain('2.0h')
  })

  it('abbreviates large numbers with K/M/B', () => {
    expect(mountCard({ value: 2500, format: 'number' }).text()).toContain('2.50K')
    expect(mountCard({ value: 3000000, format: 'number' }).text()).toContain('3.00M')
    expect(mountCard({ value: 4000000000, format: 'number' }).text()).toContain('4.00B')
  })

  it('renders unit and subtitle only when supplied', () => {
    const w = mountCard({ unit: 'Mbps', subtitle: 'inbound' })
    expect(w.text()).toContain('Mbps')
    expect(w.text()).toContain('inbound')
    expect(mountCard().text()).not.toContain('Mbps')
  })

  it('hides the change row when change is undefined and shows abs change otherwise', () => {
    expect(mountCard().text()).not.toContain('vs previous period')

    const up = mountCard({ change: 12.34 })
    expect(up.text()).toContain('12.3%')
    expect(up.text()).toContain('vs previous period')

    const down = mountCard({ change: -7.89 })
    // Math.abs -> no minus sign in the rendered percentage
    expect(down.text()).toContain('7.9%')
    expect(down.text()).not.toContain('-7.9%')
  })

  it('renders metadata table/query-time when metadata is provided', () => {
    const w = mountCard({ metadata: { table_used: 'wg_stats', query_time_ms: 17 } })
    expect(w.text()).toContain('Table: wg_stats')
    expect(w.text()).toContain('17ms')
  })
})
