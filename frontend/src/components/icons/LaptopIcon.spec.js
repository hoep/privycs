// @vitest-environment jsdom
/**
 * LaptopIcon — unit tests
 *
 * Purely presentational custom SVG icon, drawn in the Heroicons outline
 * style so it can be dropped in wherever a Heroicon is expected. There is no
 * script logic; we assert the structural contract that downstream code relies
 * on: a single <svg> root carrying `stroke="currentColor"`, the `data-slot`
 * marker, the 24x24 viewBox, and the three composing <path> strokes.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import LaptopIcon from './LaptopIcon.vue'

describe('LaptopIcon', () => {
  it('renders a single <svg> root element', () => {
    const wrapper = mount(LaptopIcon)
    expect(wrapper.element.tagName.toLowerCase()).toBe('svg')
  })

  it('uses currentColor for the stroke so it inherits text color', () => {
    const wrapper = mount(LaptopIcon)
    expect(wrapper.attributes('stroke')).toBe('currentColor')
    expect(wrapper.attributes('fill')).toBe('none')
  })

  it('carries the data-slot="icon" marker for Heroicons-style usage', () => {
    const wrapper = mount(LaptopIcon)
    expect(wrapper.attributes('data-slot')).toBe('icon')
  })

  it('declares the standard 24x24 viewBox', () => {
    const wrapper = mount(LaptopIcon)
    expect(wrapper.attributes('viewBox')).toBe('0 0 24 24')
  })

  it('is marked aria-hidden so screen readers skip the decorative icon', () => {
    const wrapper = mount(LaptopIcon)
    expect(wrapper.attributes('aria-hidden')).toBe('true')
  })

  it('composes the laptop glyph from exactly three <path> strokes', () => {
    const wrapper = mount(LaptopIcon)
    const paths = wrapper.findAll('path')
    expect(paths).toHaveLength(3)
    paths.forEach((p) => {
      expect(p.attributes('stroke-linecap')).toBe('round')
      expect(p.attributes('stroke-linejoin')).toBe('round')
    })
  })

  it('applies a hairline stroke width of 1.5', () => {
    const wrapper = mount(LaptopIcon)
    expect(wrapper.attributes('stroke-width')).toBe('1.5')
  })
})
