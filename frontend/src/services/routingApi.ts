// Routing API Service - v0.6.2
// Event-Driven Routing Architecture API Client

import { tr } from '@/i18n'
import { apiRequest } from '@/config/api'

// Base URL for routing API endpoints
const ROUTING_API_BASE = '/api/v1/routing'

// ==================== TYPES ====================

export interface Network {
  id: string
  network_name: string
  network_cidr: string
  network_type: string
  location?: string
  description?: string
  tags?: string[]
  vlan_id?: number | null
  is_active: boolean
  created_at: string
  updated_at: string
  created_by?: string
  metadata?: Record<string, any>
}

export interface RouteTemplate {
  id: string
  template_name: string
  description?: string
  destination_network_id?: string | null
  destination_cidr?: string | null
  network_ids?: string[]
  assignment_count?: number
  gateway?: string
  metric: number
  interface_name?: string
  routing_table_id: number
  failover_enabled: boolean
  failover_gateway?: string
  health_check_enabled: boolean
  health_check_interval: number
  health_check_timeout: number
  tags?: string[]
  is_active: boolean
  created_at: string
  updated_at: string
  created_by?: string
  metadata?: Record<string, any>
}

export interface AgentGroup {
  id: string
  group_name: string
  description?: string
  tags?: string[]
  created_at: string
  updated_at: string
  created_by?: string
  metadata?: Record<string, any>
  member_count?: number
}

export interface RouteAssignment {
  id: string
  route_template_id: string
  target_type: 'agent' | 'agent_group'
  agent_id?: string | null
  agent_group_id?: string | null
  override_gateway?: string
  override_metric?: number | null
  override_interface?: string
  override_routing_table_id?: number
  enabled: boolean
  created_at: string
  updated_at: string
  created_by?: string
  metadata?: Record<string, any>
  // Expanded fields from joins
  template_name?: string
  agent_name?: string
  group_name?: string
}

// What became of one assigned route on one site. 'present': the site already had
// this route. 'kept': it has another one of its own, which stays.
export interface AssignedRouteStatus {
  assignment_id: string
  target_type: 'agent' | 'agent_group'
  agent_id: string
  template_name: string
  destination_cidr: string
  destination_name: string
  gateway: string
  interface_name: string
  metric: number
  routing_table_id: number
  state: 'active' | 'present' | 'kept' | 'failed' | 'pending'
  detail?: string
}

export interface RoutingStatistics {
  networks_count: number
  templates_count: number
  groups_count: number
  assignments_count: number
  total_agents_with_routes: number
}

// ==================== NETWORKS API ====================

// Only active networks unless includeInactive is set.
export async function listNetworks(includeInactive = false): Promise<Network[]> {
  const response = await apiRequest(`${ROUTING_API_BASE}/networks${includeInactive ? '?active=false' : ''}`)
  return response.data || []
}

export async function getNetwork(id: string): Promise<Network> {
  const response = await apiRequest(`${ROUTING_API_BASE}/networks/${id}`)
  return response.data
}

export async function createNetwork(network: Partial<Network>): Promise<Network> {
  const response = await apiRequest(`${ROUTING_API_BASE}/networks`, {
    method: 'POST',
    body: JSON.stringify(network)
  })
  return response.data
}

export async function updateNetwork(id: string, network: Partial<Network>): Promise<Network> {
  const response = await apiRequest(`${ROUTING_API_BASE}/networks/${id}`, {
    method: 'PUT',
    body: JSON.stringify(network)
  })
  return response.data
}

export async function deleteNetwork(id: string): Promise<void> {
  await apiRequest(`${ROUTING_API_BASE}/networks/${id}`, {
    method: 'DELETE'
  })
}

// ==================== ROUTE TEMPLATES API ====================

export async function listRouteTemplates(): Promise<RouteTemplate[]> {
  const response = await apiRequest(`${ROUTING_API_BASE}/templates`)
  return response.data || []
}

