// @vitest-environment jsdom
/**
 * AppRadioGroup — unit tests
 *
 * Headless UI RadioGroup wrapper with 'card' (default) and 'inline' layouts.
 * We mock @headlessui/vue: RadioGroup provides its current value via inject;
 * RadioGroupOption computes `checked` from that value (loose-equality,
 * matching the real component contract) and exposes {active, checked} to its
 * scoped slot, plus emits the option value on click. We assert: option
 * normalisation (raw values + objects), card vs inline rendering, the
 * checked dot, description rendering, label, and v-model emission on select.
 */
import { describe, it, expect, vi } from 'vitest'
import { h, provide, inject, computed } from 'vue'
import { mount } from '@vue/test-utils'

const GROUP_KEY = '__radio_model__'

vi.mock('@headlessui/vue', () => ({
  RadioGroup: {
    props: ['modelValue', 'disabled'],
    emits: ['update:modelValue'],
    setup(props, { slots, emit }) {
      provide(GROUP_KEY, {
        current: () => props.modelValue,
        select: (v) => emit('update:modelValue', v),
      })
      return () => h('div', { class: 'rg-root' }, slots.default ? slots.default() : [])
    },
  },
  RadioGroupLabel: { template: '<span class="rg-label"><slot /></span>' },
  RadioGroupDescription: { template: '<span class="rg-description"><slot /></span>' },
  RadioGroupOption: {
    props: ['value', 'disabled'],
    setup(props, { slots }) {
      const group = inject(GROUP_KEY)
      // eslint-disable-next-line eqeqeq
      const checked = computed(() => group && group.current() == props.value)
      const onClick = () => { if (!props.disabled && group) group.select(props.value) }
      return () =>
        h(
          'div',
          { class: 'rg-option', 'data-value': String(props.value), onClick },
          slots.default ? slots.default({ active: false, checked: checked.value }) : [],
        )
    },
  },
}))

import AppRadioGroup from './AppRadioGroup.vue'

function mountGroup(props = {}, slots = {}) {
  return mount(AppRadioGroup, { props, slots })
}

const OPTS = [
  { value: 'a', label: 'Option A', description: 'first' },
  { value: 'b', label: 'Option B' },
]

describe('AppRadioGroup', () => {
  it('renders one option element per option (card layout default)', () => {
    const wrapper = mountGroup({ options: OPTS, modelValue: 'a' })
    expect(wrapper.findAll('.rg-option')).toHaveLength(2)
  })

  it('renders the group label when provided', () => {
    const wrapper = mountGroup({ options: OPTS, modelValue: null, label: 'Pick one' })
    expect(wrapper.text()).toContain('Pick one')
  })

  it('renders option labels and descriptions in card layout', () => {
    const wrapper = mountGroup({ options: OPTS, modelValue: 'a' })
    expect(wrapper.text()).toContain('Option A')
    expect(wrapper.text()).toContain('Option B')
    expect(wrapper.find('.rg-description').text()).toContain('first')
  })

  it('normalises raw (non-object) options to {value,label}', () => {
    const wrapper = mountGroup({ options: ['x', 'y'], modelValue: 'x' })
    const opts = wrapper.findAll('.rg-option')
    expect(opts).toHaveLength(2)
    expect(wrapper.text()).toContain('x')
    expect(wrapper.text()).toContain('y')
  })

  it('emits update:modelValue with the option value on select', async () => {
    const wrapper = mountGroup({ options: OPTS, modelValue: 'a' })
    await wrapper.findAll('.rg-option')[1].trigger('click')
    expect(wrapper.emitted('update:modelValue')).toBeTruthy()
    expect(wrapper.emitted('update:modelValue')[0]).toEqual(['b'])
  })

  it('renders the checked dot only on the selected option', () => {
    const wrapper = mountGroup({ options: OPTS, modelValue: 'a' })
    // checked card dot uses bg-primary-600 inner span
    const dots = wrapper.findAll('span.bg-primary-600')
    expect(dots.length).toBe(1)
  })

  it('uses inline layout markup when layout=inline', () => {
    const wrapper = mountGroup({ options: OPTS, modelValue: 'a', layout: 'inline' })
    // inline renders <label> pills rather than card <div>
    expect(wrapper.find('label.inline-flex').exists()).toBe(true)
  })

  it('matches numeric model value with loose equality for the checked dot', () => {
    const numOpts = [{ value: 1, label: 'One' }, { value: 2, label: 'Two' }]
    const wrapper = mountGroup({ options: numOpts, modelValue: 1 })
    expect(wrapper.findAll('span.bg-primary-600').length).toBe(1)
  })
})
