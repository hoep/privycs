// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import ServerRoutingTab from './ServerRoutingTab.vue'

const listRouteTemplates = vi.fn()
const getAgentRoutes = vi.fn()
const createRouteAssignment = vi.fn()
const deleteRouteAssignment = vi.fn()
vi.mock('@/services/routingApi', () => ({
  listRouteTemplates: (...a) => listRouteTemplates(...a),
  getAgentRoutes: (...a) => getAgentRoutes(...a),
  createRouteAssignment: (...a) => createRouteAssignment(...a),
  deleteRouteAssignment: (...a) => deleteRouteAssignment(...a)
}))

const showConfirm = vi.fn()
vi.mock('@/composables/useDialog', () => ({
  useDialog: () => ({ showConfirm })
}))

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast })
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'home', component: { template: '<div/>' } }]
  })
}

async function mountView(serverId = 'agent-1') {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(ServerRoutingTab, {
    props: { serverId },
    global: {
      plugins: [router],
      stubs: { NumberInput: true, AppListbox: true }
    }
  })
  await flushPromises()
  return wrapper
}

// Headless UI Dialog references ResizeObserver, absent in jsdom. Polyfill with
// snapshot+restore so we never leak a global between files.
let savedResizeObserver
class StubResizeObserver {
  observe() {}
  unobserve() {}
  disconnect() {}
}

describe('ServerRoutingTab.vue', () => {
  beforeEach(() => {
    savedResizeObserver = globalThis.ResizeObserver
    globalThis.ResizeObserver = StubResizeObserver
    listRouteTemplates.mockReset().mockResolvedValue([])
    getAgentRoutes.mockReset().mockResolvedValue({ routes: [], assigned: [] })
    createRouteAssignment.mockReset().mockResolvedValue({})
    deleteRouteAssignment.mockReset().mockResolvedValue({})
    showConfirm.mockReset()
    showToast.mockReset()
  })

  afterEach(() => {
    if (savedResizeObserver === undefined) {
      delete globalThis.ResizeObserver
    } else {
      globalThis.ResizeObserver = savedResizeObserver
    }
    vi.clearAllMocks()
  })

  it('loads routes and templates on mount for the given server', async () => {
    getAgentRoutes.mockResolvedValueOnce({ routes: [{ destination_cidr: '10.0.0.0/24' }], assigned: [] })
    listRouteTemplates.mockResolvedValueOnce([{ id: 'tpl1', template_name: 'A' }])
    const wrapper = await mountView('agent-9')
    expect(getAgentRoutes).toHaveBeenCalledWith('agent-9')
    expect(wrapper.vm.routes).toHaveLength(1)
    expect(wrapper.vm.routeTemplates).toHaveLength(1)
    expect(wrapper.vm.loading).toBe(false)
  })

  it('sortedRouteTemplates orders templates alphabetically', async () => {
    listRouteTemplates.mockResolvedValueOnce([
      { id: 'b', template_name: 'Zulu' },
      { id: 'a', template_name: 'Alpha' }
    ])
    const wrapper = await mountView()
    expect(wrapper.vm.sortedRouteTemplates.map(t => t.id)).toEqual(['a', 'b'])
  })

  it('templateOptions builds value/label with destination context', async () => {
    listRouteTemplates.mockResolvedValueOnce([
      { id: 'tpl1', template_name: 'Office', destination_cidr: '10.1.0.0/16', gateway: '10.1.0.1' }
    ])
    const wrapper = await mountView()
    expect(wrapper.vm.templateOptions[0]).toEqual({
      value: 'tpl1',
      label: 'Office — 10.1.0.0/16 via 10.1.0.1'
    })
  })

  it('sortBy toggles order on same column and resets on new column', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.sortColumn).toBe('destination_cidr')
    expect(wrapper.vm.sortOrder).toBe('asc')
    wrapper.vm.sortBy('destination_cidr')
    expect(wrapper.vm.sortOrder).toBe('desc')
    wrapper.vm.sortBy('target_id')
    expect(wrapper.vm.sortColumn).toBe('target_id')
    expect(wrapper.vm.sortOrder).toBe('asc')
  })

  it('sortedRoutes sorts string columns respecting order and nulls last', async () => {
    getAgentRoutes.mockResolvedValueOnce({
      routes: [{ destination_cidr: '10.2.0.0/24' }, { destination_cidr: '10.0.0.0/24' }, { destination_cidr: null }],
      assigned: []
    })
    const wrapper = await mountView()
    expect(wrapper.vm.sortedRoutes.map(r => r.destination_cidr)).toEqual(['10.0.0.0/24', '10.2.0.0/24', null])
  })

  it('handleAssignRoute is a no-op without a selected template', async () => {
    const wrapper = await mountView()
    wrapper.vm.assignForm.route_template_id = ''
    await wrapper.vm.handleAssignRoute()
    expect(createRouteAssignment).not.toHaveBeenCalled()
  })

  it('handleAssignRoute creates the assignment, closes modal and reloads', async () => {
    const wrapper = await mountView('agent-5')
    wrapper.vm.isAssignModalOpen = true
    wrapper.vm.assignForm.route_template_id = 'tpl1'
    getAgentRoutes.mockReset().mockResolvedValue({ routes: [], assigned: [] })
    await wrapper.vm.handleAssignRoute()
    const payload = createRouteAssignment.mock.calls[0][0]
    expect(payload.route_template_id).toBe('tpl1')
    expect(payload.target_type).toBe('agent')
    expect(payload.agent_id).toBe('agent-5')
    expect(wrapper.vm.isAssignModalOpen).toBe(false)
    expect(getAgentRoutes).toHaveBeenCalledWith('agent-5')
  })

  it('deleteRoute aborts when the confirm dialog is dismissed', async () => {
    const wrapper = await mountView()
    showConfirm.mockResolvedValueOnce(false)
    await wrapper.vm.deleteRoute({ assignment_id: 'as1' })
    expect(deleteRouteAssignment).not.toHaveBeenCalled()
  })

  it('shows an assigned route once, and only an own assignment can be removed here', async () => {
    getAgentRoutes.mockResolvedValue({
      routes: [
        { destination_cidr: '10.1.0.0/24', routing_table_id: 254 },
        { destination_cidr: '10.2.0.0/24', routing_table_id: 254 }
      ],
      assigned: [
        { assignment_id: 'as1', target_type: 'agent', template_name: 'Branch', destination_cidr: '10.1.0.0/24', routing_table_id: 0, state: 'active' },
        { assignment_id: 'as2', target_type: 'agent_group', template_name: 'All', destination_cidr: '10.2.0.0/24', routing_table_id: 0, state: 'kept', detail: 'the site keeps its own route' }
      ]
    })
    const wrapper = await mountView()
    expect(wrapper.vm.routes.map(r => r.destination_cidr)).toEqual(['10.1.0.0/24', '10.2.0.0/24', '10.2.0.0/24'])
    expect(wrapper.findAll('button[title="Remove assignment"]')).toHaveLength(1)
    expect(wrapper.text()).toContain('the site keeps its own route')
    showConfirm.mockResolvedValueOnce(true)
    await wrapper.vm.deleteRoute(wrapper.vm.routes[0])
    expect(deleteRouteAssignment).toHaveBeenCalledWith('as1')
  })
})
