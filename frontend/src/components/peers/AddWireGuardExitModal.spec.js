// @vitest-environment jsdom
/**
 * AddWireGuardExitModal — unit tests
 *
 * Modal that adds a WireGuard overlay exit point by importing a provider .conf.
 * Logic under test (pure computed/methods in <script setup>), asserted through
 * the rendered DOM and emitted events:
 *   - empty-state            "create one first" when interfaces=[]
 *   - sortedInterfaces       A->Z dropdown ordering (via AppListbox options)
 *   - validateExitName       length/charset/placeholder rejection branches
 *   - parseWireGuardConfig   extracts PublicKey/Endpoint/Address from an uploaded
 *                            .conf, derives country code + exit name from filename
 *   - isFormValid            gates the submit button (needs iface+pubkey+endpoint+name)
 *
 * No app-local services need mocking (handleSubmit's apiRequest is only hit when
 * the user clicks submit, which these tests do not). FileReader is jsdom-native
 * and only constructed inside the upload handler — never stubbed. The shared
 * headlessui primitives and AppListbox/AppSwitch are stubbed mount-scoped.
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

import AddWireGuardExitModal from './AddWireGuardExitModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passThroughStub = (name) => ({
  name,
  render() {
    const slot = this.$slots.default
    return h('div', slot ? slot({}) : [])
  },
})

// AppListbox stub that records the options it was handed so we can assert order.
const AppListboxStub = {
  name: 'AppListbox',
  props: ['modelValue', 'options', 'placeholder'],
  emits: ['update:modelValue'],
  render() {
    return h(
      'div',
      { class: 'listbox-stub' },
      (this.options || []).map((o) => h('span', { class: 'lbx-opt' }, o.label)),
    )
  },
}

const stubs = {
  TransitionRoot: passThroughStub('TransitionRoot'),
  TransitionChild: passThroughStub('TransitionChild'),
  Dialog: passThroughStub('Dialog'),
  DialogPanel: passThroughStub('DialogPanel'),
  DialogTitle: passThroughStub('DialogTitle'),
  AppListbox: AppListboxStub,
  AppSwitch: passThroughStub('AppSwitch'),
}

const IFACES = [
  { id: 1, interface_name: 'zulu' },
  { id: 2, interface_name: 'alpha' },
  { id: 3, interface_name: 'mike' },
]

function mountModal(interfaces = IFACES) {
  return mount(AddWireGuardExitModal, {
    props: { open: true, interfaces },
    global: { stubs },
  })
}

const SAMPLE_CONF = [
  '[Interface]',
  'PrivateKey = aPrivateKeyValue',
  'Address = 10.64.0.5/32, fd00::5/128',
  '',
  '[Peer]',
  'PublicKey = aPublicKeyValue',
  'Endpoint = 146.70.116.98:51820',
  'PresharedKey = aPresharedKeyValue',
  'AllowedIPs = 0.0.0.0/0',
].join('\n')

afterEach(() => {
  vi.restoreAllMocks()
})

describe('AddWireGuardExitModal', () => {
  it('shows an empty-state message when no interfaces are configured', async () => {
    const wrapper = mountModal([])
    await flushPromises()
    expect(wrapper.text()).toContain('No WireGuard overlay provider interfaces configured')
    expect(wrapper.find('form').exists()).toBe(false)
  })

  it('passes interface options to the listbox sorted A->Z', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const labels = wrapper.findAll('.lbx-opt').map((s) => s.text())
    expect(labels).toEqual(['alpha', 'mike', 'zulu'])
  })

  it('rejects an exit name shorter than 2 characters', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const input = wrapper.find('input[placeholder^="e.g., US-East"]')
    await input.setValue('a')
    await input.trigger('input')
    expect(wrapper.text()).toContain('at least 2 characters')
  })

  it('rejects placeholder exit names like "test"', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const input = wrapper.find('input[placeholder^="e.g., US-East"]')
    await input.setValue('test')
    await input.trigger('input')
    expect(wrapper.text()).toContain('not a placeholder')
  })

  it('rejects exit names with invalid characters', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const input = wrapper.find('input[placeholder^="e.g., US-East"]')
    await input.setValue('bad name!')
    await input.trigger('input')
    expect(wrapper.text()).toContain('letters, numbers, hyphens')
  })

  it('accepts a valid exit name without surfacing an error', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const input = wrapper.find('input[placeholder^="e.g., US-East"]')
    await input.setValue('US-East-1')
    await input.trigger('input')
    expect(wrapper.text()).not.toContain('Exit name must')
    expect(wrapper.text()).not.toContain('not a placeholder')
  })

  it('parses an uploaded .conf into public key, endpoint and country code', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const file = new File([SAMPLE_CONF], 'at-vie-wg-001.conf', { type: 'text/plain' })
    const fileInput = wrapper.find('input[type="file"]')
    Object.defineProperty(fileInput.element, 'files', { value: [file], configurable: true })
    await fileInput.trigger('change')

    // FileReader resolves asynchronously — wait for the parsed fields to populate.
    await vi.waitFor(() => {
      const pub = wrapper.find('input[placeholder="Imported from the .conf"]')
      expect(pub.element.value).toBe('aPublicKeyValue')
    })
    const endpoint = wrapper.find('input[placeholder^="Imported from the .conf (e.g."]')
    expect(endpoint.element.value).toBe('146.70.116.98:51820')
    // Country code derived from "at-..." filename prefix.
    const cc = wrapper.find('input[placeholder="US"]')
    expect(cc.element.value).toBe('AT')
  })

  it('keeps the submit button disabled until a config and name are present', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const submit = wrapper.find('button[type="submit"]')
    expect(submit.attributes('disabled')).toBeDefined()

    // Provide a name but still no parsed key/endpoint -> still invalid.
    const input = wrapper.find('input[placeholder^="e.g., US-East"]')
    await input.setValue('Vienna')
    await input.trigger('input')
    expect(wrapper.find('button[type="submit"]').attributes('disabled')).toBeDefined()
  })
})
