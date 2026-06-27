// @vitest-environment jsdom
/**
 * NumberInput — unit tests
 *
 * Self-contained component (Heroicons only). Renders a native number input
 * plus increment/decrement chevron buttons. We assert: value binding,
 * input/change emits (with the undefined-on-empty contract), increment /
 * decrement clamping to min/max, floating-point step precision, disabled
 * state on the input + spinner buttons, and the focus() expose.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import NumberInput from './NumberInput.vue'

function mountInput(props = {}) {
  return mount(NumberInput, { props })
}

describe('NumberInput', () => {
  it('renders the native number input bound to modelValue', () => {
    const wrapper = mountInput({ modelValue: 42 })
    const input = wrapper.get('input[type=number]')
    expect(input.element.value).toBe('42')
  })

  it('emits update:modelValue with a Number on input', async () => {
    const wrapper = mountInput({ modelValue: 1 })
    await wrapper.get('input').setValue('7')
    expect(wrapper.emitted('update:modelValue')).toBeTruthy()
    expect(wrapper.emitted('update:modelValue').at(-1)).toEqual([7])
  })

  it('emits undefined (not NaN) when the input is cleared', async () => {
    const wrapper = mountInput({ modelValue: 5 })
    const input = wrapper.get('input')
    input.element.value = ''
    await input.trigger('input')
    expect(wrapper.emitted('update:modelValue').at(-1)).toEqual([undefined])
  })

  it('emits change on the change event', async () => {
    const wrapper = mountInput({ modelValue: 3 })
    const input = wrapper.get('input')
    input.element.value = '9'
    await input.trigger('change')
    expect(wrapper.emitted('change').at(-1)).toEqual([9])
  })

  it('increment adds step and emits both update:modelValue and change', async () => {
    const wrapper = mountInput({ modelValue: 4, step: 2 })
    // first spinner button is increment
    await wrapper.findAll('button')[0].trigger('click')
    expect(wrapper.emitted('update:modelValue').at(-1)).toEqual([6])
    expect(wrapper.emitted('change').at(-1)).toEqual([6])
  })

  it('decrement subtracts step', async () => {
    const wrapper = mountInput({ modelValue: 4, step: 1 })
    await wrapper.findAll('button')[1].trigger('click')
    expect(wrapper.emitted('update:modelValue').at(-1)).toEqual([3])
  })

  it('clamps increment to max when the next step would overshoot', async () => {
    // 8 + step 5 = 13, clamped down to max 10
    const wrapper = mountInput({ modelValue: 8, max: 10, step: 5 })
    await wrapper.findAll('button')[0].trigger('click')
    expect(wrapper.emitted('update:modelValue').at(-1)).toEqual([10])
  })

  it('clamps decrement to min when the next step would undershoot', async () => {
    // 2 - step 5 = -3, clamped up to min 0
    const wrapper = mountInput({ modelValue: 2, min: 0, step: 5 })
    await wrapper.findAll('button')[1].trigger('click')
    expect(wrapper.emitted('update:modelValue').at(-1)).toEqual([0])
  })

  it('disables the increment button at max and the decrement button at min', () => {
    const atMax = mountInput({ modelValue: 10, max: 10 })
    expect(atMax.findAll('button')[0].attributes('disabled')).toBeDefined()
    const atMin = mountInput({ modelValue: 0, min: 0 })
    expect(atMin.findAll('button')[1].attributes('disabled')).toBeDefined()
  })

  it('handles floating-point step precision (0.1 increments)', async () => {
    const wrapper = mountInput({ modelValue: 0.2, step: 0.1 })
    await wrapper.findAll('button')[0].trigger('click')
    // 0.2 + 0.1 would be 0.30000000000000004 without rounding
    expect(wrapper.emitted('update:modelValue').at(-1)).toEqual([0.3])
  })

  it('disables the input and both spinner buttons when disabled', () => {
    const wrapper = mountInput({ modelValue: 1, disabled: true })
    expect(wrapper.get('input').attributes('disabled')).toBeDefined()
    const buttons = wrapper.findAll('button')
    expect(buttons[0].attributes('disabled')).toBeDefined()
    expect(buttons[1].attributes('disabled')).toBeDefined()
  })

  it('renders the suffix when provided', () => {
    const wrapper = mountInput({ modelValue: 30, suffix: 'sec' })
    expect(wrapper.text()).toContain('sec')
  })

  it('exposes a focus() method that focuses the input', () => {
    const wrapper = mount(NumberInput, { props: { modelValue: 1 }, attachTo: document.body })
    wrapper.vm.focus()
    expect(document.activeElement).toBe(wrapper.get('input').element)
    wrapper.unmount()
  })
})
