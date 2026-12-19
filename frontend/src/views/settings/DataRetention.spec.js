// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import DataRetention from './DataRetention.vue'

const api = {
  getStorageStatus: vi.fn(),
  getActiveConfig: vi.fn(),
  getPresets: vi.fn(),
  getSnapshotConfig: vi.fn(),
  updateSnapshotConfig: vi.fn(),
  updateConfig: vi.fn(),
  getAggregationConfig: vi.fn(),
  updateAggregationConfig: vi.fn(),
  getJobHistory: vi.fn(),
  getRetentionPolicies: vi.fn()
}
vi.mock('../../services/dataRetentionApi', () => ({
  getStorageStatus: (...a) => api.getStorageStatus(...a),
  getActiveConfig: (...a) => api.getActiveConfig(...a),
  getPresets: (...a) => api.getPresets(...a),
  getSnapshotConfig: (...a) => api.getSnapshotConfig(...a),
  updateSnapshotConfig: (...a) => api.updateSnapshotConfig(...a),
  updateConfig: (...a) => api.updateConfig(...a),
  getAggregationConfig: (...a) => api.getAggregationConfig(...a),
  updateAggregationConfig: (...a) => api.updateAggregationConfig(...a),
  getJobHistory: (...a) => api.getJobHistory(...a),
  getRetentionPolicies: (...a) => api.getRetentionPolicies(...a),
  formatBytes: (n) => `${n} B`,
  formatDuration: (n) => `${n}s`,
  getPresetInfo: (preset) => {
    const map = {
      minimal: { label: 'Minimal', color: 'blue' },
      balanced: { label: 'Balanced', color: 'green' },
      custom: { label: 'Custom', color: 'gray' }
    }
    return map[preset] || { label: 'Custom', color: 'gray' }
  }
}))

const showToast = vi.fn()
vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ user: { email: 'tester@example.test' } }),
}))

vi.mock('../../composables/useToast', () => ({
  useToast: () => ({ showToast })
}))

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'home', component: { template: '<div/>' } }]
  })
}

function fullTable(over = {}) {
  return {
    table_name: 'metrics',
    savings_percent: 0,
    current_size_mb: 0,
    estimated_size_mb: 0,
    raw_size_mb: 0,
    one_min_size_mb: 0,
    five_min_size_mb: 0,
    hourly_size_mb: 0,
    saved_mb: 0,
    ...over
  }
}

function resetApi() {
  api.getStorageStatus.mockResolvedValue({ tables: [], current_size_bytes: 0, target_size_bytes: 0 })
  api.getActiveConfig.mockResolvedValue({ cleanup_enabled: false, cleanup_interval_hours: 6 })
  api.getPresets.mockResolvedValue([])
  api.getSnapshotConfig.mockResolvedValue({ interval_minutes: 5, enabled: true })
  api.getAggregationConfig.mockResolvedValue({ enabled: true })
  api.getJobHistory.mockResolvedValue([])
  api.getRetentionPolicies.mockResolvedValue([])
  api.updateConfig.mockResolvedValue({ config: {} })
  api.updateSnapshotConfig.mockResolvedValue({ new_interval: 10 })
  api.updateAggregationConfig.mockResolvedValue({ enabled: true })
}

async function mountView() {
  const router = makeRouter()
  router.push('/')
  await router.isReady()
  const wrapper = mount(DataRetention, {
    global: {
      plugins: [router],
      stubs: {
        AppSlider: true,
        AppSwitch: true,
        AppTooltip: true,
        RetentionConfigModal: true,
        AggregationModal: true,
        StorageHistoryChart: true,
        SnapshotIntervalModal: true
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('DataRetention.vue', () => {
  beforeEach(() => {
    Object.values(api).forEach(fn => fn.mockReset())
    showToast.mockReset()
    resetApi()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('refreshes all data sources on mount', async () => {
    const wrapper = await mountView()
    expect(api.getStorageStatus).toHaveBeenCalled()
    expect(api.getActiveConfig).toHaveBeenCalled()
    expect(api.getJobHistory).toHaveBeenCalledWith({ limit: 20 })
    expect(wrapper.vm.loading).toBe(false)
  })

  it('formatIntervalDescription handles minutes, hours and days', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatIntervalDescription(15)).toContain('15 minutes')
    expect(wrapper.vm.formatIntervalDescription(60)).toContain('every hour')
    expect(wrapper.vm.formatIntervalDescription(150)).toContain('2h 30m')
    expect(wrapper.vm.formatIntervalDescription(2880)).toContain('2 days')
  })

  it('formatTableName converts snake_case to Title Case', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatTableName('agent_logs')).toBe('Agent Logs')
    expect(wrapper.vm.formatTableName('')).toBe('')
  })

  it('getPresetLabel and getStatusClass map through helper data', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.getPresetLabel('balanced')).toBe('Balanced')
    expect(wrapper.vm.getStatusClass('succeeded')).toContain('success')
    expect(wrapper.vm.getStatusClass('unknown')).toBe(wrapper.vm.getStatusClass('running'))
  })

  it('allTables sorts by savings percent descending', async () => {
    api.getStorageStatus.mockResolvedValue({
      tables: [
        fullTable({ table_name: 'low', savings_percent: 10 }),
        fullTable({ table_name: 'high', savings_percent: 80 })
      ],
      savings_percent: 45,
      current_size_bytes: 0,
      target_size_bytes: 0
    })
    const wrapper = await mountView()
    expect(wrapper.vm.allTables.map(t => t.table_name)).toEqual(['high', 'low'])
  })

  it('lastCleanupJob and nextCleanupDate derive from job history and config', async () => {
    const start = new Date(Date.now() - 60 * 60 * 1000).toISOString()
    api.getActiveConfig.mockResolvedValue({ cleanup_enabled: true, cleanup_interval_hours: 6 })
    api.getJobHistory.mockResolvedValue([
      { job_type: 'aggregate', start_time: start },
      { job_type: 'cleanup', start_time: start }
    ])
    const wrapper = await mountView()
    expect(wrapper.vm.lastCleanupJob.job_type).toBe('cleanup')
    expect(wrapper.vm.nextCleanupDate).toBeInstanceOf(Date)
    expect(wrapper.vm.nextCleanupCountdown).not.toBe('N/A')
  })

  it('formatDate returns N/A for empty input and a string otherwise', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatDate(null)).toBe('N/A')
    expect(typeof wrapper.vm.formatDate('2026-01-01T10:00:00Z')).toBe('string')
  })

  it('toggleAggregation persists the new state and toasts success', async () => {
    const wrapper = await mountView()
    api.updateAggregationConfig.mockReset().mockResolvedValueOnce({ enabled: false })
    await wrapper.vm.toggleAggregation(false)
    expect(api.updateAggregationConfig).toHaveBeenCalledWith(expect.objectContaining({ enabled: false }))
    expect(showToast).toHaveBeenCalledWith(expect.stringContaining('disabled'), 'success')
    expect(wrapper.vm.togglingAggregation).toBe(false)
  })
})
