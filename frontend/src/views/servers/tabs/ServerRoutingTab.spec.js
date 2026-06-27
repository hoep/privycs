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
    getAgentRoutes.mockReset().mockResolvedValue([])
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
    getAgentRoutes.mockResolvedValueOnce([{ id: 'r1', destination_cidr: '10.0.0.0/24' }])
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
    getAgentRoutes.mockResolvedValueOnce([
      { id: 'z', destination_cidr: '10.2.0.0/24' },
      { id: 'a', destination_cidr: '10.0.0.0/24' },
      { id: 'n', destination_cidr: null }
    ])
    const wrapper = await mountView()
    const ascIds = wrapper.vm.sortedRoutes.map(r => r.id)
    expect(ascIds[0]).toBe('a')
    expect(ascIds[ascIds.length - 1]).toBe('n')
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
    getAgentRoutes.mockReset().mockResolvedValue([])
    await wrapper.vm.handleAssignRoute()
    const payload = createRouteAssignment.mock.calls[0][0]
    expect(payload.route_template_id).toBe('tpl1')
    expect(payload.target_type).toBe('agent')
    expect(payload.target_id).toBe('agent-5')
    expect(wrapper.vm.isAssignModalOpen).toBe(false)
    expect(getAgentRoutes).toHaveBeenCalledWith('agent-5')
  })

  it('deleteRoute aborts when the confirm dialog is dismissed', async () => {
    const wrapper = await mountView()
    showConfirm.mockResolvedValueOnce(false)
    await wrapper.vm.deleteRoute('r1')
    expect(deleteRouteAssignment).not.toHaveBeenCalled()
  })
})
