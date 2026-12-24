// @vitest-environment jsdom
/**
 * RouteAssignmentsView — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted loads templates/groups/agents, then enriches assignments with
 *     template_name + target_name (agent vs agent_group resolution)
 *   - activeAssignmentCount / pendingAssignmentCount split on .enabled
 *   - sortedTemplates / sortedGroups / sortedAvailableAgents (gateway pinned first)
 *   - filter + form label computeds resolve names with fallbacks
 *   - isFormValid gates by target_type + matching target id
 *   - openCreateModal / openEditModal / closeModal manage modal + formData
 *   - formatDate pure formatter
 *
 * @/services/routingApi + @/config/api are APP-LOCAL and mocked (allowed). The
 * template renders <router-link>/$route, so a REAL memory router is installed via
 * global.plugins (NOT vi.mock('vue-router')). Real useToast/useDialog. Heavy
 * children (AppSwitch, NumberInput) stubbed at mount scope.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import RouteAssignmentsView from './RouteAssignmentsView.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const listRouteAssignments = vi.fn()
const createRouteAssignment = vi.fn()
const updateRouteAssignment = vi.fn()
const setRouteAssignmentEnabled = vi.fn()
const deleteRouteAssignment = vi.fn()
const listRouteTemplates = vi.fn()
const listAgentGroups = vi.fn()

vi.mock('@/services/routingApi', () => ({
  listRouteAssignments: (...a) => listRouteAssignments(...a),
  createRouteAssignment: (...a) => createRouteAssignment(...a),
  updateRouteAssignment: (...a) => updateRouteAssignment(...a),
  setRouteAssignmentEnabled: (...a) => setRouteAssignmentEnabled(...a),
  deleteRouteAssignment: (...a) => deleteRouteAssignment(...a),
  listRouteTemplates: (...a) => listRouteTemplates(...a),
  listAgentGroups: (...a) => listAgentGroups(...a)
}))

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a)
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/connectivity/assignments', name: 'a', component: { template: '<div/>' } }]
  })
}

async function mountView() {
  const router = makeRouter()
  router.push('/connectivity/assignments')
  await router.isReady()
  const wrapper = mount(RouteAssignmentsView, {
    global: {
      plugins: [router],
      // Stub the headless Dialog/Transition/Listbox cluster at MOUNT scope only —
      // they render `as="template"` which warns/throws under jsdom (matches the
      // repo convention in UsersView/UserSettingsView specs). These are component
      // stubs, NOT a vi.mock of the shared @headlessui/vue module. We assert the
      // view's computeds/methods directly, not the rendered modal DOM.
      stubs: {
        AppSwitch: true,
        NumberInput: true,
        TransitionRoot: true,
        TransitionChild: true,
        Dialog: true,
        DialogPanel: true,
        DialogTitle: true,
        Listbox: true,
        ListboxButton: true,
        ListboxOptions: true,
        ListboxOption: true
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('RouteAssignmentsView.vue', () => {
  beforeEach(() => {
    listRouteTemplates.mockReset().mockResolvedValue([
      { id: 'tpl-1', template_name: 'Beta' },
      { id: 'tpl-2', template_name: 'alpha' }
    ])
    listAgentGroups.mockReset().mockResolvedValue([
      { id: 'grp-1', group_name: 'Zeta' },
      { id: 'grp-2', group_name: 'amber' }
    ])
    apiRequest.mockReset().mockResolvedValue([
      { id: 'agent-x' },
      { id: 'agent-a' }
    ])
    listRouteAssignments.mockReset().mockResolvedValue({
      assignments: [
        { id: 'as-1', route_template_id: 'tpl-1', target_type: 'agent', agent_id: 'agent-x', enabled: true, override_metric: 0 },
        { id: 'as-2', route_template_id: 'tpl-2', target_type: 'agent_group', agent_group_id: 'grp-1', enabled: false }
      ],
      routes: [
        { assignment_id: 'as-1', agent_id: 'agent-x', destination_cidr: '10.1.0.0/24', state: 'active' },
        { assignment_id: 'as-1', agent_id: 'agent-x', destination_cidr: '10.2.0.0/24', state: 'failed', detail: 'no such device' },
        { assignment_id: 'as-1', agent_id: 'agent-x', destination_cidr: '10.3.0.0/24', state: 'pending' }
      ]
    })
    createRouteAssignment.mockReset().mockResolvedValue({})
    setRouteAssignmentEnabled.mockReset().mockResolvedValue()
    updateRouteAssignment.mockReset().mockResolvedValue({})
    deleteRouteAssignment.mockReset().mockResolvedValue({})
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads + enriches assignments with template and target names on mount', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.assignments).toHaveLength(2)
    const a1 = wrapper.vm.assignments.find(a => a.id === 'as-1')
    expect(a1.template_name).toBe('Beta')
    expect(a1.target_name).toBe('agent-x')
    const a2 = wrapper.vm.assignments.find(a => a.id === 'as-2')
    expect(a2.target_name).toBe('Zeta')
  })

  it('active / pending counts split on enabled', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.activeAssignmentCount).toBe(1)
    expect(wrapper.vm.pendingAssignmentCount).toBe(1)
  })

  it('sortedTemplates / sortedGroups order case-insensitively', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.sortedTemplates.map(t => t.template_name)).toEqual(['alpha', 'Beta'])
    expect(wrapper.vm.sortedGroups.map(g => g.group_name)).toEqual(['amber', 'Zeta'])
  })

  it('sortedAvailableAgents pins the gateway sentinel first', async () => {
    const wrapper = await mountView()
    const ids = wrapper.vm.sortedAvailableAgents.map(a => a.id)
    expect(ids[0]).toBe('gateway')
    // remaining agents sorted by name
    expect(ids.slice(1)).toEqual(['agent-a', 'agent-x'])
  })

  it('filter + form label computeds resolve names with fallbacks', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.getTemplateFilterLabel).toBe('All Templates')
    wrapper.vm.filters.templateId = 'tpl-1'
    await flushPromises()
    expect(wrapper.vm.getTemplateFilterLabel).toBe('Beta')

    expect(wrapper.vm.getAgentLabel).toBe('Select agent...')
    wrapper.vm.formData.target_agent_id = 'gateway'
    await flushPromises()
    expect(wrapper.vm.getAgentLabel).toBe('Gateway (Local Server)')
  })

  it('isFormValid requires a template and a matching target', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.isFormValid).toBe(false)
    wrapper.vm.formData.route_template_id = 'tpl-1'
    wrapper.vm.formData.target_type = 'agent'
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBe(false)
    wrapper.vm.formData.target_agent_id = 'agent-x'
    await flushPromises()
    expect(wrapper.vm.isFormValid).toBe(true)
  })

  it('openEditModal hydrates formData; openCreateModal + closeModal reset it', async () => {
    const wrapper = await mountView()
    wrapper.vm.openEditModal({
      id: 'as-1', route_template_id: 'tpl-1', target_type: 'agent',
      agent_id: 'agent-x', agent_group_id: '', enabled: true
    })
    expect(wrapper.vm.isEditMode).toBe(true)
    expect(wrapper.vm.isModalOpen).toBe(true)
    expect(wrapper.vm.formData.route_template_id).toBe('tpl-1')
    expect(wrapper.vm.formData.target_agent_id).toBe('agent-x')

    wrapper.vm.closeModal()
    expect(wrapper.vm.isModalOpen).toBe(false)

    wrapper.vm.openCreateModal()
    expect(wrapper.vm.isEditMode).toBe(false)
    expect(wrapper.vm.formData.route_template_id).toBe('')
    expect(wrapper.vm.formData.priority).toBeNull()
  })

  it('toggleAssignment calls the update service then reloads', async () => {
    const wrapper = await mountView()
    listRouteAssignments.mockClear()
    await wrapper.vm.toggleAssignment('as-1', false)
    await flushPromises()
    expect(setRouteAssignmentEnabled).toHaveBeenCalledWith('as-1', false)
    expect(listRouteAssignments).toHaveBeenCalled()
  })

  it('shows what became of the routes on the sites', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.routeLines('as-1').map(l => l.text)).toEqual([
      '1 of 3 route(s) in place',
      'agent-x, 10.2.0.0/24: no such device',
      'agent-x, 10.3.0.0/24: waiting for the site'
    ])
    expect(wrapper.text()).toContain('no such device')
    expect(wrapper.vm.routeLines('as-9')[0].tone).toBe('warn')
  })

  it('filters by template and group when they are applied', async () => {
    const wrapper = await mountView()
    wrapper.vm.filters.groupId = 'grp-1'
    expect(wrapper.vm.visibleAssignments).toHaveLength(2)
    wrapper.vm.applyFilters()
    expect(wrapper.vm.visibleAssignments.map(a => a.id)).toEqual(['as-2'])
    wrapper.vm.filters.templateId = 'tpl-1'
    wrapper.vm.applyFilters()
    expect(wrapper.vm.visibleAssignments).toEqual([])
  })

  it('saves the priority as the metric and keeps it when editing', async () => {
    const wrapper = await mountView()
    wrapper.vm.openEditModal(wrapper.vm.assignments.find(a => a.id === 'as-1'))
    expect(wrapper.vm.formData.priority).toBe(0)
    wrapper.vm.formData.priority = 50
    await wrapper.vm.handleSubmit()
    expect(updateRouteAssignment).toHaveBeenCalledWith('as-1', expect.objectContaining({ override_metric: 50, agent_id: 'agent-x' }))
    wrapper.vm.openEditModal(wrapper.vm.assignments.find(a => a.id === 'as-2'))
    wrapper.vm.formData.priority = ''
    await wrapper.vm.handleSubmit()
    expect(updateRouteAssignment).toHaveBeenLastCalledWith('as-2', expect.objectContaining({ override_metric: null, agent_group_id: 'grp-1' }))
  })
})
