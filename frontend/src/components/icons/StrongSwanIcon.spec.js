// @vitest-environment jsdom
/**
 * StrongSwanIcon — unit tests
 *
 * Tiny presentational SVG icon component (Heroicons-compatible usage pattern).
 * We assert the component renders an inline <svg> with the documented static
 * attributes, exposes its name, forwards arbitrary attributes (class) onto the
 * root svg, and carries the single logo <path>.
 *
 * No app-local modules and no SHARED libs are mocked — this is a pure render.
 */
import { describe, it, expect } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

import StrongSwanIcon from './StrongSwanIcon.vue'

describe('StrongSwanIcon', () => {
  it('renders an svg root element', async () => {
    const wrapper = mount(StrongSwanIcon)
    await flushPromises()
    expect(wrapper.element.tagName.toLowerCase()).toBe('svg')
  })

  it('uses currentColor fill so it inherits text color', () => {
    const wrapper = mount(StrongSwanIcon)
    expect(wrapper.find('svg').attributes('fill')).toBe('currentColor')
  })

  it('declares the documented viewBox', () => {
    const wrapper = mount(StrongSwanIcon)
    expect(wrapper.find('svg').attributes('viewBox')).toBe('0 0 80 50')
  })

  it('is aria-hidden (decorative icon)', () => {
    const wrapper = mount(StrongSwanIcon)
    expect(wrapper.find('svg').attributes('aria-hidden')).toBe('true')
  })

  it('contains exactly one logo path', () => {
    const wrapper = mount(StrongSwanIcon)
    const paths = wrapper.findAll('path')
    expect(paths).toHaveLength(1)
    expect(paths[0].attributes('d')).toBeTruthy()
  })

  it('exposes its component name', () => {
    const wrapper = mount(StrongSwanIcon)
    expect(wrapper.vm.$options.name).toBe('StrongSwanIcon')
  })

  it('forwards an arbitrary class attribute onto the root svg', () => {
    const wrapper = mount(StrongSwanIcon, { attrs: { class: 'h-4 w-4' } })
    expect(wrapper.find('svg').classes()).toContain('h-4')
    expect(wrapper.find('svg').classes()).toContain('w-4')
  })
})
