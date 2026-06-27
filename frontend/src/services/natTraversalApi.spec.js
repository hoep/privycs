import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  getConfig,
  updateConfig,
  getStatus,
  generateCredential,
  getSessions,
  closeSession,
  getAgentTCPTunnel,
  updateAgentTCPTunnel,
  getTCPTunnels,
  createTCPTunnel,
  updateTCPTunnel,
  deleteTCPTunnel
} from './natTraversalApi'

// natTraversalApi.js imports apiRequest from '../config/api'.
vi.mock('../config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api'

describe('natTraversalApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getConfig', () => {
    it('GETs the nat-traversal config', async () => {
      apiRequest.mockResolvedValue({ stun: true })

      const result = await getConfig()

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/nat-traversal/config', { method: 'GET' })
      expect(result).toEqual({ stun: true })
    })

    it('propagates errors', async () => {
      apiRequest.mockRejectedValue(new Error('x'))
      await expect(getConfig()).rejects.toThrow('x')
    })
  })

  describe('updateConfig', () => {
    it('PUTs the config payload', async () => {
      const data = { turn_enabled: true }
      apiRequest.mockResolvedValue({ updated: true })
      await updateConfig(data)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/nat-traversal/config', {
        method: 'PUT',
        data
      })
    })
  })

  describe('getStatus', () => {
    it('GETs the status endpoint', async () => {
      apiRequest.mockResolvedValue({ running: true })
      await getStatus()
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/nat-traversal/status', { method: 'GET' })
    })
  })

  describe('generateCredential', () => {
    it('POSTs the credential request', async () => {
      const data = { agent_id: 'a1', protocol: 'wireguard' }
      apiRequest.mockResolvedValue({ username: 'u', credential: 'c' })
      await generateCredential(data)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/nat-traversal/credentials', {
        method: 'POST',
        data
      })
    })
  })

  describe('getSessions', () => {
    it('GETs all sessions when no agent id', async () => {
      apiRequest.mockResolvedValue({ sessions: [], count: 0 })
      await getSessions()
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/nat-traversal/sessions', { method: 'GET' })
    })

    it('filters sessions by agent id when provided', async () => {
      apiRequest.mockResolvedValue({ sessions: [], count: 0 })
      await getSessions('agent-7')
      expect(apiRequest).toHaveBeenCalledWith(
        '/api/v1/nat-traversal/sessions?agent_id=agent-7',
        { method: 'GET' }
      )
    })
  })

  describe('closeSession', () => {
    it('DELETEs the session by id', async () => {
      apiRequest.mockResolvedValue({ status: 'closed' })
      await closeSession(99)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/nat-traversal/sessions/99', {
        method: 'DELETE'
      })
    })
  })

  describe('getAgentTCPTunnel', () => {
    it('GETs the agent tcp-tunnel config', async () => {
      apiRequest.mockResolvedValue({ tcp_tunnel_enabled: false })
      await getAgentTCPTunnel('agent-1')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/agent-1/tcp-tunnel', { method: 'GET' })
    })
  })

  describe('updateAgentTCPTunnel', () => {
    it('PUTs the agent tcp-tunnel config', async () => {
      const data = { tcp_tunnel_enabled: true, tcp_tunnel_port: 443 }
      apiRequest.mockResolvedValue({ updated: true })
      await updateAgentTCPTunnel('agent-1', data)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/agent-1/tcp-tunnel', {
        method: 'PUT',
        data
      })
    })
  })

  describe('getTCPTunnels', () => {
    it('GETs the agent tcp-tunnels list', async () => {
      apiRequest.mockResolvedValue([])
      await getTCPTunnels('agent-1')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/agent-1/tcp-tunnels', { method: 'GET' })
    })
  })

  describe('createTCPTunnel', () => {
    it('POSTs the tunnel data for an agent', async () => {
      const data = { interface_id: 3 }
      apiRequest.mockResolvedValue({ id: 1 })
      await createTCPTunnel('agent-1', data)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/agent-1/tcp-tunnels', {
        method: 'POST',
        data
      })
    })
  })

  describe('updateTCPTunnel', () => {
    it('PUTs the tunnel update by tunnel id', async () => {
      const data = { enabled: false }
      apiRequest.mockResolvedValue({ ok: true })
      await updateTCPTunnel(5, data)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/tcp-tunnels/5', {
        method: 'PUT',
        data
      })
    })
  })

  describe('deleteTCPTunnel', () => {
    it('DELETEs the tunnel by id', async () => {
      apiRequest.mockResolvedValue(undefined)
      await deleteTCPTunnel(5)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/tcp-tunnels/5', { method: 'DELETE' })
    })
  })
})
