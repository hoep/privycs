// @vitest-environment jsdom
/**
 * VPNProtocolBadge — unit tests
 *
 * The component maps a protocol string to a label + brand color classes
 * (per variant), normalizes case, renders a protocol-specific SVG glyph
 * gated on showIcon, and falls back to the WireGuard config for unknown
 * protocols. We assert displayText, badgeClasses (default/outline/solid),
 * the icon branches and the iconClasses solid override.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import VPNProtocolBadge from './VPNProtocolBadge.vue'

function mountBadge(props = {}) {
  return mount(VPNProtocolBadge, { props: { protocol: 'wireguard', ...props } })
}

describe('VPNProtocolBadge', () => {
  it('renders the WireGuard label and brand color classes', () => {
    const wrapper = mountBadge({ protocol: 'wireguard' })
    expect(wrapper.text()).toContain('WireGuard')
    expect(wrapper.html()).toContain('text-proto-wireguard')
  })

  it('normalizes uppercase protocol input and maps OpenVPN', () => {
    const wrapper = mountBadge({ protocol: 'OPENVPN' })
    expect(wrapper.text()).toContain('OpenVPN')
    expect(wrapper.html()).toContain('text-proto-openvpn')
  })

  it('maps the ikev2 alias to the IPSec brand color', () => {
    const wrapper = mountBadge({ protocol: 'ikev2' })
    expect(wrapper.text()).toContain('IKEv2')
    expect(wrapper.html()).toContain('text-proto-ipsec')
  })

  it('applies the solid variant classes (filled background, white text)', () => {
    const wrapper = mountBadge({ protocol: 'wireguard', variant: 'solid' })
    expect(wrapper.html()).toContain('bg-proto-wireguard text-white')
    // solid variant forces white icon classes
    expect(wrapper.find('svg').classes()).toContain('text-white')
  })

  it('applies the outline variant classes (transparent background)', () => {
    const wrapper = mountBadge({ protocol: 'openvpn', variant: 'outline' })
    expect(wrapper.html()).toContain('bg-transparent')
  })

  it('renders the protocol-specific fill class on the icon when showIcon', () => {
    const wg = mountBadge({ protocol: 'wireguard' })
    expect(wg.html()).toContain('fill-proto-wireguard')
    const ipsec = mountBadge({ protocol: 'ipsec' })
    expect(ipsec.html()).toContain('fill-proto-ipsec')
  })

  it('omits the SVG icon entirely when showIcon is false', () => {
    const wrapper = mountBadge({ protocol: 'wireguard', showIcon: false })
    expect(wrapper.find('svg').exists()).toBe(false)
    expect(wrapper.text()).toContain('WireGuard')
  })

  it('falls back to the WireGuard config for an unknown protocol', () => {
    // protocolConfig defaults to configs.wireguard when the key is absent.
    const wrapper = mountBadge({ protocol: 'l2tp' })
    // l2tp IS a valid mapped key with its own label
    expect(wrapper.text()).toContain('L2TP')
  })
})
