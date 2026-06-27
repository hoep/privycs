import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  listExitPools,
  getExitPool,
  createExitPool,
  updateExitPool,
  deleteExitPool,
  listPoolMembers,
  addPoolMember,
  updatePoolMember,
  removePoolMember,
  bulkAddPoolMembers,
  enableAllPoolMembers,
  disableAllPoolMembers,
  getInterfacePoolAssignments,
  assignPoolToInterface,
  getPoolStats,
  triggerPoolHealthCheck,
  getAvailableExitsForPool,
  autoPopulatePool
} from './exitPoolApi'

// exitPoolApi.js imports apiRequest from '@/config/api.js' (with .js).
vi.mock('@/config/api.js', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api.js'

describe('exitPoolApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('listExitPools', () => {
    it('requests the bare endpoint when no options given', async () => {
      apiRequest.mockResolvedValue({ pools: [], total: 0 })

      const result = await listExitPools()

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools')
      expect(result).toEqual({ pools: [], total: 0 })
    })

    it('appends pool_type, enabled_only and region_code filters', async () => {
      apiRequest.mockResolvedValue({ pools: [] })

      await listExitPools({ poolType: 'regional', enabledOnly: true, regionCode: 'EU' })

      const url = apiRequest.mock.calls[0][0]
      expect(url.startsWith('/api/v1/exit-pools?')).toBe(true)
      expect(url).toContain('pool_type=regional')
      expect(url).toContain('enabled_only=true')
      expect(url).toContain('region_code=EU')
    })

    it('propagates errors', async () => {
      apiRequest.mockRejectedValue(new Error('down'))
      await expect(listExitPools()).rejects.toThrow('down')
    })
  })

  describe('getExitPool', () => {
    it('requests a single pool by id', async () => {
      apiRequest.mockResolvedValue({ id: 'p1' })
      await getExitPool('p1')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools/p1')
    })
  })

  describe('createExitPool', () => {
    it('POSTs pool data', async () => {
      const pool = { pool_name: 'EU', pool_type: 'regional' }
      apiRequest.mockResolvedValue({ success: true, id: 'p1' })

      await createExitPool(pool)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools', {
        method: 'POST',
        data: pool
      })
    })
  })

  describe('updateExitPool', () => {
    it('PUTs updates to the pool id', async () => {
      apiRequest.mockResolvedValue({ success: true })
      await updateExitPool('p1', { description: 'x' })
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools/p1', {
        method: 'PUT',
        data: { description: 'x' }
      })
    })
  })

  describe('deleteExitPool', () => {
    it('DELETEs the pool id', async () => {
      apiRequest.mockResolvedValue({ success: true })
      await deleteExitPool('p1')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools/p1', { method: 'DELETE' })
    })
  })

  describe('listPoolMembers', () => {
    it('requests members without query when no options', async () => {
      apiRequest.mockResolvedValue({ members: [], total: 0 })
      await listPoolMembers('p1')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools/p1/members')
    })

    it('appends member filters', async () => {
      apiRequest.mockResolvedValue({ members: [] })
      await listPoolMembers('p1', {
        enabledOnly: true,
        healthyOnly: true,
        countryCode: 'DE',
        vpnType: 'wireguard'
      })
      const url = apiRequest.mock.calls[0][0]
      expect(url).toContain('/api/v1/exit-pools/p1/members?')
      expect(url).toContain('enabled_only=true')
      expect(url).toContain('healthy_only=true')
      expect(url).toContain('country_code=DE')
      expect(url).toContain('vpn_type=wireguard')
    })
  })

  describe('addPoolMember', () => {
    it('POSTs member data to the members endpoint', async () => {
      const member = { exit_id: 5, exit_vpn_type: 'openvpn' }
      apiRequest.mockResolvedValue({ success: true })
      await addPoolMember('p1', member)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools/p1/members', {
        method: 'POST',
        data: member
      })
    })
  })

  describe('updatePoolMember', () => {
    it('PUTs updates to a specific member', async () => {
      apiRequest.mockResolvedValue({ success: true })
      await updatePoolMember('p1', 'm1', { weight: 50 })
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools/p1/members/m1', {
        method: 'PUT',
        data: { weight: 50 }
      })
    })
  })

  describe('removePoolMember', () => {
    it('DELETEs a specific member', async () => {
      apiRequest.mockResolvedValue({ success: true })
      await removePoolMember('p1', 'm1')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools/p1/members/m1', {
        method: 'DELETE'
      })
    })
  })

  describe('bulkAddPoolMembers', () => {
    it('POSTs members wrapped in an object', async () => {
      const members = [{ exit_id: 1 }, { exit_id: 2 }]
      apiRequest.mockResolvedValue({ success: true, added: 2 })
      await bulkAddPoolMembers('p1', members)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools/p1/members/bulk', {
        method: 'POST',
        data: { members }
      })
    })
  })

  describe('enable/disable all members', () => {
    it('enableAllPoolMembers POSTs to enable-all', async () => {
      apiRequest.mockResolvedValue({ success: true })
      await enableAllPoolMembers('p1')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools/p1/members/enable-all', {
        method: 'POST'
      })
    })

    it('disableAllPoolMembers POSTs to disable-all', async () => {
      apiRequest.mockResolvedValue({ success: true })
      await disableAllPoolMembers('p1')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools/p1/members/disable-all', {
        method: 'POST'
      })
    })
  })

  describe('getInterfacePoolAssignments', () => {
    it('queries assignments with interface id and vpn type', async () => {
      apiRequest.mockResolvedValue({ assignments: [], total: 0 })
      await getInterfacePoolAssignments(12, 'wireguard')
      const url = apiRequest.mock.calls[0][0]
      expect(url).toContain('/api/v1/exit-pools/assignments?')
      expect(url).toContain('interface_id=12')
      expect(url).toContain('interface_vpn_type=wireguard')
    })
  })

  describe('assignPoolToInterface', () => {
    it('POSTs the assignment payload', async () => {
      const assignment = { interface_id: 1, pool_id: 'p1' }
      apiRequest.mockResolvedValue({ success: true })
      await assignPoolToInterface(assignment)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools/assignments', {
        method: 'POST',
        data: assignment
      })
    })
  })

  describe('getPoolStats', () => {
    it('requests stats for a pool', async () => {
      apiRequest.mockResolvedValue({ members: 3 })
      await getPoolStats('p1')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools/p1/stats')
    })
  })

  describe('triggerPoolHealthCheck', () => {
    it('POSTs to health-check', async () => {
      apiRequest.mockResolvedValue({ success: true, checked: 4 })
      await triggerPoolHealthCheck('p1')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools/p1/health-check', {
        method: 'POST'
      })
    })
  })

  describe('getAvailableExitsForPool', () => {
    it('requests available exits without query when no options', async () => {
      apiRequest.mockResolvedValue({ exits: [] })
      await getAvailableExitsForPool('p1')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools/p1/available-exits')
    })

    it('appends vpn/country/provider filters', async () => {
      apiRequest.mockResolvedValue({ exits: [] })
      await getAvailableExitsForPool('p1', {
        vpnType: 'openvpn',
        countryCode: 'US',
        providerInterfaceId: 9
      })
      const url = apiRequest.mock.calls[0][0]
      expect(url).toContain('vpn_type=openvpn')
      expect(url).toContain('country_code=US')
      expect(url).toContain('provider_interface_id=9')
    })
  })

  describe('autoPopulatePool', () => {
    it('POSTs to auto-populate', async () => {
      apiRequest.mockResolvedValue({ success: true, added: 5 })
      await autoPopulatePool('p1')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/exit-pools/p1/auto-populate', {
        method: 'POST'
      })
    })
  })
})
