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
 *
 * The modal itself is built on the real Headless-UI TransitionRoot/Dialog/
 * DialogPanel/DialogTitle (the ".dlg" design system) — those are NOT stubbed,
 * so Headless-UI teleports the whole DialogPanel subtree (including the
 * stubbed Menu) into document.body. All rendered-DOM lookups below therefore
 * query document.body directly instead of the @vue/test-utils wrapper, and
 * Dialog's internal ResizeObserver usage needs a jsdom polyfill.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

// Headless-UI Dialog (the .dlg modal shell) needs ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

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
  // attachTo body so Headless-UI's Dialog can teleport its panel into a real
  // DOM node (the .dlg panel renders in document.body, not inside the wrapper).
  const wrapper = mount(AddSimpleTemplateModal, {
    props: { open: true, ...props },
    global: { stubs },
    attachTo: document.body,
  })
  await flushPromises()
  return wrapper
}

// Native <input>/<select> value setter — teleported nodes are plain DOM
// elements, not @vue/test-utils DOMWrappers, so drive them by hand.
function setInputValue(el, value) {
  el.value = value
  el.dispatchEvent(new Event('input'))
}

function nameInput() {
  return document.body.querySelector('input[placeholder="Mobile Full Tunnel"]')
}
function createBtn() {
  return [...document.body.querySelectorAll('button')].find((b) => b.textContent.includes('Create Template'))
}
async function pickInterface(ifaceName) {
  // The dropdown menu items render the bare interface name as their text.
  const item = [...document.body.querySelectorAll('button')].find((b) => b.textContent.trim() === ifaceName)
  item.click()
  await flushPromises()
}

beforeEach(() => {
  getInterfaces.mockReset()
  createPeerTemplate.mockReset()
  toastError.mockReset()
  toastSuccess.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
  // Remove any teleported Headless-UI dialog nodes left in body between tests.
  document.body.innerHTML = ''
})

describe('AddSimpleTemplateModal', () => {
  it('loads interfaces on open and lists them sorted A->Z', async () => {
    await mountModal()
    expect(getInterfaces).toHaveBeenCalled()
    const items = [...document.body.querySelectorAll('button')].filter((b) => /^wg-[a-z]$/.test(b.textContent.trim()))
    const order = items.map((b) => b.textContent.trim())
    expect(order).toEqual(['wg-a', 'wg-m', 'wg-z'])
  })

  it('keeps the Create button disabled until name and interface are set', async () => {
    await mountModal()
    expect(createBtn().hasAttribute('disabled')).toBe(true)
    setInputValue(nameInput(), 'Mobile Full')
    await flushPromises()
    // Name alone is not enough — interface still missing.
    expect(createBtn().hasAttribute('disabled')).toBe(true)
    await pickInterface('wg-a')
    expect(createBtn().hasAttribute('disabled')).toBe(false)
  })

  it('shows the recommended keepalive description for the default 25s', async () => {
    await mountModal()
    expect(document.body.textContent).toContain('recommended for mobile devices and NAT traversal')
  })

  it('reports keepalive disabled when set to 0', async () => {
    await mountModal()
    setInputValue(document.body.querySelector('input[type="number"]'), 0)
    await flushPromises()
    expect(document.body.textContent).toContain('Disabled (no keepalive packets)')
  })

  it('reports a custom keepalive interval above 25s', async () => {
    await mountModal()
    setInputValue(document.body.querySelector('input[type="number"]'), 40)
    await flushPromises()
    expect(document.body.textContent).toContain('custom keepalive interval')
  })

  it('renders the split-tunnel server-networks field only for routing-like interfaces in split mode', async () => {
    await mountModal()
    await pickInterface('wg-a') // routing role
    // Switch to split tunnel (the tunnel-type toggle is a clickable "ocard" div, not a button).
    const splitCard = [...document.body.querySelectorAll('.ocard')].find((el) => el.textContent.includes('Split'))
    splitCard.click()
    await flushPromises()
    // The routing-only field is identified by its "Networks Behind Server" label.
    expect(document.body.textContent).toContain('Networks Behind Server')
  })

  it('does not render the split server-networks field for an overlay_clients interface', async () => {
    await mountModal()
    await pickInterface('wg-z') // overlay_clients role -> not routing-like
    const splitCard = [...document.body.querySelectorAll('.ocard')].find((el) => el.textContent.includes('Split'))
    splitCard.click()
    await flushPromises()
    expect(document.body.textContent).not.toContain('Networks Behind Server')
  })

  it('submits a parsed templateData and emits created on success', async () => {
    createPeerTemplate.mockResolvedValue({ success: true })
    const wrapper = await mountModal()
    setInputValue(nameInput(), 'Mobile Full')
    await flushPromises()
    await pickInterface('wg-a')
    // saveTemplate is wired to the form's @submit.prevent, not the button click.
    document.body.querySelector('form').dispatchEvent(new Event('submit', { cancelable: true }))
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
    setInputValue(nameInput(), 'Dup')
    await flushPromises()
    await pickInterface('wg-a')
    document.body.querySelector('form').dispatchEvent(new Event('submit', { cancelable: true }))
    await flushPromises()
    expect(document.body.textContent).toContain('name already taken')
    expect(wrapper.emitted('created')).toBeFalsy()
  })
})
