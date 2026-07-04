// @vitest-environment jsdom
/**
 * ServiceDetailModal — unit tests
 *
 * Covers the modal's pure mapping logic and lifecycle wiring:
 *   - selectedCheckTypeLabel / selectedIntervalLabel: option-table lookups with
 *     "default" fallbacks for unknown values
 *   - healthDotKind: the health_status -> dot-kind switch (incl. default)
 *   - isValid: the save-gate (name + ip + positive port)
 *   - populateForm: hydration from the `service` prop incl. tags join + defaults
 *   - the open-watch firing populateForm + loadHealthHistory, and saveService
 *     building the PUT payload (tags split/trimmed) via the mocked apiRequest
 *
 * App-local mocks only: `@/config/api.js` + `@/composables/useToast`. Shared
 * libs and the app child components are stubbed via mount-scoped global.stubs.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver for its
// focus/scroll management; jsdom has none. Same stub the view specs use.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))

const addToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ addToast }),
}))

import ServiceDetailModal from './ServiceDetailModal.vue'

const stub = (name) => ({ name, template: '<div><slot /></div>' })

function mountModal(props = {}) {
  return mount(ServiceDetailModal, {
    props: { open: false, service: null, ...props },
    global: {
      stubs: {
        ConfirmationModal: stub('ConfirmationModal'),
        NumberInput: stub('NumberInput'),
        Listbox: stub('Listbox'),
        ListboxButton: stub('ListboxButton'),
        ListboxOption: stub('ListboxOption'),
        ListboxOptions: stub('ListboxOptions'),
        ChevronUpDownIcon: stub('ChevronUpDownIcon'),
        CheckIcon: stub('CheckIcon'),
        XMarkIcon: stub('XMarkIcon'),
      },
    },
  })
}

const fullService = {
  id: 'svc-1',
  service_name: 'web',
  dns_name: 'web.vpn',
  description: 'frontend',
  protocol: 'http',
  internal_ip: '10.0.0.5',
  port: 8080,
  health_check_type: 'http_get',
  health_check_path: '/ping',
  health_check_skip_tls: true,
  health_check_interval_seconds: 60,
  health_check_timeout_seconds: 10,
  tags: ['prod', 'edge'],
  health_status: 'healthy',
}

describe('ServiceDetailModal', () => {
  beforeEach(() => {
    apiRequest.mockResolvedValue({ history: [] })
  })

  afterEach(() => {
    vi.restoreAllMocks()
    apiRequest.mockReset()
    addToast.mockReset()
  })

  it('maps check-type + interval values to labels with defaults for unknowns', async () => {
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.form.health_check_type = 'icmp_ping'
    wrapper.vm.form.health_check_interval_seconds = 300
    expect(wrapper.vm.selectedCheckTypeLabel).toBe('ICMP Ping')
    expect(wrapper.vm.selectedIntervalLabel).toBe('5 minutes')

    wrapper.vm.form.health_check_type = 'bogus'
    wrapper.vm.form.health_check_interval_seconds = 99
    expect(wrapper.vm.selectedCheckTypeLabel).toBe('None')
    expect(wrapper.vm.selectedIntervalLabel).toBe('30 seconds')
  })

  it('derives healthDotKind from the service health_status', async () => {
    const wrapper = mountModal({ service: { health_status: 'unhealthy' } })
    await flushPromises()
    expect(wrapper.vm.healthDotKind).toBe('bad')

    await wrapper.setProps({ service: { health_status: 'degraded' } })
    expect(wrapper.vm.healthDotKind).toBe('warn')

    await wrapper.setProps({ service: { health_status: 'healthy' } })
    expect(wrapper.vm.healthDotKind).toBe('ok')

    await wrapper.setProps({ service: { health_status: 'who-knows' } })
    expect(wrapper.vm.healthDotKind).toBe('unknown')
  })

  it('isValid requires name, internal_ip and a positive port', async () => {
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.isValid).toBeFalsy()
    wrapper.vm.form.service_name = 'web'
    wrapper.vm.form.internal_ip = '10.0.0.5'
    wrapper.vm.form.port = 0
    expect(wrapper.vm.isValid).toBeFalsy()
    wrapper.vm.form.port = 8080
    expect(wrapper.vm.isValid).toBeTruthy()
  })

  it('populateForm hydrates the form from the service incl. tags join', async () => {
    const wrapper = mountModal({ open: false, service: fullService })
    await flushPromises()
    // Opening triggers the watch -> populateForm.
    await wrapper.setProps({ open: true })
    await flushPromises()
    expect(wrapper.vm.form.service_name).toBe('web')
    expect(wrapper.vm.form.protocol).toBe('http')
    expect(wrapper.vm.form.health_check_skip_tls).toBe(true)
    expect(wrapper.vm.form.tagsInput).toBe('prod, edge')
  })

  it('populateForm applies defaults for missing service fields', async () => {
    const wrapper = mountModal({ open: false, service: { id: 'x' } })
    await flushPromises()
    await wrapper.setProps({ open: true })
    await flushPromises()
    expect(wrapper.vm.form.protocol).toBe('https')
    expect(wrapper.vm.form.port).toBe(443)
    expect(wrapper.vm.form.health_check_type).toBe('none')
    expect(wrapper.vm.form.tagsInput).toBe('')
  })

  it('loads health history when opened with a service', async () => {
    apiRequest.mockResolvedValue({ history: [{ ts: '1', status: 'ok' }] })
    const wrapper = mountModal({ open: false, service: fullService })
    await wrapper.setProps({ open: true })
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/services/svc-1/health-history?limit=20')
    expect(wrapper.vm.healthHistory).toHaveLength(1)
  })

  it('saveService PUTs a payload with tags split + trimmed and toasts success', async () => {
    const wrapper = mountModal({ open: false, service: fullService })
    await wrapper.setProps({ open: true })
    await flushPromises()
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({})
    wrapper.vm.form.tagsInput = ' a ,b,, c '
    await wrapper.vm.saveService()
    await flushPromises()
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/services/svc-1')
    expect(opts.method).toBe('PUT')
    expect(opts.data.tags).toEqual(['a', 'b', 'c'])
    expect(addToast).toHaveBeenCalledWith('Service updated successfully', 'success')
  })

  it('saveService is a no-op when the form is invalid', async () => {
    const wrapper = mountModal({ open: false, service: { id: 'svc-1' } })
    await wrapper.setProps({ open: true })
    await flushPromises()
    // Defaults leave service_name + internal_ip empty -> invalid.
    apiRequest.mockClear()
    await wrapper.vm.saveService()
    await flushPromises()
    expect(apiRequest).not.toHaveBeenCalled()
  })
})
