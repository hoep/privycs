import { describe, it, expect } from 'vitest'
import { bucketSeconds, rateMBps } from './trafficRate'

describe('trafficRate', () => {
  it('knows the period of each rollup', () => {
    expect(['1min', 'peer_traffic_metrics_1min', 'network_metrics_5min', 'hourly', 'daily', undefined].map(bucketSeconds))
      .toEqual([60, 60, 300, 3600, 86400, 60])
  })
  it('constant traffic is a constant rate, not zero', () => {
    const points = [60, 60, 60].map((mb) => rateMBps(mb * 1024 * 1024, 60))
    expect(points).toEqual([1, 1, 1])
  })
})
