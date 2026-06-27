// @vitest-environment jsdom
/**
 * IPSecTemplatesTab — unit tests
 *
 * Templates table/cards tab. onMounted calls loadTemplates(); we mock the
 * app-local @/services/ipsecTemplatesApi so that resolves deterministically.
 * Logic under test:
 *   - loadTemplates unwraps {templates} and toggles `loading`
 *   - uniqueTypes / linkedInterfaces KPI computeds
 *   - filteredTemplates: case-insensitive search across several fields
 *   - formatType / formatAuth / typePillClass label + class maps
 *   - openCreate / openEdit / closeModal modal state transitions
 *   - confirmDelete -> executeDelete deletes then reloads
 *
 * Child modals + ConfirmationModal + tooltip/logo are mount-scoped stubs;
 * no SHARED lib is vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const listIPSecTemplates = vi.fn()
const deleteIPSecTemplate = vi.fn()
const toast = { success: vi.fn(), error: vi.fn() }

vi.mock('@/services/ipsecTemplatesApi', () => ({
  listIPSecTemplates: (...a) => listIPSecTemplates(...a),
  deleteIPSecTemplate: (...a) => deleteIPSecTemplate(...a),
}))
vi.mock('@/composables/useToast', () => ({ useToast: () => toast }))

import IPSecTemplatesTab from './IPSecTemplatesTab.vue'

const inert = { template: '<div />' }
const passthrough = (tag = 'div') => ({ template: `<${tag}><slot /></${tag}>` })

const stubs = {
  IPSecTemplateModal: inert,
  AddSimpleIPSecTemplateModal: inert,
  ConfirmationModal: inert,
  AppTooltip: passthrough(),
  ProtocolLogo: inert,
}

const sample = [
  { id: 1, template_name: 'Office HQ', template_type: 'site-to-site', auth_method: 'psk', interface_id: 'if-a', interface_name: 'ipsec0' },
  { id: 2, template_name: 'Mobile', template_type: 'roadwarrior', auth_method: 'eap-tls', interface_id: 'if-a', interface_name: 'ipsec0' },
  { id: 3, template_name: 'Hub', template_type: 'hub-spoke', auth_method: 'pubkey', interface_id: 'if-b', interface_name: 'ipsec1' },
]

function mountTab(props = {}) {
  return mount(IPSecTemplatesTab, { props, global: { stubs } })
}

describe('IPSecTemplatesTab', () => {
  let wrapper
  beforeEach(async () => {
    listIPSecTemplates.mockResolvedValue({ templates: [...sample] })
    deleteIPSecTemplate.mockResolvedValue({})
    wrapper = mountTab()
    await flushPromises()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads templates on mount and clears loading', () => {
    expect(listIPSecTemplates).toHaveBeenCalledTimes(1)
    expect(wrapper.vm.templates).toHaveLength(3)
    expect(wrapper.vm.loading).toBe(false)
  })

  it('computes uniqueTypes and linkedInterfaces KPIs', () => {
    expect(wrapper.vm.uniqueTypes).toBe(3)
    expect(wrapper.vm.linkedInterfaces).toBe(2)
  })

  it('filteredTemplates returns all when search is empty', () => {
    expect(wrapper.vm.filteredTemplates).toHaveLength(3)
  })

  it('filteredTemplates matches case-insensitively across fields', async () => {
    wrapper.vm.searchQuery = 'mobile'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.filteredTemplates.map(t => t.id)).toEqual([2])

    wrapper.vm.searchQuery = 'IPSEC1'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.filteredTemplates.map(t => t.id)).toEqual([3])
  })

  it('formatType / formatAuth resolve known keys and fall back', () => {
    expect(wrapper.vm.formatType('site-to-site')).toBe('Site-to-Site')
    expect(wrapper.vm.formatType('mystery')).toBe('mystery')
    expect(wrapper.vm.formatAuth('psk')).toBe('PSK')
    expect(wrapper.vm.formatAuth('pubkey')).toBe('Certificate')
    expect(wrapper.vm.formatAuth(undefined)).toBe('N/A')
  })

  it('typePillClass maps type to a pill class', () => {
    expect(wrapper.vm.typePillClass('roadwarrior')).toBe('on')
    expect(wrapper.vm.typePillClass('hub-spoke')).toBe('warn')
    expect(wrapper.vm.typePillClass('site-to-site')).toBe('off')
  })

  it('openEditModal selects a template and opens the full modal', async () => {
    wrapper.vm.openEditModal(sample[0])
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.selectedTemplate).toEqual(sample[0])
    expect(wrapper.vm.showModal).toBe(true)
    wrapper.vm.closeModal()
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.showModal).toBe(false)
    expect(wrapper.vm.selectedTemplate).toBeNull()
  })

  it('executeDelete deletes the target then reloads templates', async () => {
    wrapper.vm.confirmDelete(sample[2])
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.deleteConfirmOpen).toBe(true)
    await wrapper.vm.executeDelete()
    await flushPromises()
    expect(deleteIPSecTemplate).toHaveBeenCalledWith(3)
    expect(toast.success).toHaveBeenCalled()
    expect(listIPSecTemplates).toHaveBeenCalledTimes(2)
  })
})
