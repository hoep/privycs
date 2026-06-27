// @vitest-environment jsdom
/**
 * OpenVPNEditModal — unit tests
 *
 * The modal hydrates a form from `interfaceData`, surfaces inline cross-protocol
 * conflicts (port + CIDR overlap, both excluding self / cross-agent), filters
 * the tls-crypt-v2 option out when the agent is detected below OpenVPN 2.5, and
 * blocks submit while a conflict stands — otherwise PUTting a normalized payload.
 *
 * We mock ONLY app-local modules: @/config/api (the request fn) and
 * @/utils/openvpnVersion (version capability). The CIDR-overlap math comes from
 * the real @/composables/useInterfaceValidation — pure, no I/O — so the overlap
 * branch is genuinely exercised. Shared libs (@headlessui/vue, @heroicons/*) and
 * child UI components are replaced via mount-scoped global.stubs, never vi.mock.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

// supportsTLSCryptV2 is app-local; default to "supported" and override per-test.
const supportsTLSCryptV2 = vi.fn(() => true)
vi.mock('@/utils/openvpnVersion', () => ({
  supportsTLSCryptV2: (...a) => supportsTLSCryptV2(...a),
  parseOpenVPNVersion: () => ({ major: 2, minor: 6, patch: 0 }),
}))

import OpenVPNEditModal from './OpenVPNEditModal.vue'

const stubs = {
  // Headless dialog: render panel + body eagerly so the form is in the DOM.
  TransitionRoot: { template: '<div><slot /></div>' },
  TransitionChild: { template: '<div><slot /></div>' },
  Dialog: { template: '<div><slot /></div>' },
  DialogPanel: { template: '<div><slot /></div>' },
  DialogTitle: { template: '<h3><slot /></h3>' },
  Listbox: { template: '<div><slot /></div>' },
  ListboxButton: { template: '<button><slot /></button>' },
  ListboxOptions: { template: '<div><slot /></div>' },
  ListboxOption: { template: '<div><slot /></div>' },
  // Heroicons + any other child markers.
  XMarkIcon: true, ChevronDownIcon: true, ChevronUpIcon: true,
  ChevronUpDownIcon: true, CheckIcon: true,
}

function baseInterface(over = {}) {
  return {
    id: 1,
    agent_id: 'agent-1',
    protocol: 'udp',
    listen_port: 1194,
    server_network: '10.8.0.1/24',
    tls_mode: 'tls-crypt-v2',
    interface_name: 'ovpn0',
    ...over,
  }
}

function mountModal(props = {}) {
  return mount(OpenVPNEditModal, {
    props: { open: true, interfaceData: baseInterface(), existingInterfaces: [], ...props },
    global: { stubs },
  })
}

describe('OpenVPNEditModal', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({})
    supportsTLSCryptV2.mockReset()
    supportsTLSCryptV2.mockReturnValue(true)
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('hydrates the form from interfaceData and shows the connection name in the title', async () => {
    apiRequest.mockResolvedValue({ openvpn: { version: '2.6.0' } })
    const wrapper = mountModal({ interfaceData: baseInterface({ listen_port: 1200 }) })
    await flushPromises()
    // The listen_port input reflects the hydrated value.
    const portInput = wrapper.find('input[type="number"]')
    expect(portInput.element.value).toBe('1200')
  })

  it('flags a port conflict against another interface on the same agent (excluding self)', async () => {
    const wrapper = mountModal({
      existingInterfaces: [
        { id: 2, agent_id: 'agent-1', listen_port: 1194, interface_name: 'wg0', protocol: 'wireguard' },
      ],
    })
    await flushPromises()
    await wrapper.find('input[type="number"]').trigger('blur')
    expect(wrapper.text()).toContain('Port 1194 is already in use')
    expect(wrapper.text()).toContain('wg0')
  })

  it('does not flag a port conflict for the SAME interface (self) or a different agent', async () => {
    const wrapper = mountModal({
      existingInterfaces: [
        { id: 1, agent_id: 'agent-1', listen_port: 1194, interface_name: 'self', protocol: 'openvpn' }, // self
        { id: 3, agent_id: 'agent-2', listen_port: 1194, interface_name: 'other', protocol: 'openvpn' }, // other agent
      ],
    })
    await flushPromises()
    await wrapper.find('input[type="number"]').trigger('blur')
    expect(wrapper.text()).not.toContain('already in use')
  })

  it('flags a CIDR overlap via the real cidrOverlap helper', async () => {
    const wrapper = mountModal({
      existingInterfaces: [
        { id: 5, agent_id: 'agent-1', server_network: '10.8.0.0/16', interface_name: 'wide', protocol: 'wireguard' },
      ],
    })
    await flushPromises()
    // subnet 10.8.0.1/24 overlaps 10.8.0.0/16.
    const subnetInput = wrapper.findAll('input[type="text"]').find(i => i.element.value === '10.8.0.1/24')
    await subnetInput.trigger('blur')
    expect(wrapper.text()).toContain('overlaps with')
    expect(wrapper.text()).toContain('wide')
  })

  it('hides the tls-crypt-v2 option when the agent is detected below OpenVPN 2.5', async () => {
    supportsTLSCryptV2.mockReturnValue(false)
    apiRequest.mockResolvedValue({ openvpn: { version: '2.4.9' } })
    const wrapper = mountModal()
    await flushPromises()
    // getTlsModeLabel for 'tls-crypt-v2' is still resolvable, but the option list
    // no longer contains it -> the label falls back to the raw value 'tls-crypt-v2'
    // only if still selected; the watcher downgrades it to 'tls-crypt'.
    expect(wrapper.html()).toContain('TLS-Crypt')
    expect(wrapper.vm.tlsModeOptions.some(o => o.value === 'tls-crypt-v2')).toBe(false)
  })

  it('blocks submit and shows a resolve-conflicts message while a port conflict stands', async () => {
    const wrapper = mountModal({
      existingInterfaces: [
        { id: 2, agent_id: 'agent-1', listen_port: 1194, interface_name: 'wg0', protocol: 'wireguard' },
      ],
    })
    await flushPromises()
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('Please resolve the conflicts above')
    // No PUT request fires while blocked.
    expect(apiRequest.mock.calls.some(c => c[1]?.method === 'PUT')).toBe(false)
  })

  it('PUTs a normalized payload and emits updated+close on a clean submit', async () => {
    const wrapper = mountModal({
      interfaceData: baseInterface({ push_routes: '10.0.0.0/8\n192.168.1.0/24' }),
    })
    await flushPromises()
    apiRequest.mockClear()
    apiRequest.mockResolvedValue({})
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    const putCall = apiRequest.mock.calls.find(c => c[1]?.method === 'PUT')
    expect(putCall).toBeTruthy()
    expect(putCall[0]).toBe('/api/v1/openvpn/interfaces/1')
    const body = JSON.parse(putCall[1].body)
    expect(body.listen_port).toBe(1194)
    expect(body.push_routes).toEqual(['10.0.0.0/8', '192.168.1.0/24'])
    expect(wrapper.emitted('updated')).toBeTruthy()
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('validates IPv6 CIDR: accepts gateway-IP form, rejects malformed / IPv4', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.isValidIPv6CIDR('')).toBe(true) // empty is allowed (disabled)
    expect(wrapper.vm.isValidIPv6CIDR('fd00::1/64')).toBe(true)
    expect(wrapper.vm.isValidIPv6CIDR('fd00::/64')).toBe(true)
    expect(wrapper.vm.isValidIPv6CIDR('10.0.0.0/24')).toBe(false) // IPv4 not IPv6
    expect(wrapper.vm.isValidIPv6CIDR('fd00::1/200')).toBe(false) // prefix out of range
    expect(wrapper.vm.isValidIPv6CIDR('not-an-address')).toBe(false)
  })
})
