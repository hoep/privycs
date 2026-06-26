// @vitest-environment jsdom
/**
 * ConfirmationModal — unit tests
 *
 * A generic confirm/cancel dialog. The logic worth covering is small but real:
 *   - prop defaults (confirmText='Confirm', cancelText='Cancel', variant='danger')
 *   - the title/message render from props
 *   - the variant drives the kick label, the icon-box class (ck-icon--<variant>)
 *     and the confirm button class (btn-danger for danger, else btn-primary)
 *   - confirm/cancel buttons emit 'confirm' / 'cancel'
 *
 * Headless Dialog/Transition primitives are pass-through stubs via global.stubs
 * (the DialogPanel is teleported by the real component, so stubbing keeps its
 * content inside the wrapper) and never leak across files.
 */
import { describe, it, expect } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import ConfirmationModal from './ConfirmationModal.vue'

const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({}) : [])
  },
})

const headlessStubs = {
  TransitionRoot: passthrough('TransitionRoot'),
  TransitionChild: passthrough('TransitionChild'),
  Dialog: passthrough('Dialog'),
  DialogPanel: passthrough('DialogPanel'),
  DialogTitle: passthrough('DialogTitle'),
}

function mountModal(props = {}) {
  return mount(ConfirmationModal, {
    props: { isOpen: true, title: 'Delete item', message: 'Are you sure?', ...props },
    global: { stubs: headlessStubs },
  })
}

const confirmBtn = (w) => w.findAll('button').find((b) => /Confirm|Delete|Yes/.test(b.text()))
const cancelBtn = (w) => w.findAll('button').find((b) => /Cancel|No/.test(b.text()))

describe('ConfirmationModal', () => {
  it('renders the title and message from props', () => {
    const wrapper = mountModal()
    expect(wrapper.text()).toContain('Delete item')
    expect(wrapper.text()).toContain('Are you sure?')
  })

  it('uses the default Confirm / Cancel button labels', () => {
    const wrapper = mountModal()
    expect(wrapper.findAll('button').some((b) => b.text().trim() === 'Confirm')).toBe(true)
    expect(wrapper.findAll('button').some((b) => b.text().trim() === 'Cancel')).toBe(true)
  })

  it('honours custom confirmText / cancelText', () => {
    const wrapper = mountModal({ confirmText: 'Yes, delete', cancelText: 'Keep it' })
    expect(wrapper.findAll('button').some((b) => b.text().trim() === 'Yes, delete')).toBe(true)
    expect(wrapper.findAll('button').some((b) => b.text().trim() === 'Keep it')).toBe(true)
  })

  it('defaults to the danger variant (danger kick + icon + danger confirm button)', () => {
    const wrapper = mountModal()
    expect(wrapper.find('.ck-icon--danger').exists()).toBe(true)
    expect(wrapper.find('.kick.danger').exists()).toBe(true)
    expect(confirmBtn(wrapper).classes()).toContain('btn-danger')
  })

  it('uses the info variant styling and a primary confirm button when variant=info', () => {
    const wrapper = mountModal({ variant: 'info' })
    expect(wrapper.find('.ck-icon--info').exists()).toBe(true)
    expect(wrapper.find('.kick.danger').exists()).toBe(false)
    expect(confirmBtn(wrapper).classes()).toContain('btn-primary')
  })

  it('shows the variant name as the kick label', () => {
    expect(mountModal({ variant: 'info' }).text()).toContain('info')
    expect(mountModal().text()).toContain('danger')
  })

  it('emits confirm when the confirm button is clicked', async () => {
    const wrapper = mountModal()
    await confirmBtn(wrapper).trigger('click')
    expect(wrapper.emitted('confirm')).toBeTruthy()
    expect(wrapper.emitted('cancel')).toBeFalsy()
  })

  it('emits cancel when the cancel button is clicked', async () => {
    const wrapper = mountModal()
    await cancelBtn(wrapper).trigger('click')
    expect(wrapper.emitted('cancel')).toBeTruthy()
    expect(wrapper.emitted('confirm')).toBeFalsy()
  })
})
