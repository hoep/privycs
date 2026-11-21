import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import {
  fetchServerMetricsHistory,
  fetchVPNMetricsHistory,
  mergeHistoricalAndLiveData,
  deduplicateByTime
} from './metricsHistoryApi'

// metricsHistoryApi.js imports from '../config/api' -- mock that exact specifier.
vi.mock('../config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api'

const EMPTY = { data: [], count: 0, interval_seconds: 2 }

describe('metricsHistoryApi', () => {
  let errorSpy
  let warnSpy

  beforeEach(() => {
    vi.clearAllMocks()
    errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
    warnSpy = vi.spyOn(console, 'warn').mockImplementation(() => {})
  })

  afterEach(() => {
    errorSpy.mockRestore()
    warnSpy.mockRestore()
  })

  describe('fetchServerMetricsHistory', () => {
    it('requests the server history endpoint with default limit', async () => {
      const payload = { data: [{ cpu: 1 }], count: 1, interval_seconds: 2 }
      apiRequest.mockResolvedValue(payload)
      const res = await fetchServerMetricsHistory()
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/dashboard/server/history?limit=30')
      expect(res).toEqual(payload)
    })

    it('passes a custom limit', async () => {
      apiRequest.mockResolvedValue({ data: [], count: 0, interval_seconds: 2 })
      await fetchServerMetricsHistory(100)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/dashboard/server/history?limit=100')
    })

    it('returns an empty result shape when response lacks data', async () => {
      apiRequest.mockResolvedValue({})
      const res = await fetchServerMetricsHistory()
      expect(res).toEqual(EMPTY)
    })

    it('returns the empty result shape on error instead of throwing', async () => {
      apiRequest.mockRejectedValue(new Error('boom'))
      const res = await fetchServerMetricsHistory()
      expect(res).toEqual(EMPTY)
    })
  })

  describe('fetchVPNMetricsHistory', () => {
    it('requests the VPN history endpoint with default limit', async () => {
      const payload = { data: [{ latency: 5 }], count: 1, interval_seconds: 2 }
      apiRequest.mockResolvedValue(payload)
      const res = await fetchVPNMetricsHistory()
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/dashboard/vpn/history?limit=30')
      expect(res).toEqual(payload)
    })

    it('returns the empty result shape on error', async () => {
      apiRequest.mockRejectedValue(new Error('down'))
      const res = await fetchVPNMetricsHistory(50)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/dashboard/vpn/history?limit=50')
      expect(res).toEqual(EMPTY)
    })
  })

  describe('mergeHistoricalAndLiveData', () => {
    it('maps historical values then appends live data', () => {
      const historical = [
        { value: 10, timestamp: '2026-01-01T00:00:00Z' },
        { value: 20, timestamp: '2026-01-01T00:00:02Z' }
      ]
      const live = [30, 40]
      expect(mergeHistoricalAndLiveData(historical, live, 'value')).toEqual([10, 20, 30, 40])
    })

    it('defaults missing historical values to 0', () => {
      const historical = [{ timestamp: '2026-01-01T00:00:00Z' }]
      expect(mergeHistoricalAndLiveData(historical, [5], 'value')).toEqual([0, 5])
    })

    it('uses only live data when no historical data', () => {
      expect(mergeHistoricalAndLiveData([], [1, 2, 3], 'value')).toEqual([1, 2, 3])
    })
  })

  describe('deduplicateByTime', () => {
    it('returns empty array for empty input', () => {
      expect(deduplicateByTime([])).toEqual([])
      expect(deduplicateByTime(null)).toEqual([])
    })

    it('keeps first point and drops points closer than the interval', () => {
      const data = [
        { timestamp: '2026-01-01T00:00:00Z' },
        { timestamp: '2026-01-01T00:00:01Z' }, // 1s < 2s -> dropped
        { timestamp: '2026-01-01T00:00:03Z' }  // 3s >= 2s from first kept -> kept
      ]
      const res = deduplicateByTime(data, 2)
      expect(res).toHaveLength(2)
      expect(res[0].timestamp).toBe('2026-01-01T00:00:00Z')
      expect(res[1].timestamp).toBe('2026-01-01T00:00:03Z')
    })

    it('keeps all points spaced at or above the interval', () => {
      const data = [
        { timestamp: '2026-01-01T00:00:00Z' },
        { timestamp: '2026-01-01T00:00:02Z' },
        { timestamp: '2026-01-01T00:00:04Z' }
      ]
      expect(deduplicateByTime(data, 2)).toHaveLength(3)
    })
  })
})
