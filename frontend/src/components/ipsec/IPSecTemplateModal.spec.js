// @vitest-environment jsdom
/**
 * IPSecTemplateModal — unit tests
 *
 * Create/edit dialog for IPSec connection templates. Logic under test:
 *   - isEditMode (template prop != null), isFormValid (name + interface)
 *   - sortedInterfaces orders by interface_name case-insensitively
 *   - getIkeVersion parses '1'/'2' from interface_mode; getAuthLabel maps labels
 *   - onInterfaceSelected pre-fills name + full-tunnel + crypto from the iface
 *   - loadTemplate hydrates formData (incl. array→CSV bypass/push/peer fields)
 *   - submitForm builds the payload (full-tunnel TS + split CSV parsing) and
 *     calls create vs update, toasts, emits saved+close
 *
 * `@/services/ipsecTemplatesApi`, `@/services/ipsecApi` and
 * `@/composables/useToast` are APP-LOCAL → vi.mock'd, reset per-test. The
 * constants (TEMPLATE_TYPES/etc.) come through the real module via the mock
 * factory's importActual so the component's lookups behave realistically.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const createIPSecTemplate = vi.fn()
const updateIPSecTemplate = vi.fn()
const listIPSecInterfaces = vi.fn()
const showToast = vi.fn()

vi.mock('@/services/ipsecTemplatesApi', async (orig) => {
  const actual = await orig()
  return {
    ...actual,
    createIPSecTemplate: (...a) => createIPSecTemplate(...a),
    updateIPSecTemplate: (...a) => updateIPSecTemplate(...a),
  }
})
vi.mock('@/services/ipsecApi', () => ({
  listIPSecInterfaces: (...a) => listIPSecInterfaces(...a),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast: (...a) => showToast(...a) }),
}))

import IPSecTemplateModal from './IPSecTemplateModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passthrough = (name) => ({
  name,
  props: ['options', 'modelValue', 'text', 'parentDefaults'],
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ active: false, selected: false, checked: false }) : [])
  },
})
// Leaf stub: renders NOTHING (no slot), so nested headless *Label internals
// never mount (the real *Label throws "not inside a parent" in jsdom).
const leaf = (name) => ({ name, render() { return h('span') } })

const STUBS = {}
// Outer dialog scaffolding renders its slot so the form mounts.
for (const n of [
  'Dialog', 'DialogPanel', 'DialogTitle', 'TransitionRoot', 'TransitionChild',
]) STUBS[n] = passthrough(n)
// Headless form widgets (Listbox/RadioGroup/Switch families) and their
// *Label children render NOTHING — the real @headlessui Label throws
// "not inside a parent" in jsdom when its provider isn't fully wired. We
// only exercise script-side logic, so an empty leaf is safe.
for (const n of [
  'Listbox', 'ListboxButton', 'ListboxOptions', 'ListboxOption', 'ListboxLabel',
  'RadioGroup', 'RadioGroupOption', 'RadioGroupLabel', 'SwitchGroup', 'SwitchLabel',
  'AppListbox', 'AppSwitch', 'BypassNetworkSelector', 'AppTooltip',
]) STUBS[n] = leaf(n)

function mountCmp(props = { open: true, template: null }) {
  return mount(IPSecTemplateModal, { props, global: { stubs: STUBS } })
}

beforeEach(() => {
  createIPSecTemplate.mockReset().mockResolvedValue({ id: 1 })
  updateIPSecTemplate.mockReset().mockResolvedValue({})
  listIPSecInterfaces.mockReset().mockResolvedValue({ interfaces: [] })
  showToast.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('IPSecTemplateModal', () => {
  it('isEditMode follows the template prop', async () => {
    const wrapper = mountCmp({ open: true, template: null })
    await flushPromises()
    expect(wrapper.vm.isEditMode).toBe(false)
    await wrapper.setProps({ template: { id: 9, template_name: 'X' } })
    await flushPromises()
    expect(wrapper.vm.isEditMode).toBe(true)
  })

  it('getIkeVersion parses the IKE version and defaults to 2', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.getIkeVersion('ikev1')).toBe('1')
    expect(wrapper.vm.getIkeVersion('IKEv2')).toBe('2')
    expect(wrapper.vm.getIkeVersion('')).toBe('2')
  })

  it('sortedInterfaces orders by interface_name case-insensitively', async () => {
    listIPSecInterfaces.mockResolvedValue({ interfaces: [
      { id: 2, interface_name: 'beta' },
      { id: 1, interface_name: 'Alpha' },
    ] })
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.sortedInterfaces.map((i) => i.id)).toEqual([1, 2])
  })

  it('isFormValid requires a name and a selected interface', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBeFalsy()
    wrapper.vm.formData.template_name = 'My template'
    wrapper.vm.selectedInterface = { id: 1, interface_name: 'wg0' }
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBeTruthy()
  })

  it('onInterfaceSelected pre-fills name, full-tunnel and crypto from the interface', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.onInterfaceSelected({
      id: 5, interface_name: 'edge0', local_ts: ['0.0.0.0/0'], remote_ts: [],
      auth_method: 'pubkey', interface_mode: 'ikev2', dpd_delay: '45s',
    })
    expect(wrapper.vm.formData.template_name).toBe('edge0 Template')
    expect(wrapper.vm.fullTunnel).toBe(true)
    expect(wrapper.vm.formData.auth_method).toBe('pubkey')
    expect(wrapper.vm.formData.dpd_delay).toBe('45s')
    expect(wrapper.vm.formData.interface_id).toBe(5)
  })

  it('onInterfaceSelected with explicit TS keeps split-tunnel inputs', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.onInterfaceSelected({
      id: 6, interface_name: 'split0',
      local_ts: ['10.0.0.0/24'], remote_ts: ['192.168.1.0/24'],
    })
    expect(wrapper.vm.fullTunnel).toBe(false)
    expect(wrapper.vm.localTsInput).toBe('10.0.0.0/24')
    expect(wrapper.vm.remoteTsInput).toBe('192.168.1.0/24')
  })

  it('loadTemplate converts array bypass/peer fields to comma-joined strings', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.loadTemplate({
      template_name: 'T', bypass_networks: ['10.0.0.0/8', '172.16.0.0/12'],
      peer_networks: ['192.168.5.0/24'], local_ts: ['0.0.0.0/0'], remote_ts: ['0.0.0.0/0'],
    })
    expect(wrapper.vm.formData.bypass_networks).toBe('10.0.0.0/8, 172.16.0.0/12')
    expect(wrapper.vm.formData.peer_networks).toBe('192.168.5.0/24')
    expect(wrapper.vm.fullTunnel).toBe(true)
  })

  it('submitForm (create) sends full-tunnel TS, toasts success and emits saved+close', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.formData.template_name = 'New'
    wrapper.vm.selectedInterface = { id: 3, interface_name: 'wg0' }
    wrapper.vm.formData.interface_id = 3
    wrapper.vm.fullTunnel = true
    await wrapper.vm.submitForm()
    await flushPromises()
    expect(createIPSecTemplate).toHaveBeenCalledTimes(1)
    const payload = createIPSecTemplate.mock.calls[0][0]
    expect(payload.local_ts).toEqual(['0.0.0.0/0', '::/0'])
    expect(payload.template_name).toBe('New')
    expect(showToast).toHaveBeenCalledWith('Template created successfully', 'success')
    expect(wrapper.emitted('saved')).toBeTruthy()
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('submitForm (edit) calls update with the template id', async () => {
    const wrapper = mountCmp({ open: true, template: { id: 42, template_name: 'Existing' } })
    await flushPromises()
    wrapper.vm.selectedInterface = { id: 3, interface_name: 'wg0' }
    wrapper.vm.formData.template_name = 'Existing'
    await wrapper.vm.submitForm()
    await flushPromises()
    expect(updateIPSecTemplate).toHaveBeenCalledWith(42, expect.any(Object))
    expect(showToast).toHaveBeenCalledWith('Template updated successfully', 'success')
  })
})
