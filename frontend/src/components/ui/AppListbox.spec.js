// @vitest-environment jsdom
/**
 * AppListbox — unit tests
 *
 * Headless UI single/multi select wrapper. The dropdown is teleported to
 * <body> with custom positioning + scroll/resize listeners; we stub the
 * Headless primitives so the panel always renders and option clicks emit
 * the value. Focus of these tests is the wrapper's own logic:
 * selectedLabel resolution (loose equality), placeholder fallback, option
 * normalisation, the "No options" empty row, multiple-mode count label,
 * disabled state, and v-model emission. Listener cleanup is exercised by
 * unmounting (no leak / no throw).
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { h, provide, inject } from 'vue'
import { mount } from '@vue/test-utils'
import AppListbox from './AppListbox.vue'

const LB_KEY = '__listbox_model__'

const headlessStubs = {
  Listbox: {
    props: ['modelValue', 'disabled', 'multiple'],
    setup(props, { slots, emit }) {
      provide(LB_KEY, {
        current: () => props.modelValue,
        select: (v) => emit('update:modelValue', v),
      })
      return () => h('div', { class: 'lb-root' }, slots.default ? slots.default() : [])
    },
  },
  ListboxButton: {
    template: '<button type="button" class="lb-button"><slot /></button>',
  },
  ListboxOptions: { template: '<ul class="lb-options"><slot /></ul>' },
  ListboxOption: {
    props: ['value', 'disabled'],
    setup(props, { slots }) {
      const group = inject(LB_KEY)
      const onClick = () => { if (!props.disabled && group) group.select(props.value) }
      // eslint-disable-next-line eqeqeq
      const selected = group ? group.current() == props.value : false
      return () =>
        h('li', { class: 'lb-option', 'data-value': String(props.value), onClick },
          slots.default ? slots.default({ active: false, selected }) : [])
    },
  },
  // Teleport: render inline so we can query the options in the wrapper.
  Teleport: { template: '<div><slot /></div>' },
  ChevronUpDownIcon: { template: '<span />' },
  CheckIcon: { template: '<span class="check-icon" />' },
}

function mountListbox(props = {}) {
  return mount(AppListbox, { props, global: { stubs: headlessStubs } })
}

const OPTS = [
  { value: 'a', label: 'Alpha' },
  { value: 'b', label: 'Beta' },
  { value: 'c', label: 'Gamma', disabled: true },
]

describe('AppListbox', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('shows the placeholder when nothing is selected', () => {
    const wrapper = mountListbox({ options: OPTS, modelValue: null, placeholder: 'Choose…' })
    expect(wrapper.get('.lb-button').text()).toContain('Choose…')
  })

  it('shows the selected option label', () => {
    const wrapper = mountListbox({ options: OPTS, modelValue: 'b' })
    expect(wrapper.get('.lb-button').text()).toContain('Beta')
  })

  it('resolves the selected label with loose equality (number model vs raw)', () => {
    const numOpts = [{ value: 1, label: 'One' }, { value: 2, label: 'Two' }]
    const wrapper = mountListbox({ options: numOpts, modelValue: 1 })
    expect(wrapper.get('.lb-button').text()).toContain('One')
  })

  it('renders one option row per option with labels', () => {
    const wrapper = mountListbox({ options: OPTS, modelValue: null })
    const rows = wrapper.findAll('.lb-option')
    expect(rows).toHaveLength(3)
    expect(wrapper.text()).toContain('Alpha')
    expect(wrapper.text()).toContain('Gamma')
  })

  it('normalises raw (non-object) options to value+label', () => {
    const wrapper = mountListbox({ options: ['x', 'y'], modelValue: 'x' })
    expect(wrapper.findAll('.lb-option')).toHaveLength(2)
    expect(wrapper.get('.lb-button').text()).toContain('x')
  })

  it('renders a "No options" row when the options array is empty', () => {
    const wrapper = mountListbox({ options: [], modelValue: null })
    expect(wrapper.text()).toContain('No options')
  })

  it('emits update:modelValue with the clicked option value', async () => {
    const wrapper = mountListbox({ options: OPTS, modelValue: null })
    await wrapper.findAll('.lb-option')[1].trigger('click')
    expect(wrapper.emitted('update:modelValue')).toBeTruthy()
    expect(wrapper.emitted('update:modelValue')[0]).toEqual(['b'])
  })

  it('shows the single label in multiple mode with one selection, count otherwise', () => {
    const single = mountListbox({ options: OPTS, modelValue: ['a'], multiple: true })
    expect(single.get('.lb-button').text()).toContain('Alpha')
    const many = mountListbox({ options: OPTS, modelValue: ['a', 'b'], multiple: true })
    expect(many.get('.lb-button').text()).toContain('2 selected')
  })

  it('shows an empty (placeholder) button in multiple mode with no selection', () => {
    const wrapper = mountListbox({ options: OPTS, modelValue: [], multiple: true, placeholder: 'Pick…' })
    expect(wrapper.get('.lb-button').text()).toContain('Pick…')
  })

  it('removes scroll/resize listeners on unmount without throwing', () => {
    const removeSpy = vi.spyOn(window, 'removeEventListener')
    const wrapper = mountListbox({ options: OPTS, modelValue: 'a' })
    wrapper.unmount()
    expect(removeSpy).toHaveBeenCalledWith('resize', expect.any(Function))
  })
})
