import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  listNetworks,
  getNetwork,
  createNetwork,
  updateNetwork,
  deleteNetwork,
  listRouteTemplates,
  createRouteTemplate,
  deleteRouteTemplate,
  listAgentGroups,
  createAgentGroup,
  listGroupMembers,
  addAgentToGroup,
  removeAgentFromGroup,
  listRouteAssignments,
  createRouteAssignment,
  deleteRouteAssignment,
  listAssignmentsForAgent,
  bulkAssignRouteToAgents,
  bulkAssignRouteToGroups,
  bulkDeleteAssignments,
  getRoutingStatistics,
  getAgentRoutes,
  formatCIDR,
  getNetworkTypeColor,
  getTargetTypeLabel
} from './routingApi'

// routingApi.ts imports from '@/config/api' -- mock that exact specifier.
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'

const mockedApiRequest = vi.mocked(apiRequest)
const BASE = '/api/v1/routing'

describe('routingApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('networks', () => {
    it('listNetworks unwraps response.data', async () => {
      mockedApiRequest.mockResolvedValue({ data: [{ id: 'n1' }] })
      const res = await listNetworks()
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/networks`)
      expect(res).toEqual([{ id: 'n1' }])
    })

    it('listNetworks returns [] when data is absent', async () => {
      mockedApiRequest.mockResolvedValue({})
      expect(await listNetworks()).toEqual([])
    })

    it('getNetwork returns response.data', async () => {
      mockedApiRequest.mockResolvedValue({ data: { id: 'n1' } })
      const res = await getNetwork('n1')
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/networks/n1`)
      expect(res).toEqual({ id: 'n1' })
    })

    it('createNetwork POSTs JSON-stringified body', async () => {
      mockedApiRequest.mockResolvedValue({ data: { id: 'n2' } })
      await createNetwork({ network_name: 'office' })
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/networks`, {
        method: 'POST',
        body: JSON.stringify({ network_name: 'office' })
      })
    })

    it('updateNetwork PUTs JSON-stringified body', async () => {
      mockedApiRequest.mockResolvedValue({ data: {} })
      await updateNetwork('n1', { is_active: false })
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/networks/n1`, {
        method: 'PUT',
        body: JSON.stringify({ is_active: false })
      })
    })

    it('deleteNetwork DELETEs', async () => {
      mockedApiRequest.mockResolvedValue({})
      await deleteNetwork('n1')
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/networks/n1`, { method: 'DELETE' })
    })
  })

  describe('route templates', () => {
    it('listRouteTemplates unwraps data', async () => {
      mockedApiRequest.mockResolvedValue({ data: [{ id: 't1' }] })
      expect(await listRouteTemplates()).toEqual([{ id: 't1' }])
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/templates`)
    })

    it('createRouteTemplate POSTs body', async () => {
      mockedApiRequest.mockResolvedValue({ data: {} })
      await createRouteTemplate({ template_name: 'tpl' })
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/templates`, {
        method: 'POST',
        body: JSON.stringify({ template_name: 'tpl' })
      })
    })

    it('deleteRouteTemplate DELETEs', async () => {
      mockedApiRequest.mockResolvedValue({})
      await deleteRouteTemplate('t1')
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/templates/t1`, { method: 'DELETE' })
    })
  })

  describe('agent groups', () => {
    it('listAgentGroups unwraps data', async () => {
      mockedApiRequest.mockResolvedValue({ data: [{ id: 'g1' }] })
      expect(await listAgentGroups()).toEqual([{ id: 'g1' }])
    })

    it('createAgentGroup POSTs body', async () => {
      mockedApiRequest.mockResolvedValue({ data: {} })
      await createAgentGroup({ group_name: 'grp' })
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/groups`, {
        method: 'POST',
        body: JSON.stringify({ group_name: 'grp' })
      })
    })

    it('listGroupMembers returns agent IDs from the gateway member records', async () => {
      // The real response shape (GET /routing/groups/{id}/members).
      mockedApiRequest.mockResolvedValue({
        data: [
          { id: 'm1', agent_group_id: 'g1', agent_id: 'agent-a', added_at: '2026-12-19T00:00:00Z' },
          { id: 'm2', agent_group_id: 'g1', agent_id: 'agent-b', added_at: '2026-12-19T00:00:00Z' }
        ]
      })
      await expect(listGroupMembers('g1')).resolves.toEqual(['agent-a', 'agent-b'])
    })

    it('listGroupMembers unwraps members', async () => {
      mockedApiRequest.mockResolvedValue({ data: ['a1', 'a2'] })
      expect(await listGroupMembers('g1')).toEqual(['a1', 'a2'])
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/groups/g1/members`)
    })

    it('addAgentToGroup POSTs agent_id', async () => {
      mockedApiRequest.mockResolvedValue({})
      await addAgentToGroup('g1', 'a1')
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/groups/g1/members`, {
        method: 'POST',
        body: JSON.stringify({ agent_id: 'a1' })
      })
    })

    it('removeAgentFromGroup DELETEs the member', async () => {
      mockedApiRequest.mockResolvedValue({})
      await removeAgentFromGroup('g1', 'a1')
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/groups/g1/members/a1`, { method: 'DELETE' })
    })
  })

  describe('assignments', () => {
    it('listRouteAssignments unwraps data', async () => {
      mockedApiRequest.mockResolvedValue({ data: [{ id: 'as1' }] })
      expect(await listRouteAssignments()).toEqual({ assignments: [{ id: 'as1' }], routes: [] })
    })

    it('createRouteAssignment POSTs body', async () => {
      mockedApiRequest.mockResolvedValue({ data: {} })
      await createRouteAssignment({ route_template_id: 't1', target_type: 'agent' })
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/assignments`, {
        method: 'POST',
        body: JSON.stringify({ route_template_id: 't1', target_type: 'agent' })
      })
    })

    it('deleteRouteAssignment DELETEs', async () => {
      mockedApiRequest.mockResolvedValue({})
      await deleteRouteAssignment('as1')
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/assignments/as1`, { method: 'DELETE' })
    })

    it('listAssignmentsForAgent GETs agent-scoped list', async () => {
      mockedApiRequest.mockResolvedValue({ data: [] })
      await listAssignmentsForAgent('a1')
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/assignments/agent/a1`)
    })
  })

  describe('bulk operations', () => {
    it('bulkAssignRouteToAgents POSTs template_id + agent_ids', async () => {
      mockedApiRequest.mockResolvedValue({})
      await bulkAssignRouteToAgents('t1', ['a1', 'a2'])
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/assignments/bulk/agents`, {
        method: 'POST',
        body: JSON.stringify({ template_id: 't1', agent_ids: ['a1', 'a2'] })
      })
    })

    it('bulkAssignRouteToGroups POSTs template_id + group_ids', async () => {
      mockedApiRequest.mockResolvedValue({})
      await bulkAssignRouteToGroups('t1', ['g1'])
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/assignments/bulk/groups`, {
        method: 'POST',
        body: JSON.stringify({ template_id: 't1', group_ids: ['g1'] })
      })
    })

    it('bulkDeleteAssignments POSTs assignment_ids', async () => {
      mockedApiRequest.mockResolvedValue({})
      await bulkDeleteAssignments(['as1', 'as2'])
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/assignments/bulk/delete`, {
        method: 'POST',
        body: JSON.stringify({ assignment_ids: ['as1', 'as2'] })
      })
    })
  })

  describe('statistics & monitoring', () => {
    it('getRoutingStatistics returns response.data', async () => {
      mockedApiRequest.mockResolvedValue({ data: { networks_count: 2 } })
      const res = await getRoutingStatistics()
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/statistics`)
      expect(res).toEqual({ networks_count: 2 })
    })

    it('getAgentRoutes returns [] when data absent', async () => {
      mockedApiRequest.mockResolvedValue({})
      expect(await getAgentRoutes('a1')).toEqual({ routes: [], assigned: [] })
      expect(mockedApiRequest).toHaveBeenCalledWith(`${BASE}/agents/a1/routes`)
    })
  })

  describe('pure utility functions', () => {
    it('formatCIDR passes the value through', () => {
      expect(formatCIDR('10.0.0.0/24')).toBe('10.0.0.0/24')
    })

    it('getNetworkTypeColor maps types with gray fallback', () => {
      expect(getNetworkTypeColor('datacenter')).toBe('blue')
      expect(getNetworkTypeColor('dmz')).toBe('red')
      expect(getNetworkTypeColor('unknown')).toBe('gray')
    })

    it('getTargetTypeLabel distinguishes agent and group', () => {
      expect(getTargetTypeLabel('agent')).toBe('Single Agent')
      expect(getTargetTypeLabel('agent_group')).toBe('Agent Group')
    })
  })
})
