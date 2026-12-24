// @vitest-environment jsdom
/**
 * MaintenanceView -- the Create Backup button in the page header.
 * It had no click handler, so it did nothing; it must start a backup in
 * the Backups tab like the button above the backup table.
 */
import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { defineComponent, h, ref } from 'vue'

vi.mock('vue-router', () => ({
  useRoute: () => ({ path: '/maintenance/backup', params: {}, query: {} }),
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
}))
vi.mock('@/services/maintenanceApi', () => {
  const ok = () => vi.fn().mockResolvedValue({})
  return {
    getWorkerStatus: ok(), getAggregationCompleteness: ok(), triggerGapBackfill: ok(),
    getDBHealth: ok(), getAutovacuumConfig: ok(), updateAutovacuumConfig: ok(),
    runVacuum: ok(), runRepack: ok(), runReindex: ok(), runAnalyze: ok(),
    getPgRepackStatus: ok(), installPgRepack: ok(), getMaintenanceOperations: ok(),
  }
})
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: vi.fn(), addToast: vi.fn() }) }))

const createBackup = vi.fn()
const BackupTabStub = defineComponent({
  name: 'BackupTab',
  setup(_, { expose }) {
    expose({ createBackup, creatingBackup: ref(false) })
    return () => h('div')
  },
})

import { runVacuum, getMaintenanceOperations } from '@/services/maintenanceApi'
import MaintenanceView from './MaintenanceView.vue'

describe('MaintenanceView header Create Backup', () => {
  it('starts a backup in the Backups tab', async () => {
    const w = mount(MaintenanceView, {
      global: { stubs: { BackupTab: BackupTabStub, AppTooltip: true } },
    })
    await flushPromises()
    const btn = w.find('[data-testid="header-create-backup"]')
    expect(btn.exists()).toBe(true)
    await btn.trigger('click')
    expect(createBackup).toHaveBeenCalledTimes(1)
  })
})

describe('MaintenanceView operation buttons', () => {
  const start = async (answer, operations = {}) => {
    runVacuum.mockImplementationOnce(answer)
    getMaintenanceOperations.mockResolvedValue({ operations })
    const w = mount(MaintenanceView, {
      global: { stubs: { BackupTab: BackupTabStub, AppTooltip: true } },
    })
    await flushPromises()
    await w.vm.runQuickVacuum('peers')
    return w
  }

  it('are free again after an error', async () => {
    const w = await start(() => Promise.reject(new Error('already running')))
    expect(w.vm.operationLoading['vacuum-peers']).toBeUndefined()
    w.unmount()
  })

  it('stay busy while the operation runs and are freed by its end', async () => {
    const w = await start(() => Promise.resolve({ async: true }))
    expect(w.vm.operationLoading['vacuum-peers']).toBe(true)
    getMaintenanceOperations.mockResolvedValue({ operations: { vacuum: { id: '1', status: 'completed', message: '' } } })
    await w.vm.loadMaintenanceOperations()
    expect(w.vm.operationLoading['vacuum-peers']).toBeUndefined()
    w.unmount()
  })
})
