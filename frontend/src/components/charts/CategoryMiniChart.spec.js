// @vitest-environment jsdom
/**
 * CategoryMiniChart — unit tests
 *
 * Pure presentational card. Two real pieces of logic:
 *  - barWidth: count/maxCount as a rounded percentage, defaulting to 100 when
 *    maxCount is 0/falsy.
 *  - severityClass: a case-insensitive severity -> tailwind class map with a
 *    default branch for unknown/missing severities.
 * We assert both through the rendered DOM (no mocks; the component has no async
 * or shared-library dependencies).
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import CategoryMiniChart from './CategoryMiniChart.vue'

function mountCard(category = {}, maxCount = 0) {
  return mount(CategoryMiniChart, {
    props: {
      category: {
        category_name: 'Malware',
        domain: 'example.com',
        category_id: 'CAT-1',
        count: 10,
        color: '#ff0000',
        severity: 'low',
        ...category,
      },
      maxCount,
    },
  })
}

describe('CategoryMiniChart', () => {
  it('renders category name, domain, count and category id from props', () => {
    const wrapper = mountCard({ category_name: 'Phishing', domain: 'evil.test', category_id: 'CAT-99', count: 7 })
    expect(wrapper.text()).toContain('Phishing')
    expect(wrapper.text()).toContain('evil.test')
    expect(wrapper.text()).toContain('CAT-99')
    expect(wrapper.text()).toContain('7')
  })

  it('defaults barWidth to 100% when maxCount is 0', () => {
    const wrapper = mountCard({ count: 3 }, 0)
    expect(wrapper.text()).toContain('100%')
    const bar = wrapper.find('.h-full.rounded-full')
    expect(bar.attributes('style')).toContain('width: 100%')
  })

  it('computes barWidth as a rounded percentage of maxCount', () => {
    // 3 / 8 = 37.5 -> rounds to 38
    const wrapper = mountCard({ count: 3 }, 8)
    expect(wrapper.text()).toContain('38%')
  })

  it('caps the rendered width style at the computed percentage', () => {
    const wrapper = mountCard({ count: 5 }, 10)
    const bar = wrapper.find('.h-full.rounded-full')
    expect(bar.attributes('style')).toContain('width: 50%')
  })

  it('maps critical severity to the error class', () => {
    const wrapper = mountCard({ severity: 'critical' })
    const badge = wrapper.findAll('span').at(-1)
    expect(badge.classes()).toContain('bg-error-100')
    expect(badge.classes()).toContain('text-error-800')
  })

  it('maps high and medium severities to the warning class', () => {
    expect(mountCard({ severity: 'high' }).html()).toContain('bg-warning-100')
    expect(mountCard({ severity: 'MEDIUM' }).html()).toContain('bg-warning-100')
  })

  it('maps low severity (case-insensitively) to the info class', () => {
    const wrapper = mountCard({ severity: 'LoW' })
    expect(wrapper.html()).toContain('bg-info-100')
  })

  it('falls back to the neutral surface class for unknown/missing severity', () => {
    const wrapper = mountCard({ severity: 'bogus' })
    expect(wrapper.html()).toContain('bg-surface-tertiary')
  })

  it('applies the category color to the bar fill and badge text', () => {
    const wrapper = mountCard({ color: 'rgb(18, 58, 188)' })
    // Bar fill uses the raw color as background-color.
    const bar = wrapper.find('.h-full.rounded-full')
    expect(bar.attributes('style')).toContain('background-color: rgb(18, 58, 188)')
    // Count badge text uses the raw color.
    const badge = wrapper.find('.rounded-full.text-xs')
    expect(badge.attributes('style')).toContain('color: rgb(18, 58, 188)')
  })
})
