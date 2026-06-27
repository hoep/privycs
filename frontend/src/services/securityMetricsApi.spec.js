import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  getLatestMetrics,
  getMetricsHistory,
  getSourceSpecificMetrics,
  getAllAgentsMetrics,
  getBanStatistics,
  getBanReleaseStatistics
} from './securityMetricsApi'

// securityMetricsApi.js imports apiRequest from '@/config/api' (no extension).
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'

describe('securityMetricsApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getLatestMetrics', () => {
    it('GETs latest metrics with empty params when no source', async () => {
      apiRequest.mockResolvedValue({ score: 90 })

      const result = await getLatestMetrics('agent-1')

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/security-metrics/latest/agent-1', {
        params: {}
      })
      expect(result).toEqual({ score: 90 })
    })

    it('passes the source param when given', async () => {
      apiRequest.mockResolvedValue({})
      await getLatestMetrics('agent-1', 'suricata')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/security-metrics/latest/agent-1', {
        params: { source: 'suricata' }
      })
    })

    it('propagates errors', async () => {
      apiRequest.mockRejectedValue(new Error('boom'))
      await expect(getLatestMetrics('agent-1')).rejects.toThrow('boom')
    })
  })

  describe('getMetricsHistory', () => {
    it('serializes from/to to ISO strings', async () => {
      apiRequest.mockResolvedValue({ data: [] })
      const from = new Date('2026-01-01T00:00:00.000Z')
      const to = new Date('2026-01-02T00:00:00.000Z')

      await getMetricsHistory('agent-1', from, to)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/security-metrics/history/agent-1', {
        params: {
          from: '2026-01-01T00:00:00.000Z',
          to: '2026-01-02T00:00:00.000Z'
        }
      })
    })

    it('includes source when provided', async () => {
      apiRequest.mockResolvedValue({})
      const from = new Date('2026-01-01T00:00:00.000Z')
      const to = new Date('2026-01-02T00:00:00.000Z')

      await getMetricsHistory('agent-1', from, to, 'crowdsec')

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/security-metrics/history/agent-1',
        expect.objectContaining({
          params: expect.objectContaining({ source: 'crowdsec' })
        })
      )
    })
  })

  describe('getSourceSpecificMetrics', () => {
    it('GETs the source-specific endpoint with ISO range', async () => {
      apiRequest.mockResolvedValue({})
      const from = new Date('2026-01-01T00:00:00.000Z')
      const to = new Date('2026-01-02T00:00:00.000Z')

      await getSourceSpecificMetrics('agent-1', 'suricata', from, to)

      expect(apiRequest).toHaveBeenCalledWith(
        '/api/v1/security-metrics/source-specific/agent-1/suricata',
        {
          params: {
            from: '2026-01-01T00:00:00.000Z',
            to: '2026-01-02T00:00:00.000Z'
          }
        }
      )
    })
  })

  describe('getAllAgentsMetrics', () => {
    it('returns an empty array placeholder without calling apiRequest', async () => {
      const result = await getAllAgentsMetrics()
      expect(result).toEqual([])
      expect(apiRequest).not.toHaveBeenCalled()
    })
  })

  describe('getBanStatistics', () => {
    it('GETs ban statistics with interval and ISO range', async () => {
      apiRequest.mockResolvedValue({ buckets: [] })
      const from = new Date('2026-01-01T00:00:00.000Z')
      const to = new Date('2026-01-02T00:00:00.000Z')

      await getBanStatistics('agent-1', from, to, 'hour')

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/security-metrics/ban-statistics/agent-1', {
        params: {
          from: '2026-01-01T00:00:00.000Z',
          to: '2026-01-02T00:00:00.000Z',
          interval: 'hour'
        }
      })
    })
  })

  describe('getBanReleaseStatistics', () => {
    it('GETs ban-release statistics with interval and ISO range', async () => {
      apiRequest.mockResolvedValue({ buckets: [] })
      const from = new Date('2026-01-01T00:00:00.000Z')
      const to = new Date('2026-01-02T00:00:00.000Z')

      await getBanReleaseStatistics('agent-1', from, to, 'day')

      expect(apiRequest).toHaveBeenCalledWith(
        '/api/v1/security-metrics/ban-release-statistics/agent-1',
        {
          params: {
            from: '2026-01-01T00:00:00.000Z',
            to: '2026-01-02T00:00:00.000Z',
            interval: 'day'
          }
        }
      )
    })
  })
})
