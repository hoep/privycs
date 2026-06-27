// @vitest-environment jsdom
/**
 * VPNStatusIndicator — unit tests
 *
 * Maps a status string to a label + dot/text color via statusConfigs,
 * shows an animated ping dot ONLY for active/connected when showAnimation
 * is on, gates the label and secondary text, and scales dot/text classes
 * by size. We assert the config selection, the animation branch, and the
 * unknown-status fallback to "inactive".
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import VPNStatusIndicator from './VPNStatusIndicator.vue'

function mountIndicator(props = {}) {
  return mount(VPNStatusIndicator, { props: { status: 'active', ...props } })
}

describe('VPNStatusIndicator', () => {
  it('renders the mapped label and success dot for active', () => {
    const wrapper = mountIndicator({ status: 'active' })
    expect(wrapper.text()).toContain('Active')
    expect(wrapper.html()).toContain('bg-success-500')
  })

  it('shows the animated ping dot for connected when animation is on', () => {
    const wrapper = mountIndicator({ status: 'connected' })
    expect(wrapper.find('.animate-ping').exists()).toBe(true)
    expect(wrapper.text()).toContain('Connected')
  })

  it('renders only a static dot when showAnimation is false', () => {
    const wrapper = mountIndicator({ status: 'active', showAnimation: false })
    expect(wrapper.find('.animate-ping').exists()).toBe(false)
  })

  it('never animates non-active states even with animation on', () => {
    const wrapper = mountIndicator({ status: 'error' })
    expect(wrapper.find('.animate-ping').exists()).toBe(false)
    expect(wrapper.text()).toContain('Error')
    expect(wrapper.html()).toContain('bg-error-500')
  })

  it('hides the label when showLabel is false', () => {
    const wrapper = mountIndicator({ status: 'active', showLabel: false })
    expect(wrapper.text()).not.toContain('Active')
  })

  it('renders optional secondary text when provided', () => {
    const wrapper = mountIndicator({ status: 'connected', secondaryText: 'up 3d' })
    expect(wrapper.text()).toContain('up 3d')
  })

  it('applies large size dot/text classes for size lg', () => {
    const wrapper = mountIndicator({ status: 'active', size: 'lg' })
    expect(wrapper.html()).toContain('h-2.5 w-2.5')
    expect(wrapper.html()).toContain('text-base')
  })

  it('falls back to the inactive config for an unknown status', () => {
    // Validator allows any string at runtime; computed returns inactive.
    const wrapper = mountIndicator({ status: 'gibberish' })
    expect(wrapper.text()).toContain('Inactive')
    expect(wrapper.html()).toContain('bg-text-tertiary')
  })
})
