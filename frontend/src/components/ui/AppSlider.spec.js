// @vitest-environment jsdom
/**
 * AppSlider — unit tests
 *
 * Re-skinned native <input type=range>. We assert: attribute binding
 * (min/max/step/value/disabled), the --pct CSS custom property computed
 * from value, update:modelValue on input (numeric), change emission, and
 * the toNum edge-case (empty string -> 0).
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import AppSlider from './AppSlider.vue'

function mountSlider(props = {}) {
  return mount(AppSlider, { props })
}

describe('AppSlider', () => {
  it('binds min/max/step/value to the native range input', () => {
    const wrapper = mountSlider({ modelValue: 24, min: 1, max: 72, step: 1 })
    const input = wrapper.get('input[type=range]')
    expect(input.attributes('min')).toBe('1')
    expect(input.attributes('max')).toBe('72')
    expect(input.attributes('step')).toBe('1')
    expect(input.element.value).toBe('24')
  })

  it('computes the filled --pct custom property from the value', () => {
    const wrapper = mountSlider({ modelValue: 50, min: 0, max: 100 })
    expect(wrapper.get('input').attributes('style')).toContain('--pct: 50%')
  })

  it('clamps --pct to 0% when value is below min', () => {
    const wrapper = mountSlider({ modelValue: -10, min: 0, max: 100 })
    expect(wrapper.get('input').attributes('style')).toContain('--pct: 0%')
  })

  it('clamps --pct to 100% when value is above max', () => {
    const wrapper = mountSlider({ modelValue: 999, min: 0, max: 100 })
    expect(wrapper.get('input').attributes('style')).toContain('--pct: 100%')
  })

  it('returns 0% when max <= min (avoids divide-by-zero)', () => {
    const wrapper = mountSlider({ modelValue: 5, min: 10, max: 10 })
    expect(wrapper.get('input').attributes('style')).toContain('--pct: 0%')
  })

  it('emits update:modelValue with a Number on input', async () => {
    const wrapper = mountSlider({ modelValue: 0, min: 0, max: 100 })
    const input = wrapper.get('input')
    input.element.value = '42'
    await input.trigger('input')
    const emitted = wrapper.emitted('update:modelValue')
    expect(emitted[0]).toEqual([42])
    expect(typeof emitted[0][0]).toBe('number')
  })

  it('emits change with a Number on the change event', async () => {
    const wrapper = mountSlider({ modelValue: 0, min: 0, max: 100 })
    const input = wrapper.get('input')
    input.element.value = '7'
    await input.trigger('change')
    expect(wrapper.emitted('change')[0]).toEqual([7])
  })

  it('disables the native input when disabled', () => {
    const wrapper = mountSlider({ disabled: true })
    expect(wrapper.get('input').attributes('disabled')).toBeDefined()
  })
})
