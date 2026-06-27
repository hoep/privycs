// @vitest-environment jsdom
/**
 * AppColorPicker — unit tests
 *
 * Headless-UI Popover swatch + hex field. We stub Popover/PopoverButton/
 * PopoverPanel as pass-through wrappers (so the panel always renders) and
 * the ChevronDownIcon. Assert: swatch button label, default vs custom
 * swatch grid, preset-click emission, hex-input normalisation (auto '#'),
 * the selected-ring on the matching swatch, and disabled state.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import AppColorPicker from './AppColorPicker.vue'

const popoverStubs = {
  Popover: { template: '<div><slot /></div>' },
  PopoverButton: {
    props: ['disabled'],
    template: '<button type="button" :disabled="disabled" data-testid="swatch-btn"><slot /></button>',
  },
  PopoverPanel: { template: '<div data-testid="panel"><slot /></div>' },
  ChevronDownIcon: { template: '<span />' },
}

function mountPicker(props = {}) {
  return mount(AppColorPicker, {
    props,
    global: { stubs: popoverStubs },
  })
}

describe('AppColorPicker', () => {
  it('shows the current value (uppercased label) on the swatch button', () => {
    const wrapper = mountPicker({ modelValue: '#1f9d8b' })
    expect(wrapper.get('[data-testid=swatch-btn]').text()).toContain('#1f9d8b')
  })

  it('shows an em-dash placeholder when no value is set', () => {
    const wrapper = mountPicker({ modelValue: '' })
    expect(wrapper.get('[data-testid=swatch-btn]').text()).toContain('—')
  })

  it('renders the 16-colour default swatch grid', () => {
    const wrapper = mountPicker()
    const swatches = wrapper.findAll('[data-testid=panel] button')
    expect(swatches).toHaveLength(16)
  })

  it('renders a custom swatch palette when provided', () => {
    const wrapper = mountPicker({ swatches: ['#000000', '#ffffff'] })
    const swatches = wrapper.findAll('[data-testid=panel] button')
    expect(swatches).toHaveLength(2)
  })

  it('emits update:modelValue with the clicked preset colour', async () => {
    const wrapper = mountPicker({ swatches: ['#abcdef'] })
    await wrapper.get('[data-testid=panel] button').trigger('click')
    expect(wrapper.emitted('update:modelValue')[0]).toEqual(['#abcdef'])
  })

  it('prefixes a missing # when typing a hex value', async () => {
    const wrapper = mountPicker({ modelValue: '' })
    const hexInput = wrapper.get('input[type=text]')
    hexInput.element.value = '00cdab'
    await hexInput.trigger('input')
    expect(wrapper.emitted('update:modelValue')[0]).toEqual(['#00cdab'])
  })

  it('keeps the # when the typed hex already has one', async () => {
    const wrapper = mountPicker({ modelValue: '' })
    const hexInput = wrapper.get('input[type=text]')
    hexInput.element.value = '#ff0000'
    await hexInput.trigger('input')
    expect(wrapper.emitted('update:modelValue')[0]).toEqual(['#ff0000'])
  })

  it('rings the swatch matching the current value (case-insensitive)', () => {
    const wrapper = mountPicker({ swatches: ['#00CDAB', '#2563eb'], modelValue: '#00cdab' })
    const swatches = wrapper.findAll('[data-testid=panel] button')
    expect(swatches[0].classes()).toContain('ring-2')
    expect(swatches[1].classes()).not.toContain('ring-2')
  })

  it('disables the swatch button when disabled', () => {
    const wrapper = mountPicker({ disabled: true })
    expect(wrapper.get('[data-testid=swatch-btn]').attributes('disabled')).toBeDefined()
  })
})
