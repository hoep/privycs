// @vitest-environment jsdom
/**
 * AmneziaWGIcon — unit tests
 *
 * A tintable single-colour silhouette rendered via CSS mask-image (no inline
 * <path>). We assert the accessibility role/label, the size class pass-through,
 * and the `maskStyle` computed object: backgroundColor follows `tint`, and the
 * mask url() points at the imported brand asset (both standard + -webkit
 * prefixed properties).
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import AmneziaWGIcon from './AmneziaWGIcon.vue'

function mountIcon(props = {}) {
  return mount(AmneziaWGIcon, { props })
}

describe('AmneziaWGIcon', () => {
  it('renders an img-role element with the default aria-label', () => {
    const el = mountIcon().get('[role="img"]')
    expect(el.attributes('aria-label')).toBe('AmneziaWG')
  })

  it('uses the provided alt as the aria-label', () => {
    const el = mountIcon({ alt: 'Obfuscated tunnel' }).get('[role="img"]')
    expect(el.attributes('aria-label')).toBe('Obfuscated tunnel')
  })

  it('applies the default h-4 w-4 size class', () => {
    const el = mountIcon().get('[role="img"]')
    expect(el.classes()).toContain('h-4')
    expect(el.classes()).toContain('w-4')
  })

  it('applies a custom sizeClass override', () => {
    const el = mountIcon({ sizeClass: 'h-8 w-8' }).get('[role="img"]')
    expect(el.classes()).toContain('h-8')
    expect(el.classes()).toContain('w-8')
    expect(el.classes()).not.toContain('h-4')
  })

  it('tints the silhouette with the default brand indigo', () => {
    const style = mountIcon().get('[role="img"]').attributes('style')
    // Browsers normalise the hex to rgb; accept either form.
    expect(style).toMatch(/background-color:\s*(#6366F1|rgb\(99,\s*102,\s*241\))/i)
  })

  it('honours a custom tint colour', () => {
    const style = mountIcon({ tint: 'white' }).get('[role="img"]').attributes('style')
    expect(style).toMatch(/background-color:\s*white/i)
  })

  it('points the mask-image at the imported brand asset', () => {
    const style = mountIcon().get('[role="img"]').attributes('style')
    // jsdom's CSSOM drops the -webkit-mask-* properties it doesn't recognise,
    // so we only assert the standard mask properties that survive.
    expect(style).toContain('mask-image: url(')
    expect(style).toContain('amneziawg.svg')
    expect(style).toContain('mask-repeat: no-repeat')
  })
})
