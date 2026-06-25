import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  getNetworkMetrics,
  getNetworkTraffic,
  getNetworkInterfaces,
  getVpnMetrics,
  getVpnTraffic,
  getVpnPeers,
  clearAnalyticsCache,
  formatBytes,
  formatBandwidth,
  formatDuration,
  getExpectedTable
} from './analyticsApi'

// analyticsApi.js imports apiRequest from '../config/api'.
vi.mock('../config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api'

describe('analyticsApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    // Each test starts with a clean cache so cached results from one test do
    // not satisfy another test's request and suppress the apiRequest call.
    clearAnalyticsCache()
  })

  describe('network endpoints', () => {
    it('getNetworkMetrics requests the network/metrics URL with agent_id, from and to', async () => {
      apiRequest.mockResolvedValue({ total: 1 })

      const result = await getNetworkMetrics('agent-1', '1h')

      expect(apiRequest).toHaveBeenCalledTimes(1)
      const url = apiRequest.mock.calls[0][0]
      expect(url).toContain('/api/v1/analytics/network/metrics?agent_id=agent-1')
      expect(url).toContain('from=')
      expect(url).toContain('to=')
      expect(result).toEqual({ total: 1 })
    })

    it('getNetworkTraffic requests the network/traffic URL', async () => {
      apiRequest.mockResolvedValue([])
      await getNetworkTraffic('agent-1', '6h')
      expect(apiRequest.mock.calls[0][0]).toContain('/api/v1/analytics/network/traffic?agent_id=agent-1')
    })

    it('getNetworkInterfaces requests the network/interfaces URL', async () => {
      apiRequest.mockResolvedValue([])
      await getNetworkInterfaces('agent-1', '1d')
      expect(apiRequest.mock.calls[0][0]).toContain('/api/v1/analytics/network/interfaces?agent_id=agent-1')
    })
  })

  describe('vpn endpoints', () => {
    it('getVpnMetrics requests the vpn/metrics URL', async () => {
      apiRequest.mockResolvedValue({})
      await getVpnMetrics('agent-2', '1w')
      expect(apiRequest.mock.calls[0][0]).toContain('/api/v1/analytics/vpn/metrics?agent_id=agent-2')
    })

    it('getVpnTraffic requests the vpn/traffic URL', async () => {
      apiRequest.mockResolvedValue([])
      await getVpnTraffic('agent-2', '1m')
      expect(apiRequest.mock.calls[0][0]).toContain('/api/v1/analytics/vpn/traffic?agent_id=agent-2')
    })

    it('getVpnPeers requests the vpn/peers URL', async () => {
      apiRequest.mockResolvedValue([])
      await getVpnPeers('agent-2', '1y')
      expect(apiRequest.mock.calls[0][0]).toContain('/api/v1/analytics/vpn/peers?agent_id=agent-2')
    })
  })

  describe('caching behaviour', () => {
    it('serves the second identical request from cache without a second apiRequest', async () => {
      apiRequest.mockResolvedValue({ cached: true })

      const first = await getNetworkMetrics('agent-9', '1h')
      const second = await getNetworkMetrics('agent-9', '1h')

      expect(apiRequest).toHaveBeenCalledTimes(1)
      expect(second).toEqual(first)
    })

    it('bypasses the cache when useCache is false', async () => {
      apiRequest.mockResolvedValue({ fresh: true })

      await getNetworkMetrics('agent-9', '1h', false)
      await getNetworkMetrics('agent-9', '1h', false)

      expect(apiRequest).toHaveBeenCalledTimes(2)
    })

    it('clearAnalyticsCache forces the next call to hit apiRequest again', async () => {
      apiRequest.mockResolvedValue({})

      await getNetworkMetrics('agent-9', '1h')
      clearAnalyticsCache()
      await getNetworkMetrics('agent-9', '1h')

      expect(apiRequest).toHaveBeenCalledTimes(2)
    })
  })

  describe('error propagation', () => {
    it('propagates apiRequest rejections', async () => {
      apiRequest.mockRejectedValue(new Error('analytics down'))
      await expect(getNetworkMetrics('agent-1', '1h')).rejects.toThrow('analytics down')
    })
  })

  describe('formatBytes', () => {
    it('returns 0 B for zero', () => {
      expect(formatBytes(0)).toBe('0 B')
    })

    it('formats KB / MB / GB with default 2 decimals', () => {
      expect(formatBytes(1024)).toBe('1.00 KB')
      expect(formatBytes(1024 * 1024)).toBe('1.00 MB')
      expect(formatBytes(1536)).toBe('1.50 KB')
    })

    it('honours a custom decimals argument', () => {
      expect(formatBytes(1536, 0)).toBe('2 KB')
    })
  })

  describe('formatBandwidth', () => {
    it('formats sub-gigabit values as Mbps', () => {
      expect(formatBandwidth(100)).toBe('100.00 Mbps')
    })

    it('formats values >= 1000 as Gbps', () => {
      expect(formatBandwidth(1500)).toBe('1.50 Gbps')
    })
  })

  describe('formatDuration', () => {
    it('formats milliseconds, seconds, minutes and hours', () => {
      expect(formatDuration(500)).toBe('500.0ms')
      expect(formatDuration(1500)).toBe('1.5s')
      expect(formatDuration(90000)).toBe('1.5m')
      expect(formatDuration(5400000)).toBe('1.5h')
    })
  })

  describe('getExpectedTable', () => {
    it('maps time ranges to aggregation tables for the default metric type', () => {
      expect(getExpectedTable('1h')).toBe('network_metrics_1min')
      expect(getExpectedTable('6h')).toBe('network_metrics_5min')
      expect(getExpectedTable('1w')).toBe('network_metrics_hourly')
      expect(getExpectedTable('1y')).toBe('network_metrics_daily')
    })

    it('honours a custom metric type and falls back to _1min for unknown ranges', () => {
      expect(getExpectedTable('1d', 'wireguard_metrics')).toBe('wireguard_metrics_5min')
      expect(getExpectedTable('unknown', 'wireguard_metrics')).toBe('wireguard_metrics_1min')
    })
  })
})
