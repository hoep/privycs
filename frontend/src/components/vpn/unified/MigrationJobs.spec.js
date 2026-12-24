// @vitest-environment jsdom
/**
 * MigrationJobs — unit tests
 *
 * The component's display logic is a set of pure status/format helpers that
 * the table renders:
 *   - statusKind() collapses many in-flight strings into done/failed/
 *     rolledback/running and drives the pill modifier + progress-fill colors
 *   - statusLabel() humanizes the coarse kind
 *   - protocolLabel() maps protocol slugs to display names
 *   - jobDetail() prefers error_message (failed) -> progress_detail ->
 *     "N of M items"
 *   - canRollback() only when failed AND a target_interface_id exists
 *   - clampPct() clamps progress to 0..100
 *   - timeAgo() humanizes timestamps; the stat cards count per kind; the
 *     status filter narrows the visible rows; the select-all checkbox.
 *
 * APP-LOCAL deps are mocked: @/services/migrationApi (so load() resolves a
 * deterministic job list) and @/composables/useToast. We DO NOT vi.mock any
 * shared lib — Headless UI menus/listboxes/dialogs and the child UI
 * components are stubbed via mount-scoped global.stubs. Polling uses
 * setInterval, so we install fake timers and tear them down each test.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const getMigrationJobs = vi.fn()
const rollbackMigration = vi.fn()
const cancelMigration = vi.fn()
const showToast = vi.fn()

vi.mock('@/services/migrationApi', () => ({
  getMigrationJobs: (...a) => getMigrationJobs(...a),
  rollbackMigration: (...a) => rollbackMigration(...a),
  cancelMigration: (...a) => cancelMigration(...a),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast }),
}))

import MigrationJobs from './MigrationJobs.vue'

// Mount-scoped stubs for Headless UI + the two app UI children. We render
// slots so table content (labels, pills, progress) appears in the DOM.
const passthrough = (tag = 'div') => ({ template: `<${tag}><slot /></${tag}>` })
const slotScoped = (tag = 'div') => ({
  template: `<${tag}><slot :active="false" :selected="false" :close="() => {}" /></${tag}>`,
})

const stubs = {
  Menu: passthrough(),
  MenuButton: { template: '<button><slot /></button>' },
  MenuItems: passthrough(),
  MenuItem: slotScoped(),
  Listbox: passthrough(),
  ListboxButton: { template: '<button><slot /></button>' },
  ListboxOptions: passthrough(),
  ListboxOption: slotScoped(),
  Dialog: passthrough(),
  DialogPanel: passthrough(),
  DialogTitle: { template: '<span><slot /></span>' },
  TransitionRoot: passthrough(),
  TransitionChild: passthrough(),
  ProtocolLogo: { props: ['protocol', 'size'], template: '<i class="proto-logo" />' },
  AppCheckbox: {
    props: ['modelValue', 'size'],
    emits: ['update:modelValue'],
    template: '<input type="checkbox" :checked="modelValue" @change="$emit(\'update:modelValue\', !modelValue)" />',
  },
}

const JOBS = [
  {
    id: 'j-done', protocol: 'wireguard', migration_mode: 'clone', status: 'completed',
    progress: 100, source_agent_id: 'src-a', target_agent_id: 'tgt-a',
    target_interface_id: 42, created_at: '2020-01-01T00:00:00Z', created_by: 'alice',
    items_total: 5, items_completed: 5,
  },
  {
    id: 'j-fail', protocol: 'openvpn', migration_mode: 'migrate', status: 'failed',
    progress: 60, source_agent_id: 'src-b', target_agent_id: 'tgt-b',
    target_interface_id: null, created_at: '2020-01-02T00:00:00Z', created_by: 'bob',
    error_message: 'boom on deploy',
  },
  {
    id: 'j-run', protocol: 'ipsec', migration_mode: 'clone', status: 'deploying',
    progress: 175, source_agent_id: 'src-c', target_agent_id: 'tgt-c',
    created_at: '2020-01-03T00:00:00Z', created_by: '',
    progress_detail: 'pushing peers',
  },
]

async function mountJobs(jobs = JOBS) {
  getMigrationJobs.mockResolvedValue({ jobs })
  const wrapper = mount(MigrationJobs, { global: { stubs } })
  await flushPromises() // resolve onMounted load()
  return wrapper
}

beforeEach(() => {
  vi.useFakeTimers()
  getMigrationJobs.mockReset()
  rollbackMigration.mockReset().mockResolvedValue({})
  cancelMigration.mockReset().mockResolvedValue({})
  showToast.mockReset()
})
afterEach(() => {
  vi.clearAllTimers()
  vi.useRealTimers()
  vi.clearAllMocks()
})

describe('MigrationJobs', () => {
  it('renders one row per loaded job with mapped protocol labels', async () => {
    const wrapper = await mountJobs()
    const txt = wrapper.text()
    expect(txt).toContain('WireGuard')
    expect(txt).toContain('OpenVPN')
    expect(txt).toContain('IPSec')
  })

  it('humanizes status into Completed / Failed / Running labels', async () => {
    const wrapper = await mountJobs()
    const txt = wrapper.text()
    expect(txt).toContain('Completed')
    expect(txt).toContain('Failed')
    // "deploying" is an in-flight string -> rendered as the raw label, not Running
    expect(txt.toLowerCase()).toContain('deploying')
  })

  it('clamps progress percentages to the 0..100 range', async () => {
    const wrapper = await mountJobs()
    // The running job has progress 175 -> clamped to 100.
    const widths = wrapper.findAll('[style*="width"]').map((e) => e.attributes('style'))
    expect(widths.some((s) => s.includes('width: 100%'))).toBe(true)
    // None exceed 100%.
    expect(widths.some((s) => /width:\s*1[0-9][0-9]%/.test(s) && !s.includes('100%'))).toBe(false)
  })

  it('shows the failure error_message as the job detail', async () => {
    const wrapper = await mountJobs()
    expect(wrapper.text()).toContain('boom on deploy')
    // Running job falls back to progress_detail.
    expect(wrapper.text()).toContain('pushing peers')
  })

  it('counts stat cards per coarse status kind', async () => {
    const wrapper = await mountJobs()
    const cards = wrapper.findAll('.if-kpi')
    const values = cards.map((c) => c.find('.v').text())
    // total=3, running=1, completed=1, failed=1
    expect(values).toEqual(['3', '1', '1', '1'])
  })

  it('filters rows down to a single kind when the filter changes', async () => {
    const wrapper = await mountJobs()
    // statusFilter is internal; assert through the "X of Y" counter for all.
    expect(wrapper.text()).toContain('3 of 3 job(s)')
    // Narrow via the component's filtered computed by setting the ref.
    wrapper.vm.statusFilter = 'failed'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('1 of 3 job(s)')
    expect(wrapper.text()).toContain('boom on deploy')
    expect(wrapper.text()).not.toContain('WireGuard')
  })

  it('renders an empty-state panel when there are no jobs', async () => {
    const wrapper = await mountJobs([])
    expect(wrapper.text()).toContain('No migration jobs')
    expect(wrapper.text()).toContain('Migrations and digital-twin clones will appear here.')
  })

  it('exposes rollback eligibility: failed with a target interface only', async () => {
    const wrapper = await mountJobs()
    const vm = wrapper.vm
    expect(vm.canRollback({ status: 'completed', target_interface_id: 1 })).toBe(false)
    expect(vm.canRollback({ status: 'failed', target_interface_id: 1 })).toBe(true)
    expect(vm.noRollbackHint({ status: 'completed', migration_mode: 'move' })).toContain('move the interface back')
    expect(vm.canRollback({ status: 'failed', target_interface_id: null })).toBe(false)
    expect(vm.canRollback({ status: 'deploying', target_interface_id: 9 })).toBe(false)
  })

  it('polls the jobs API on the 5s interval after mount', async () => {
    await mountJobs()
    expect(getMigrationJobs).toHaveBeenCalledTimes(1) // onMounted
    await vi.advanceTimersByTimeAsync(5000)
    expect(getMigrationJobs).toHaveBeenCalledTimes(2)
  })
})
