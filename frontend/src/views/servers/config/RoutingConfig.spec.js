// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { nextTick } from 'vue'
import RoutingConfig from './RoutingConfig.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


// app-local modules are mockable.
const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a)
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

async function mountView(rules = []) {
  apiRequest.mockResolvedValue({ data: rules })
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(RoutingConfig, {
    props: { serverId: 'agent-xyz' },
    global: {
      plugins: [router],
      stubs: {
        AppListbox: { props: ['modelValue', 'options'], template: '<div class="stub-listbox" />' },
        AppSwitch: { props: ['modelValue'], template: '<div class="stub-switch" />' },
        AppTooltip: { template: '<div><slot /></div>' },
        NumberInput: { props: ['modelValue'], template: '<div class="stub-number" />' },
        Dialog: { template: '<div><slot /></div>' },
        DialogPanel: { template: '<div><slot /></div>' },
        DialogTitle: { template: '<div><slot /></div>' },
        TransitionRoot: { template: '<div><slot /></div>' },
        TransitionChild: { template: '<div><slot /></div>' }
      }
    }
  })
  await flushPromises()
  return wrapper
}

const ruleFixture = (over = {}) => ({
  id: 'r1', agent_id: 'agent-xyz', rule_name: 'rule', priority: 1000,
  action: 'lookup', table_id: 100, enabled: true,
  created_at: '', updated_at: '', ...over
})

describe('RoutingConfig.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    showToast.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads IP rules on mount using the encoded agent path', async () => {
    const wrapper = await mountView([ruleFixture()])
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/routing/agents/agent-xyz/rules', { method: 'GET' })
    expect(wrapper.vm.rules).toHaveLength(1)
    expect(wrapper.vm.loading).toBe(false)
  })

  it('sortedRules orders by ascending priority without mutating source', async () => {
    const wrapper = await mountView([
      ruleFixture({ id: 'a', priority: 3000 }),
      ruleFixture({ id: 'b', priority: 1000 }),
      ruleFixture({ id: 'c', priority: 2000 })
    ])
    expect(wrapper.vm.sortedRules.map(r => r.id)).toEqual(['b', 'c', 'a'])
    expect(wrapper.vm.rules.map(r => r.id)).toEqual(['a', 'b', 'c'])
  })

  it('parseFwmark handles decimal, hex, empty and out-of-range', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.parseFwmark('')).toBe(null)
    expect(wrapper.vm.parseFwmark('  ')).toBe(null)
    expect(wrapper.vm.parseFwmark('16')).toBe(16)
    expect(wrapper.vm.parseFwmark('0x1')).toBe(1)
    expect(wrapper.vm.parseFwmark('0xff')).toBe(255)
    expect(Number.isNaN(wrapper.vm.parseFwmark('notnum'))).toBe(true)
    expect(Number.isNaN(wrapper.vm.parseFwmark('0x100000000'))).toBe(true)
  })

  it('formatFwmark renders mark and optional mask as hex', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatFwmark(null, null)).toBe('')
    expect(wrapper.vm.formatFwmark(1, null)).toBe('0x1')
    expect(wrapper.vm.formatFwmark(255, 4294967295)).toBe('0xff/0xffffffff')
  })

  it('actionPillClass maps each action to a console-kit pill variant', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.actionPillClass('lookup')).toBe('on')
    expect(wrapper.vm.actionPillClass('blackhole')).toBe('off')
    expect(wrapper.vm.actionPillClass('unreachable')).toBe('warn')
    expect(wrapper.vm.actionPillClass('prohibit')).toBe('err')
  })

  it('the action watcher clears table_id away from lookup and restores it on return', async () => {
    const wrapper = await mountView()
    wrapper.vm.openCreateModal()
    expect(wrapper.vm.form.table_id).toBe(100)
    wrapper.vm.form.action = 'blackhole'
    await nextTick()
    expect(wrapper.vm.form.table_id).toBe(null)
    wrapper.vm.form.action = 'lookup'
    await nextTick()
    expect(wrapper.vm.form.table_id).toBe(100)
  })

  it('submitForm validates a missing selector before any API round-trip', async () => {
    const wrapper = await mountView()
    wrapper.vm.openCreateModal()
    apiRequest.mockClear()
    wrapper.vm.form.rule_name = 'r'
    wrapper.vm.form.from_cidr = ''
    wrapper.vm.form.to_cidr = ''
    wrapper.vm.form.fwmark = ''
    await wrapper.vm.submitForm()
    expect(wrapper.vm.formError).toContain('At least one selector')
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('submitForm posts a clean payload and appends the created rule', async () => {
    const wrapper = await mountView()
    wrapper.vm.openCreateModal()
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({ data: ruleFixture({ id: 'new', rule_name: 'created' }) })
    wrapper.vm.form.rule_name = 'created'
    wrapper.vm.form.from_cidr = '10.0.0.0/24'
    await wrapper.vm.submitForm()
    expect(apiRequest).toHaveBeenCalledTimes(1)
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/routing/agents/agent-xyz/rules')
    expect(opts.method).toBe('POST')
    const sent = JSON.parse(opts.body)
    expect(sent.from_cidr).toBe('10.0.0.0/24')
    expect(sent.action).toBe('lookup')
    expect(sent.table_id).toBe(100)
    expect(wrapper.vm.rules.some(r => r.id === 'new')).toBe(true)
    expect(wrapper.vm.modalOpen).toBe(false)
  })

  it('executeDelete removes the targeted rule from the list', async () => {
    const wrapper = await mountView([ruleFixture({ id: 'r1' }), ruleFixture({ id: 'r2' })])
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({})
    wrapper.vm.confirmDelete(wrapper.vm.rules[0])
    await wrapper.vm.executeDelete()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/routing/agents/agent-xyz/rules/r1', { method: 'DELETE' })
    expect(wrapper.vm.rules.map(r => r.id)).toEqual(['r2'])
    expect(wrapper.vm.deleteOpen).toBe(false)
  })
})
