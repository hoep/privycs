// @vitest-environment jsdom
/**
 * ClientTemplatesTab — unit tests
 *
 * OpenVPN client-template list. Logic under test (script-side):
 *   - stats computed: system vs user counts + distinct interface count
 *   - filteredTemplates: case-insensitive search across name/description/
 *     interface/client_type
 *   - pure formatters: formatClientType map + fallback, clientTypePillClass map
 *   - loadTemplates populates from the API and toasts on failure
 *   - confirmDelete short-circuits when the confirm dialog is declined and
 *     calls the delete API + reloads when accepted
 *
 * `../../services/openvpnClientTemplatesApi`, `../../composables/useToast`
 * and `../../composables/useDialog` are APP-LOCAL → vi.mock'd and reset
 * per-test. @headlessui Dialog/Transition + the ClientTemplateModal /
 * ProtocolLogo / AppTooltip children are pass-through stubs via global.stubs
 * (no SHARED lib vi.mock'd).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const listClientTemplates = vi.fn()
const deleteClientTemplate = vi.fn()
const generateCCDFromTemplate = vi.fn()
const showToast = vi.fn()
const showConfirm = vi.fn()

vi.mock('../../services/openvpnClientTemplatesApi', () => ({
  listClientTemplates: (...a) => listClientTemplates(...a),
  deleteClientTemplate: (...a) => deleteClientTemplate(...a),
  generateCCDFromTemplate: (...a) => generateCCDFromTemplate(...a),
}))
vi.mock('../../composables/useToast', () => ({
  useToast: () => ({ showToast: (...a) => showToast(...a) }),
}))
vi.mock('../../composables/useDialog', () => ({
  useDialog: () => ({ showConfirm: (...a) => showConfirm(...a) }),
}))

import ClientTemplatesTab from './ClientTemplatesTab.vue'

const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({}) : [])
  },
})

function tmpl(over = {}) {
  return {
    id: over.id ?? 't1',
    template_name: 'office-vpn',
    description: 'main office',
    interface_name: 'tun0',
    client_type: 'standard',
    created_by: 'user',
    ...over,
  }
}

function mountTab() {
  return mount(ClientTemplatesTab, {
    props: { interfaces: [] },
    global: {
      stubs: {
        Dialog: passthrough('Dialog'),
        DialogPanel: passthrough('DialogPanel'),
        DialogTitle: passthrough('DialogTitle'),
        TransitionRoot: passthrough('TransitionRoot'),
        TransitionChild: passthrough('TransitionChild'),
        ClientTemplateModal: passthrough('ClientTemplateModal'),
        ProtocolLogo: passthrough('ProtocolLogo'),
        AppTooltip: passthrough('AppTooltip'),
      },
    },
  })
}

beforeEach(() => {
  listClientTemplates.mockReset().mockResolvedValue({ data: [] })
  deleteClientTemplate.mockReset().mockResolvedValue({})
  generateCCDFromTemplate.mockReset().mockResolvedValue({ ccd_config: '' })
  showToast.mockReset()
  showConfirm.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('ClientTemplatesTab', () => {
  it('loads templates on mount from the API response data array', async () => {
    listClientTemplates.mockResolvedValueOnce({ data: [tmpl(), tmpl({ id: 't2' })] })
    const wrapper = mountTab()
    await flushPromises()
    expect(listClientTemplates).toHaveBeenCalledTimes(1)
    expect(wrapper.vm.templates).toHaveLength(2)
  })

  it('stats counts system vs user templates and distinct interfaces', async () => {
    const wrapper = mountTab()
    await flushPromises()
    wrapper.vm.templates = [
      tmpl({ id: 'a', created_by: 'system', interface_name: 'tun0' }),
      tmpl({ id: 'b', created_by: 'user', interface_name: 'tun1' }),
      tmpl({ id: 'c', created_by: 'admin', interface_name: 'tun1' }),
    ]
    await flushPromises()
    expect(wrapper.vm.stats).toEqual({ system: 1, user: 2, interfaces: 2 })
  })

  it('filteredTemplates returns everything when the query is empty', async () => {
    const wrapper = mountTab()
    await flushPromises()
    wrapper.vm.templates = [tmpl({ id: 'a' }), tmpl({ id: 'b' })]
    await flushPromises()
    expect(wrapper.vm.filteredTemplates).toHaveLength(2)
  })

  it('filteredTemplates searches across name, description and interface', async () => {
    const wrapper = mountTab()
    await flushPromises()
    wrapper.vm.templates = [
      tmpl({ id: 'a', template_name: 'alpha', interface_name: 'tun0' }),
      tmpl({ id: 'b', template_name: 'beta', interface_name: 'wgRoad' }),
    ]
    wrapper.vm.searchQuery = 'wgroad'
    await flushPromises()
    expect(wrapper.vm.filteredTemplates.map((t) => t.id)).toEqual(['b'])
  })

  it('formatClientType maps known types and falls back to Standard', async () => {
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.vm.formatClientType('site-to-site')).toBe('Site-to-Site')
    expect(wrapper.vm.formatClientType('mobile')).toBe('Mobile')
    expect(wrapper.vm.formatClientType(null)).toBe('Standard')
    expect(wrapper.vm.formatClientType('weird')).toBe('weird')
  })

  it('clientTypePillClass maps to the console-kit pill modifier', async () => {
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.vm.clientTypePillClass('server')).toBe('warn')
    expect(wrapper.vm.clientTypePillClass('router')).toBe('err')
    expect(wrapper.vm.clientTypePillClass('mystery')).toBe('off')
  })

  it('loadTemplates toasts an error when the API rejects', async () => {
    listClientTemplates.mockRejectedValueOnce(new Error('nope'))
    const wrapper = mountTab()
    await flushPromises()
    expect(showToast).toHaveBeenCalledWith('Failed to load templates', 'error')
    expect(wrapper.vm.loading).toBe(false)
  })

  it('confirmDelete does nothing when declined, deletes + reloads when accepted', async () => {
    const wrapper = mountTab()
    await flushPromises()

    showConfirm.mockResolvedValueOnce(false)
    await wrapper.vm.confirmDelete(tmpl({ id: 'x' }))
    await flushPromises()
    expect(deleteClientTemplate).not.toHaveBeenCalled()

    listClientTemplates.mockClear()
    showConfirm.mockResolvedValueOnce(true)
    await wrapper.vm.confirmDelete(tmpl({ id: 'x' }))
    await flushPromises()
    expect(deleteClientTemplate).toHaveBeenCalledWith('x')
    expect(showToast).toHaveBeenCalledWith('Template deleted successfully', 'success')
    expect(listClientTemplates).toHaveBeenCalledTimes(1) // reload
  })
})
