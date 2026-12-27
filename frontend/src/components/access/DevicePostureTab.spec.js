// @vitest-environment jsdom
/**
 * DevicePostureTab — unit tests
 *
 * Device-posture policies + reports tab. Logic under test (script-side):
 *   - policySortBy / reportSortBy: 3-state asc -> desc -> clear, reset page
 *   - sortedPolicies / sortedReports (incl. virtual 'violations' length sort)
 *   - paginated lists + totalPages: 20/page paging
 *   - checkTypeLabel / operatorLabel option-label lookups
 *   - formatStatus / formatCheckType / formatValue / formatUptime / reportRows
 *   - resetPolicyForm / addRule mutate the policy form
 *   - confirmDeletePolicy / executeDeletePolicy confirm flow
 *
 * `@/services/postureApi` is APP-LOCAL → vi.mock'd, reset per-test. Heavy child
 * components (ConfirmationModal, AppTooltip) + @headlessui Menu/* are
 * pass-through stubs via global.stubs (no SHARED lib vi.mock'd).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const api = {
  listPolicies: vi.fn(),
  createPolicy: vi.fn(),
  updatePolicy: vi.fn(),
  deletePolicy: vi.fn(),
  addPolicyRule: vi.fn(),
  deletePolicyRule: vi.fn(),
  getPolicy: vi.fn(),
  listReports: vi.fn(),
  getComplianceSummary: vi.fn(),
  triggerPostureCheck: vi.fn(),
}

vi.mock('@/services/postureApi', () => ({
  listPolicies: (...a) => api.listPolicies(...a),
  createPolicy: (...a) => api.createPolicy(...a),
  updatePolicy: (...a) => api.updatePolicy(...a),
  deletePolicy: (...a) => api.deletePolicy(...a),
  addPolicyRule: (...a) => api.addPolicyRule(...a),
  deletePolicyRule: (...a) => api.deletePolicyRule(...a),
  getPolicy: (...a) => api.getPolicy(...a),
  listReports: (...a) => api.listReports(...a),
  getComplianceSummary: (...a) => api.getComplianceSummary(...a),
  triggerPostureCheck: (...a) => api.triggerPostureCheck(...a),
}))

import DevicePostureTab from './DevicePostureTab.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({ active: false }) : [])
  },
})

function mountTab() {
  return mount(DevicePostureTab, {
    global: {
      stubs: {
        Menu: passthrough('Menu'),
        MenuButton: passthrough('MenuButton'),
        MenuItems: passthrough('MenuItems'),
        MenuItem: passthrough('MenuItem'),
        ConfirmationModal: passthrough('ConfirmationModal'),
        AppTooltip: passthrough('AppTooltip'),
      },
    },
  })
}

beforeEach(() => {
  api.listPolicies.mockReset().mockResolvedValue([])
  api.listReports.mockReset().mockResolvedValue([])
  api.getComplianceSummary.mockReset().mockResolvedValue({ compliant: 0, non_compliant: 0, unknown: 0, total: 0 })
  api.deletePolicy.mockReset().mockResolvedValue(undefined)
})

afterEach(() => {
  vi.clearAllMocks()
})

describe('DevicePostureTab', () => {
  it('mounts and loads policies/reports/summary on mount without unhandled errors', async () => {
    api.listPolicies.mockResolvedValue([{ id: 1, name: 'P', action: 'warn', priority: 0 }])
    api.getComplianceSummary.mockResolvedValue({ compliant: 3, non_compliant: 1, unknown: 0, total: 4 })
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.exists()).toBe(true)
    expect(wrapper.vm.policies).toHaveLength(1)
    expect(wrapper.vm.summary.total).toBe(4)
  })

  it('policySortBy cycles asc -> desc -> clear and sorts by name', async () => {
    api.listPolicies.mockResolvedValue([
      { id: 1, name: 'Charlie', priority: 0 },
      { id: 2, name: 'Alpha', priority: 0 },
      { id: 3, name: 'Bravo', priority: 0 },
    ])
    const wrapper = mountTab()
    await flushPromises()

    wrapper.vm.policySortBy('name')
    expect(wrapper.vm.sortedPolicies.map(p => p.name)).toEqual(['Alpha', 'Bravo', 'Charlie'])
    wrapper.vm.policySortBy('name')
    expect(wrapper.vm.sortedPolicies.map(p => p.name)).toEqual(['Charlie', 'Bravo', 'Alpha'])
    wrapper.vm.policySortBy('name')
    expect(wrapper.vm.policySortCol).toBe(null)
    expect(wrapper.vm.policySortDir).toBe(null)
  })

  it('sortedReports sorts by virtual violations length', async () => {
    api.listReports.mockResolvedValue([
      { agent_id: 'a', violations: [1, 2] },
      { agent_id: 'b', violations: [] },
      { agent_id: 'c', violations: [1, 2, 3] },
    ])
    const wrapper = mountTab()
    await flushPromises()
    wrapper.vm.reportSortBy('violations') // asc
    expect(wrapper.vm.sortedReports.map(r => r.agent_id)).toEqual(['b', 'a', 'c'])
  })

  it('paginatedPolicies limits to pageSize and totalPages reflects count', async () => {
    api.listPolicies.mockResolvedValue(
      Array.from({ length: 25 }, (_, i) => ({ id: i, name: `P${i}`, priority: 0 }))
    )
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.vm.policiesTotalPages).toBe(2)
    expect(wrapper.vm.paginatedPolicies).toHaveLength(20)
  })

  it('label + format helpers map values correctly', async () => {
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.vm.checkTypeLabel('firewall_enabled')).toBe('Firewall Enabled')
    expect(wrapper.vm.checkTypeLabel('nonexistent')).toBe('nonexistent')
    expect(wrapper.vm.operatorLabel('gte')).toBe('At Least')
    expect(wrapper.vm.formatStatus('non_compliant')).toBe('Non-compliant')
    expect(wrapper.vm.formatCheckType('disk_encryption')).toBe('Disk Encryption')
    expect(wrapper.vm.formatValue(true)).toBe('Yes')
    expect(wrapper.vm.formatValue(false)).toBe('No')
  })

  it('formatUptime renders compound d/h/m/s', async () => {
    const wrapper = mountTab()
    await flushPromises()
    // 1d 1h 1m 1s = 86400 + 3600 + 60 + 1
    expect(wrapper.vm.formatUptime(90061)).toBe('1d 1h 1m 1s')
    expect(wrapper.vm.formatUptime(0)).toBe('0s')
  })

  it('marks only policy violations in a report and leaves collector notes out', async () => {
    const wrapper = mountTab()
    await flushPromises()
    const rows = wrapper.vm.reportRows({
      report_data: { _errors: {}, _degraded: false, reboot_required: 'false', security_updates_pending: '0', firewall_enabled: 'true', disk_encryption: 'false', ssh_root_login_disabled: 'false', os_version: '13' },
      violations: [{ check_type: 'ssh_root_login_disabled' }]
    })
    expect(Object.fromEntries(rows.map(r => [r.key, r.state]))).toEqual({
      reboot_required: 'good', security_updates_pending: 'good', firewall_enabled: 'good',
      disk_encryption: 'plain', ssh_root_login_disabled: 'violated', os_version: 'plain'
    })
    expect(rows.find(r => r.key === 'ssh_root_login_disabled')).toMatchObject({ label: 'SSH Root Login Disabled', value: 'No' })
  })

  it('lists sites that break a policy first, then by name', async () => {
    const wrapper = mountTab()
    await flushPromises()
    wrapper.vm.reports = [
      { agent_id: 'c', hostname: 'c', compliance_status: 'compliant' },
      { agent_id: 'a', hostname: 'a', compliance_status: 'compliant' },
      { agent_id: 'b', hostname: 'b', compliance_status: 'non_compliant' }
    ]
    expect(wrapper.vm.sortedReports.map(r => r.agent_id)).toEqual(['b', 'a', 'c'])
  })

  it('resetPolicyForm + addRule mutate the policy form', async () => {
    const wrapper = mountTab()
    await flushPromises()
    wrapper.vm.resetPolicyForm()
    expect(wrapper.vm.policyForm.rules).toHaveLength(0)
    wrapper.vm.addRule()
    expect(wrapper.vm.policyForm.rules).toHaveLength(1)
    expect(wrapper.vm.policyForm.rules[0].check_type).toBe('firewall_enabled')
  })

  it('confirmDeletePolicy opens confirm; executeDeletePolicy deletes + reloads', async () => {
    const wrapper = mountTab()
    await flushPromises()
    const policy = { id: 7, name: 'Doomed' }
    wrapper.vm.confirmDeletePolicy(policy)
    expect(wrapper.vm.deletePolicyConfirmOpen).toBe(true)
    expect(wrapper.vm.deletePolicyTarget).toEqual(policy)

    api.listPolicies.mockClear()
    await wrapper.vm.executeDeletePolicy()
    await flushPromises()
    expect(api.deletePolicy).toHaveBeenCalledWith(7)
    expect(api.listPolicies).toHaveBeenCalledTimes(1)
    expect(wrapper.vm.deletePolicyConfirmOpen).toBe(false)
  })
})