export async function getRouteTemplate(id: string): Promise<RouteTemplate> {
  const response = await apiRequest(`${ROUTING_API_BASE}/templates/${id}`)
  return response.data
}

export async function createRouteTemplate(template: Partial<RouteTemplate>): Promise<RouteTemplate> {
  const response = await apiRequest(`${ROUTING_API_BASE}/templates`, {
    method: 'POST',
    body: JSON.stringify(template)
  })
  return response.data
}

export async function updateRouteTemplate(id: string, template: Partial<RouteTemplate>): Promise<RouteTemplate> {
  const response = await apiRequest(`${ROUTING_API_BASE}/templates/${id}`, {
    method: 'PUT',
    body: JSON.stringify(template)
  })
  return response.data
}

export async function deleteRouteTemplate(id: string): Promise<void> {
  await apiRequest(`${ROUTING_API_BASE}/templates/${id}`, {
    method: 'DELETE'
  })
}

// ==================== AGENT GROUPS API ====================

export async function listAgentGroups(): Promise<AgentGroup[]> {
  const response = await apiRequest(`${ROUTING_API_BASE}/groups`)
  return response.data || []
}

export async function getAgentGroup(id: string): Promise<AgentGroup> {
  const response = await apiRequest(`${ROUTING_API_BASE}/groups/${id}`)
  return response.data
}

export async function createAgentGroup(group: Partial<AgentGroup>): Promise<AgentGroup> {
  const response = await apiRequest(`${ROUTING_API_BASE}/groups`, {
    method: 'POST',
    body: JSON.stringify(group)
  })
  return response.data
}

export async function updateAgentGroup(id: string, group: Partial<AgentGroup>): Promise<AgentGroup> {
  const response = await apiRequest(`${ROUTING_API_BASE}/groups/${id}`, {
    method: 'PUT',
    body: JSON.stringify(group)
  })
  return response.data
}

export async function deleteAgentGroup(id: string): Promise<void> {
  await apiRequest(`${ROUTING_API_BASE}/groups/${id}`, {
    method: 'DELETE'
  })
}

// Group Member Management
export async function listGroupMembers(groupId: string): Promise<string[]> {
  const response = await apiRequest(`${ROUTING_API_BASE}/groups/${groupId}/members`)
  // The gateway returns member records ({ id, agent_group_id, agent_id, ... }).
  // They used to be passed on as they were, so the edit dialog compared
  // objects with agent IDs: existing members never showed as selected and
  // saving tried to remove "/members/[object Object]", which aborted the save.
  return (response.data || [])
    .map((m: any) => (typeof m === 'string' ? m : m?.agent_id))
    .filter((id: unknown): id is string => typeof id === 'string' && id !== '')
}

export async function addAgentToGroup(groupId: string, agentId: string): Promise<void> {
  await apiRequest(`${ROUTING_API_BASE}/groups/${groupId}/members`, {
    method: 'POST',
    body: JSON.stringify({ agent_id: agentId })
  })
}

export async function removeAgentFromGroup(groupId: string, agentId: string): Promise<void> {
  await apiRequest(`${ROUTING_API_BASE}/groups/${groupId}/members/${agentId}`, {
    method: 'DELETE'
  })
}

// ==================== ROUTE ASSIGNMENTS API ====================

// Enabled and disabled assignments, and the state of their routes on each site.
export async function listRouteAssignments(): Promise<{ assignments: RouteAssignment[]; routes: AssignedRouteStatus[] }> {
  const response = await apiRequest(`${ROUTING_API_BASE}/assignments?enabled=false`)
  return { assignments: response.data || [], routes: response.routes || [] }
}

export async function setRouteAssignmentEnabled(id: string, enabled: boolean): Promise<void> {
  await apiRequest(`${ROUTING_API_BASE}/assignments/${id}/${enabled ? 'enable' : 'disable'}`, { method: 'POST' })
}

