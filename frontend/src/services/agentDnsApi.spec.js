import { describe, it, expect, vi, beforeEach } from 'vitest'
import { deployDnsStack } from './agentDnsApi'

// agentDnsApi.js imports apiRequest from '../config/api'. The mock specifier
// must match the source import; it resolves to the same src/config/api module
// the alias '@/config/api' resolves to.
vi.mock('../config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api'

describe('agentDnsApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('deployDnsStack', () => {
    it('should POST to the deploy-stack endpoint defaulting install_coredns to false', async () => {
      const mockResponse = { dnsmasq: 'installed', coredns: 'absent', dns_routing_capable: true }
      apiRequest.mockResolvedValue(mockResponse)

      const result = await deployDnsStack('agent-123')

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/agent-123/dns/deploy-stack', {
        method: 'POST',
        data: { install_coredns: false }
      })
      expect(result).toEqual(mockResponse)
    })

    it('should pass install_coredns true when requested', async () => {
      apiRequest.mockResolvedValue({ coredns_installed: true })

      await deployDnsStack('agent-xyz', { installCoredns: true })

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/agent-xyz/dns/deploy-stack', {
        method: 'POST',
        data: { install_coredns: true }
      })
    })

    it('should throw when agentId is missing', async () => {
      await expect(deployDnsStack()).rejects.toThrow('agentId is required')
      expect(apiRequest).not.toHaveBeenCalled()
    })

    it('should propagate apiRequest errors', async () => {
      apiRequest.mockRejectedValue(new Error('Network error'))
      await expect(deployDnsStack('agent-123')).rejects.toThrow('Network error')
    })
  })
})
