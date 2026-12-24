// @vitest-environment jsdom
/**
 * WhitelistManagement — unit tests
 *
 * CrowdSec IP-whitelist manager. Logic under test (script-side):
 *   - sortedAgents / agentOptions order agents case-insensitively
 *   - sortedEntries sorts allEntries by the active column/order (sortBy toggles)
 *   - loadAllEntries fans out getWhitelistEntries per agent (or for agentFilter)
 *   - validateCIDRInput sets validationError / cidrValidationStatus
 *   - openAddModal / openEditModal / closeEntryModal seed + reset formData
 *   - saveEntry validates, POSTs/PUTs, toasts, reloads; confirmDelete deletes
 *
 * `../services/whitelistApi` and `../composables/useToast` are APP-LOCAL
 * → vi.mock'd and reset per-test. The @headlessui Menu/Dialog children and
 * app UI helpers are pass-through stubs via global.stubs (no SHARED lib mocked).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const getWhitelistEntries = vi.fn()
const addWhitelistEntry = vi.fn()
const updateWhitelistEntry = vi.fn()
const deleteWhitelistEntry = vi.fn()
const syncWhitelist = vi.fn()
const addToast = vi.fn()

// Real-ish validator: '/'-bearing inputs are CIDR, otherwise IP.
const validateIPOrCIDR = vi.fn((input) => {
  const t = String(input || '').trim()
  if (!t) return { valid: false, type: null, message: 'Input cannot be empty' }
  if (t === 'bad') return { valid: false, type: null, message: 'Invalid IP address format' }
  return { valid: true, type: t.includes('/') ? 'cidr' : 'ip', message: 'ok' }
})

vi.mock('../services/whitelistApi', () => ({
  getWhitelistEntries: (...a) => getWhitelistEntries(...a),
  addWhitelistEntry: (...a) => addWhitelistEntry(...a),
  updateWhitelistEntry: (...a) => updateWhitelistEntry(...a),
  deleteWhitelistEntry: (...a) => deleteWhitelistEntry(...a),
  syncWhitelist: (...a) => syncWhitelist(...a),
  validateIPOrCIDR: (...a) => validateIPOrCIDR(...a),
}))
vi.mock('../composables/useToast', () => ({
  useToast: () => ({ addToast: (...a) => addToast(...a) }),
}))

import WhitelistManagement from './WhitelistManagement.vue'

const passthrough = (name) => ({
  name,
  props: ['options', 'modelValue', 'text'],
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ active: false }) : [])
  },
})

function mountCmp(props = {}) {
  return mount(WhitelistManagement, {
    props: { agents: [{ id: 'agent-b' }, { id: 'agent-a' }], ...props },
    global: {
      stubs: {
        Menu: passthrough('Menu'),
        MenuButton: passthrough('MenuButton'),
        MenuItem: passthrough('MenuItem'),
        MenuItems: passthrough('MenuItems'),
        Dialog: passthrough('Dialog'),
        DialogPanel: passthrough('DialogPanel'),
        DialogTitle: passthrough('DialogTitle'),
        TransitionRoot: passthrough('TransitionRoot'),
        TransitionChild: passthrough('TransitionChild'),
        AppTooltip: passthrough('AppTooltip'),
        AppListbox: passthrough('AppListbox'),
      },
    },
  })
}

beforeEach(() => {
  getWhitelistEntries.mockReset().mockResolvedValue({ entries: [] })
  addWhitelistEntry.mockReset().mockResolvedValue({})
  updateWhitelistEntry.mockReset().mockResolvedValue({})
  deleteWhitelistEntry.mockReset().mockResolvedValue({})
  syncWhitelist.mockReset().mockResolvedValue({})
  addToast.mockReset()
  validateIPOrCIDR.mockClear()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('WhitelistManagement', () => {
  it('agentOptions are sorted case-insensitively by id', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    expect(wrapper.vm.agentOptions.map((o) => o.value)).toEqual(['agent-a', 'agent-b'])
  })

  it('loadAllEntries fans out per agent and aggregates entries', async () => {
    getWhitelistEntries
      .mockResolvedValueOnce({ entries: [{ id: 1, agent_id: 'agent-b', cidr_notation: '10.0.0.0/8' }] })
      .mockResolvedValueOnce({ entries: [{ id: 2, agent_id: 'agent-a', cidr_notation: '10.0.0.1' }] })
    const wrapper = mountCmp()
    await flushPromises()
    expect(getWhitelistEntries).toHaveBeenCalledTimes(2)
    expect(wrapper.vm.allEntries).toHaveLength(2)
  })

  it('agentFilter loads only the filtered agent', async () => {
    const wrapper = mountCmp({ agentFilter: 'agent-a' })
    await flushPromises()
    expect(getWhitelistEntries).toHaveBeenCalledTimes(1)
    expect(getWhitelistEntries).toHaveBeenCalledWith('agent-a')
  })

  it('sortBy toggles order and sortedEntries reflects the active column', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.allEntries = [
      { id: 1, agent_id: 'a', cidr_notation: '10.0.0.2' },
      { id: 2, agent_id: 'a', cidr_notation: '10.0.0.1' },
    ]
    wrapper.vm.sortBy('cidr_notation') // asc
    await flushPromises()
    expect(wrapper.vm.sortedEntries.map((e) => e.id)).toEqual([2, 1])
    wrapper.vm.sortBy('cidr_notation') // toggle -> desc
    await flushPromises()
    expect(wrapper.vm.sortedEntries.map((e) => e.id)).toEqual([1, 2])
  })

  it('validateCIDRInput surfaces an error for invalid input and clears it for valid', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.formData.cidr_notation = 'bad'
    wrapper.vm.validateCIDRInput()
    expect(wrapper.vm.validationError).toBe('Invalid IP address format')
    expect(wrapper.vm.cidrValidationStatus).toBe('invalid')
    wrapper.vm.formData.cidr_notation = '192.168.1.0/24'
    wrapper.vm.validateCIDRInput()
    expect(wrapper.vm.validationError).toBe('')
    expect(wrapper.vm.cidrValidationStatus).toBe('cidr')
  })

  it('openEditModal seeds edit form; closeEntryModal resets it', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.openEditModal({ id: 7, agent_id: 'agent-a', cidr_notation: '10.0.0.0/8', reason: 'office', whitelist_type: 'cidr' })
    expect(wrapper.vm.isEditMode).toBe(true)
    expect(wrapper.vm.formData.id).toBe(7)
    expect(wrapper.vm.formData.reason).toBe('office')
    wrapper.vm.closeEntryModal()
    expect(wrapper.vm.showEntryModal).toBe(false)
    expect(wrapper.vm.formData.cidr_notation).toBe('')
  })

  it('saveEntry (add) posts the payload, toasts success and reloads', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    getWhitelistEntries.mockClear()
    wrapper.vm.openAddModal()
    Object.assign(wrapper.vm.formData, { agent_id: 'agent-a', cidr_notation: '192.168.1.0/24', reason: 'lan' })
    await wrapper.vm.saveEntry()
    await flushPromises()
    expect(addWhitelistEntry).toHaveBeenCalledWith('agent-a', expect.objectContaining({ cidr_notation: '192.168.1.0/24', whitelist_type: 'cidr' }))
    expect(addToast).toHaveBeenCalledWith('Success', 'Whitelist entry added', 'success')
    expect(getWhitelistEntries).toHaveBeenCalled()
  })

  it('confirmDelete deletes the targeted entry and toasts success', async () => {
    const wrapper = mountCmp()
    await flushPromises()
    wrapper.vm.openDeleteModal({ id: 3, agent_id: 'agent-a', cidr_notation: '10.0.0.1' })
    await wrapper.vm.confirmDelete()
    await flushPromises()
    expect(deleteWhitelistEntry).toHaveBeenCalledWith('agent-a', 3)
    expect(addToast).toHaveBeenCalledWith('Success', 'Whitelist entry deleted', 'success')
    expect(wrapper.vm.entryToDelete).toBeNull()
  })

  const importFile = (entries) => ({
    target: { files: [{ name: 'list.json', text: async () => JSON.stringify({ entries }) }] }
  })

  it('import stores all entries, applies them once and names what failed', async () => {
    getWhitelistEntries.mockResolvedValue({ entries: [{ id: 1, agent_id: 'agent-a', cidr_notation: '10.0.0.1' }] })
    addWhitelistEntry.mockImplementation(async (_, entry) => {
      if (entry.cidr_notation === '10.0.0.3') throw new Error('HTTP 500: broken')
    })
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const wrapper = mountCmp({ agentFilter: 'agent-a' })
    await flushPromises()
    await wrapper.vm.importWhitelist(importFile([
      { cidr_notation: '10.0.0.1' }, { cidr_notation: '10.0.0.2' }, { cidr_notation: '10.0.0.3' },
      { cidr_notation: '10.0.0.4' }, { cidr_notation: 'bad' }, { reason: 'no address' }
    ]))
    expect(addWhitelistEntry).toHaveBeenCalledWith('agent-a', { cidr_notation: '10.0.0.2', reason: 'Imported from list.json', defer_sync: true })
    expect(syncWhitelist).toHaveBeenCalledTimes(1)
    expect(addToast).toHaveBeenCalledWith('Import incomplete',
      '2 imported, 1 already there, 3 failed: 10.0.0.3, bad, (entry without address)', 'warning')
  })

  it('import says when the site did not take the whitelist over', async () => {
    syncWhitelist.mockRejectedValue(new Error('HTTP 502: offline'))
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const wrapper = mountCmp({ agentFilter: 'agent-a' })
    await flushPromises()
    await wrapper.vm.importWhitelist(importFile([{ cidr_notation: '10.0.0.2' }]))
    expect(addToast).toHaveBeenCalledWith('Import incomplete', expect.stringContaining('not yet active'), 'warning')
  })

  it('import with nothing new does not bother the site', async () => {
    const wrapper = mountCmp({ agentFilter: 'agent-a' })
    await flushPromises()
    await wrapper.vm.importWhitelist(importFile([]))
    expect(syncWhitelist).not.toHaveBeenCalled()
  })

  it('marks the entries the gateway keeps itself', async () => {
    getWhitelistEntries.mockResolvedValue({ entries: [
      { id: 1, agent_id: 'agent-a', cidr_notation: '10.0.0.1', created_by: 'system' },
      { id: 2, agent_id: 'agent-a', cidr_notation: '10.0.0.2', created_by: 'admin' }
    ] })
    const wrapper = mountCmp({ agentFilter: 'agent-a' })
    await flushPromises()
    expect(wrapper.text().match(/Automatic/g)).toHaveLength(1)
  })

  it('an entry stored but not applied closes the dialog and is listed', async () => {
    addWhitelistEntry.mockRejectedValue(new Error('HTTP 502: Whitelist entry 10.0.0.9 was stored but NOT applied on the agent'))
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const wrapper = mountCmp({ agentFilter: 'agent-a' })
    await flushPromises()
    wrapper.vm.openAddModal()
    wrapper.vm.formData.cidr_notation = '10.0.0.9'
    await wrapper.vm.saveEntry()
    expect(addToast).toHaveBeenCalledWith('Error', 'Whitelist entry 10.0.0.9 was stored but NOT applied on the agent', 'error')
    expect(wrapper.vm.showEntryModal).toBe(false)
    expect(getWhitelistEntries).toHaveBeenCalledTimes(2)
  })
})
