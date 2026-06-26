// @vitest-environment jsdom
/**
 * AppSwitch — unit tests
 *
 * Headless UI Switch wrapper. We mock @headlessui/vue with minimal
 * pass-through components: Switch renders a button that toggles its bound
 * model on click (mirroring real behaviour), the rest render their slots.
 * We assert: label via prop vs slot vs none, description rendering,
 * v-model emit on toggle, disabled state, and the sm/md size track class.
 */
import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@headlessui/vue', () => ({
  SwitchGroup: { template: '<div><slot /></div>' },
  Switch: {
    name: 'Switch',
    props: ['modelValue', 'disabled'],
    emits: ['update:modelValue'],
    template: `<button
      type="button"
      role="switch"
      :disabled="disabled"
      :aria-checked="modelValue ? 'true' : 'false'"
      @click="$emit('update:modelValue', !modelValue)"
    ><slot /></button>`,
  },
  SwitchLabel: { template: '<span class="switch-label"><slot /></span>' },
  SwitchDescription: { template: '<span class="switch-description"><slot /></span>' },
}))

// Import after the mock is registered.
import AppSwitch from './AppSwitch.vue'

function mountSwitch(props = {}, slots = {}) {
  return mount(AppSwitch, { props, slots })
}

describe('AppSwitch', () => {
  it('renders the toggle button with aria-checked reflecting modelValue', () => {
    const off = mountSwitch({ modelValue: false })
    expect(off.get('button').attributes('aria-checked')).toBe('false')
    const on = mountSwitch({ modelValue: true })
    expect(on.get('button').attributes('aria-checked')).toBe('true')
  })

  it('emits update:modelValue with the negated value on toggle', async () => {
    const wrapper = mountSwitch({ modelValue: false })
    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('update:modelValue')).toBeTruthy()
    expect(wrapper.emitted('update:modelValue')[0]).toEqual([true])
  })

  it('renders the label prop', () => {
    const wrapper = mountSwitch({ label: 'Enable feature' })
    expect(wrapper.find('.switch-label').text()).toContain('Enable feature')
  })

  it('prefers the default slot over the label prop', () => {
    const wrapper = mountSwitch({ label: 'PropLabel' }, { default: 'SlotLabel' })
    expect(wrapper.text()).toContain('SlotLabel')
    expect(wrapper.text()).not.toContain('PropLabel')
  })

  it('does not render a label element when neither slot nor label is given', () => {
    const wrapper = mountSwitch({})
    expect(wrapper.find('.switch-label').exists()).toBe(false)
  })

  it('renders the description when provided', () => {
    const wrapper = mountSwitch({ label: 'X', description: 'Helpful hint' })
    expect(wrapper.find('.switch-description').text()).toContain('Helpful hint')
  })

  it('passes disabled through to the toggle button', () => {
    const wrapper = mountSwitch({ disabled: true })
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
  })

  it('applies the md track size class when size=md (else sm default)', () => {
    const md = mountSwitch({ size: 'md' })
    expect(md.get('button').classes()).toContain('h-6')
    const sm = mountSwitch({ size: 'sm' })
    expect(sm.get('button').classes()).toContain('h-5')
  })
})
