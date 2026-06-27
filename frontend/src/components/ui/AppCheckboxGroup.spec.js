// @vitest-environment jsdom
/**
 * AppCheckboxGroup — unit tests
 *
 * Multi-select array wrapper rendering one AppSwitch per option. We stub
 * AppSwitch with a minimal pass-through checkbox so toggle() logic can be
 * driven via the DOM, and assert: option normalisation, per-option checked
 * state derived from the model array, immutable add/remove emission, label,
 * disabled propagation, and inline layout class.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import AppCheckboxGroup from './AppCheckboxGroup.vue'

// Minimal AppSwitch stub: renders a checkbox reflecting modelValue and emits
// update:model-value(boolean) on change so toggle() runs for real.
const AppSwitchStub = {
  props: ['modelValue', 'label', 'description', 'disabled'],
  emits: ['update:modelValue'],
  template: `
    <label class="switch-stub" :data-disabled="disabled ? '1' : '0'">
      <input
        type="checkbox"
        :checked="modelValue"
        :disabled="disabled"
        @change="$emit('update:modelValue', $event.target.checked)"
      />
      <span class="lbl">{{ label }}</span>
    </label>
  `,
}

const OPTIONS = [
  { value: 'read', label: 'Read' },
  { value: 'write', label: 'Write' },
  { value: 'admin', label: 'Admin', disabled: true },
]

function mountGroup(props = {}) {
  return mount(AppCheckboxGroup, {
    props: { options: OPTIONS, ...props },
    global: { stubs: { AppSwitch: AppSwitchStub } },
  })
}

describe('AppCheckboxGroup', () => {
  it('renders one switch per option', () => {
    const wrapper = mountGroup()
    expect(wrapper.findAll('.switch-stub')).toHaveLength(3)
    expect(wrapper.text()).toContain('Read')
    expect(wrapper.text()).toContain('Admin')
  })

  it('marks options present in the model array as checked', () => {
    const wrapper = mountGroup({ modelValue: ['write'] })
    const boxes = wrapper.findAll('input[type=checkbox]')
    expect(boxes[0].element.checked).toBe(false) // read
    expect(boxes[1].element.checked).toBe(true)  // write
    expect(boxes[2].element.checked).toBe(false) // admin
  })

  it('emits a NEW array adding the value when an option is switched on', async () => {
    const wrapper = mountGroup({ modelValue: ['read'] })
    await wrapper.findAll('input[type=checkbox]')[1].setValue(true) // write on
    const emitted = wrapper.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    expect(emitted[0][0]).toEqual(['read', 'write'])
  })

  it('emits the array with the value removed when an option is switched off', async () => {
    const wrapper = mountGroup({ modelValue: ['read', 'write'] })
    await wrapper.findAll('input[type=checkbox]')[0].setValue(false) // read off
    expect(wrapper.emitted('update:modelValue')[0][0]).toEqual(['write'])
  })

  it('normalises primitive string options into {value,label}', () => {
    const wrapper = mountGroup({ options: ['alpha', 'beta'] })
    const labels = wrapper.findAll('.lbl').map((l) => l.text())
    expect(labels).toEqual(['alpha', 'beta'])
  })

  it('renders the group label when provided', () => {
    const wrapper = mountGroup({ label: 'Scopes' })
    expect(wrapper.get('label.block').text()).toBe('Scopes')
  })

  it('propagates disabled to every switch when the group is disabled', () => {
    const wrapper = mountGroup({ disabled: true })
    const stubs = wrapper.findAll('.switch-stub')
    expect(stubs.every((s) => s.attributes('data-disabled') === '1')).toBe(true)
  })

  it('keeps a per-option disabled flag even when the group is enabled', () => {
    const wrapper = mountGroup()
    const stubs = wrapper.findAll('.switch-stub')
    expect(stubs[2].attributes('data-disabled')).toBe('1') // admin disabled
    expect(stubs[0].attributes('data-disabled')).toBe('0')
  })

  it('applies the inline flex layout class when layout=inline', () => {
    const wrapper = mountGroup({ layout: 'inline' })
    expect(wrapper.find('.flex.flex-wrap').exists()).toBe(true)
    const grid = mountGroup({ layout: 'grid' })
    expect(grid.find('.grid').exists()).toBe(true)
  })
})
