// @vitest-environment jsdom
/**
 * ProtocolSelectorModal — unit tests
 *
 * Small but real behaviour:
 *   - title/subtitle render from props (with sensible defaults).
 *   - three protocol cards (WireGuard / OpenVPN / IPSec) are rendered.
 *   - clicking a card emits BOTH 'select' (with the protocol id) and 'close'.
 *   - the X button and the Dialog @close path emit 'close'.
 *
 * Headless Dialog/Transition primitives + ProtocolLogo are pass-through stubs
 * via mount-scoped global.stubs so the panel content renders inline and nothing
 * leaks across files.
 */
import { describe, it, expect } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import ProtocolSelectorModal from './ProtocolSelectorModal.vue'

const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({}) : [])
  },
})

const stubs = {
  TransitionRoot: passthrough('TransitionRoot'),
  TransitionChild: passthrough('TransitionChild'),
  Dialog: passthrough('Dialog'),
  DialogPanel: passthrough('DialogPanel'),
  DialogTitle: passthrough('DialogTitle'),
  ProtocolLogo: { name: 'ProtocolLogo', template: '<i class="plogo" />' },
}

function mountModal(props = {}) {
  return mount(ProtocolSelectorModal, {
    props: { open: true, ...props },
    global: { stubs },
  })
}

const cardFor = (w, label) => w.findAll('button').find((b) => b.text().includes(label))

describe('ProtocolSelectorModal', () => {
  it('renders the default title and subtitle', () => {
    const wrapper = mountModal()
    expect(wrapper.text()).toContain('Select Protocol')
    expect(wrapper.text()).toContain('Choose the VPN protocol for the new connection')
  })

  it('renders a custom title and subtitle from props', () => {
    const wrapper = mountModal({ title: 'Pick one', subtitle: 'do it now' })
    expect(wrapper.text()).toContain('Pick one')
    expect(wrapper.text()).toContain('do it now')
  })

  it('renders all three protocol cards', () => {
    const wrapper = mountModal()
    expect(cardFor(wrapper, 'WireGuard')).toBeTruthy()
    expect(cardFor(wrapper, 'OpenVPN')).toBeTruthy()
    expect(cardFor(wrapper, 'IPSec/IKEv2')).toBeTruthy()
  })

  it('emits select=wireguard and close when the WireGuard card is clicked', async () => {
    const wrapper = mountModal()
    await cardFor(wrapper, 'WireGuard').trigger('click')
    expect(wrapper.emitted('select')[0]).toEqual(['wireguard'])
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('emits select=openvpn when the OpenVPN card is clicked', async () => {
    const wrapper = mountModal()
    await cardFor(wrapper, 'OpenVPN').trigger('click')
    expect(wrapper.emitted('select')[0]).toEqual(['openvpn'])
  })

  it('emits select=ipsec when the IPSec card is clicked', async () => {
    const wrapper = mountModal()
    await cardFor(wrapper, 'IPSec/IKEv2').trigger('click')
    expect(wrapper.emitted('select')[0]).toEqual(['ipsec'])
  })

  it('emits close from the header X button', async () => {
    const wrapper = mountModal()
    // The X button is the only one with no protocol text and an svg child.
    const xBtn = wrapper.findAll('button').find((b) => b.find('svg').exists() && !/Wire|Open|IPSec/.test(b.text()))
    await xBtn.trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('renders a protocol logo per card', () => {
    const wrapper = mountModal()
    expect(wrapper.findAll('.plogo').length).toBe(3)
  })
})
