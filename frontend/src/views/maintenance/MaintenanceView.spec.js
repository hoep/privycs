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
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: vi.fn() }) }))

const createBackup = vi.fn()
const BackupTabStub = defineComponent({
  name: 'BackupTab',
  setup(_, { expose }) {
    expose({ createBackup, creatingBackup: ref(false) })
    return () => h('div')
  },
})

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
