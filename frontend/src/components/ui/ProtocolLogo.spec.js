// @vitest-environment jsdom
/**
 * ProtocolLogo — unit tests
 *
 * Pure presentational SVG switch keyed on `protocol`, with a `size` -> class
 * map and a `color` override that swaps the brand-fill utility for an inline
 * fill attribute. We assert the rendered branch, the size class, and the
 * color-override behavior straight from source.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import ProtocolLogo from './ProtocolLogo.vue'

// AmneziaWGIcon is a child component; stub it to a marker element so we can
// assert the awg branch and prop pass-through without its internals.
const AmneziaWGIconStub = {
  name: 'AmneziaWGIcon',
  props: ['sizeClass', 'tint'],
  template: '<span data-testid="awg" :data-tint="tint" :data-size="sizeClass" />',
}

function mountLogo(props = {}) {
  return mount(ProtocolLogo, {
    props,
    global: { stubs: { AmneziaWGIcon: AmneziaWGIconStub } },
  })
}

describe('ProtocolLogo', () => {
  it('renders the wireguard svg with the brand-fill utility by default', () => {
    const wrapper = mountLogo({ protocol: 'wireguard' })
    const svg = wrapper.find('svg')
    expect(svg.exists()).toBe(true)
    expect(svg.classes()).toContain('fill-proto-wireguard')
    expect(svg.attributes('viewBox')).toBe('0 0 24 24')
  })

  it('renders the openvpn svg branch', () => {
    const wrapper = mountLogo({ protocol: 'openvpn' })
    expect(wrapper.find('svg').classes()).toContain('fill-proto-openvpn')
  })

  it('treats ikev2 / strongswan as ipsec', () => {
    for (const p of ['ipsec', 'ikev2', 'strongswan']) {
      const wrapper = mountLogo({ protocol: p })
      expect(wrapper.find('svg').classes()).toContain('fill-proto-ipsec')
    }
  })

  it('renders the AmneziaWGIcon child for awg/amneziawg and passes the tint', () => {
    const wrapper = mountLogo({ protocol: 'amneziawg' })
    const awg = wrapper.find('[data-testid="awg"]')
    expect(awg.exists()).toBe(true)
    // Default tint is the brand violet when no color prop is given.
    expect(awg.attributes('data-tint')).toBe('#6366F1')
  })

  it('falls back to the globe outline for unknown protocols', () => {
    const wrapper = mountLogo({ protocol: 'mystery' })
    const svg = wrapper.find('svg')
    expect(svg.exists()).toBe(true)
    // The globe branch has neither a brand-fill class nor a fixed viewBox==80x50.
    expect(svg.classes()).not.toContain('fill-proto-wireguard')
    expect(svg.find('circle').exists()).toBe(true)
  })

  it('maps size prop to width/height utility classes', () => {
    expect(mountLogo({ protocol: 'wireguard', size: 'xs' }).find('svg').classes()).toContain('w-3.5')
    expect(mountLogo({ protocol: 'wireguard', size: 'sm' }).find('svg').classes()).toContain('w-4')
    expect(mountLogo({ protocol: 'wireguard', size: 'lg' }).find('svg').classes()).toContain('w-6')
    // default / md
    expect(mountLogo({ protocol: 'wireguard' }).find('svg').classes()).toContain('w-5')
  })

  it('drops the brand-fill utility and applies an inline fill when color is given', () => {
    const wrapper = mountLogo({ protocol: 'wireguard', color: 'currentColor' })
    const svg = wrapper.find('svg')
    expect(svg.classes()).not.toContain('fill-proto-wireguard')
    expect(svg.attributes('fill')).toBe('currentColor')
  })
})
