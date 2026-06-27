import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  getExitAssignments,
  createExitAssignment,
  updateExitAssignment,
  deleteExitAssignment,
  getInterfacesForExit,
  getAvailableExits,
  bulkAssignExits,
  getAssignmentStats
} from './exitAssignmentApi'

// exitAssignmentApi.js imports `apiRequest` from '@/config/api.js' (with the
// .js extension). The mock specifier MUST match exactly.
vi.mock('@/config/api.js', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api.js'

describe('exitAssignmentApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getExitAssignments', () => {
    it('builds query with interface id and vpn type', async () => {
      apiRequest.mockResolvedValue({ assignments: [], total: 0 })

      const result = await getExitAssignments(42, 'wireguard')

      const url = apiRequest.mock.calls[0][0]
      expect(url).toContain('/api/v1/overlay/interface-exits?')
      expect(url).toContain('interface_id=42')
      expect(url).toContain('interface_vpn_type=wireguard')
      expect(result).toEqual({ assignments: [], total: 0 })
    })

    it('adds enabled_only and healthy_only filters when requested', async () => {
      apiRequest.mockResolvedValue({ assignments: [], total: 0 })

      await getExitAssignments(7, 'openvpn', { enabledOnly: true, healthyOnly: true })

      const url = apiRequest.mock.calls[0][0]
      expect(url).toContain('enabled_only=true')
      expect(url).toContain('healthy_only=true')
    })

    it('propagates errors from apiRequest', async () => {
      apiRequest.mockRejectedValue(new Error('boom'))
      await expect(getExitAssignments(1, 'wireguard')).rejects.toThrow('boom')
    })
  })

  describe('createExitAssignment', () => {
    it('POSTs the assignment payload', async () => {
      const payload = { interface_id: 1, exit_id: 'abc', exit_vpn_type: 'wireguard' }
      apiRequest.mockResolvedValue({ success: true, id: 9 })

      const result = await createExitAssignment(payload)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/interface-exits', {
        method: 'POST',
        data: payload
      })
      expect(result).toEqual({ success: true, id: 9 })
    })
  })

  describe('updateExitAssignment', () => {
    it('PUTs updates to the assignment id', async () => {
      apiRequest.mockResolvedValue({ success: true })

      await updateExitAssignment(55, { priority: 10 })

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/interface-exits/55', {
        method: 'PUT',
        data: { priority: 10 }
      })
    })
  })

  describe('deleteExitAssignment', () => {
    it('DELETEs the assignment id', async () => {
      apiRequest.mockResolvedValue({ success: true })

      await deleteExitAssignment(77)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/overlay/interface-exits/77', {
        method: 'DELETE'
      })
    })
  })

  describe('getInterfacesForExit', () => {
    it('queries exit-interfaces with exit id and type', async () => {
      apiRequest.mockResolvedValue({ interfaces: [], total: 0 })

      await getInterfacesForExit('uuid-1', 'wireguard')

      const url = apiRequest.mock.calls[0][0]
      expect(url).toContain('/api/v1/overlay/exit-interfaces?')
      expect(url).toContain('exit_id=uuid-1')
      expect(url).toContain('exit_vpn_type=wireguard')
    })
  })

  describe('getAvailableExits', () => {
    it('defaults vpn_type to all and omits agent_id when empty', async () => {
      apiRequest.mockResolvedValue({ exits: [], total: 0 })

      await getAvailableExits()

      const url = apiRequest.mock.calls[0][0]
      expect(url).toContain('/api/v1/overlay/available-exits?')
      expect(url).toContain('vpn_type=all')
      expect(url).not.toContain('agent_id')
    })

    it('passes vpn_type and agent_id when provided', async () => {
      apiRequest.mockResolvedValue({ exits: [], total: 0 })

      await getAvailableExits('openvpn', 'agent-9')

      const url = apiRequest.mock.calls[0][0]
      expect(url).toContain('vpn_type=openvpn')
      expect(url).toContain('agent_id=agent-9')
    })
  })

  describe('bulkAssignExits', () => {
    it('creates one assignment per exit with defaults and counts successes', async () => {
      apiRequest.mockResolvedValue({ success: true })

      const result = await bulkAssignExits(3, 'wireguard', [
        { exitId: 'e1', exitVpnType: 'wireguard' },
        { exitId: 'e2', exitVpnType: 'openvpn', priority: 5, weight: 50 }
      ])

      expect(apiRequest).toHaveBeenCalledTimes(2)
      // First exit uses default priority/weight 100.
      expect(apiRequest).toHaveBeenNthCalledWith(1, '/api/v1/overlay/interface-exits', {
        method: 'POST',
        data: {
          interface_id: 3,
          interface_vpn_type: 'wireguard',
          exit_id: 'e1',
          exit_vpn_type: 'wireguard',
          priority: 100,
          weight: 100,
          enabled: true
        }
      })
      // Second exit keeps explicit priority/weight.
      expect(apiRequest).toHaveBeenNthCalledWith(2, '/api/v1/overlay/interface-exits',
        expect.objectContaining({
          data: expect.objectContaining({ priority: 5, weight: 50, exit_id: 'e2' })
        })
      )
      expect(result).toEqual({ success: true, created: 2, errors: [] })
    })

    it('records errors and marks success false when a create fails', async () => {
      apiRequest
        .mockResolvedValueOnce({ success: true })
        .mockRejectedValueOnce(new Error('dup'))

      const result = await bulkAssignExits(3, 'wireguard', [
        { exitId: 'ok', exitVpnType: 'wireguard' },
        { exitId: 'bad', exitVpnType: 'wireguard' }
      ])

      expect(result.created).toBe(1)
      expect(result.success).toBe(false)
      expect(result.errors).toEqual([
        { exitId: 'bad', exitVpnType: 'wireguard', error: 'dup' }
      ])
    })
  })

  describe('getAssignmentStats', () => {
    it('queries the stats endpoint with interface filters', async () => {
      apiRequest.mockResolvedValue({ total: 3, enabled: 2, healthy: 1 })

      const result = await getAssignmentStats(8, 'openvpn')

      const url = apiRequest.mock.calls[0][0]
      expect(url).toContain('/api/v1/overlay/interface-exits/stats?')
      expect(url).toContain('interface_id=8')
      expect(url).toContain('interface_vpn_type=openvpn')
      expect(result).toEqual({ total: 3, enabled: 2, healthy: 1 })
    })
  })
})
