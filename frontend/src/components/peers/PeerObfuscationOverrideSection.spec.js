// @vitest-environment jsdom
/**
 * PeerObfuscationOverrideSection — unit tests
 *
 * Per-peer Jc/Jmin/Jmax override section. The interesting behaviour is pure
 * and lives in the script: the `hasActiveOverride` computed, the
 * `parentPlaceholder` hint builder, and the emit-normalisation in
 * `updateField`/`clearAll`/`emitChange` (none-set → emit null, otherwise emit
 * a sparse object with only the set fields). We drive those by reading
 * model state and asserting the update:modelValue payloads.
 *
 * Headless `Disclosure*` and the `NumberInput` child are pass-through stubs
 * passed via mount-scoped global.stubs (never module-level vi.mock) so they
 * cannot leak into sibling specs. The NumberInput stub re-emits a native input
 * event as update:model-value so we can exercise updateField through the DOM.
 */
import { describe, it, expect } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import PeerObfuscationOverrideSection from './PeerObfuscationOverrideSection.vue'

// Pass-through Disclosure stubs that always render their slots eagerly so the
// panel (and the NumberInput stubs inside it) are mounted in the test DOM.
const disclosureStub = (name, slotArgs = {}) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default(slotArgs) : [])
  },
})

// NumberInput stub: renders an <input> whose value mirrors model-value and
// re-emits the raw string on input as update:model-value (the event the real
// component uses). Each gets a data-field marker derived from placeholder/order.
const NumberInputStub = {
  name: 'NumberInput',
  props: ['modelValue', 'min', 'max', 'placeholder'],
  emits: ['update:model-value'],
  render() {
    return h('input', {
      class: 'ni-stub',
      'data-placeholder': this.placeholder,
      value: this.modelValue ?? '',
      onInput: (e) => this.$emit('update:model-value', e.target.value),
    })
  },
}

function mountSection(props = {}) {
  return mount(PeerObfuscationOverrideSection, {
    props,
    global: {
      stubs: {
        Disclosure: disclosureStub('Disclosure', { open: true }),
        DisclosureButton: disclosureStub('DisclosureButton'),
        DisclosurePanel: disclosureStub('DisclosurePanel'),
        NumberInput: NumberInputStub,
        ShieldExclamationIcon: true,
        ChevronUpIcon: true,
      },
    },
  })
}

// Order of the three NumberInputs in the template is Jc, Jmin, Jmax.
const fieldIndex = { jc: 0, jmin: 1, jmax: 2 }
function inputFor(wrapper, field) {
  return wrapper.findAll('input.ni-stub')[fieldIndex[field]]
}

describe('PeerObfuscationOverrideSection', () => {
  it('renders three number inputs (Jc/Jmin/Jmax) and no "Custom Junk" badge by default', () => {
    const wrapper = mountSection()
    expect(wrapper.findAll('input.ni-stub')).toHaveLength(3)
    expect(wrapper.text()).not.toContain('Custom Junk')
  })

  it('shows the "Custom Junk" active badge when modelValue carries an override', () => {
    const wrapper = mountSection({ modelValue: { jc: 12 } })
    expect(wrapper.text()).toContain('Custom Junk')
  })

  it('renders parent-default placeholders as "inherit (N)" and blank when absent', () => {
    const wrapper = mountSection({ parentDefaults: { jc: 16, jmax: 64 } })
    expect(inputFor(wrapper, 'jc').attributes('data-placeholder')).toBe('inherit (16)')
    expect(inputFor(wrapper, 'jmax').attributes('data-placeholder')).toBe('inherit (64)')
    // jmin has no parent default → empty placeholder hint
    expect(inputFor(wrapper, 'jmin').attributes('data-placeholder')).toBe('')
  })

  it('emits a sparse object with only the edited field when one value is set', async () => {
    const wrapper = mountSection()
    await inputFor(wrapper, 'jc').setValue('20')
    const events = wrapper.emitted('update:modelValue')
    expect(events).toBeTruthy()
    expect(events[events.length - 1]).toEqual([{ jc: 20 }])
  })

  it('coerces the raw string to a number and merges multiple fields', async () => {
    const wrapper = mountSection({ modelValue: { jc: 5 } })
    await inputFor(wrapper, 'jmin').setValue('120')
    const events = wrapper.emitted('update:modelValue')
    expect(events[events.length - 1]).toEqual([{ jc: 5, jmin: 120 }])
  })

  it('emits null when the last set field is cleared (back to inherit)', async () => {
    const wrapper = mountSection({ modelValue: { jmax: 80 } })
    await inputFor(wrapper, 'jmax').setValue('')
    const events = wrapper.emitted('update:modelValue')
    expect(events[events.length - 1]).toEqual([null])
  })

  it('"Reset to inherit" is disabled with no override and emits null when an override exists', async () => {
    const inactive = mountSection()
    const resetInactive = inactive.findAll('button').find((b) => b.text().includes('Reset to inherit'))
    expect(resetInactive.attributes('disabled')).toBeDefined()

    const active = mountSection({ modelValue: { jc: 9, jmin: 3 } })
    const reset = active.findAll('button').find((b) => b.text().includes('Reset to inherit'))
    expect(reset.attributes('disabled')).toBeUndefined()
    await reset.trigger('click')
    const events = active.emitted('update:modelValue')
    expect(events[events.length - 1]).toEqual([null])
  })

  it('reacts to an external modelValue change by syncing local state into the inputs', async () => {
    const wrapper = mountSection({ modelValue: null })
    expect(inputFor(wrapper, 'jc').element.value).toBe('')
    await wrapper.setProps({ modelValue: { jc: 42 } })
    expect(inputFor(wrapper, 'jc').element.value).toBe('42')
    expect(wrapper.text()).toContain('Custom Junk')
  })
})
