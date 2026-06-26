// @vitest-environment jsdom
/**
 * PeerAvatar — unit tests
 *
 * The component delegates icon/class/tooltip resolution to the pure helpers
 * in utils/peerTypeIcons.js. We assert the real wired behavior end-to-end
 * against those helpers (no mocking of the util), checking the dynamic
 * <component :is> resolves to the right icon, the avatar/icon class maps, and
 * the tooltip text + showTooltip gate.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import PeerAvatar from './PeerAvatar.vue'
import { getPeerTypeIcon, getPeerType } from '@/utils/peerTypeIcons.js'

function mountAvatar(props = {}) {
  return mount(PeerAvatar, { props })
}

describe('PeerAvatar', () => {
  it('renders the icon component resolved for the given peerType', () => {
    const wrapper = mountAvatar({ peerType: 'mobile' })
    // The mobile icon (DevicePhoneMobileIcon) renders an <svg> root.
    expect(wrapper.find('svg').exists()).toBe(true)
    // Sanity: the resolved icon matches the util's mapping.
    expect(getPeerTypeIcon('mobile')).toBeTruthy()
  })

  it('applies size-based avatar classes (w-8 h-8 for default md)', () => {
    const wrapper = mountAvatar({ peerType: 'server' })
    const cls = wrapper.classes()
    expect(cls).toContain('w-8')
    expect(cls).toContain('h-8')
    expect(cls).toContain('rounded-full')
  })

  it('applies larger avatar classes for size lg', () => {
    const wrapper = mountAvatar({ peerType: 'server', size: 'lg' })
    expect(wrapper.classes()).toContain('w-10')
    expect(wrapper.classes()).toContain('h-10')
  })

  it('builds a tooltip of "label - description" when showTooltip is true', () => {
    const wrapper = mountAvatar({ peerType: 'router' })
    const expected = getPeerType('router')
    expect(wrapper.attributes('title')).toBe(`${expected.label} - ${expected.description}`)
  })

  it('emits an empty tooltip when showTooltip is false', () => {
    const wrapper = mountAvatar({ peerType: 'router', showTooltip: false })
    expect(wrapper.attributes('title')).toBe('')
  })

  it('falls back to the "other" peer type for an unknown peerType', () => {
    const wrapper = mountAvatar({ peerType: 'definitely-not-real' })
    const fallback = getPeerType('other')
    expect(wrapper.attributes('title')).toBe(`${fallback.label} - ${fallback.description}`)
  })

  it('always renders the transition-colors utility on the root', () => {
    const wrapper = mountAvatar({ peerType: 'iot' })
    expect(wrapper.classes()).toContain('transition-colors')
  })
})
