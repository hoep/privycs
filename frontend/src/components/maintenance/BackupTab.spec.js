// @vitest-environment jsdom
/**
 * BackupTab — unit tests
 *
 * Backup management tab (DB / gateway / agent backups + schedule + mount).
 * Logic under test (script-side):
 *   - formatBackupTime: empty -> 'Never', otherwise locale string
 *   - toggleSort: per-table 3-state asc -> desc -> clear, resets page
 *   - sortItems: created_at (date), size (numeric), string columns
 *   - sortedXBackups / paginatedXBackups / xTotalPages: 20/page paging
 *   - mountTypeLabel resolves the mount-protocol label
 *
 * `@/config/api` and `@/composables/useToast` are APP-LOCAL → vi.mock'd, reset
 * per-test. Child UI components + @headlessui Dialog/Menu are pass-through
 * stubs via global.stubs (no SHARED lib vi.mock'd).
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
const showToast = vi.fn()

vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast: (...a) => showToast(...a) }),
}))

import BackupTab from './BackupTab.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({}) : [])
  },
})

function mountTab() {
  return mount(BackupTab, {
    global: {
      stubs: {
        Menu: passthrough('Menu'),
        MenuButton: passthrough('MenuButton'),
        MenuItems: passthrough('MenuItems'),
        MenuItem: passthrough('MenuItem'),
        Dialog: passthrough('Dialog'),
        DialogPanel: passthrough('DialogPanel'),
        DialogTitle: passthrough('DialogTitle'),
        TransitionRoot: passthrough('TransitionRoot'),
        TransitionChild: passthrough('TransitionChild'),
        AppListbox: passthrough('AppListbox'),
        AppSwitch: passthrough('AppSwitch'),
        AppTooltip: passthrough('AppTooltip'),
      },
    },
  })
}

beforeEach(() => {
  // onMounted fires 6 async loaders, all through apiRequest. Resolve benignly.
  apiRequest.mockReset().mockResolvedValue({})
  showToast.mockReset()
})

afterEach(() => {
  vi.clearAllMocks()
})

describe('BackupTab', () => {
  it('mounts and runs the onMounted loaders without unhandled errors', async () => {
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.exists()).toBe(true)
    expect(apiRequest).toHaveBeenCalled()
  })

  it('Storage Used sums the sizes of all listed backups', async () => {
    apiRequest.mockImplementation(async (url) => {
      if (url.startsWith('/api/v1/backup/list')) return { success: true, data: [{ name: 'a.sql.gz', size: 1024 * 1024 }] }
      if (url.startsWith('/api/v1/backup/gateway/list')) return { success: true, data: [{ name: 'g.tar.gz', size: 512 * 1024 }] }
      if (url.startsWith('/api/v1/backup/agent/list')) return { success: true, data: [{ name: 'x.tar.gz', size_bytes: 512 * 1024 }] }
      return {}
    })
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.find('[data-testid="storage-used"]').text()).toBe('2.0 MB')
  })

  it('Storage Used shows a dash without backups', async () => {
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.find('[data-testid="storage-used"]').text()).toBe('—')
  })

  it('formatBackupTime returns Never for empty input', async () => {
    const wrapper = mountTab()
    await flushPromises()
    expect(wrapper.vm.formatBackupTime('')).toBe('Never')
    expect(wrapper.vm.formatBackupTime(null)).toBe('Never')
    expect(typeof wrapper.vm.formatBackupTime('2026-01-01T00:00:00Z')).toBe('string')
  })

  it('sortItems sorts by created_at descending/ascending as date', async () => {
    const wrapper = mountTab()
    await flushPromises()
    const items = [
      { id: 'a', created_at: '2026-01-01T00:00:00Z' },
      { id: 'b', created_at: '2026-03-01T00:00:00Z' },
      { id: 'c', created_at: '2026-02-01T00:00:00Z' },
    ]
    const asc = wrapper.vm.sortItems(items, { col: 'created_at', dir: 'asc' })
    expect(asc.map(i => i.id)).toEqual(['a', 'c', 'b'])
    const desc = wrapper.vm.sortItems(items, { col: 'created_at', dir: 'desc' })
    expect(desc.map(i => i.id)).toEqual(['b', 'c', 'a'])
  })

  it('sortItems sorts by numeric size column', async () => {
    const wrapper = mountTab()
    await flushPromises()
    const items = [{ id: 'x', size: 300 }, { id: 'y', size: 100 }, { id: 'z', size: 200 }]
    const asc = wrapper.vm.sortItems(items, { col: 'size', dir: 'asc' })
    expect(asc.map(i => i.id)).toEqual(['y', 'z', 'x'])
  })

  it('sortItems returns a copy unsorted when no column is set', async () => {
    const wrapper = mountTab()
    await flushPromises()
    const items = [{ id: 'b' }, { id: 'a' }]
    const result = wrapper.vm.sortItems(items, { col: null, dir: null })
    expect(result.map(i => i.id)).toEqual(['b', 'a'])
    expect(result).not.toBe(items)
  })

  it('toggleSort cycles a table sort asc -> desc -> clear and resets page', async () => {
    const wrapper = mountTab()
    await flushPromises()
    wrapper.vm.dbPage = 3
    wrapper.vm.toggleSort('db', 'name')
    expect(wrapper.vm.dbSort.col).toBe('name')
    expect(wrapper.vm.dbSort.dir).toBe('asc')
    expect(wrapper.vm.dbPage).toBe(1)
    wrapper.vm.toggleSort('db', 'name')
    expect(wrapper.vm.dbSort.dir).toBe('desc')
    wrapper.vm.toggleSort('db', 'name')
    expect(wrapper.vm.dbSort.col).toBe(null)
    expect(wrapper.vm.dbSort.dir).toBe(null)
  })

  it('pagination computeds split DB backups into pages of 20', async () => {
    const wrapper = mountTab()
    await flushPromises()
    wrapper.vm.backups = Array.from({ length: 25 }, (_, i) => ({ id: i, created_at: `2026-01-${(i % 28) + 1}` }))
    await flushPromises()
    expect(wrapper.vm.dbTotalPages).toBe(2)
    expect(wrapper.vm.paginatedDbBackups).toHaveLength(20)
    wrapper.vm.dbPage = 2
    await flushPromises()
    expect(wrapper.vm.paginatedDbBackups).toHaveLength(5)
  })

  it('mountTypeLabel resolves a protocol label and falls back', async () => {
    const wrapper = mountTab()
    await flushPromises()
    wrapper.vm.mount.type = 'smb'
    await flushPromises()
    expect(wrapper.vm.mountTypeLabel).toBe('SMB/CIFS')
    wrapper.vm.mount.type = 'unknown-proto'
    await flushPromises()
    expect(wrapper.vm.mountTypeLabel).toBe('Select Protocol')
  })
})
