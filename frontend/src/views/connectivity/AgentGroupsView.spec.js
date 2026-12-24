// @vitest-environment jsdom
/**
 * AgentGroupsView — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted loads listAgentGroups() + /api/agents in parallel
 *   - loadAvailableAgents maps agent rows to { id, name: id }
 *   - sortedAvailableAgents sorts case-insensitively by name
 *   - totalAgentsInGroups / avgAgentsPerGroup stat computeds
 *   - getAgentsLabel reflects the selected-agent count
 *   - openCreateModal / openEditModal seed formData and load members
 *   - handleSubmit creates a group + assigns each selected agent, then reloads
 *   - confirmDelete + handleDelete delete the staged group and reload
 *
 * @/services/routingApi, @/config/api, @/composables/useToast are APP-LOCAL
 * and mocked. Shared libs are NOT mocked.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import AgentGroupsView from './AgentGroupsView.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', component: AgentGroupsView }]
})

const listAgentGroups = vi.fn()
const createAgentGroup = vi.fn()
const updateAgentGroup = vi.fn()
const deleteAgentGroup = vi.fn()
const listGroupMembers = vi.fn()
const addAgentToGroup = vi.fn()
const removeAgentFromGroup = vi.fn()
vi.mock('@/services/routingApi', () => ({
  listAgentGroups: (...a) => listAgentGroups(...a),
  createAgentGroup: (...a) => createAgentGroup(...a),
  updateAgentGroup: (...a) => updateAgentGroup(...a),
  deleteAgentGroup: (...a) => deleteAgentGroup(...a),
  listGroupMembers: (...a) => listGroupMembers(...a),
  addAgentToGroup: (...a) => addAgentToGroup(...a),
  removeAgentFromGroup: (...a) => removeAgentFromGroup(...a)
}))

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a)
}))

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast })
}))

if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

function freshGroups() {
  return [
    { id: 'g1', group_name: 'Edge', description: 'd', member_count: 3, is_active: true, tags: [] },
    { id: 'g2', group_name: 'Core', description: '', member_count: 1, is_active: true, tags: [] }
  ]
}
const agents = [{ id: 'zeta-agent' }, { id: 'alpha-agent' }]

async function mountView() {
  const wrapper = mount(AgentGroupsView, { global: { plugins: [router] } })
  await flushPromises()
  return wrapper
}

describe('AgentGroupsView.vue', () => {
  beforeEach(() => {
    listAgentGroups.mockReset().mockResolvedValue(freshGroups())
    createAgentGroup.mockReset().mockResolvedValue({ id: 'gNew' })
    updateAgentGroup.mockReset().mockResolvedValue({})
    deleteAgentGroup.mockReset().mockResolvedValue({})
    listGroupMembers.mockReset().mockResolvedValue([])
    addAgentToGroup.mockReset().mockResolvedValue({})
    removeAgentFromGroup.mockReset().mockResolvedValue({})
    apiRequest.mockReset().mockResolvedValue(agents)
    showToast.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads groups and available agents on mount', async () => {
    const wrapper = await mountView()
    expect(listAgentGroups).toHaveBeenCalledOnce()
    expect(apiRequest).toHaveBeenCalledWith('/api/servers')
    expect(wrapper.vm.groups).toHaveLength(2)
    expect(wrapper.vm.availableAgents).toEqual([
      { id: 'zeta-agent', name: 'zeta-agent' },
      { id: 'alpha-agent', name: 'alpha-agent' }
    ])
    expect(wrapper.vm.loading).toBe(false)
  })

  it('sortedAvailableAgents sorts by name case-insensitively', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.sortedAvailableAgents.map(a => a.id)).toEqual(['alpha-agent', 'zeta-agent'])
  })

  it('totalAgentsInGroups sums member counts and avg formats to one decimal', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.totalAgentsInGroups).toBe(4)
    expect(wrapper.vm.avgAgentsPerGroup).toBe('2.0')
  })

  it('getAgentsLabel reflects the selected agent count', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.getAgentsLabel).toBe('Select agents...')
    wrapper.vm.formData.agent_ids = ['zeta-agent']
    await flushPromises()
    expect(wrapper.vm.getAgentsLabel).toBe('zeta-agent')
    wrapper.vm.formData.agent_ids = ['zeta-agent', 'alpha-agent']
    await flushPromises()
    expect(wrapper.vm.getAgentsLabel).toBe('2 agents selected')
  })

  it('openCreateModal resets formData and opens the modal', async () => {
    const wrapper = await mountView()
    wrapper.vm.formData.group_name = 'stale'
    wrapper.vm.openCreateModal()
    expect(wrapper.vm.isEditMode).toBe(false)
    expect(wrapper.vm.currentEditId).toBe(null)
    expect(wrapper.vm.formData.group_name).toBe('')
    expect(wrapper.vm.isModalOpen).toBe(true)
  })

  it('openEditModal seeds formData and loads the member list', async () => {
    listGroupMembers.mockResolvedValueOnce(['zeta-agent'])
    const wrapper = await mountView()
    await wrapper.vm.openEditModal(wrapper.vm.groups[0])
    expect(wrapper.vm.isEditMode).toBe(true)
    expect(wrapper.vm.currentEditId).toBe('g1')
    expect(wrapper.vm.formData.group_name).toBe('Edge')
    expect(wrapper.vm.formData.agent_ids).toEqual(['zeta-agent'])
    expect(wrapper.vm.isModalOpen).toBe(true)
  })

  it('does not open a group whose members could not be loaded', async () => {
    listGroupMembers.mockRejectedValueOnce(new Error('HTTP 500: database busy'))
    const wrapper = await mountView()
    await wrapper.vm.openEditModal(wrapper.vm.groups[0])
    expect(wrapper.vm.isModalOpen).toBe(false)
    expect(showToast).toHaveBeenCalledWith(expect.stringContaining('database busy'), 'error')
  })

  it('handleSubmit creates a group, assigns selected agents and reloads', async () => {
    const wrapper = await mountView()
    wrapper.vm.openCreateModal()
    wrapper.vm.formData.group_name = 'New Group'
    wrapper.vm.formData.agent_ids = ['zeta-agent', 'alpha-agent']
    await wrapper.vm.handleSubmit()
    expect(createAgentGroup).toHaveBeenCalledWith(expect.objectContaining({ group_name: 'New Group' }))
    expect(addAgentToGroup).toHaveBeenCalledWith('gNew', 'zeta-agent')
    expect(addAgentToGroup).toHaveBeenCalledWith('gNew', 'alpha-agent')
    expect(listAgentGroups).toHaveBeenCalledTimes(2)
    expect(wrapper.vm.isModalOpen).toBe(false)
  })

  it('confirmDelete stages a group and handleDelete removes it', async () => {
    const wrapper = await mountView()
    wrapper.vm.confirmDelete(wrapper.vm.groups[0])
    expect(wrapper.vm.isDeleteModalOpen).toBe(true)
    expect(wrapper.vm.groupToDelete.id).toBe('g1')
    await wrapper.vm.handleDelete()
    expect(deleteAgentGroup).toHaveBeenCalledWith('g1')
    expect(wrapper.vm.isDeleteModalOpen).toBe(false)
    expect(wrapper.vm.groupToDelete).toBe(null)
    expect(listAgentGroups).toHaveBeenCalledTimes(2)
  })
})
