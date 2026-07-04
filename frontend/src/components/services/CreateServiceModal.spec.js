// @vitest-environment jsdom
/**
 * CreateServiceModal — unit tests
 *
 * Service-registration dialog. Logic under test (script-side):
 *   - computedDNSName sanitizes the hostname (lowercase, strip illegal chars,
 *     collapse dashes, trim) and appends the dns_suffix
 *   - isValid requires network/name/ip/port>0/hostname
 *   - sortedNetworks / selectedNetworkLabel / selectedCheckTypeLabel /
 *     selectedIntervalLabel label computeds
 *   - onPortInput / adjustPort clamp to 1..65535
 *   - handleSubmit builds the payload (incl. split tags + computed dns_name),
 *     toasts + emits created/close on success, toasts on error
 *
 * `@/config/api.js` (apiRequest) and `@/composables/useToast` are APP-LOCAL
 * → vi.mock'd and reset per-test. The @headlessui Listbox/* children are
 * pass-through stubs via global.stubs (no SHARED lib vi.mock'd).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
const addToast = vi.fn()

vi.mock('@/config/api.js', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ addToast: (...a) => addToast(...a) }),
}))

import CreateServiceModal from './CreateServiceModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({}) : [])
  },
})

function mountModal(props = { open: true }) {
  return mount(CreateServiceModal, {
    props,
    global: {
      stubs: {
        Listbox: passthrough('Listbox'),
        ListboxButton: passthrough('ListboxButton'),
        ListboxOption: passthrough('ListboxOption'),
        ListboxOptions: passthrough('ListboxOptions'),
      },
    },
  })
}

beforeEach(() => {
  // onMounted fires loadNetworks + loadDomainSuffixes; resolve them benignly.
  apiRequest.mockReset().mockResolvedValue({ networks: [], settings: {} })
  addToast.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('CreateServiceModal', () => {
  it('computedDNSName sanitizes the hostname and appends the suffix', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.computedDNSName).toBe('') // empty hostname -> empty
    wrapper.vm.form.dns_hostname = 'My Service!!Name'
    wrapper.vm.form.dns_suffix = 'privycs.internal'
    await flushPromises()
    expect(wrapper.vm.computedDNSName).toBe('my-service-name.privycs.internal')
  })

  it('isValid requires network, name, ip, positive port and hostname', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.isValid).toBeFalsy()
    Object.assign(wrapper.vm.form, {
      network_id: 'n1',
      service_name: 'svc',
      internal_ip: '10.0.0.5',
      port: 8443,
      dns_hostname: 'svc',
    })
    await flushPromises()
    expect(wrapper.vm.isValid).toBeTruthy()
  })

  it('adjustPort clamps within 1..65535', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.form.port = 65535
    wrapper.vm.adjustPort(1) // would exceed max -> ignored
    expect(wrapper.vm.form.port).toBe(65535)
    wrapper.vm.form.port = 1
    wrapper.vm.adjustPort(-1) // would drop below 1 -> ignored
    expect(wrapper.vm.form.port).toBe(1)
    wrapper.vm.form.port = 100
    wrapper.vm.adjustPort(50)
    expect(wrapper.vm.form.port).toBe(150)
  })

  it('onPortInput only accepts valid in-range integers', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.form.port = 443
    wrapper.vm.onPortInput({ target: { value: '9090' } })
    expect(wrapper.vm.form.port).toBe(9090)
    wrapper.vm.onPortInput({ target: { value: '99999' } }) // out of range -> unchanged
    expect(wrapper.vm.form.port).toBe(9090)
    wrapper.vm.onPortInput({ target: { value: 'abc' } }) // NaN -> unchanged
    expect(wrapper.vm.form.port).toBe(9090)
  })

  it('label computeds reflect the selected network / check-type / interval', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.networks = [{ id: 'n1', name: 'LAN', cidr: '10.0.0.0/24' }]
    wrapper.vm.form.network_id = 'n1'
    wrapper.vm.form.health_check_type = 'http_get'
    wrapper.vm.form.health_check_interval_seconds = 60
    await flushPromises()
    expect(wrapper.vm.selectedNetworkLabel).toBe('LAN (10.0.0.0/24)')
    expect(wrapper.vm.selectedCheckTypeLabel).toBe('HTTP GET')
    expect(wrapper.vm.selectedIntervalLabel).toBe('1 minute')
  })

  it('sortedNetworks orders by name case-insensitively', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.networks = [
      { id: 'b', name: 'beta' },
      { id: 'a', name: 'Alpha' },
    ]
    await flushPromises()
    expect(wrapper.vm.sortedNetworks.map((n) => n.id)).toEqual(['a', 'b'])
  })

  it('handleSubmit posts the payload, splits tags, toasts success and emits created+close', async () => {
    const wrapper = mountModal()
    await flushPromises()
    apiRequest.mockClear()
    Object.assign(wrapper.vm.form, {
      network_id: 'n1',
      service_name: 'svc',
      internal_ip: '10.0.0.5',
      port: 8443,
      dns_hostname: 'svc',
      dns_suffix: 'privycs.internal',
      tagsInput: 'web, , api',
    })
    await flushPromises()
    await wrapper.vm.handleSubmit()
    await flushPromises()
    const postCall = apiRequest.mock.calls.find((c) => c[1]?.method === 'POST')
    expect(postCall[0]).toBe('/api/v1/services')
    expect(postCall[1].data.tags).toEqual(['web', 'api'])
    expect(postCall[1].data.dns_name).toBe('svc.privycs.internal')
    expect(addToast).toHaveBeenCalledWith('Service created successfully', 'success')
    expect(wrapper.emitted('created')).toBeTruthy()
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('handleSubmit surfaces an error toast when the POST rejects', async () => {
    const wrapper = mountModal()
    await flushPromises()
    Object.assign(wrapper.vm.form, {
      network_id: 'n1',
      service_name: 'svc',
      internal_ip: '10.0.0.5',
      port: 8443,
      dns_hostname: 'svc',
    })
    await flushPromises()
    apiRequest.mockRejectedValueOnce(new Error('boom'))
    await wrapper.vm.handleSubmit()
    await flushPromises()
    expect(addToast).toHaveBeenCalledWith('Failed to create service: boom', 'error')
    expect(wrapper.emitted('created')).toBeFalsy()
  })
})
