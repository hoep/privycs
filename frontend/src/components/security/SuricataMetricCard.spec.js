// @vitest-environment jsdom
/**
 * SuricataMetricCard — unit tests
 *
 * Real logic to cover:
 *   - formattedValue: numbers go through toLocaleString(); strings pass through.
 *   - iconComponent: maps a known icon name, falls back to ChartBarIcon.
 *   - colorClasses/gradientClass: drives the bottom gradient bar by `color`,
 *     unknown colors fall back to the blue map.
 *   - trend block: only renders when trend !== null; absolute value shown;
 *     trend icon is up for >0, down otherwise.
 *
 * Heroicon imports are real render fns, so no mocking is needed.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import SuricataMetricCard from './SuricataMetricCard.vue'

function mountCard(props = {}) {
  return mount(SuricataMetricCard, {
    props: { title: 'Alerts', value: 0, ...props },
  })
}

describe('SuricataMetricCard', () => {
  it('renders the title and a localized numeric value', () => {
    const wrapper = mountCard({ title: 'Total Alerts', value: 1234567 })
    expect(wrapper.text()).toContain('Total Alerts')
    expect(wrapper.text()).toContain((1234567).toLocaleString())
  })

  it('passes string values through without number formatting', () => {
    const wrapper = mountCard({ value: 'N/A' })
    expect(wrapper.text()).toContain('N/A')
  })

  it('renders the subtitle only when provided', () => {
    expect(mountCard({ subtitle: 'last 24h' }).text()).toContain('last 24h')
    expect(mountCard().text()).not.toContain('last 24h')
  })

  it('hides the trend block when trend is null and shows the absolute trend otherwise', () => {
    const none = mountCard()
    expect(none.text()).not.toContain('%')

    const up = mountCard({ trend: 12 })
    expect(up.text()).toContain('12%')

    const down = mountCard({ trend: -8 })
    // Math.abs is applied, so the minus sign is not rendered
    expect(down.text()).toContain('8%')
    expect(down.text()).not.toContain('-8%')
  })

  it('renders an icon component for the metric (default fallback resolves)', () => {
    const wrapper = mountCard({ icon: 'NotARealIcon' })
    // falls back to ChartBarIcon -> an svg still renders
    expect(wrapper.find('svg').exists()).toBe(true)
  })

  it('applies a distinct gradient bar class per color', () => {
    const gradient = (w) => w.findAll('div').at(-1).classes()
    // blue (default) vs red should differ on the gradient div
    const blue = gradient(mountCard({ color: 'blue' }))
    const red = gradient(mountCard({ color: 'red' }))
    expect(blue).not.toEqual(red)
  })

  it('falls back to the blue color map for an unknown color', () => {
    const known = mountCard({ color: 'blue' })
    const unknown = mountCard({ color: 'totally-unknown' })
    // unknown -> colors.blue, so the rendered class list matches blue
    const lastClasses = (w) => w.findAll('div').at(-1).classes().join(' ')
    expect(lastClasses(unknown)).toBe(lastClasses(known))
  })

  it('shows two svgs (metric icon + trend icon) when a trend is present', () => {
    const wrapper = mountCard({ trend: 5 })
    expect(wrapper.findAll('svg').length).toBe(2)
  })
})
