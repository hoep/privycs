// @vitest-environment jsdom
/**
 * PeerCloneMoveDialog — unit tests
 *
 * Three-step (config -> preview -> result) wizard that clones/moves peers to a
 * different interface. Logic under test (all in script):
 *   - protocolLabel computed maps protocol slug -> display name (fallback raw)
 *   - watch(isOpen) resets the wizard and loadInterfaces() (filters out the
 *     source interface, normalises address array -> string)
 *   - sortedAvailableInterfaces sorts the dropdown A->Z
 *   - selectedTarget computed resolves targetInterfaceId -> the chosen object
 *   - loadPreview() calls previewPeerCloneMove and previewOkCount counts the
 *     ok/reassigned rows; formatIP() takes the first CIDR of a comma list
 *   - execute() calls executePeerCloneMove; close() emits 'completed' only when
 *     a result succeeded, always emits 'close'
 *
 * APP-LOCAL services (interfacesApi, peerCloneMoveApi) are vi.mock'd and reset
 * per-test. Headlessui Dialog/Menu/RadioGroup/Switch primitives plus AppSwitch
 * are stubbed mount-scoped via global.stubs (never vi.mock a shared lib).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const getInterfaces = vi.fn()
const previewPeerCloneMove = vi.fn()
const executePeerCloneMove = vi.fn()

vi.mock('@/services/interfacesApi.js', () => ({
  getInterfaces: (...a) => getInterfaces(...a),
}))
vi.mock('@/services/peerCloneMoveApi', () => ({
  previewPeerCloneMove: (...a) => previewPeerCloneMove(...a),
  executePeerCloneMove: (...a) => executePeerCloneMove(...a),
}))

import PeerCloneMoveDialog from './PeerCloneMoveDialog.vue'

const INTERFACES = [
  { id: 1, interface_name: 'wg-src', agent_id: 'a1', address: ['10.0.0.1/24'] },
  { id: 2, interface_name: 'wg-z', agent_id: 'a2', address: ['10.0.2.1/24'] },
  { id: 3, interface_name: 'wg-a', agent_id: 'a3', address: ['10.0.3.1/24'] },
]

const slotScopeStub = (name) => ({
  name,
  render() {
    const slot = this.$slots.default
    return h('div', slot ? slot({ active: false, open: true, checked: false }) : [])
  },
})

const stubs = {
  TransitionRoot: slotScopeStub('TransitionRoot'),
  TransitionChild: slotScopeStub('TransitionChild'),
  Dialog: slotScopeStub('Dialog'),
  DialogPanel: slotScopeStub('DialogPanel'),
  DialogTitle: slotScopeStub('DialogTitle'),
  Menu: slotScopeStub('Menu'),
  MenuButton: slotScopeStub('MenuButton'),
  MenuItems: slotScopeStub('MenuItems'),
  MenuItem: slotScopeStub('MenuItem'),
  RadioGroup: slotScopeStub('RadioGroup'),
  RadioGroupOption: slotScopeStub('RadioGroupOption'),
  SwitchGroup: { name: 'SwitchGroup', template: '<div><slot /></div>' },
  SwitchLabel: { name: 'SwitchLabel', template: '<div><slot /></div>' },
  AppSwitch: { name: 'AppSwitch', template: '<button />' },
}

const PEER = { id: 7, peer_name: 'phone' }

async function mountDialog(props = {}) {
  getInterfaces.mockResolvedValue({ interfaces: INTERFACES })
  // The wizard seeds its state from the isOpen false->true watch transition
  // (there is no onMounted loader), so we mount closed then open it.
  // NOTE: default protocol is 'openvpn' here on purpose — the wireguard-only
  // headlessui SwitchGroup block requires a real Switch provide/inject context
  // that we deliberately do not reproduce; openvpn exercises the exact same
  // interface/preview/execute logic without that branch.
  const wrapper = mount(PeerCloneMoveDialog, {
    props: {
      isOpen: false,
      peerIds: [7],
      selectedPeers: [PEER],
      sourceInterfaceId: 1,
      protocol: 'openvpn',
      ...props,
    },
    global: { stubs },
  })
  await wrapper.setProps({ isOpen: true })
  await flushPromises()
  return wrapper
}

async function pickTarget(wrapper, name) {
  const item = wrapper.findAll('button').find((b) => b.text().includes(name))
  await item.trigger('click')
}
function btnByText(wrapper, text) {
  return wrapper.findAll('button').find((b) => b.text().includes(text))
}

beforeEach(() => {
  getInterfaces.mockReset()
  previewPeerCloneMove.mockReset()
  executePeerCloneMove.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('PeerCloneMoveDialog', () => {
  it('maps the protocol slug to a display label and filters the source interface out', async () => {
    const wrapper = await mountDialog({ protocol: 'openvpn' })
    expect(wrapper.text()).toContain('OpenVPN')
    // Source interface (wg-src, id 1) must be excluded from the dropdown.
    expect(wrapper.text()).not.toContain('wg-src')
    expect(wrapper.text()).toContain('wg-a')
    expect(wrapper.text()).toContain('wg-z')
  })

  it('falls back to the raw protocol string for an unknown protocol', async () => {
    const wrapper = await mountDialog({ protocol: 'l2tp' })
    expect(wrapper.text()).toContain('l2tp')
  })

  it('lists the target interfaces sorted A->Z (sortedAvailableInterfaces)', async () => {
    const wrapper = await mountDialog()
    const names = wrapper.findAll('button')
      .map((b) => b.text().trim())
      .filter((t) => t === 'wg-a' || t === 'wg-z' || t.startsWith('wg-a') || t.startsWith('wg-z'))
    const firstA = names.findIndex((t) => t.startsWith('wg-a'))
    const firstZ = names.findIndex((t) => t.startsWith('wg-z'))
    expect(firstA).toBeGreaterThanOrEqual(0)
    expect(firstA).toBeLessThan(firstZ)
  })

  it('reflects the picked interface via the selectedTarget computed in the trigger', async () => {
    const wrapper = await mountDialog()
    await pickTarget(wrapper, 'wg-a')
    // The dropdown trigger now shows the chosen interface name + its agent id.
    expect(wrapper.text()).toContain('wg-a')
    expect(wrapper.text()).toContain('a3')
  })

  it('runs the preview, counts ok/reassigned rows (previewOkCount), and formats the IP', async () => {
    previewPeerCloneMove.mockResolvedValue({
      peers: [
        { peer_id: 7, peer_name: 'phone', source_ip: '10.0.0.7/32, fd00::7/128', target_ip: '10.0.3.7/32', status: 'ok' },
        { peer_id: 8, peer_name: 'laptop', source_ip: '', target_ip: '', status: 'error' },
      ],
    })
    const wrapper = await mountDialog()
    await pickTarget(wrapper, 'wg-a')
    await btnByText(wrapper, 'Preview').trigger('click')
    await flushPromises()
    expect(previewPeerCloneMove).toHaveBeenCalledTimes(1)
    // formatIP takes only the first comma-separated CIDR.
    expect(wrapper.text()).toContain('10.0.0.7/32')
    expect(wrapper.text()).not.toContain('fd00::7/128')
    // previewOkCount = 1 -> the execute button labels a single peer.
    expect(wrapper.text()).toContain('Clone 1 Peer')
  })

  it('executes the clone/move and emits completed + close when a result succeeds', async () => {
    previewPeerCloneMove.mockResolvedValue({
      peers: [{ peer_id: 7, peer_name: 'phone', source_ip: '10.0.0.7/32', target_ip: '10.0.3.7/32', status: 'ok' }],
    })
    executePeerCloneMove.mockResolvedValue({
      results: [{ source_peer_id: 7, peer_name: 'phone', target_ip: '10.0.3.7/32', status: 'ok' }],
      summary: { total: 1, success: 1, failed: 0 },
    })
    const wrapper = await mountDialog()
    await pickTarget(wrapper, 'wg-a')
    await btnByText(wrapper, 'Preview').trigger('click')
    await flushPromises()
    await btnByText(wrapper, 'Clone 1 Peer').trigger('click')
    await flushPromises()
    expect(executePeerCloneMove).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('1/1')
    // Close from a successful result emits BOTH completed and close.
    await btnByText(wrapper, 'Close').trigger('click')
    expect(wrapper.emitted('completed')).toBeTruthy()
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('emits only close (never completed) when cancelled from the config step', async () => {
    const wrapper = await mountDialog()
    await btnByText(wrapper, 'Cancel').trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
    expect(wrapper.emitted('completed')).toBeFalsy()
  })

  it('surfaces a preview API error as an error row without throwing', async () => {
    previewPeerCloneMove.mockRejectedValue(new Error('preview blew up'))
    const wrapper = await mountDialog()
    await pickTarget(wrapper, 'wg-a')
    await btnByText(wrapper, 'Preview').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('preview blew up')
    // No ok rows -> the execute button is not rendered.
    expect(btnByText(wrapper, 'Clone 1 Peer')).toBeUndefined()
  })
})
