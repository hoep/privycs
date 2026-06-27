// @vitest-environment jsdom
/**
 * AppCheckbox — unit tests
 *
 * Renders as a button[role=checkbox] (no native input). We assert the
 * rendered DOM (aria state, checkmark vs mixed svg), v-model emission on
 * click/space, disabled state, label vs slot, and computed box classes.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import AppCheckbox from './AppCheckbox.vue'

function mountCheckbox(props = {}, slots = {}) {
  return mount(AppCheckbox, { props, slots })
}

describe('AppCheckbox', () => {
  it('renders a button with role=checkbox and aria-checked=false by default', () => {
    const wrapper = mountCheckbox()
    const btn = wrapper.get('button')
    expect(btn.attributes('role')).toBe('checkbox')
    expect(btn.attributes('aria-checked')).toBe('false')
    // No checkmark / mixed svg when unchecked + not indeterminate
    expect(wrapper.find('svg').exists()).toBe(false)
  })

  it('renders the checkmark svg and aria-checked=true when modelValue is true', () => {
    const wrapper = mountCheckbox({ modelValue: true })
    expect(wrapper.get('button').attributes('aria-checked')).toBe('true')
    expect(wrapper.find('svg').exists()).toBe(true)
  })

  it('renders aria-checked=mixed and the dash svg when indeterminate', () => {
    const wrapper = mountCheckbox({ indeterminate: true })
    expect(wrapper.get('button').attributes('aria-checked')).toBe('mixed')
    // mixed path uses the horizontal-dash stroke
    expect(wrapper.find('svg path').attributes('d')).toBe('M3.5 8h9')
  })

  it('emits update:modelValue with the negated value on click', async () => {
    const wrapper = mountCheckbox({ modelValue: false })
    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('update:modelValue')).toBeTruthy()
    expect(wrapper.emitted('update:modelValue')[0]).toEqual([true])
  })

  it('emits update:modelValue on space keydown (negated)', async () => {
    const wrapper = mountCheckbox({ modelValue: true })
    await wrapper.get('button').trigger('keydown.space')
    expect(wrapper.emitted('update:modelValue')[0]).toEqual([false])
  })

  it('renders the label prop and falls back to aria-label only when no label/slot', () => {
    const labelled = mountCheckbox({ label: 'Remember me' })
    expect(labelled.text()).toContain('Remember me')
    // aria-label suppressed when a visible label exists
    expect(labelled.get('button').attributes('aria-label')).toBeUndefined()

    const bare = mountCheckbox({ ariaLabel: 'Toggle row' })
    expect(bare.get('button').attributes('aria-label')).toBe('Toggle row')
  })

  it('prefers the default slot over the label prop', () => {
    const wrapper = mountCheckbox({ label: 'PropLabel' }, { default: 'SlotLabel' })
    expect(wrapper.text()).toContain('SlotLabel')
    expect(wrapper.text()).not.toContain('PropLabel')
  })

  it('applies the disabled attribute when disabled', () => {
    const wrapper = mountCheckbox({ disabled: true })
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
  })

  it('uses the smaller box size class when size=sm', () => {
    const sm = mountCheckbox({ size: 'sm' })
    expect(sm.find('span.h-4.w-4').exists()).toBe(true)
    const md = mountCheckbox({ size: 'md' })
    expect(md.find('span.h-4.w-4').exists()).toBe(false)
  })
})
