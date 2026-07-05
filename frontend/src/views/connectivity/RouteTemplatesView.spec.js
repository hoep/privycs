// @vitest-environment jsdom
/**
 * RouteTemplatesView — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted loads templates + networks via the routingApi service
 *   - activeTemplateCount / networksCoveredCount stat computeds
 *   - sortedNetworks sorts the dropdown list by name
 *   - getNetworksLabel summarises the multi-select selection
 *   - gatewayError validates IPs through isValidIP
 *   - handleSubmit guards on missing name AND missing destination
 *   - handleSubmit (valid create) posts a payload and reloads
 *
 * @/services/routingApi is APP-LOCAL and mocked (allowed). useDialog / useToast
 * are REAL composables. A REAL memory vue-router is installed. NumberInput is
 * stubbed mount-scoped. Shared libs (@headlessui/vue, @heroicons, vue) are NOT
 * mocked.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import RouteTemplatesView from './RouteTemplatesView.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const listRouteTemplates = vi.fn()
const listNetworks = vi.fn()
const createRouteTemplate = vi.fn()
const updateRouteTemplate = vi.fn()
const deleteRouteTemplate = vi.fn()

vi.mock('@/services/routingApi', () => ({
  listRouteTemplates: (...a) => listRouteTemplates(...a),
  listNetworks: (...a) => listNetworks(...a),
  createRouteTemplate: (...a) => createRouteTemplate(...a),
  updateRouteTemplate: (...a) => updateRouteTemplate(...a),
  deleteRouteTemplate: (...a) => deleteRouteTemplate(...a)
}))

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/connectivity/templates', component: RouteTemplatesView },
    { path: '/:pathMatch(.*)*', component: { template: '<div />' } }
  ]
})

const stubs = {
  NumberInput: { props: ['modelValue'], template: '<input class="num-stub" />' }
}

const templates = [
  { id: 't1', template_name: 'Bravo', metric: 0, is_active: true, network_ids: ['n1'], destination_network_id: null },
  { id: 't2', template_name: 'Alpha', metric: 0, is_active: false, network_ids: [], destination_network_id: 'n2' }
]
const networks = [
  { id: 'n1', network_name: 'Zeta' },
  { id: 'n2', network_name: 'Alpha-Net' }
]

async function mountView() {
  const wrapper = mount(RouteTemplatesView, { global: { plugins: [router], stubs } })
  await flushPromises()
  return wrapper
}

describe('RouteTemplatesView.vue', () => {
  beforeEach(() => {
    listRouteTemplates.mockReset().mockResolvedValue(templates)
    listNetworks.mockReset().mockResolvedValue(networks)
    createRouteTemplate.mockReset().mockResolvedValue({ id: 'new' })
    updateRouteTemplate.mockReset().mockResolvedValue({ id: 't1' })
    deleteRouteTemplate.mockReset().mockResolvedValue(undefined)
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads templates and networks on mount', async () => {
    const wrapper = await mountView()
    expect(listRouteTemplates).toHaveBeenCalled()
    expect(listNetworks).toHaveBeenCalled()
    expect(wrapper.vm.templates).toHaveLength(2)
    expect(wrapper.vm.networks).toHaveLength(2)
  })

  it('activeTemplateCount counts only active templates', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.activeTemplateCount).toBe(1)
  })

  it('networksCoveredCount unions legacy + multi network ids', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.networksCoveredCount).toBe(2)
  })

  it('sortedNetworks orders the dropdown by name', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.sortedNetworks.map(n => n.network_name)).toEqual(['Alpha-Net', 'Zeta'])
  })

  it('getNetworksLabel summarises the selection', async () => {
    const wrapper = await mountView()
    wrapper.vm.formData.network_ids = []
    await flushPromises()
    expect(wrapper.vm.getNetworksLabel).toBe('Select networks...')
    wrapper.vm.formData.network_ids = ['n1']
    await flushPromises()
    expect(wrapper.vm.getNetworksLabel).toBe('Zeta')
    wrapper.vm.formData.network_ids = ['a', 'b', 'c', 'd']
    await flushPromises()
    expect(wrapper.vm.getNetworksLabel).toBe('4 networks selected')
  })

  it('gatewayError flags an invalid IP and clears for a valid one', async () => {
    const wrapper = await mountView()
    wrapper.vm.formData.gateway = 'not-an-ip'
    await flushPromises()
    expect(wrapper.vm.gatewayError).toContain('Invalid')
    wrapper.vm.formData.gateway = '10.0.0.1'
    await flushPromises()
    expect(wrapper.vm.gatewayError).toBe('')
  })

  it('handleSubmit guards on missing name then missing destination', async () => {
    const wrapper = await mountView()
    wrapper.vm.formData.template_name = ''
    await wrapper.vm.handleSubmit()
    expect(wrapper.vm.validationErrorMessage).toContain('Template Name')
    expect(createRouteTemplate).not.toHaveBeenCalled()

    wrapper.vm.formData.template_name = 'X'
    wrapper.vm.formData.network_ids = []
    wrapper.vm.formData.destination_cidr = ''
    await wrapper.vm.handleSubmit()
    expect(wrapper.vm.validationErrorMessage).toContain('destination')
    expect(createRouteTemplate).not.toHaveBeenCalled()
  })

  it('handleSubmit posts a create payload and reloads on a valid form', async () => {
    const wrapper = await mountView()
    wrapper.vm.isEditMode = false
    wrapper.vm.formData.template_name = 'Charlie'
    wrapper.vm.formData.network_ids = ['n1']
    wrapper.vm.formData.gateway = ''
    listRouteTemplates.mockClear()
    await wrapper.vm.handleSubmit()
    await flushPromises()
    expect(createRouteTemplate).toHaveBeenCalledTimes(1)
    const payload = createRouteTemplate.mock.calls[0][0]
    expect(payload.template_name).toBe('Charlie')
    expect(payload.network_ids).toEqual(['n1'])
    expect(listRouteTemplates).toHaveBeenCalled()
    expect(wrapper.vm.isModalOpen).toBe(false)
  })
})
