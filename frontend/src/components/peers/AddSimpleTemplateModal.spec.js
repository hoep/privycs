// @vitest-environment jsdom
/**
 * AddSimpleTemplateModal — unit tests
 *
 * The "create simple peer template" modal. Logic under test (all in script):
 *   - watch(open) -> resetForm() + loadInterfaces() (getInterfaces normaliser
 *     handles array / {data} / {interfaces} shapes)
 *   - sortedInterfaces computed sorts the dropdown A->Z (numeric, case-insens.)
 *   - interface-role computeds (isOverlayClientInterface / isRoutingLikeInterface)
 *     gate which extra fields render once an interface is picked
 *   - keepaliveDescription computed branches on persistent_keepalive (0 / <=25 / >25)
 *   - isFormValid gates the Create button :disabled (needs name + interface_id)
 *   - saveTemplate parses comma networks and calls createPeerTemplate
 *
 * APP-LOCAL services (interfacesApi, peerTemplatesApi) and the useToast
 * composable are vi.mock'd + reset per-test. Child modals/selectors and the
 * headlessui Menu primitives are stubbed mount-scoped via global.stubs (never
 * vi.mock a shared lib). NumberInput is stubbed to a plain number input so we
 * can drive keepalive deterministically.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const getInterfaces = vi.fn()
const createPeerTemplate = vi.fn()
const toastError = vi.fn()
const toastSuccess = vi.fn()

vi.mock('@/services/interfacesApi', () => ({
  getInterfaces: (...a) => getInterfaces(...a),
}))
vi.mock('@/services/peerTemplatesApi', () => ({
  createPeerTemplate: (...a) => createPeerTemplate(...a),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ error: toastError, success: toastSuccess }),
}))

import AddSimpleTemplateModal from './AddSimpleTemplateModal.vue'

const INTERFACES = [
  { id: 10, interface_name: 'wg-z', interface_role: 'overlay_clients' },
  { id: 11, interface_name: 'wg-a', interface_role: 'routing' },
  { id: 12, interface_name: 'wg-m', interface_role: 'overlay_providers' },
]

// headlessui pass-through that exposes the { active } / { open } slot scope.
const slotScopeStub = (name) => ({
  name,
  render() {
    const slot = this.$slots.default
    return h('div', slot ? slot({ active: false, open: true }) : [])
  },
})

const NumberInputStub = {
  name: 'NumberInput',
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template: `<input type="number" :value="modelValue" @input="$emit('update:modelValue', Number($event.target.value))" />`,
}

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
  NumberInput: NumberInputStub,
  AllowedIpsGeneratorModal: { name: 'AllowedIpsGeneratorModal', template: '<div />' },
  BypassNetworkSelector: { name: 'BypassNetworkSelector', template: '<div />' },
  ExcludedNetworkSelector: { name: 'ExcludedNetworkSelector', template: '<div />' },
  AppTooltip: { name: 'AppTooltip', template: '<div><slot /></div>' },
}

async function mountModal(props = {}) {
  getInterfaces.mockResolvedValue(INTERFACES)
  const wrapper = mount(AddSimpleTemplateModal, {
    props: { open: true, ...props },
    global: { stubs },
  })
  await flushPromises()
  return wrapper
}

function nameInput(wrapper) {
  return wrapper.find('input[placeholder="Mobile Full Tunnel"]')
}
function createBtn(wrapper) {
  return wrapper.findAll('button').find((b) => b.text().includes('Create Template'))
}
async function pickInterface(wrapper, ifaceName) {
  // The dropdown menu items render the bare interface name as their text.
  const item = wrapper.findAll('button').find((b) => b.text().trim() === ifaceName)
  await item.trigger('click')
}

beforeEach(() => {
  getInterfaces.mockReset()
  createPeerTemplate.mockReset()
  toastError.mockReset()
  toastSuccess.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('AddSimpleTemplateModal', () => {
  it('loads interfaces on open and lists them sorted A->Z', async () => {
    const wrapper = await mountModal()
    expect(getInterfaces).toHaveBeenCalled()
    const items = wrapper.findAll('button').filter((b) => /^wg-[a-z]$/.test(b.text().trim()))
    const order = items.map((b) => b.text().trim())
    expect(order).toEqual(['wg-a', 'wg-m', 'wg-z'])
  })

  it('keeps the Create button disabled until name and interface are set', async () => {
    const wrapper = await mountModal()
    expect(createBtn(wrapper).attributes('disabled')).toBeDefined()
    await nameInput(wrapper).setValue('Mobile Full')
    // Name alone is not enough — interface still missing.
    expect(createBtn(wrapper).attributes('disabled')).toBeDefined()
    await pickInterface(wrapper, 'wg-a')
    expect(createBtn(wrapper).attributes('disabled')).toBeUndefined()
  })

  it('shows the recommended keepalive description for the default 25s', async () => {
    const wrapper = await mountModal()
    expect(wrapper.text()).toContain('recommended for mobile devices and NAT traversal')
  })

  it('reports keepalive disabled when set to 0', async () => {
    const wrapper = await mountModal()
    await wrapper.find('input[type="number"]').setValue(0)
    expect(wrapper.text()).toContain('Disabled (no keepalive packets)')
  })

  it('reports a custom keepalive interval above 25s', async () => {
    const wrapper = await mountModal()
    await wrapper.find('input[type="number"]').setValue(40)
    expect(wrapper.text()).toContain('custom keepalive interval')
  })

  it('renders the split-tunnel server-networks field only for routing-like interfaces in split mode', async () => {
    const wrapper = await mountModal()
    await pickInterface(wrapper, 'wg-a') // routing role
    // Switch to split tunnel.
    const splitBtn = wrapper.findAll('button').find((b) => b.text().includes('Split'))
    await splitBtn.trigger('click')
    // The routing-only field is identified by its "Networks Behind Server" label.
    expect(wrapper.text()).toContain('Networks Behind Server')
  })

  it('does not render the split server-networks field for an overlay_clients interface', async () => {
    const wrapper = await mountModal()
    await pickInterface(wrapper, 'wg-z') // overlay_clients role -> not routing-like
    const splitBtn = wrapper.findAll('button').find((b) => b.text().includes('Split'))
    await splitBtn.trigger('click')
    expect(wrapper.text()).not.toContain('Networks Behind Server')
  })

  it('submits a parsed templateData and emits created on success', async () => {
    createPeerTemplate.mockResolvedValue({ success: true })
    const wrapper = await mountModal()
    await nameInput(wrapper).setValue('Mobile Full')
    await pickInterface(wrapper, 'wg-a')
    // saveTemplate is wired to the form's @submit.prevent, not the button click.
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()
    expect(createPeerTemplate).toHaveBeenCalledTimes(1)
    const payload = createPeerTemplate.mock.calls[0][0]
    expect(payload.template_name).toBe('Mobile Full')
    expect(payload.interface_id).toBe(11)
    expect(wrapper.emitted('created')).toBeTruthy()
  })

  it('surfaces the server-side error when creation reports failure', async () => {
    createPeerTemplate.mockResolvedValue({ success: false, error: 'name already taken' })
    const wrapper = await mountModal()
    await nameInput(wrapper).setValue('Dup')
    await pickInterface(wrapper, 'wg-a')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()
    expect(wrapper.text()).toContain('name already taken')
    expect(wrapper.emitted('created')).toBeFalsy()
  })
})
