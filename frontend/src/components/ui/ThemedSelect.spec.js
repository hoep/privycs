// @vitest-environment jsdom
/**
 * ThemedSelect — unit tests
 *
 * Headless UI Menu-based select with icon support. We mock @headlessui/vue
 * (Menu/MenuButton/MenuItems/MenuItem as pass-through; MenuItem exposes
 * {active} to its scoped slot) and @heroicons/vue/20/solid (Chevron/Check as
 * tagged stubs) so the markup is deterministic. Logic under test belongs to
 * the wrapper: displayValue (selected label vs placeholder), the CheckIcon
 * on the selected row, select emits update:modelValue + change, the
 * disabled-option guard, the disabled button state, and option icons.
 */
import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@headlessui/vue', () => ({
  Menu: { template: '<div class="menu"><slot /></div>' },
  MenuButton: {
    props: ['disabled'],
    template: '<button type="button" class="menu-button" :disabled="disabled"><slot /></button>',
  },
  MenuItems: { template: '<div class="menu-items"><slot /></div>' },
  MenuItem: {
    props: ['disabled'],
    template: '<div class="menu-item"><slot :active="false" /></div>',
  },
}))

vi.mock('@heroicons/vue/20/solid', () => ({
  ChevronDownIcon: { template: '<span class="chevron" />' },
  CheckIcon: { template: '<span class="check-icon" />' },
}))

import ThemedSelect from './ThemedSelect.vue'

function mountSelect(props = {}) {
  return mount(ThemedSelect, { props })
}

const OPTS = [
  { value: 'a', label: 'Alpha' },
  { value: 'b', label: 'Beta' },
  { value: 'c', label: 'Gamma', disabled: true },
]

describe('ThemedSelect', () => {
  it('shows the placeholder when no value matches', () => {
    const wrapper = mountSelect({ options: OPTS, modelValue: null, placeholder: 'Pick one' })
    expect(wrapper.get('.menu-button').text()).toContain('Pick one')
  })

  it('shows the selected option label as the display value', () => {
    const wrapper = mountSelect({ options: OPTS, modelValue: 'b' })
    expect(wrapper.get('.menu-button').text()).toContain('Beta')
  })

  it('renders one option row per option with labels', () => {
    const wrapper = mountSelect({ options: OPTS, modelValue: 'a' })
    expect(wrapper.findAll('.menu-item button')).toHaveLength(3)
    expect(wrapper.text()).toContain('Alpha')
    expect(wrapper.text()).toContain('Gamma')
  })

  it('emits update:modelValue and change with the clicked value', async () => {
    const wrapper = mountSelect({ options: OPTS, modelValue: 'a' })
    const optionButtons = wrapper.findAll('.menu-item button')
    await optionButtons[1].trigger('click')
    expect(wrapper.emitted('update:modelValue')).toBeTruthy()
    expect(wrapper.emitted('update:modelValue')[0]).toEqual(['b'])
    expect(wrapper.emitted('change')[0]).toEqual(['b'])
  })

  it('does not emit when a disabled option is clicked', async () => {
    const wrapper = mountSelect({ options: OPTS, modelValue: 'a' })
    const optionButtons = wrapper.findAll('.menu-item button')
    await optionButtons[2].trigger('click') // Gamma is disabled
    expect(wrapper.emitted('update:modelValue')).toBeFalsy()
  })

  it('renders the CheckIcon only on the selected row', () => {
    const wrapper = mountSelect({ options: OPTS, modelValue: 'b' })
    expect(wrapper.findAll('.check-icon')).toHaveLength(1)
  })

  it('disables the menu button when disabled prop is set', () => {
    const wrapper = mountSelect({ options: OPTS, modelValue: 'a', disabled: true })
    expect(wrapper.get('.menu-button').attributes('disabled')).toBeDefined()
  })

  it('renders an option icon component when the option provides one', () => {
    const IconStub = { template: '<span class="opt-icon" />' }
    const wrapper = mountSelect({
      options: [{ value: 'a', label: 'Alpha', icon: IconStub }],
      modelValue: 'a',
    })
    // one icon in the selected-button area + one in the option row
    expect(wrapper.findAll('.opt-icon').length).toBeGreaterThanOrEqual(1)
  })

  it('falls back to placeholder display when modelValue is unknown', () => {
    const wrapper = mountSelect({ options: OPTS, modelValue: 'zzz', placeholder: 'Default' })
    expect(wrapper.get('.menu-button').text()).toContain('Default')
  })
})
