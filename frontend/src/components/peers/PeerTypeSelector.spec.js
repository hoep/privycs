// @vitest-environment jsdom
/**
 * PeerTypeSelector — unit tests
 *
 * A Headless-Menu dropdown over the selectable peer types. The label, the
 * selected button text + preview, and the per-item rows are driven by the
 * pure helpers getSelectablePeerTypes / getPeerType. We stub the Headless
 * Menu primitives to flat elements (so menu items always render) and stub
 * PeerAvatar so the preview branch mounts deterministically, then assert
 * selectedType, the option list, and the update:modelValue emit.
 */
import { describe, it, expect } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import PeerTypeSelector from './PeerTypeSelector.vue'
import { getSelectablePeerTypes, getPeerType } from '@/utils/peerTypeIcons.js'

// Local Headless-Menu stubs (passed via global.stubs so they NEVER replace
// the real @headlessui/vue module — a module-level vi.mock would leak into
// sibling specs that need the real RadioGroup/Switch/Listbox primitives).
// Each stub renders its default slot eagerly and hands MenuItem a close().
const menuSlotStub = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ active: false, close: () => {} }) : [])
  },
})

const headlessStubs = {
  Menu: menuSlotStub('Menu'),
  MenuButton: menuSlotStub('MenuButton'),
  MenuItems: menuSlotStub('MenuItems'),
  MenuItem: menuSlotStub('MenuItem'),
}

// PeerAvatar pulls in icon utils; render it as a marker stub.
const PeerAvatarStub = { name: 'PeerAvatar', template: '<div class="peer-avatar-stub" />' }

function mountSelector(props = {}) {
  return mount(PeerTypeSelector, {
    props,
    global: { stubs: { ...headlessStubs, PeerAvatar: PeerAvatarStub } },
  })
}

describe('PeerTypeSelector', () => {
  it('renders the provided label', () => {
    const wrapper = mountSelector({ label: 'Pick a device' })
    expect(wrapper.text()).toContain('Pick a device')
  })

  it('shows the selected type label in the button', () => {
    const wrapper = mountSelector({ modelValue: 'server' })
    expect(wrapper.text()).toContain(getPeerType('server').label)
  })

  it('renders one option per selectable peer type', () => {
    const wrapper = mountSelector({ modelValue: 'other' })
    const types = getSelectablePeerTypes()
    // Each option button carries the type label.
    for (const t of types) {
      expect(wrapper.text()).toContain(t.label)
    }
  })

  it('renders the visual preview by default with the avatar stub', () => {
    const wrapper = mountSelector({ modelValue: 'server' })
    expect(wrapper.find('.peer-avatar-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain(getPeerType('server').description)
  })

  it('hides the preview when showPreview is false', () => {
    const wrapper = mountSelector({ modelValue: 'server', showPreview: false })
    expect(wrapper.find('.peer-avatar-stub').exists()).toBe(false)
  })

  it('emits update:modelValue when an option is clicked', async () => {
    const wrapper = mountSelector({ modelValue: 'other' })
    const types = getSelectablePeerTypes()
    const target = types.find((t) => t.value !== 'other') || types[0]
    // Find the option button whose text contains the target label.
    const buttons = wrapper.findAll('button[type="button"]')
    const btn = buttons.find((b) => b.text().includes(target.label))
    expect(btn).toBeTruthy()
    await btn.trigger('click')
    expect(wrapper.emitted('update:modelValue')).toBeTruthy()
    expect(wrapper.emitted('update:modelValue')[0]).toEqual([target.value])
  })

  it('defaults the selected type to "other" when no modelValue given', () => {
    const wrapper = mountSelector()
    expect(wrapper.text()).toContain(getPeerType('other').label)
  })
})
