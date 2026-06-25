import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  getWorkerStatus,
  getAggregationCompleteness,
  triggerBackfill,
  triggerGapBackfill,
  getDBHealth,
  getAutovacuumConfig,
  updateAutovacuumConfig,
  runVacuum,
  runRepack,
  runReindex,
  runAnalyze,
  getPgRepackStatus,
  installPgRepack,
  getMaintenanceOperations
} from './maintenanceApi'

// maintenanceApi.js imports apiRequest from '@/config/api'.
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'

const BASE = '/api/v1/maintenance'

describe('maintenanceApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('GET endpoints', () => {
    it('getWorkerStatus should GET the workers status', async () => {
      apiRequest.mockResolvedValue({ ok: true })
      const r = await getWorkerStatus()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/workers/status`, { method: 'GET' })
      expect(r).toEqual({ ok: true })
    })

    it('getAggregationCompleteness should GET completeness', async () => {
      apiRequest.mockResolvedValue({})
      await getAggregationCompleteness()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/aggregations/completeness`, { method: 'GET' })
    })

    it('getDBHealth should GET db health', async () => {
      apiRequest.mockResolvedValue({})
      await getDBHealth()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/db/health`, { method: 'GET' })
    })

    it('getAutovacuumConfig should GET autovacuum config', async () => {
      apiRequest.mockResolvedValue({})
      await getAutovacuumConfig()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/db/autovacuum`, { method: 'GET' })
    })

    it('getPgRepackStatus should GET pg-repack status', async () => {
      apiRequest.mockResolvedValue({})
      await getPgRepackStatus()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/db/pg-repack/status`, { method: 'GET' })
    })

    it('getMaintenanceOperations should GET db operations', async () => {
      apiRequest.mockResolvedValue({})
      await getMaintenanceOperations()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/db/operations`, { method: 'GET' })
    })

    it('should propagate errors and log them (getWorkerStatus)', async () => {
      const spy = vi.spyOn(console, 'error').mockImplementation(() => {})
      apiRequest.mockRejectedValue(new Error('boom'))
      await expect(getWorkerStatus()).rejects.toThrow('boom')
      expect(spy).toHaveBeenCalled()
      spy.mockRestore()
    })
  })

  describe('triggerBackfill', () => {
    it('should POST table_name + force only when no dates supplied', async () => {
      apiRequest.mockResolvedValue({})
      await triggerBackfill('metrics')
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/aggregations/backfill`, {
        method: 'POST',
        data: { table_name: 'metrics', force: false }
      })
    })

    it('should include ISO start/end dates and force when provided', async () => {
      apiRequest.mockResolvedValue({})
      const start = new Date('2026-01-01T00:00:00Z')
      const end = new Date('2026-01-02T00:00:00Z')
      await triggerBackfill('metrics', start, end, true)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/aggregations/backfill`, {
        method: 'POST',
        data: {
          table_name: 'metrics',
          force: true,
          start_date: start.toISOString(),
          end_date: end.toISOString()
        }
      })
    })
  })

  describe('triggerGapBackfill', () => {
    it('should POST the gap time range', async () => {
      apiRequest.mockResolvedValue({})
      await triggerGapBackfill('metrics', '2026-01-01T00:00:00Z', '2026-01-01T01:00:00Z')
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/aggregations/gaps/backfill`, {
        method: 'POST',
        data: {
          table_name: 'metrics',
          start_time: '2026-01-01T00:00:00Z',
          end_time: '2026-01-01T01:00:00Z'
        }
      })
    })
  })

  describe('updateAutovacuumConfig', () => {
    it('should POST the config object verbatim', async () => {
      apiRequest.mockResolvedValue({})
      const cfg = { autovacuum_naptime: '30s' }
      await updateAutovacuumConfig(cfg)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/db/autovacuum`, {
        method: 'POST',
        data: cfg
      })
    })
  })

  describe('runVacuum', () => {
    it('should default all flags off and table_name empty', async () => {
      apiRequest.mockResolvedValue({})
      await runVacuum()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/db/vacuum`, {
        method: 'POST',
        data: { table_name: '', full: false, analyze: false, verbose: false }
      })
    })

    it('should map option keys to snake_case payload', async () => {
      apiRequest.mockResolvedValue({})
      await runVacuum({ tableName: 'metrics', full: true, analyze: true, verbose: true })
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/db/vacuum`, {
        method: 'POST',
        data: { table_name: 'metrics', full: true, analyze: true, verbose: true }
      })
    })
  })

  describe('runRepack', () => {
    it('should map indexOnly to index_only and default empty table', async () => {
      apiRequest.mockResolvedValue({})
      await runRepack({ indexOnly: true })
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/db/repack`, {
        method: 'POST',
        data: { table_name: '', index_only: true }
      })
    })
  })

  describe('runReindex', () => {
    it('should POST the bare endpoint when no table given', async () => {
      apiRequest.mockResolvedValue({})
      await runReindex()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/db/reindex`, { method: 'POST' })
    })

    it('should append an encoded table query param', async () => {
      apiRequest.mockResolvedValue({})
      await runReindex('my table')
      expect(apiRequest).toHaveBeenCalledWith(
        `${BASE}/db/reindex?table=${encodeURIComponent('my table')}`,
        { method: 'POST' }
      )
    })
  })

  describe('runAnalyze', () => {
    it('should POST the bare endpoint when no table given', async () => {
      apiRequest.mockResolvedValue({})
      await runAnalyze()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/db/analyze`, { method: 'POST' })
    })

    it('should append an encoded table query param', async () => {
      apiRequest.mockResolvedValue({})
      await runAnalyze('metrics')
      expect(apiRequest).toHaveBeenCalledWith(
        `${BASE}/db/analyze?table=metrics`,
        { method: 'POST' }
      )
    })
  })

  describe('installPgRepack', () => {
    it('should POST the pg-repack install endpoint', async () => {
      apiRequest.mockResolvedValue({})
      await installPgRepack()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/db/pg-repack/install`, { method: 'POST' })
    })
  })
})
