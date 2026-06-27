import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import {
  getPresets,
  applyPreset,
  getActiveConfig,
  updateConfig,
  getStorageStatus,
  getSnapshotConfig,
  updateSnapshotConfig,
  triggerAggregation,
  getStorageHistory,
  recordStorageSnapshot,
  getJobHistory,
  getAggregationConfig,
  updateAggregationConfig,
  getRetentionPolicies,
  updateRetentionPolicy,
  formatBytes,
  formatDuration,
  getPresetInfo
} from './dataRetentionApi'

// dataRetentionApi.js imports apiRequest from '@/config/api'.
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'

const BASE = '/api/v1/data-retention'

describe('dataRetentionApi', () => {
  let consoleErrorSpy

  beforeEach(() => {
    vi.clearAllMocks()
    apiRequest.mockResolvedValue({ ok: true })
    // The service logs caught errors before re-throwing; silence to keep
    // the error-path tests' output clean.
    consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
  })

  afterEach(() => {
    consoleErrorSpy.mockRestore()
  })

  describe('presets and config', () => {
    it('getPresets GETs the presets endpoint', async () => {
      await getPresets()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/presets`, { method: 'GET' })
    })

    it('applyPreset POSTs the request to presets/apply', async () => {
      const request = { preset: 'balanced', updated_by: 'tester', change_reason: 'x' }
      await applyPreset(request)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/presets/apply`, { method: 'POST', data: request })
    })

    it('getActiveConfig GETs the config endpoint', async () => {
      await getActiveConfig()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/config`, { method: 'GET' })
    })

    it('updateConfig PUTs the config payload', async () => {
      const config = { raw_retention_hours: 24, updated_by: 'tester' }
      await updateConfig(config)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/config`, { method: 'PUT', data: config })
    })
  })

  describe('storage and snapshots', () => {
    it('getStorageStatus GETs the storage/status endpoint', async () => {
      await getStorageStatus()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/storage/status`, { method: 'GET' })
    })

    it('getSnapshotConfig GETs the snapshot-config endpoint', async () => {
      await getSnapshotConfig()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/storage/snapshot-config`, { method: 'GET' })
    })

    it('updateSnapshotConfig PUTs the snapshot config payload', async () => {
      const config = { interval_minutes: 30, updated_by: 'tester' }
      await updateSnapshotConfig(config)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/storage/snapshot-config`, { method: 'PUT', data: config })
    })

    it('getStorageHistory GETs the storage/history endpoint', async () => {
      await getStorageHistory()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/storage/history`, { method: 'GET' })
    })

    it('recordStorageSnapshot POSTs the storage/snapshot endpoint', async () => {
      await recordStorageSnapshot()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/storage/snapshot`, { method: 'POST' })
    })
  })

  describe('aggregation', () => {
    it('triggerAggregation POSTs the aggregate request', async () => {
      const request = { tier: 'all', triggered_by_user: 'tester', dry_run: true }
      await triggerAggregation(request)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/aggregate`, { method: 'POST', data: request })
    })

    it('getAggregationConfig GETs the aggregation-config endpoint', async () => {
      await getAggregationConfig()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/aggregation-config`, { method: 'GET' })
    })

    it('updateAggregationConfig PUTs the aggregation-config payload', async () => {
      const config = { enabled: true }
      await updateAggregationConfig(config)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/aggregation-config`, { method: 'PUT', data: config })
    })
  })

  describe('getJobHistory', () => {
    it('GETs the jobs endpoint with no query string when no filters supplied', async () => {
      await getJobHistory()
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/jobs`, { method: 'GET' })
    })

    it('appends provided filters as query parameters', async () => {
      await getJobHistory({ job_type: 'cleanup', status: 'failed', limit: 25 })
      const url = apiRequest.mock.calls[0][0]
      expect(url.startsWith(`${BASE}/jobs?`)).toBe(true)
      expect(url).toContain('job_type=cleanup')
      expect(url).toContain('status=failed')
      expect(url).toContain('limit=25')
      expect(apiRequest.mock.calls[0][1]).toEqual({ method: 'GET' })
    })
  })

  describe('per-table retention policies', () => {
    it('getRetentionPolicies GETs the retention/policies endpoint', async () => {
      await getRetentionPolicies()
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/retention/policies', { method: 'GET' })
    })

    it('updateRetentionPolicy PUTs the policy payload', async () => {
      const policy = { table_name: 'agent_logs', retention_days: 30, enabled: true }
      await updateRetentionPolicy(policy)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/retention/policies', { method: 'PUT', data: policy })
    })
  })

  describe('error handling', () => {
    it('logs and re-throws when apiRequest rejects', async () => {
      apiRequest.mockRejectedValue(new Error('retention failure'))
      await expect(getPresets()).rejects.toThrow('retention failure')
      expect(consoleErrorSpy).toHaveBeenCalled()
    })
  })

  describe('formatBytes', () => {
    it('returns "0 Bytes" for zero', () => {
      expect(formatBytes(0)).toBe('0 Bytes')
    })

    it('formats KB / MB / GB', () => {
      expect(formatBytes(1024)).toBe('1 KB')
      expect(formatBytes(1536)).toBe('1.5 KB')
      expect(formatBytes(1073741824)).toBe('1 GB')
    })
  })

  describe('formatDuration', () => {
    it('formats milliseconds and seconds', () => {
      expect(formatDuration(500)).toBe('500ms')
      expect(formatDuration(1500)).toBe('1.5s')
    })

    it('formats minutes and seconds for durations over a minute', () => {
      expect(formatDuration(90000)).toBe('1m 30s')
    })
  })

  describe('getPresetInfo', () => {
    it('returns the matching preset display info', () => {
      expect(getPresetInfo('balanced').label).toBe('Balanced')
      expect(getPresetInfo('compliance_365').color).toBe('yellow')
    })

    it('falls back to the custom entry for unknown presets', () => {
      const info = getPresetInfo('does-not-exist')
      expect(info.label).toBe('Custom')
      expect(info.color).toBe('gray')
    })
  })
})
