// @vitest-environment jsdom
// DomainRoutingView: what the page tells about a rule and its site, and what it
// sends when a rule is edited or made from a template.
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import DomainRoutingView from './DomainRoutingView.vue'

if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}

const api = vi.hoisted(() => ({
  listAllGroups: vi.fn(),
  listTemplates: vi.fn(),
  createGroup: vi.fn(),
  createFromPreset: vi.fn(),
  updateGroup: vi.fn(),
  deleteGroup: vi.fn(),
  addRule: vi.fn(),
  removeRule: vi.fn(),
  syncGroup: vi.fn(),
  copyGroupToAgent: vi.fn(),
  syncLearnedIPs: vi.fn(),
  testGroup: vi.fn()
}))
vi.mock('@/services/domainRoutingApi', () => ({ default: api }))
const exits = vi.hoisted(() => ({ getUnifiedExitsForUI: vi.fn(), getUnifiedExits: vi.fn() }))
vi.mock('@/services/openvpnOverlayApi', () => exits)
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn(async () => ({ agents: [{ id: 'site-1' }, { id: 'site-2', dns_routing_capable: true }] }))
}))
const addToast = vi.hoisted(() => vi.fn())
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ addToast }) }))
vi.mock('@/composables/useWebSocket', () => ({ useWebSocket: () => ({ on: () => () => {} }) }))

const rule = (id, extra = {}) => ({
  id, agent_id: 'site-1', group_name: `Rule ${id}`, description: 'd', exit_protocol: 'wireguard', exit_id: 7,
  enabled: true, apply_state: { success: true }, rules: [{ id: id * 10, domain_pattern: 'a.example', rule_type: 'domain', enabled: true }], ...extra
})

let wrapper
async function open(groups) {
  api.listAllGroups.mockResolvedValue({ groups })
  wrapper = mount(DomainRoutingView, {
    attachTo: document.body,
    global: { stubs: { Dialog: true, TransitionRoot: true, RouterLink: { template: '<a><slot /></a>' }, AppTooltip: { template: '<div><slot /></div>' } }, mocks: { $route: { path: '/' } } }
  })
  await flushPromises()
  await flushPromises()
  return wrapper.vm.$.setupState
}

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  Object.values(api).forEach(f => f.mockReset().mockResolvedValue({}))
  addToast.mockReset()
  api.listTemplates.mockResolvedValue({ templates: [{ id: 3, name: 't', display_name: 'T', description: 'td', domains: [] }] })
  exits.getUnifiedExitsForUI.mockReset().mockImplementation(async (agent) => ({
    exits: agent === 'site-1' ? [{ protocol: 'wireguard', exit_id: 7, exit_name: 'EXIT-7' }] : []
  }))
})
afterEach(() => {
  wrapper.unmount()
  vi.useRealTimers()
})

describe('DomainRoutingView', () => {
  it('says why a rule does not route', async () => {
    await open([
      rule(1, { apply_state: { success: false, error: 'no device v0-7' } }),
      rule(2, { exit_id: 99 }),
      rule(3, { apply_state: null }),
      rule(4),
      rule(5, { enabled: false, apply_state: null, exit_id: 99 }),
      rule(6, { apply_state: undefined })
    ])
    const rows = wrapper.findAll('tbody > tr').map(row => row.text())
    expect(rows[0]).toContain('no device v0-7')
    expect(rows[1]).toContain('no longer exists')
    expect(rows[2]).toContain('Waiting for the site')
    for (const i of [3, 4, 5]) {
      expect(rows[i]).not.toMatch(/Waiting|Not in place|no longer/)
    }
  })

  it('does not call an exit missing when the exits could not be loaded', async () => {
    exits.getUnifiedExitsForUI.mockRejectedValue(new Error('HTTP 500: x'))
    await open([rule(1)])
    expect(wrapper.text()).not.toContain('no longer exists')
  })

  it('keeps the exit when a rule is edited', async () => {
    const vm = await open([rule(1)])
    vm.openEditRuleModal(rule(1))
    await flushPromises()
    expect(vm.ruleForm.exitSelection).toBe('wireguard:7')
    expect(vm.availableExits).toHaveLength(1)
    await vm.saveRule()
    expect(api.updateGroup).toHaveBeenCalledWith(1, expect.objectContaining({ exit_protocol: 'wireguard', exit_id: 7 }))
  })

  it('sends name and switches when a rule is made from a template', async () => {
    const vm = await open([rule(1)])
    vm.openCreateRuleModal()
    vm.ruleForm.agentId = 'site-1'
    await flushPromises()
    vm.ruleForm.templateId = 3
    vm.onTemplateSelect()
    vm.ruleForm.groupName = 'T for the kids'
    vm.ruleForm.dnsInterceptEnabled = false
    await vm.saveRule()
    expect(api.createFromPreset).toHaveBeenCalledWith('site-1', expect.objectContaining({
      template_id: 3, group_name: 'T for the kids', description: 'td', dns_intercept_enabled: false, exit_protocol: 'default'
    }))
  })

  it('shows the reason of a refusal and that a site is offline', async () => {
    const vm = await open([rule(1)])
    api.addRule.mockRejectedValueOnce(new Error("HTTP 409: 'a.example' is already in this rule"))
    vm.newDomainInputs[1] = 'a.example'
    await vm.addDomainToGroup(1)
    expect(addToast).toHaveBeenLastCalledWith('Error', "'a.example' is already in this rule", 'error')
    api.addRule.mockResolvedValueOnce({ site_offline: true })
    vm.newDomainInputs[1] = 'b.example'
    await vm.addDomainToGroup(1)
    expect(addToast).toHaveBeenLastCalledWith('Saved', expect.stringContaining('offline'), 'warning')
  })

  it('does not call the checks failed when the test got no answer', async () => {
    const vm = await open([rule(1)])
    api.testGroup.mockRejectedValue(new Error('Failed to fetch'))
    vm.runTestGroup(rule(1))
    await flushPromises()
    expect(vm.showTestModal).toBe(false)
    expect(addToast).toHaveBeenCalledWith('Error', 'Failed to fetch', 'error')
  })

  it('looks at the state again after a change', async () => {
    const vm = await open([rule(1)])
    await vm.syncGroupToAgent(1)
    const before = api.listAllGroups.mock.calls.length
    await vi.advanceTimersByTimeAsync(3100)
    expect(api.listAllGroups.mock.calls.length).toBe(before + 1)
  })

  it('leaves an emptied page and forgets deleted rules in the selection', async () => {
    const many = Array.from({ length: 21 }, (_, i) => rule(i + 1))
    const vm = await open(many)
    vm.rulesPage = 2
    vm.toggleGroupSelected(21)
    vm.toggleGroupSelected(1)
    api.listAllGroups.mockResolvedValue({ groups: many.slice(0, 20) })
    vm.confirmDeleteGroup(many[20])
    await vm.executeDelete()
    await flushPromises()
    expect(vm.rulesPage).toBe(1)
    expect([...vm.selectedGroupIds]).toEqual([1])
  })
})
