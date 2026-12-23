// @vitest-environment node
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

// overlayClientRoutingApi.js imports { apiRequest } from '../config/api'
vi.mock('../config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api'
import * as api from './overlayClientRoutingApi'

describe('overlayClientRoutingApi', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({ ok: true })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  describe('exit selection', () => {
    it('selectExit POSTs the full payload including a null server interface', async () => {
      await api.selectExit(5, 'geo', 7, null, 'ipsec')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/select-exit', {
        method: 'POST',
        data: {
          client_peer_id: 5,
          policy: 'geo',
          provider_interface_id: 7,
          server_interface_id: null,
          client_protocol: 'ipsec'
        }
      })
    })

    it('selectExit forwards an explicit server interface id', async () => {
      await api.selectExit(5, 'manual', 7, 9, 'openvpn')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/select-exit', {
        method: 'POST',
        data: { client_peer_id: 5, policy: 'manual', provider_interface_id: 7, server_interface_id: 9, client_protocol: 'openvpn' }
      })
    })

    it('listAvailableExits adds the provider filter only when supplied', async () => {
      await api.listAvailableExits()
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/exits', { method: 'GET' })

      await api.listAvailableExits(3)
      expect(apiRequest).toHaveBeenLastCalledWith('/api/v1/overlay/routing/exits?provider_interface_id=3', { method: 'GET' })
    })

    it('listAvailableRegions adds the provider filter only when supplied', async () => {
      await api.listAvailableRegions(8)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/regions?provider_interface_id=8', { method: 'GET' })
    })
  })

  describe('manual assignment', () => {
    it('setPeerExit PUTs to the peer exit route', async () => {
      await api.setPeerExit(2, 11, 4, 'wireguard')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/peer/2/exit?client_protocol=wireguard', {
        method: 'PUT',
        data: { exit_peer_id: 11, server_interface_id: 4 }
      })
    })

    it('getPeerExit and getPeerRouting GET their respective routes', async () => {
      await api.getPeerExit(2)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/peer/2/exit', { method: 'GET' })
      await api.getPeerRouting(2, 'openvpn')
      expect(apiRequest).toHaveBeenLastCalledWith('/api/v1/overlay/routing/peer/2/routing?client_protocol=openvpn', { method: 'GET' })
    })

    it('setRoundRobin PUTs region and interval to the round-robin route', async () => {
      await api.setRoundRobin(2, 4, 'europe', 600, 'wireguard')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/peer/2/round-robin?client_protocol=wireguard', {
        method: 'PUT',
        data: { server_interface_id: 4, region: 'europe', interval_seconds: 600 }
      })
    })
  })

  describe('bypass networks', () => {
    it('addBypassNetwork applies default description and priority', async () => {
      await api.addBypassNetwork(3, '10.0.0.0/8')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/interface/3/bypass-networks', {
        method: 'POST',
        data: { network: '10.0.0.0/8', description: '', priority: 100 }
      })
    })

    it('deleteBypassNetwork DELETEs by network id', async () => {
      await api.deleteBypassNetwork(77)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/bypass-networks/77', { method: 'DELETE' })
    })
  })

  describe('peer-level bypass + excluded networks', () => {
    it('listPeerBypassNetworks defaults network_type to bypass', async () => {
      await api.listPeerBypassNetworks(5, 'ipsec')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/peer/5/bypass-networks?client_protocol=ipsec&network_type=bypass', { method: 'GET' })
    })

    it('listPeerExcludedNetworks delegates with the excluded type', async () => {
      await api.listPeerExcludedNetworks(5, 'ipsec')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/peer/5/bypass-networks?client_protocol=ipsec&network_type=excluded', { method: 'GET' })
    })

    it('addPeerExcludedNetwork delegates to addPeerBypassNetwork with excluded type', async () => {
      await api.addPeerExcludedNetwork(5, 'ipsec', '192.168.0.0/16')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/peer/5/bypass-networks?client_protocol=ipsec', {
        method: 'POST',
        data: { network: '192.168.0.0/16', network_type: 'excluded' }
      })
    })

    it('addPeerBypassNetworksBatch sends the whole set in ONE request', async () => {
      await api.addPeerBypassNetworksBatch(5, 'ipsec', ['10.0.0.0/8', '192.168.1.0/24'])
      expect(apiRequest).toHaveBeenCalledTimes(1)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/peer/5/bypass-networks/batch?client_protocol=ipsec', {
        method: 'POST',
        data: { networks: ['10.0.0.0/8', '192.168.1.0/24'], network_type: 'bypass' }
      })
    })

    it('addPeerExcludedNetworksBatch delegates with the excluded type', async () => {
      await api.addPeerExcludedNetworksBatch(5, 'ipsec', ['192.168.0.0/16'])
      expect(apiRequest).toHaveBeenCalledTimes(1)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/peer/5/bypass-networks/batch?client_protocol=ipsec', {
        method: 'POST',
        data: { networks: ['192.168.0.0/16'], network_type: 'excluded' }
      })
    })

    it('replacePeerBypassNetworks PUTs the desired set in ONE request', async () => {
      await api.replacePeerBypassNetworks(5, 'ipsec', ['10.0.0.0/8', '192.168.1.0/24'])
      expect(apiRequest).toHaveBeenCalledTimes(1)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/peer/5/bypass-networks?client_protocol=ipsec', {
        method: 'PUT',
        data: { networks: ['10.0.0.0/8', '192.168.1.0/24'], network_type: 'bypass' }
      })
    })

    it('replacePeerBypassNetworks sends an empty set to clear the networks', async () => {
      await api.replacePeerBypassNetworks(5, 'ipsec', [])
      expect(apiRequest).toHaveBeenCalledTimes(1)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/peer/5/bypass-networks?client_protocol=ipsec', {
        method: 'PUT',
        data: { networks: [], network_type: 'bypass' }
      })
    })

    it('replacePeerExcludedNetworks delegates with the excluded type', async () => {
      await api.replacePeerExcludedNetworks(5, 'ipsec', ['192.168.0.0/16'])
      expect(apiRequest).toHaveBeenCalledTimes(1)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/peer/5/bypass-networks?client_protocol=ipsec', {
        method: 'PUT',
        data: { networks: ['192.168.0.0/16'], network_type: 'excluded' }
      })
    })

    it('deletePeerBypassNetwork sends network and type in the body', async () => {
      await api.deletePeerBypassNetwork(5, 'ipsec', '192.168.1.0/24')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/peer/5/bypass-networks?client_protocol=ipsec', {
        method: 'DELETE',
        data: { network: '192.168.1.0/24', network_type: 'bypass' }
      })
    })

    it('refuses to send a request without a valid protocol', async () => {
      await expect(api.listPeerBypassNetworks(5)).rejects.toThrow('Client protocol missing')
      await expect(api.replacePeerBypassNetworks(5, ['10.0.0.0/8'])).rejects.toThrow('Client protocol missing')
      await expect(api.getPeerRouting(5, 'pptp')).rejects.toThrow('Client protocol missing')
      await expect(api.selectExit(5, 'geo', 1, 2)).rejects.toThrow('Client protocol missing')
      expect(apiRequest).not.toHaveBeenCalled()
    })
  })

  describe('geo info', () => {
    it('updatePeerGeoInfo PUTs the client_ip', async () => {
      await api.updatePeerGeoInfo(5, '203.0.113.5')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/routing/peer/5/geo', {
        method: 'PUT',
        data: { client_ip: '203.0.113.5' }
      })
    })
  })

  describe('display-name helpers (pure)', () => {
    it('getRoutingPolicyName maps known codes and falls back to the raw code', () => {
      expect(api.getRoutingPolicyName('manual')).toBe('Manual')
      expect(api.getRoutingPolicyName('lowest_latency')).toBe('Lowest Latency')
      expect(api.getRoutingPolicyName('round_robin')).toBe('Round Robin')
      expect(api.getRoutingPolicyName('unknown_policy')).toBe('unknown_policy')
    })

    it('getRegionName maps known regions and falls back to the raw code', () => {
      expect(api.getRegionName('europe')).toBe('Europe')
      expect(api.getRegionName('all')).toBe('All Regions')
      expect(api.getRegionName('mars')).toBe('mars')
    })
  })
})
