// @vitest-environment jsdom
/**
 * DialogContainer — unit tests
 *
 * Global confirm/alert dialog rendered from the useDialog() store. Logic under
 * test (all in the script):
 *   - accentVariant computed maps confirmButtonClass ('red'/'green') and
 *     dialog.type ('error'/'warning') to a design-system variant
 *   - getIcon picks the icon component from the same vocabulary
 *   - getIconBgClass / getIconColorClass always return the primary tints
 *   - handleConfirm invokes onConfirm; handleCancel prefers onCancel, else falls
 *     back to onConfirm (alert dialogs close on outside-click)
 *   - title/message/buttons render from the store; the Cancel button only shows
 *     for type==='confirm'
 *
 * useDialog is the real APP-LOCAL singleton store (a shared ref) — we drive it
 * directly via its exported `dialog` ref and reset it in afterEach so state
 * never leaks between tests. Headless Dialog/Transition + heroicons are
 * pass-through stubs via mount-scoped global.stubs.
 */
import { describe, it, expect, afterEach, vi } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import DialogContainer from './DialogContainer.vue'
import { useDialog } from '@/composables/useDialog'
import {
  ExclamationTriangleIcon,
  CheckCircleIcon,
  XCircleIcon,
  InformationCircleIcon,
} from '@heroicons/vue/24/outline'

const { dialog } = useDialog()

const baseDialog = () => ({
  show: true,
  type: 'confirm',
  title: 'Title',
  message: 'Message',
  confirmText: 'Confirm',
  cancelText: 'Cancel',
  onConfirm: null,
  onCancel: null,
  confirmButtonClass: 'bg-primary-600 hover:bg-primary-500 text-white',
})

const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({}) : [])
  },
})

function mountContainer() {
  return mount(DialogContainer, {
    global: {
      stubs: {
        TransitionRoot: passthrough('TransitionRoot'),
        TransitionChild: passthrough('TransitionChild'),
        Dialog: passthrough('Dialog'),
        DialogPanel: passthrough('DialogPanel'),
        DialogTitle: passthrough('DialogTitle'),
        ExclamationTriangleIcon: { name: 'ExclamationTriangleIcon', render: () => h('span', { class: 'i-warn' }) },
        CheckCircleIcon: { name: 'CheckCircleIcon', render: () => h('span', { class: 'i-ok' }) },
        XCircleIcon: { name: 'XCircleIcon', render: () => h('span', { class: 'i-err' }) },
        InformationCircleIcon: { name: 'InformationCircleIcon', render: () => h('span', { class: 'i-info' }) },
      },
    },
  })
}

afterEach(() => {
  dialog.value = { ...baseDialog(), show: false }
})

describe('DialogContainer', () => {
  it('renders title, message and confirm text from the store', () => {
    dialog.value = { ...baseDialog(), title: 'Delete?', message: 'Are you sure?', confirmText: 'Yes' }
    const wrapper = mountContainer()
    expect(wrapper.text()).toContain('Delete?')
    expect(wrapper.text()).toContain('Are you sure?')
    expect(wrapper.text()).toContain('Yes')
  })

  it('shows the Cancel button only for confirm dialogs', () => {
    dialog.value = { ...baseDialog(), type: 'confirm', cancelText: 'Nope' }
    let wrapper = mountContainer()
    expect(wrapper.text()).toContain('Nope')

    dialog.value = { ...baseDialog(), type: 'alert', cancelText: 'Nope' }
    wrapper = mountContainer()
    expect(wrapper.text()).not.toContain('Nope')
  })

  it('accentVariant maps red class -> danger and getIcon picks the warning icon', () => {
    dialog.value = { ...baseDialog(), confirmButtonClass: 'bg-error-600 text-red-something' }
    const wrapper = mountContainer()
    expect(wrapper.vm.accentVariant).toBe('danger')
    expect(wrapper.vm.getIcon()).toBe(ExclamationTriangleIcon)
  })

  it('accentVariant maps green class -> success and getIcon picks the check icon', () => {
    dialog.value = { ...baseDialog(), confirmButtonClass: 'btn-green text-white' }
    const wrapper = mountContainer()
    expect(wrapper.vm.accentVariant).toBe('success')
    expect(wrapper.vm.getIcon()).toBe(CheckCircleIcon)
  })

  it('accentVariant falls back to type (error -> danger, warning -> warning, else info)', () => {
    dialog.value = { ...baseDialog(), type: 'error', confirmButtonClass: 'bg-primary-600' }
    expect(mountContainer().vm.accentVariant).toBe('danger')

    dialog.value = { ...baseDialog(), type: 'warning', confirmButtonClass: 'bg-primary-600' }
    expect(mountContainer().vm.accentVariant).toBe('warning')

    dialog.value = { ...baseDialog(), type: 'confirm', confirmButtonClass: 'bg-primary-600' }
    expect(mountContainer().vm.accentVariant).toBe('info')
  })

  it('getIcon returns XCircle for an error dialog and Information for the default', () => {
    dialog.value = { ...baseDialog(), type: 'error', confirmButtonClass: 'bg-primary-600' }
    expect(mountContainer().vm.getIcon()).toBe(XCircleIcon)

    dialog.value = { ...baseDialog(), type: 'confirm', confirmButtonClass: 'bg-primary-600' }
    expect(mountContainer().vm.getIcon()).toBe(InformationCircleIcon)
  })

  it('handleConfirm invokes onConfirm', async () => {
    const onConfirm = vi.fn()
    dialog.value = { ...baseDialog(), type: 'confirm', onConfirm, onCancel: vi.fn() }
    const wrapper = mountContainer()
    await wrapper.vm.handleConfirm()
    expect(onConfirm).toHaveBeenCalledTimes(1)
  })

  it('handleCancel prefers onCancel, else falls back to onConfirm', async () => {
    const onCancel = vi.fn()
    const onConfirm = vi.fn()
    dialog.value = { ...baseDialog(), onConfirm, onCancel }
    let wrapper = mountContainer()
    await wrapper.vm.handleCancel()
    expect(onCancel).toHaveBeenCalledTimes(1)
    expect(onConfirm).not.toHaveBeenCalled()

    // Alert dialog: no onCancel -> outside-click closes via onConfirm
    const onConfirm2 = vi.fn()
    dialog.value = { ...baseDialog(), type: 'alert', onConfirm: onConfirm2, onCancel: null }
    wrapper = mountContainer()
    await wrapper.vm.handleCancel()
    expect(onConfirm2).toHaveBeenCalledTimes(1)
  })

  it('icon bg/color helpers always return the primary tint classes', () => {
    dialog.value = { ...baseDialog(), confirmButtonClass: 'btn-neutral' }
    const wrapper = mountContainer()
    expect(wrapper.vm.getIconBgClass()).toContain('bg-primary-100')
    expect(wrapper.vm.getIconColorClass()).toContain('text-primary-600')
  })
})
