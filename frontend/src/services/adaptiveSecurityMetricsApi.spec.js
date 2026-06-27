import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  getAdaptiveSecurityMetricsHistory,
  getSecurityMetricsHistory,
  calculateQueryStrategy,
  formatTableMetadata
} from './adaptiveSecurityMetricsApi'

// adaptiveSecurityMetricsApi.js imports apiRequest from '@/config/api'.
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'

describe('adaptiveSecurityMetricsApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    apiRequest.mockResolvedValue({ metrics: [] })
  })

  describe('getAdaptiveSecurityMetricsHistory', () => {
    it('requests the history endpoint with adaptive=true and ISO from/to params', async () => {
      const start = new Date('2026-01-01T00:00:00.000Z')
      const end = new Date('2026-01-02T00:00:00.000Z')

      await getAdaptiveSecurityMetricsHistory('agent-1', start, end)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/security-metrics/history/agent-1', {
        params: {
          from: '2026-01-01T00:00:00.000Z',
          to: '2026-01-02T00:00:00.000Z',
          adaptive: 'true'
        }
      })
    })

    it('includes the source filter when provided', async () => {
      const start = new Date('2026-01-01T00:00:00.000Z')
      const end = new Date('2026-01-02T00:00:00.000Z')

      await getAdaptiveSecurityMetricsHistory('all', start, end, 'crowdsec')

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/security-metrics/history/all', {
        params: {
          from: '2026-01-01T00:00:00.000Z',
          to: '2026-01-02T00:00:00.000Z',
          adaptive: 'true',
          source: 'crowdsec'
        }
      })
    })

    it('propagates apiRequest rejections', async () => {
      apiRequest.mockRejectedValue(new Error('metrics down'))
      await expect(
        getAdaptiveSecurityMetricsHistory('agent-1', new Date(), new Date())
      ).rejects.toThrow('metrics down')
    })
  })

  describe('getSecurityMetricsHistory', () => {
    it('requests the history endpoint without the adaptive flag', async () => {
      const start = new Date('2026-02-01T00:00:00.000Z')
      const end = new Date('2026-02-02T00:00:00.000Z')

      await getSecurityMetricsHistory('agent-2', start, end)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/security-metrics/history/agent-2', {
        params: {
          from: '2026-02-01T00:00:00.000Z',
          to: '2026-02-02T00:00:00.000Z'
        }
      })
    })

    it('includes the source filter when provided', async () => {
      const start = new Date('2026-02-01T00:00:00.000Z')
      const end = new Date('2026-02-02T00:00:00.000Z')

      await getSecurityMetricsHistory('agent-2', start, end, 'suricata')

      expect(apiRequest.mock.calls[0][1].params).toEqual({
        from: '2026-02-01T00:00:00.000Z',
        to: '2026-02-02T00:00:00.000Z',
        source: 'suricata'
      })
    })
  })

  describe('calculateQueryStrategy', () => {
    const availability = {
      common: {
        raw: '6h0m0s',
        '1min': '24h0m0s',
        '5min': '168h0m0s',
        hourly: '720h0m0s'
      }
    }

    it('selects the raw table for recent, short ranges', () => {
      const now = new Date()
      const start = new Date(now.getTime() - 2 * 60 * 60 * 1000) // 2h ago
      const end = now

      const result = calculateQueryStrategy(start, end, availability)

      expect(result.availableTable).toBe('raw')
      expect(result.optimalTable).toBe('raw')
      expect(result.unavailable).toBe(false)
      expect(result.warning).toBeNull()
    })

    it('prefers the hourly table for long (over a week) ranges within hourly retention', () => {
      const now = new Date()
      const start = new Date(now.getTime() - 10 * 24 * 60 * 60 * 1000) // 10 days ago
      const end = now

      const result = calculateQueryStrategy(start, end, availability)

      expect(result.optimalTable).toBe('hourly')
      expect(result.granularity).toBe('Hourly aggregation')
    })

    it('flags data older than all retention periods as unavailable', () => {
      const now = new Date()
      const start = new Date(now.getTime() - 400 * 24 * 60 * 60 * 1000) // ~400 days ago
      const end = now

      const result = calculateQueryStrategy(start, end, availability)

      expect(result.unavailable).toBe(true)
      expect(result.availableTable).toBeNull()
      expect(result.warning).toMatch(/Data unavailable/)
    })
  })

  describe('formatTableMetadata', () => {
    it('returns null for missing metadata', () => {
      expect(formatTableMetadata(null)).toBeNull()
    })

    it('maps a raw table type to its labels, badge colour and available icon', () => {
      const result = formatTableMetadata({
        table_name: 'security_metrics',
        table_type: 'raw',
        available: true,
        reason: 'within retention'
      })

      expect(result.tableName).toBe('security_metrics')
      expect(result.tableType).toBe('raw')
      expect(result.granularity).toBe('Raw (unaggregated)')
      expect(result.typeLabel).toBe('Raw Data')
      expect(result.badgeColor).toBe('blue')
      expect(result.icon).toBe('CheckCircleIcon')
    })

    it('uses the warning icon when the table is unavailable and falls back for unknown types', () => {
      const result = formatTableMetadata({
        table_name: 'x',
        table_type: 'weekly',
        granularity: 'Weekly',
        available: false
      })

      expect(result.icon).toBe('ExclamationTriangleIcon')
      expect(result.badgeColor).toBe('gray')
      expect(result.granularity).toBe('Weekly')
      expect(result.typeLabel).toBe('weekly')
    })
  })
})
