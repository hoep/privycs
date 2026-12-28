import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  getActiveShields,
  getShieldStats,
  getExitPoints,
  getShieldDetail,
  changeExitPoint
} from './shieldApi'

// shieldApi.js imports apiRequest from '@/config/api'.
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'

describe('shieldApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getActiveShields', () => {
    it('should GET active-shields with no query string when no filters', async () => {
      const mockResponse = [{ peer_id: 'abc' }]
      apiRequest.mockResolvedValue(mockResponse)

      const result = await getActiveShields()

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/overlay/active-shields', {
        method: 'GET'
      })
      expect(result).toEqual(mockResponse)
    })

    it('should append all provided filters as query params', async () => {
      apiRequest.mockResolvedValue([])

      await getActiveShields({
        interface: 'wg0',
        policy: 'strict',
        min_latency: 10,
        max_latency: 200
      })

      const calledUrl = apiRequest.mock.calls[0][0]
      expect(calledUrl).toContain('/api/v1/vpn/overlay/active-shields?')
      expect(calledUrl).toContain('interface=wg0')
      expect(calledUrl).toContain('policy=strict')
      expect(calledUrl).toContain('min_latency=10')
      expect(calledUrl).toContain('max_latency=200')
    })

    it('should propagate apiRequest errors', async () => {
      apiRequest.mockRejectedValue(new Error('Network error'))
      await expect(getActiveShields()).rejects.toThrow('Network error')
    })
  })

  describe('getShieldStats', () => {
    it('should GET shield-stats', async () => {
      apiRequest.mockResolvedValue({ total: 0 })

      await getShieldStats()

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/overlay/shield-stats', {
        method: 'GET'
      })
    })
  })

  describe('getExitPoints', () => {
    it('should GET exit-points without query when no peerId', async () => {
      apiRequest.mockResolvedValue([])

      await getExitPoints()

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/overlay/exit-points', {
        method: 'GET'
      })
    })

    it('should append peer_id query param when provided', async () => {
      apiRequest.mockResolvedValue([])

      await getExitPoints(11)

      expect(apiRequest).toHaveBeenCalledWith(
        '/api/v1/vpn/overlay/exit-points?peer_id=11&client_protocol=wireguard',
        { method: 'GET' }
      )
    })
  })

  describe('getShieldDetail', () => {
    it('should GET the shield detail with an encoded peerId', async () => {
      apiRequest.mockResolvedValue({ peer_id: 'a/b+c' })

      await getShieldDetail('a/b+c')

      expect(apiRequest).toHaveBeenCalledWith(
        `/api/v1/vpn/overlay/shields/${encodeURIComponent('a/b+c')}`,
        { method: 'GET' }
      )
    })
  })

  describe('changeExitPoint', () => {
    it('should POST the new exit peer id with reason "manual" and encoded peerId', async () => {
      apiRequest.mockResolvedValue({ updated: true })

      await changeExitPoint('peer/1', 'exit-2', 'openvpn')

      expect(apiRequest).toHaveBeenCalledWith(
        `/api/v1/vpn/overlay/shields/${encodeURIComponent('peer/1')}/change-exit?client_protocol=openvpn`,
        {
          method: 'POST',
          body: JSON.stringify({ new_exit_peer_id: 'exit-2', reason: 'manual' })
        }
      )
    })

    it('should propagate apiRequest errors', async () => {
      apiRequest.mockRejectedValue(new Error('409'))
      await expect(changeExitPoint('p', 'e')).rejects.toThrow('409')
    })
  })
})
