// @vitest-environment jsdom
/**
 * ProviderCatalogModal — unit tests
 *
 * Settings dialog for the provider server catalog of an overlay provider
 * interface. Logic under test:
 *   - load: GET .../interfaces/{id}/catalog fills settings + form
 *   - selecting a catalog pre-fills its known per-key limit (only when unset)
 *   - save: PUT with the normalised payload, applies the response, emits saved
 *   - errors from load/save are shown, not thrown
 *   - status label / pill helpers
 *
 * `@/config/api.js` (apiRequest) is APP-LOCAL → vi.mock'd per test.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api.js', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))

import ProviderCatalogModal from './ProviderCatalogModal.vue'

if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}

const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({}) : [])
  },
})

const settings = (over = {}) => ({
  interface_id: 5,
  interface_name: 'wgVPNProviders1',
  agent_id: 'agent-1',
  provider_catalog: '',
  catalog_auto_update_endpoint: false,
  max_connections_per_key: 0,
  available_catalogs: [{ name: 'mullvad', default_max_connections_per_key: 16 }],
  ...over,
})

function mountModal() {
  return mount(ProviderCatalogModal, {
    props: { isOpen: true, interfaceId: 5 },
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
  apiRequest.mockReset()
})

describe('ProviderCatalogModal', () => {
  it('loads the settings of the interface', async () => {
    apiRequest.mockResolvedValueOnce(settings({ provider_catalog: 'mullvad', max_connections_per_key: 16 }))
    const wrapper = mountModal()
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/providers/interfaces/5/catalog')
    expect(wrapper.vm.form.provider_catalog).toBe('mullvad')
    expect(wrapper.vm.form.max_connections_per_key).toBe(16)
    expect(wrapper.vm.catalogOptions.map((o) => o.value)).toEqual(['', 'mullvad'])
  })

  it('pre-fills the provider limit when a catalog is selected and no limit is set', async () => {
    apiRequest.mockResolvedValueOnce(settings())
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.form.provider_catalog = 'mullvad'
    await flushPromises()
    expect(wrapper.vm.form.max_connections_per_key).toBe(16)
    expect(wrapper.vm.defaultLimitHint).toContain('16')
  })

  it('does not overwrite a limit that is already set', async () => {
    apiRequest.mockResolvedValueOnce(settings({ max_connections_per_key: 12 }))
    const wrapper = mountModal()
    await flushPromises()
    wrapper.vm.form.provider_catalog = 'mullvad'
    await flushPromises()
    expect(wrapper.vm.form.max_connections_per_key).toBe(12)
  })

  it('saves with a PUT and applies the response', async () => {
    apiRequest.mockResolvedValueOnce(settings())
    const wrapper = mountModal()
    await flushPromises()
    Object.assign(wrapper.vm.form, { provider_catalog: 'mullvad', catalog_auto_update_endpoint: true, max_connections_per_key: 16 })
    apiRequest.mockResolvedValueOnce(settings({
      provider_catalog: 'mullvad', catalog_auto_update_endpoint: true, max_connections_per_key: 16,
      last_check: { checked_at: '2026-12-07T21:00:00Z', counts: { ok: 3 }, key_load: [{ key_prefix: 'abc...', active: 3, limit: 16, over_limit: false }] },
    }))
    await wrapper.vm.save()
    await flushPromises()
    expect(apiRequest).toHaveBeenLastCalledWith('/api/v1/overlay/providers/interfaces/5/catalog', {
      method: 'PUT',
      data: { provider_catalog: 'mullvad', catalog_auto_update_endpoint: true, max_connections_per_key: 16 },
    })
    expect(wrapper.emitted('saved')).toBeTruthy()
    expect(wrapper.vm.lastCheck.counts.ok).toBe(3)
  })

  it('shows load and save errors', async () => {
    apiRequest.mockRejectedValueOnce(new Error('boom'))
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.error).toBe('boom')

    apiRequest.mockResolvedValueOnce(settings())
    await wrapper.vm.load()
    apiRequest.mockRejectedValueOnce(new Error('denied'))
    await wrapper.vm.save()
    expect(wrapper.vm.error).toBe('denied')
    expect(wrapper.emitted('saved')).toBeFalsy()
  })

  it('maps catalog statuses to labels and pill classes', async () => {
    apiRequest.mockResolvedValueOnce(settings())
    const wrapper = mountModal()
    await flushPromises()
    expect(wrapper.vm.statusLabel('server_gone')).toBe('Server removed')
    expect(wrapper.vm.statusLabel('other')).toBe('other')
    expect(wrapper.vm.statusPillClass('ok')).toBe('on')
    expect(wrapper.vm.statusPillClass('server_inactive')).toBe('warn')
    expect(wrapper.vm.statusPillClass('server_gone')).toBe('off')
    expect(wrapper.vm.formatTime('')).toBe('')
  })
})
