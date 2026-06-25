import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  previewMigration,
  executeMigration,
  getMigrationJobs,
  getMigrationJobStatus,
  rollbackMigration,
  cancelMigration
} from './migrationApi'
import type { MigrationRequest } from './migrationApi'

// migrationApi.ts imports from '@/config/api' -- mock that exact specifier.
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'

const mockedApiRequest = vi.mocked(apiRequest)

const baseReq: MigrationRequest = {
  source_agent_id: 'src',
  target_agent_id: 'dst',
  protocol: 'wireguard',
  interface_id: 7,
  mode: 'clone'
}

describe('migrationApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('previewMigration POSTs the request to the preview endpoint', async () => {
    mockedApiRequest.mockResolvedValue({ success: true, preview: {} })
    const res = await previewMigration(baseReq)
    expect(mockedApiRequest).toHaveBeenCalledWith('/api/v1/admin/migrate/preview', {
      method: 'POST',
      data: baseReq
    })
    expect(res).toEqual({ success: true, preview: {} })
  })

  it('executeMigration POSTs the request to the execute endpoint', async () => {
    mockedApiRequest.mockResolvedValue({ success: true, job: { id: 'j1' } })
    const res = await executeMigration(baseReq)
    expect(mockedApiRequest).toHaveBeenCalledWith('/api/v1/admin/migrate/execute', {
      method: 'POST',
      data: baseReq
    })
    expect(res.job.id).toBe('j1')
  })

  it('getMigrationJobs GETs the jobs list', async () => {
    mockedApiRequest.mockResolvedValue({ success: true, jobs: [] })
    await getMigrationJobs()
    expect(mockedApiRequest).toHaveBeenCalledWith('/api/v1/admin/migrate/jobs')
  })

  it('getMigrationJobStatus GETs a single job by id', async () => {
    mockedApiRequest.mockResolvedValue({ success: true, job: { id: 'j1' } })
    await getMigrationJobStatus('j1')
    expect(mockedApiRequest).toHaveBeenCalledWith('/api/v1/admin/migrate/jobs/j1')
  })

  it('rollbackMigration POSTs to the rollback endpoint', async () => {
    mockedApiRequest.mockResolvedValue({ success: true, message: 'ok' })
    await rollbackMigration('j1')
    expect(mockedApiRequest).toHaveBeenCalledWith('/api/v1/admin/migrate/jobs/j1/rollback', {
      method: 'POST'
    })
  })

  it('cancelMigration DELETEs the job', async () => {
    mockedApiRequest.mockResolvedValue({ success: true, message: 'cancelled' })
    await cancelMigration('j1')
    expect(mockedApiRequest).toHaveBeenCalledWith('/api/v1/admin/migrate/jobs/j1', {
      method: 'DELETE'
    })
  })

  it('propagates apiRequest errors', async () => {
    mockedApiRequest.mockRejectedValue(new Error('boom'))
    await expect(getMigrationJobs()).rejects.toThrow('boom')
  })
})
