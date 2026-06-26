// @vitest-environment jsdom
/**
 * FlagIcon — unit tests
 *
 * Asserts the real computed logic from source: the CDN flag URL is built from
 * the upper-cased country code, the "XX"/empty branch renders the placeholder
 * glyph, the size map drives the inline style + class, and the tooltip block
 * is gated on showTooltip plus presence of metadata.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import FlagIcon from './FlagIcon.vue'

function mountFlag(props = {}) {
  return mount(FlagIcon, { props: { countryCode: 'US', ...props } })
}

describe('FlagIcon', () => {
  it('builds the CDN flag URL from the upper-cased country code', () => {
    const wrapper = mountFlag({ countryCode: 'de' })
    const img = wrapper.find('img')
    expect(img.exists()).toBe(true)
    expect(img.attributes('src')).toBe(
      'https://purecatamphetamine.github.io/country-flag-icons/3x2/DE.svg'
    )
    expect(img.attributes('alt')).toBe('de flag')
  })

  it('renders the placeholder glyph (no img) for the XX country code', () => {
    const wrapper = mountFlag({ countryCode: 'XX' })
    expect(wrapper.find('img').exists()).toBe(false)
    expect(wrapper.text()).toContain('🏳️')
  })

  it('applies the size class map for sm and xl', () => {
    expect(mountFlag({ size: 'sm' }).find('span').classes()).toContain('w-4')
    expect(mountFlag({ size: 'xl' }).find('span').classes()).toContain('w-8')
  })

  it('applies the size map width/height to the img inline style', () => {
    const wrapper = mountFlag({ size: 'lg' })
    const style = wrapper.find('img').attributes('style') || ''
    expect(style).toContain('width: 24px')
    expect(style).toContain('height: 18px')
  })

  it('renders the tooltip block when showTooltip is true and metadata present', () => {
    const wrapper = mountFlag({ countryName: 'Germany', organization: 'Acme ISP', asn: 'AS1234' })
    expect(wrapper.text()).toContain('Germany')
    expect(wrapper.text()).toContain('Acme ISP')
    expect(wrapper.text()).toContain('AS1234')
  })

  it('omits the tooltip block when showTooltip is false', () => {
    const wrapper = mountFlag({ countryName: 'Germany', showTooltip: false })
    expect(wrapper.text()).not.toContain('Germany')
  })

  it('omits the tooltip block when no metadata is provided', () => {
    const wrapper = mountFlag({ countryCode: 'FR' })
    // No countryName/organization/asn -> tooltip v-if is false.
    expect(wrapper.findAll('.dropdown').length).toBe(0)
  })
})
