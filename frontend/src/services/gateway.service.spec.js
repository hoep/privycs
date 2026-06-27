import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

// gateway.service.js imports apiRequest + buildWSUrl from '@/config/api'.
// buildWSUrl is stubbed to a deterministic value so URL assertions are stable.
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn(),
  buildWSUrl: vi.fn((endpoint) => `ws://test.local${endpoint}`)
}))

import { apiRequest, buildWSUrl } from '@/config/api'
import gatewayService from './gateway.service'

describe('gateway.service', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('simple GET passthroughs', () => {
    it.each([
      ['getStatus', '/status'],
      ['getAgents', '/agents'],
      ['getDashboardStats', '/dashboard/stats'],
      ['getServers', '/servers'],
      ['getInterfaces', '/interfaces'],
      ['healthCheck', '/health']
    ])('%s should call apiRequest with %s', async (method, endpoint) => {
      apiRequest.mockResolvedValue({ ok: true })

      const result = await gatewayService[method]()

      // makeRequest forwards a default options object ({}) to apiRequest.
      expect(apiRequest).toHaveBeenCalledWith(endpoint, {})
      expect(result).toEqual({ ok: true })
    })
  })

  describe('getMetrics', () => {
    it('should request /metrics with no params by default', async () => {
      apiRequest.mockResolvedValue([])
      await gatewayService.getMetrics()
      expect(apiRequest).toHaveBeenCalledWith('/metrics?limit=100', {})
    })

    it('should include agent_id and limit when supplied', async () => {
      apiRequest.mockResolvedValue([])
      await gatewayService.getMetrics('agent-7', 25)
      const url = apiRequest.mock.calls[0][0]
      expect(url).toContain('/metrics?')
      expect(url).toContain('agent_id=agent-7')
      expect(url).toContain('limit=25')
    })
  })

  describe('sendCommand', () => {
    it('should POST a JSON body with agent_id and command', async () => {
      apiRequest.mockResolvedValue({ accepted: true })

      await gatewayService.sendCommand('agent-7', 'restart')

      expect(apiRequest).toHaveBeenCalledWith('/command', {
        method: 'POST',
        body: JSON.stringify({ agent_id: 'agent-7', command: 'restart' })
      })
    })
  })

  describe('makeRequest error handling', () => {
    it('should log and rethrow apiRequest errors', async () => {
      const spy = vi.spyOn(console, 'error').mockImplementation(() => {})
      apiRequest.mockRejectedValue(new Error('gateway down'))

      await expect(gatewayService.getStatus()).rejects.toThrow('gateway down')
      expect(spy).toHaveBeenCalled()
      spy.mockRestore()
    })
  })

  describe('getMetricsWebSocketURL', () => {
    it('should build the ws metrics URL via buildWSUrl', () => {
      const url = gatewayService.getMetricsWebSocketURL()
      expect(buildWSUrl).toHaveBeenCalledWith('/ws/metrics')
      expect(url).toBe('ws://test.local/ws/metrics')
    })
  })

  describe('createWebSocket', () => {
    let originalWebSocket

    beforeEach(() => {
      originalWebSocket = global.WebSocket
      global.WebSocket = vi.fn(function MockWebSocket () {
        this.onopen = null
        this.onerror = null
        this.send = vi.fn()
      })
      window.localStorage.setItem('auth-token', 'jwt-test-token')
    })

    afterEach(() => {
      global.WebSocket = originalWebSocket
      window.localStorage.removeItem('auth-token')
    })

    it('should open a WebSocket at the default /metrics endpoint', () => {
      const ws = gatewayService.createWebSocket()
      expect(buildWSUrl).toHaveBeenCalledWith('/metrics')
      expect(global.WebSocket).toHaveBeenCalledWith('ws://test.local/metrics')
      expect(ws).toBeInstanceOf(global.WebSocket)
    })

    it('should send an auth message on open when a token exists', () => {
      const ws = gatewayService.createWebSocket('/ws/custom')
      ws.onopen()
      expect(ws.send).toHaveBeenCalledWith(
        JSON.stringify({ type: 'auth', token: 'jwt-test-token' })
      )
    })

    it('should not send an auth message when no token exists', () => {
      window.localStorage.removeItem('auth-token')
      const ws = gatewayService.createWebSocket()
      ws.onopen()
      expect(ws.send).not.toHaveBeenCalled()
    })
  })
})
