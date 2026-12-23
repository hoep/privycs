// @vitest-environment jsdom
/**
 * AddTwinModal — unit tests
 *
 * The modal's logic is a chain of pure computeds over the (freshly fetched or
 * prop-passed) interface + agent lists:
 *   - sourceOptions: filtered by protocolFilter, mapped to
 *     `${proto}:${id}` keys + a "name — agent (proto)" label, sorted
 *   - selectedSource / sourceLabel: lookup by the picked key
 *   - agentIds / targetAgentOptions: candidate targets, excluding the
 *     source's own agent
 *   - canSubmit: requires both a source and a target
 *   - overlayProviderOptions / overlayProviderLabel
 * Opening the modal (watch on props.open) refetches the interface list and
 * resets the form; the fresh list takes precedence over the stale prop.
 *
 * APP-LOCAL deps are mocked: @/config/api (apiRequest) and
 * @/composables/useToast. No shared lib is vi.mock'd — Headless UI + AppSwitch
 * are stubbed via mount-scoped global.stubs.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const apiRequest = vi.fn()
const toastSuccess = vi.fn()
const toastWarning = vi.fn()

vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ success: toastSuccess, warning: toastWarning }),
}))

import AddTwinModal from './AddTwinModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passthrough = (tag = 'div') => ({ template: `<${tag}><slot /></${tag}>` })
const slotScoped = (tag = 'div') => ({
  template: `<${tag}><slot :active="false" :selected="false" /></${tag}>`,
})

const stubs = {
  Dialog: passthrough(),
  DialogPanel: passthrough(),
  DialogTitle: { template: '<span><slot /></span>' },
  TransitionRoot: passthrough(),
  TransitionChild: passthrough(),
  Listbox: passthrough(),
  ListboxButton: { template: '<button><slot /></button>' },
  ListboxOptions: passthrough(),
  ListboxOption: slotScoped(),
  AppSwitch: {
    props: ['modelValue'],
    emits: ['update:modelValue'],
    template: '<button class="app-switch" @click="$emit(\'update:modelValue\', !modelValue)" />',
  },
}

const IFACES = [
  { id: 1, interface_name: 'wg0', agent_id: 'agent-A', protocol: 'wireguard' },
  { id: 2, interface_name: 'ovpn0', agent_id: 'agent-B', protocol: 'openvpn' },
  { id: 3, interface_name: 'ipsec0', agent_id: 'agent-C', protocol: 'ipsec' },
]

// apiRequest is hit by fetchFreshInterfaces (on open) and
// fetchOverlayProvidersOnTarget (on target pick). Default both to empty so a
// closed-modal mount stays inert; tests opt into specific responses.
function setupApi(freshList = IFACES) {
  apiRequest.mockImplementation((url) => {
    if (url.includes('role=overlay_providers')) return Promise.resolve({ interfaces: [] })
    if (url.includes('/api/v1/vpn/interfaces')) return Promise.resolve({ interfaces: freshList })
    return Promise.resolve({ success: true })
  })
}

async function mountOpen(props = {}, freshList = IFACES) {
  setupApi(freshList)
  // The on-open refetch is wired to a watch on props.open (not immediate), so
  // it only fires on a false->true transition. Mount closed, then open.
  const wrapper = mount(AddTwinModal, {
    props: { open: false, agents: ['agent-A', 'agent-B', 'agent-C'], interfaces: IFACES, ...props },
    global: { stubs },
  })
  await wrapper.setProps({ open: true })
  await flushPromises() // resolve the on-open fetch
  return wrapper
}

beforeEach(() => {
  apiRequest.mockReset()
  toastSuccess.mockReset()
  toastWarning.mockReset()
})
afterEach(() => {
  vi.clearAllMocks()
})

describe('AddTwinModal', () => {
  it('fetches a fresh interface list when opened', async () => {
    await mountOpen()
    expect(apiRequest).toHaveBeenCalledWith(expect.stringContaining('/api/v1/vpn/interfaces?page_size=100'))
  })

  it('builds source options with protocol-prefixed keys and descriptive labels', async () => {
    const wrapper = await mountOpen()
    const opts = wrapper.vm.sourceOptions
    expect(opts).toHaveLength(3)
    const wg = opts.find((o) => o.key === 'wireguard:1')
    expect(wg).toBeTruthy()
    expect(wg.label).toContain('wg0')
    expect(wg.label).toContain('agent-A')
    expect(wg.label).toContain('(wireguard)')
  })

  it('filters source options by protocolFilter', async () => {
    const wrapper = await mountOpen({ protocolFilter: 'openvpn' })
    const opts = wrapper.vm.sourceOptions
    expect(opts).toHaveLength(1)
    expect(opts[0].key).toBe('openvpn:2')
  })

  it('excludes the source agent from the target agent options', async () => {
    const wrapper = await mountOpen()
    wrapper.vm.sourceId = 'wireguard:1' // source on agent-A
    await wrapper.vm.$nextTick()
    const targets = wrapper.vm.targetAgentOptions
    expect(targets).not.toContain('agent-A')
    expect(targets).toContain('agent-B')
    expect(targets).toContain('agent-C')
  })

  it('canSubmit only once a source AND a target are selected', async () => {
    const wrapper = await mountOpen()
    expect(wrapper.vm.canSubmit).toBe(false)
    wrapper.vm.sourceId = 'wireguard:1'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.canSubmit).toBe(false) // still no target
    wrapper.vm.targetAgentId = 'agent-B'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.canSubmit).toBe(true)
  })

  it('resolves selectedSource and its label from the picked key', async () => {
    const wrapper = await mountOpen()
    wrapper.vm.sourceId = 'ipsec:3'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.selectedSource.protocol).toBe('ipsec')
    expect(wrapper.vm.selectedSource.agent).toBe('agent-C')
    expect(wrapper.vm.sourceLabel).toContain('ipsec0')
  })

  it('prefers the freshly fetched list over the stale prop snapshot', async () => {
    const fresh = [{ id: 9, interface_name: 'wg-fresh', agent_id: 'agent-Z', protocol: 'wireguard' }]
    const wrapper = await mountOpen({}, fresh)
    const opts = wrapper.vm.sourceOptions
    expect(opts).toHaveLength(1)
    expect(opts[0].key).toBe('wireguard:9')
    expect(opts[0].label).toContain('wg-fresh')
  })

  it('shows what the clone lacks on the target site', async () => {
    const wrapper = await mountOpen()
    apiRequest.mockResolvedValue({ success: true, job: { warnings: ['no exits there'] } })
    wrapper.vm.sourceId = 'ipsec:3'
    await wrapper.vm.$nextTick()
    wrapper.vm.targetAgentId = 'agent-B'
    await wrapper.vm.$nextTick()
    await wrapper.vm.submit()
    expect(toastSuccess).toHaveBeenCalled()
    expect(toastWarning).toHaveBeenCalledWith('no exits there', 15000)
  })

  it('emits close when cancel is invoked and not busy', async () => {
    const wrapper = await mountOpen()
    const cancel = wrapper.findAll('button').find((b) => b.text().trim() === 'Cancel')
    await cancel.trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
  })
})