export async function getRouteAssignment(id: string): Promise<RouteAssignment> {
  const response = await apiRequest(`${ROUTING_API_BASE}/assignments/${id}`)
  return response.data
}

export async function createRouteAssignment(assignment: Partial<RouteAssignment>): Promise<RouteAssignment> {
  const response = await apiRequest(`${ROUTING_API_BASE}/assignments`, {
    method: 'POST',
    body: JSON.stringify(assignment)
  })
  return response.data
}

export async function updateRouteAssignment(id: string, assignment: Partial<RouteAssignment>): Promise<RouteAssignment> {
  const response = await apiRequest(`${ROUTING_API_BASE}/assignments/${id}`, {
    method: 'PUT',
    body: JSON.stringify(assignment)
  })
  return response.data
}

export async function deleteRouteAssignment(id: string): Promise<void> {
  await apiRequest(`${ROUTING_API_BASE}/assignments/${id}`, {
    method: 'DELETE'
  })
}

// Assignment filtering
export async function listAssignmentsForAgent(agentId: string): Promise<RouteAssignment[]> {
  const response = await apiRequest(`${ROUTING_API_BASE}/assignments/agent/${agentId}`)
  return response.data || []
}

export async function listAssignmentsForGroup(groupId: string): Promise<RouteAssignment[]> {
  const response = await apiRequest(`${ROUTING_API_BASE}/assignments/group/${groupId}`)
  return response.data || []
}

export async function listAssignmentsForTemplate(templateId: string): Promise<RouteAssignment[]> {
  const response = await apiRequest(`${ROUTING_API_BASE}/assignments/template/${templateId}`)
  return response.data || []
}

// ==================== BULK OPERATIONS API ====================

export async function bulkAssignRouteToAgents(templateId: string, agentIds: string[]): Promise<void> {
  await apiRequest(`${ROUTING_API_BASE}/assignments/bulk/agents`, {
    method: 'POST',
    body: JSON.stringify({
      template_id: templateId,
      agent_ids: agentIds
    })
  })
}

export async function bulkAssignRouteToGroups(templateId: string, groupIds: string[]): Promise<void> {
  await apiRequest(`${ROUTING_API_BASE}/assignments/bulk/groups`, {
    method: 'POST',
    body: JSON.stringify({
      template_id: templateId,
      group_ids: groupIds
    })
  })
}

export async function bulkDeleteAssignments(assignmentIds: string[]): Promise<void> {
  await apiRequest(`${ROUTING_API_BASE}/assignments/bulk/delete`, {
    method: 'POST',
    body: JSON.stringify({
      assignment_ids: assignmentIds
    })
  })
}

// ==================== STATISTICS & MONITORING ====================

export async function getRoutingStatistics(): Promise<RoutingStatistics> {
  const response = await apiRequest(`${ROUTING_API_BASE}/statistics`)
  return response.data
}

// The routes a site has, and the ones assigned to it.
export async function getAgentRoutes(agentId: string): Promise<{ routes: any[]; assigned: AssignedRouteStatus[] }> {
  const response = await apiRequest(`${ROUTING_API_BASE}/agents/${agentId}/routes`)
  return { routes: response.data || [], assigned: response.assigned || [] }
}

// ==================== UTILITY FUNCTIONS ====================

export function formatCIDR(cidr: string): string {
  // Format CIDR notation for display
  return cidr
}

export function getNetworkTypeColor(type: string): string {
  const colors: Record<string, string> = {
    datacenter: 'blue',
    office: 'green',
    remote_office: 'yellow',
    cloud_vpc: 'purple',
    vpn_subnet: 'pink',
    management: 'indigo',
    dmz: 'red',
    customer_network: 'teal',
    partner_network: 'cyan',
    other: 'gray'
  }
  return colors[type] || 'gray'
}

export function getTargetTypeLabel(type: string): string {
  return type === 'agent' ? tr('Single Agent') : tr('Agent Group')
}
