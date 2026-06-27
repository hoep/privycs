// @vitest-environment jsdom
/**
 * ThreatCategoryBadge — unit tests
 *
 * A small presentational badge whose real logic lives in four computeds:
 *   - displayName: "Category" or "Category -> Subcategory" when both present;
 *     when categoryName is missing the badge does not render at all (v-if).
 *   - domainIconComponent: maps a known domain to its icon, else the
 *     ShieldExclamation fallback (also the fallback when no domain given).
 *   - badgeClasses: severity-driven class when a valid severity is set,
 *     else the neutral surface/text class.
 *   - tooltipText: pipe-joined parts assembled from the optional props.
 *
 * Heroicon imports are real (tiny SVG render fns), so no mocking is needed.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import ThreatCategoryBadge from './ThreatCategoryBadge.vue'

function mountBadge(props = {}) {
  return mount(ThreatCategoryBadge, {
    props: { categoryName: 'Malware', ...props },
  })
}

describe('ThreatCategoryBadge', () => {
  it('renders the category name alone when no subcategory is given', () => {
    const wrapper = mountBadge({ categoryName: 'Recon' })
    expect(wrapper.get('span span').text()).toBe('Recon')
    expect(wrapper.text()).not.toContain('→')
  })

  it('joins category and subcategory with an arrow when both are present', () => {
    const wrapper = mountBadge({ categoryName: 'Recon', subcategoryName: 'Port Scan' })
    expect(wrapper.text()).toContain('Recon → Port Scan')
  })

  it('renders the domain icon when showIcon is true and hides it when false', () => {
    const shown = mountBadge({ domain: 'RECONNAISSANCE', showIcon: true })
    expect(shown.find('svg').exists()).toBe(true)

    const hidden = mountBadge({ domain: 'RECONNAISSANCE', showIcon: false })
    expect(hidden.find('svg').exists()).toBe(false)
  })

  it('falls back to the shield icon for an unknown domain (still renders an svg)', () => {
    const wrapper = mountBadge({ domain: 'NOPE_NOT_A_DOMAIN', showIcon: true })
    expect(wrapper.find('svg').exists()).toBe(true)
  })

  it('applies a severity class for a valid severity', () => {
    const wrapper = mountBadge({ severity: 'critical' })
    // severity classes are token-based (bg-primary-100 ...); assert it is NOT
    // the neutral fallback rather than matching palette literals.
    expect(wrapper.get('span').classes()).not.toContain('bg-surface-tertiary')
  })

  it('uses the neutral surface class when severity is absent', () => {
    const wrapper = mountBadge()
    const cls = wrapper.get('span').classes()
    expect(cls).toContain('bg-surface-tertiary')
    expect(cls).toContain('text-text')
  })

  it('builds the tooltip from the supplied optional props', () => {
    const wrapper = mountBadge({
      domain: 'COMMAND & CONTROL',
      categoryName: 'C2',
      subcategoryName: 'Beaconing',
      categoryId: 'C-7',
      subcategoryId: 'S-3',
      severity: 'high',
    })
    const title = wrapper.get('span').attributes('title')
    expect(title).toContain('Domain: COMMAND & CONTROL')
    expect(title).toContain('Category: C2')
    expect(title).toContain('Category ID: C-7')
    expect(title).toContain('Subcategory ID: S-3')
    expect(title).toContain('Severity: high')
    expect(title.split(' | ').length).toBe(5)
  })

  it('omits absent fields from the tooltip', () => {
    const wrapper = mountBadge({ categoryName: 'Malware' })
    // no domain / ids / severity -> tooltip is empty
    expect(wrapper.get('span').attributes('title')).toBe('')
  })
})
