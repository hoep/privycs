// @vitest-environment jsdom
/**
 * AddExitModal — unit tests
 *
 * "Add / edit OpenVPN overlay exit" modal. The TransitionRoot is always shown
 * (:show="true"), so we pass a `provider` prop on mount to skip the network
 * load (onMounted only calls loadProviders when neither provider nor exit is
 * set). Logic under test:
 *   - isEditing / hasExistingPassword: derived from the `exit` prop
 *   - activeProvider: prefers the provider prop, else the picked id
 *   - sortedOverlayInterfaces: case-insensitive A->Z sort
 *   - selectInterface / onSelectInterface: pick an interface + auto-pick the
 *     provider that shares its agent_id
 *   - validateExitName: length, charset and placeholder rules
 *   - form prefill from the `exit` prop in edit mode
 *
 * APP-LOCAL service modules (@/services/openvpnOverlayApi, @/services/openvpnApi)
 * are vi.mock'd and reset per-test. Headless UI + child components are
 * mount-scoped stubs; no SHARED lib is vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const getProviders = vi.fn()
const createExit = vi.fn()
const updateExit = vi.fn()
const getOpenVPNInterfaces = vi.fn()

vi.mock('@/services/openvpnOverlayApi', () => ({
  getProviders: (...a) => getProviders(...a),
  createExit: (...a) => createExit(...a),
  updateExit: (...a) => updateExit(...a),
}))
vi.mock('@/services/openvpnApi', () => ({
  getOpenVPNInterfaces: (...a) => getOpenVPNInterfaces(...a),
}))

import AddExitModal from './AddExitModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passthrough = (tag = 'div') => ({ template: `<${tag}><slot /></${tag}>` })
const inert = { template: '<div />' }

const stubs = {
  Dialog: passthrough(),
  DialogPanel: passthrough(),
  DialogTitle: { template: '<h3><slot /></h3>' },
  TransitionRoot: passthrough(),
  TransitionChild: passthrough(),
  NumberInput: inert,
  AppListbox: inert,
}

const PROVIDER = { id: 'prov-1', provider_name: 'NordExit', agent_id: 'agent-A' }

function mountModal(props = {}) {
  return mount(AddExitModal, {
    props: { provider: PROVIDER, ...props },
    global: { stubs },
  })
}

describe('AddExitModal', () => {
  let wrapper
  beforeEach(async () => {
    getProviders.mockResolvedValue({ providers: [] })
    getOpenVPNInterfaces.mockResolvedValue({ interfaces: [] })
    wrapper = mountModal()
    await flushPromises()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('does not load providers when a provider prop is supplied', () => {
    expect(getProviders).not.toHaveBeenCalled()
    expect(getOpenVPNInterfaces).not.toHaveBeenCalled()
  })

  it('is in create mode (isEditing false) without an exit prop', () => {
    expect(wrapper.vm.isEditing).toBe(false)
    expect(wrapper.vm.hasExistingPassword).toBe(false)
  })

  it('activeProvider resolves to the provider prop', () => {
    expect(wrapper.vm.activeProvider).toEqual(PROVIDER)
  })

  it('selectInterface auto-selects the provider sharing the interface agent_id', async () => {
    wrapper.vm.availableProviders = [
      { id: 'p-A', agent_id: 'agent-A' },
      { id: 'p-B', agent_id: 'agent-B' },
    ]
    wrapper.vm.overlayInterfaces = [{ id: 9, interface_name: 'ovl0', agent_id: 'agent-B' }]
    await wrapper.vm.$nextTick()
    wrapper.vm.onSelectInterface(9)
    expect(wrapper.vm.selectedInterfaceId).toBe(9)
    expect(wrapper.vm.selectedProviderId).toBe('p-B')
  })

  it('sortedOverlayInterfaces orders names case-insensitively and numerically', async () => {
    wrapper.vm.overlayInterfaces = [
      { id: 1, interface_name: 'Ovl10' },
      { id: 2, interface_name: 'ovl2' },
    ]
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.sortedOverlayInterfaces.map(i => i.interface_name)).toEqual(['ovl2', 'Ovl10'])
  })

  it('validateExitName rejects too-short, bad-charset and placeholder names', () => {
    wrapper.vm.form.exit_name = 'a'
    expect(wrapper.vm.validateExitName()).toBe(false)

    wrapper.vm.form.exit_name = 'has space'
    expect(wrapper.vm.validateExitName()).toBe(false)

    wrapper.vm.form.exit_name = 'example'
    expect(wrapper.vm.validateExitName()).toBe(false)
  })

  it('validateExitName accepts a meaningful namespace-safe name', () => {
    wrapper.vm.form.exit_name = 'frankfurt-1'
    expect(wrapper.vm.validateExitName()).toBe(true)
    expect(wrapper.vm.exitNameError).toBe('')
  })

  it('prefills the form and enters edit mode when an exit prop is passed', async () => {
    const editing = mount(AddExitModal, {
      props: {
        provider: PROVIDER,
        exit: {
          id: 'e-1',
          exit_name: 'berlin',
          server_hostname: 'vpn.example.com',
          port: 443,
          protocol: 'tcp',
          has_auth_password: true,
        },
      },
      global: { stubs },
    })
    await flushPromises()
    expect(editing.vm.isEditing).toBe(true)
    expect(editing.vm.hasExistingPassword).toBe(true)
    expect(editing.vm.form.exit_name).toBe('berlin')
    expect(editing.vm.form.remote_host).toBe('vpn.example.com')
    expect(editing.vm.form.remote_port).toBe(443)
  })
})
