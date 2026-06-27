// @vitest-environment jsdom
/**
 * CountryMultiSelect — unit tests
 *
 * Pure-logic, dependency-free component (only @heroicons icons, which we stub).
 * Logic under test (all in the script):
 *   - availableOptions computed = availableCountries minus the selected ones
 *   - addCountry appends (deduped) and emits update:modelValue
 *   - removeCountry(index) splices the index out and emits
 *   - handleDragStart + handleDrop reorder the array and emit the new order
 *   - getCountryFlag converts a 2-letter ISO code to its flag emoji, with a
 *     globe fallback for invalid input
 *   - selected vs empty-state rendering
 *
 * No app-local module is mocked. Heroicons are pass-through stubs via
 * mount-scoped global.stubs (never module-level) so nothing can leak.
 */
import { describe, it, expect } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import CountryMultiSelect from './CountryMultiSelect.vue'

const iconStub = (name) => ({ name, render: () => h('span', { class: name }) })

function mountSel(props = {}) {
  return mount(CountryMultiSelect, {
    props,
    global: {
      stubs: {
        PlusIcon: iconStub('PlusIcon'),
        XMarkIcon: iconStub('XMarkIcon'),
        Bars3Icon: iconStub('Bars3Icon'),
        GlobeAltIcon: iconStub('GlobeAltIcon'),
      },
    },
  })
}

describe('CountryMultiSelect', () => {
  it('availableOptions excludes already-selected countries', () => {
    const wrapper = mountSel({
      availableCountries: ['DE', 'AT', 'CH'],
      modelValue: ['AT'],
    })
    expect(wrapper.vm.availableOptions).toEqual(['DE', 'CH'])
  })

  it('renders the empty state when nothing is selected', () => {
    const wrapper = mountSel({ availableCountries: ['DE'], modelValue: [] })
    expect(wrapper.text()).toContain('No countries selected')
    // Each available country renders an add button
    expect(wrapper.findAll('button').length).toBe(1)
  })

  it('addCountry appends and emits the new array', () => {
    const wrapper = mountSel({ availableCountries: ['DE', 'AT'], modelValue: ['DE'] })
    wrapper.vm.addCountry('AT')
    expect(wrapper.emitted('update:modelValue')[0]).toEqual([['DE', 'AT']])
  })

  it('addCountry is a no-op when the country is already selected', () => {
    const wrapper = mountSel({ availableCountries: ['DE'], modelValue: ['DE'] })
    wrapper.vm.addCountry('DE')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })

  it('removeCountry splices the given index and emits', () => {
    const wrapper = mountSel({ availableCountries: ['DE', 'AT', 'CH'], modelValue: ['DE', 'AT', 'CH'] })
    wrapper.vm.removeCountry(1)
    expect(wrapper.emitted('update:modelValue')[0]).toEqual([['DE', 'CH']])
  })

  it('handleDragStart + handleDrop reorders the selection and emits', () => {
    const wrapper = mountSel({ availableCountries: ['DE', 'AT', 'CH'], modelValue: ['DE', 'AT', 'CH'] })
    wrapper.vm.handleDragStart(2) // pick up CH
    wrapper.vm.handleDrop(0) // drop at the front
    expect(wrapper.emitted('update:modelValue')[0]).toEqual([['CH', 'DE', 'AT']])
  })

  it('handleDrop is a no-op when no drag is in progress', () => {
    const wrapper = mountSel({ availableCountries: ['DE'], modelValue: ['DE'] })
    wrapper.vm.handleDrop(0)
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })

  it('getCountryFlag maps a 2-letter code to its flag and falls back for invalid input', () => {
    const wrapper = mountSel()
    // 'DE' -> regional-indicator D + E
    expect(wrapper.vm.getCountryFlag('DE')).toBe('🇩🇪')
    // lower-case is upper-cased internally
    expect(wrapper.vm.getCountryFlag('de')).toBe('🇩🇪')
    expect(wrapper.vm.getCountryFlag('USA')).toBe('🌐')
    expect(wrapper.vm.getCountryFlag('')).toBe('🌐')
  })
})
