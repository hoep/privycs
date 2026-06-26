// @vitest-environment jsdom
/**
 * AppFileButton — unit tests
 *
 * On-brand button driving a visually-hidden native <input type=file>. We
 * stub the Heroicon, assert: label/accept/multiple binding, that the button
 * click forwards to the hidden input, that a single-file change shows the
 * file name + re-emits the native event, the multi-file count label, and
 * that clearing the selection clears the name.
 */
import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import AppFileButton from './AppFileButton.vue'

const stubs = { ArrowUpTrayIcon: { template: '<span />' } }

function mountButton(props = {}) {
  return mount(AppFileButton, { props, global: { stubs } })
}

// Build a change-like event with a fake FileList.
function changeEvent(names) {
  const files = names.map((name) => ({ name }))
  files.length = names.length
  return { target: { files } }
}

describe('AppFileButton', () => {
  it('renders the default label and a hidden file input', () => {
    const wrapper = mountButton()
    expect(wrapper.get('button').text()).toContain('Choose file')
    const input = wrapper.get('input[type=file]')
    expect(input.classes()).toContain('sr-only')
  })

  it('renders a custom label', () => {
    const wrapper = mountButton({ label: 'Upload avatar' })
    expect(wrapper.get('button').text()).toContain('Upload avatar')
  })

  it('binds accept and multiple to the native input', () => {
    const wrapper = mountButton({ accept: '.conf,.ovpn', multiple: true })
    const input = wrapper.get('input[type=file]')
    expect(input.attributes('accept')).toBe('.conf,.ovpn')
    expect(input.element.multiple).toBe(true)
  })

  it('forwards a button click to the hidden input', async () => {
    const wrapper = mountButton()
    const clickSpy = vi.spyOn(wrapper.vm.$refs.input, 'click')
    await wrapper.get('button').trigger('click')
    expect(clickSpy).toHaveBeenCalled()
  })

  it('shows the chosen file name and re-emits the native change event', async () => {
    const wrapper = mountButton()
    const evt = changeEvent(['server.conf'])
    await wrapper.get('input[type=file]').trigger('change')
    // Drive onChange directly with a controllable FileList payload.
    wrapper.vm.onChange(evt)
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('server.conf')
    const emitted = wrapper.emitted('change')
    expect(emitted).toBeTruthy()
    expect(emitted[emitted.length - 1][0]).toBe(evt)
  })

  it('shows an "N files" summary when multiple files are selected', async () => {
    const wrapper = mountButton({ multiple: true })
    wrapper.vm.onChange(changeEvent(['a.conf', 'b.conf', 'c.conf']))
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('3 files')
  })

  it('clears the displayed name when the selection is empty', async () => {
    const wrapper = mountButton()
    wrapper.vm.onChange(changeEvent(['x.conf']))
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('x.conf')
    wrapper.vm.onChange(changeEvent([]))
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).not.toContain('x.conf')
  })

  it('disables the button when disabled', () => {
    const wrapper = mountButton({ disabled: true })
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
  })
})
