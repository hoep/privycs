// @vitest-environment node
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'
import * as api from './networkAccessApi'

const mockApiRequest = vi.mocked(apiRequest)

// The module wraps apiRequest in an axios-like shim that resolves to { data: <apiRequest result> }.
// Unwrapping logic reads response.data.data — so apiRequest should resolve to { data: ... }.

describe('networkAccessApi', () => {
  beforeEach(() => {
    mockApiRequest.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  describe('user network access', () => {
    it('listUserNetworkAccess GETs the per-user route and unwraps data.data', async () => {
      mockApiRequest.mockResolvedValue({ data: [{ id: 'x' }] })
      const res = await api.listUserNetworkAccess('u1')
      expect(mockApiRequest).toHaveBeenCalledWith('/api/v1/users/u1/network-access', { method: 'GET' })
      expect(res).toEqual([{ id: 'x' }])
    })

    it('listUserNetworkAccess defaults to [] when data is absent', async () => {
      mockApiRequest.mockResolvedValue({})
      expect(await api.listUserNetworkAccess('u1')).toEqual([])
    })

    it('getUserCombinedNetworkAccess hits the combined route', async () => {
      mockApiRequest.mockResolvedValue({ data: [{ id: 'c' }] })
      const res = await api.getUserCombinedNetworkAccess('u2')
      expect(mockApiRequest).toHaveBeenCalledWith('/api/v1/users/u2/network-access/combined', { method: 'GET' })
      expect(res).toEqual([{ id: 'c' }])
    })

    it('grantNetworkAccess POSTs the body via the data field', async () => {
      const body = { network_id: 'n1', access_type: 'full' as const }
      mockApiRequest.mockResolvedValue({ data: { id: 'granted' } })
      const res = await api.grantNetworkAccess('u3', body)
      expect(mockApiRequest).toHaveBeenCalledWith('/api/v1/users/u3/network-access', { method: 'POST', data: body })
      expect(res).toEqual({ id: 'granted' })
    })

    it('revokeNetworkAccess DELETEs the per-network route', async () => {
      mockApiRequest.mockResolvedValue({ data: null })
      await api.revokeNetworkAccess('u4', 'n9')
      expect(mockApiRequest).toHaveBeenCalledWith('/api/v1/users/u4/network-access/n9', { method: 'DELETE' })
    })

    it('checkUserNetworkAccess returns null when data is missing', async () => {
      mockApiRequest.mockResolvedValueOnce({ data: { id: 'has' } })
      expect(await api.checkUserNetworkAccess('u5', 'n1')).toEqual({ id: 'has' })

      mockApiRequest.mockResolvedValueOnce({})
      expect(await api.checkUserNetworkAccess('u5', 'n1')).toBeNull()
    })
  })

  describe('bulk + expiring', () => {
    it('bulkGrantAccess POSTs to the bulk-grant route', async () => {
      const body = { user_ids: ['a', 'b'], network_id: 'n1', access_type: 'ssh_only' as const }
      mockApiRequest.mockResolvedValue({ data: {} })
      await api.bulkGrantAccess(body)
      expect(mockApiRequest).toHaveBeenCalledWith('/api/v1/network-access/bulk-grant', { method: 'POST', data: body })
    })

    it('listExpiringAccess forwards the days param and defaults it to 7', async () => {
      mockApiRequest.mockResolvedValue({ data: [] })
      await api.listExpiringAccess()
      expect(mockApiRequest).toHaveBeenCalledWith('/api/v1/network-access/expiring', {
        method: 'GET',
        params: { days: 7 }
      })

      mockApiRequest.mockResolvedValue({ data: [] })
      await api.listExpiringAccess(30)
      expect(mockApiRequest).toHaveBeenLastCalledWith('/api/v1/network-access/expiring', {
        method: 'GET',
        params: { days: 30 }
      })
    })
  })

  describe('VPN peers', () => {
    it('createVPNPeer POSTs to /vpn/peers and unwraps data.data', async () => {
      const body = { peer_name: 'p', interface_id: 1, vpn_ip: '10.0.0.2' }
      mockApiRequest.mockResolvedValue({ data: { id: 'peer1' } })
      const res = await api.createVPNPeer(body)
      expect(mockApiRequest).toHaveBeenCalledWith('/api/v1/vpn/peers', { method: 'POST', data: body })
      expect(res).toEqual({ id: 'peer1' })
    })

    it('updateVPNPeer PUTs to the peer id route', async () => {
      mockApiRequest.mockResolvedValue({ data: { id: 'peer1', is_active: false } })
      const res = await api.updateVPNPeer('peer1', { is_active: false })
      expect(mockApiRequest).toHaveBeenCalledWith('/api/v1/vpn/peers/peer1', { method: 'PUT', data: { is_active: false } })
      expect(res).toEqual({ id: 'peer1', is_active: false })
    })

    it('listInterfaceVPNPeers hits the interface peers route and defaults to []', async () => {
      mockApiRequest.mockResolvedValue({})
      const res = await api.listInterfaceVPNPeers(42)
      expect(mockApiRequest).toHaveBeenCalledWith('/api/v1/vpn/interfaces/42/peers', { method: 'GET' })
      expect(res).toEqual([])
    })
  })

  describe('user groups + members', () => {
    it('createUserGroup POSTs to /user-groups', async () => {
      mockApiRequest.mockResolvedValue({ data: { id: 'g1' } })
      const res = await api.createUserGroup({ group_name: 'admins' })
      expect(mockApiRequest).toHaveBeenCalledWith('/api/v1/user-groups', { method: 'POST', data: { group_name: 'admins' } })
      expect(res).toEqual({ id: 'g1' })
    })

    it('addGroupMember wraps the userId in a user_id payload', async () => {
      mockApiRequest.mockResolvedValue({ data: {} })
      await api.addGroupMember('g1', 'u9')
      expect(mockApiRequest).toHaveBeenCalledWith('/api/v1/user-groups/g1/members', { method: 'POST', data: { user_id: 'u9' } })
    })

    it('removeGroupMember DELETEs the nested member route', async () => {
      mockApiRequest.mockResolvedValue({ data: {} })
      await api.removeGroupMember('g1', 'u9')
      expect(mockApiRequest).toHaveBeenCalledWith('/api/v1/user-groups/g1/members/u9', { method: 'DELETE' })
    })

    it('grantGroupNetworkAccess POSTs to the group network-access route', async () => {
      const body = { network_id: 'n1', access_type: 'web_only' as const }
      mockApiRequest.mockResolvedValue({ data: { id: 'gna' } })
      const res = await api.grantGroupNetworkAccess('g1', body)
      expect(mockApiRequest).toHaveBeenCalledWith('/api/v1/user-groups/g1/network-access', { method: 'POST', data: body })
      expect(res).toEqual({ id: 'gna' })
    })
  })
})
