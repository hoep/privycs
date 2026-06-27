// @vitest-environment jsdom
/**
 * SubnetWarning — unit tests
 *
 * Thin presentational wrapper over smallSubnetWarning(cidr). Renders a
 * warning <p> with an icon only when the computed warning is non-empty.
 * Assert: nothing rendered for large/empty/invalid CIDRs, the warning
 * paragraph + text for /30,/31,/32, reactivity to prop changes, and that
 * the dual-stack IPv4 part is what drives the warning.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import SubnetWarning from './SubnetWarning.vue'

function mountWarn(cidr = '') {
  return mount(SubnetWarning, { props: { cidr } })
}

describe('SubnetWarning', () => {
  it('renders nothing when cidr is empty', () => {
    const wrapper = mountWarn('')
    expect(wrapper.find('p').exists()).toBe(false)
  })

  it('renders nothing for a roomy /24 subnet', () => {
    const wrapper = mountWarn('10.0.0.1/24')
    expect(wrapper.find('p').exists()).toBe(false)
  })

  it('renders nothing for an invalid / non-CIDR value', () => {
    const wrapper = mountWarn('not-a-cidr')
    expect(wrapper.find('p').exists()).toBe(false)
  })

  it('shows a warning for a /30 with the address count', () => {
    const wrapper = mountWarn('10.0.0.1/30')
    const p = wrapper.find('p')
    expect(p.exists()).toBe(true)
    expect(p.text()).toContain('/30')
    expect(p.text()).toContain('4 addresses')
  })

  it('shows a singular-address warning for a /32', () => {
    const wrapper = mountWarn('10.0.0.1/32')
    expect(wrapper.find('p').text()).toContain('1 address')
    // singular: no trailing "es"
    expect(wrapper.find('p').text()).not.toContain('1 addresses')
  })

  it('renders the warning icon svg alongside the text', () => {
    const wrapper = mountWarn('10.0.0.1/31')
    expect(wrapper.find('p svg').exists()).toBe(true)
    expect(wrapper.find('p span').text()).toContain('/31')
  })

  it('reacts when the cidr prop changes from roomy to small', async () => {
    const wrapper = mountWarn('10.0.0.1/24')
    expect(wrapper.find('p').exists()).toBe(false)
    await wrapper.setProps({ cidr: '10.0.0.1/30' })
    expect(wrapper.find('p').exists()).toBe(true)
  })

  it('uses the IPv4 part of a dual-stack CIDR', () => {
    const wrapper = mountWarn('10.0.0.1/30,fd00::/64')
    expect(wrapper.find('p').text()).toContain('/30')
  })
})
