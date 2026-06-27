// @vitest-environment jsdom
/**
 * TwinClusterConnector — unit tests
 *
 * Tiny SVG gutter element. Exactly one of three branches renders, keyed on
 * `variant` (trunk / elbow-mid / elbow-last), each with a distinct line
 * geometry. `size`/`rowHeight` are computed from the `compact` flag. We assert
 * the rendered branch (by counting <line>s + coordinates), the width/height
 * attributes for both density modes, and the validator default.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import TwinClusterConnector from './TwinClusterConnector.vue'

function mountConnector(props = {}) {
  return mount(TwinClusterConnector, { props })
}

describe('TwinClusterConnector', () => {
  it('renders the trunk variant as a single full-height vertical line', () => {
    const wrapper = mountConnector({ variant: 'trunk' })
    const lines = wrapper.findAll('line')
    expect(lines.length).toBe(1)
    // Single line spans the full 0..36 viewBox height at x=12.
    expect(lines[0].attributes('y1')).toBe('0')
    expect(lines[0].attributes('y2')).toBe('36')
    expect(lines[0].attributes('x1')).toBe('12')
  })

  it('renders the elbow-mid variant with three lines including a continuation below the elbow', () => {
    const wrapper = mountConnector({ variant: 'elbow-mid' })
    const lines = wrapper.findAll('line')
    expect(lines.length).toBe(3)
    // Third line is the continuation from the elbow (y=18) down to the bottom.
    expect(lines[2].attributes('y1')).toBe('18')
    expect(lines[2].attributes('y2')).toBe('36')
  })

  it('renders the elbow-last variant with two lines and no continuation below the elbow', () => {
    const wrapper = mountConnector({ variant: 'elbow-last' })
    const lines = wrapper.findAll('line')
    expect(lines.length).toBe(2)
    // Vertical stops at the elbow midpoint; horizontal arm reaches x=24.
    expect(lines[0].attributes('y2')).toBe('18')
    expect(lines[1].attributes('x2')).toBe('24')
  })

  it('falls back to the elbow-last branch for an unknown/default variant', () => {
    // No variant prop -> default 'elbow-last' -> the v-else branch (2 lines).
    const wrapper = mountConnector()
    expect(wrapper.findAll('line').length).toBe(2)
  })

  it('uses full 24x36 dimensions by default (compact=false)', () => {
    const svg = mountConnector({ variant: 'trunk' }).get('svg')
    expect(svg.attributes('width')).toBe('24')
    expect(svg.attributes('height')).toBe('36')
  })

  it('shrinks to 16x28 dimensions when compact', () => {
    const svg = mountConnector({ variant: 'trunk', compact: true }).get('svg')
    expect(svg.attributes('width')).toBe('16')
    expect(svg.attributes('height')).toBe('28')
  })

  it('marks the svg aria-hidden and never renders more than one svg element', () => {
    const wrapper = mountConnector({ variant: 'elbow-mid' })
    expect(wrapper.findAll('svg').length).toBe(1)
    expect(wrapper.get('svg').attributes('aria-hidden')).toBe('true')
  })
})
