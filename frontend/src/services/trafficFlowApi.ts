// Traffic Flow API Service - Network Flow Monitoring
import { apiRequest } from '@/config/api'

const BASE = '/api/v1/traffic-flows'

// --- Types ---

export interface TrafficFlow {
  time: string
  agent_id: string
  protocol: string
  src_ip?: string
  dst_ip: string
  // Resolved from the assigned tunnel IP against the peer/client/connection tables;
  // empty when the address is not a known client (exit/overlay/external). Show the
  // name when present, fall back to the raw IP otherwise.
  src_device_name?: string
  dst_device_name?: string
  dst_port: number
  interface_name: string
  process_name: string
  rx_bytes: number
  tx_bytes: number
  connection_count: number
}

export interface TopDestination {
  dst_ip: string
  dst_port: number
  connection_count: number
  rx_bytes: number
  tx_bytes: number
}

export interface TopSource {
  src_ip: string
  flows: number
  rx_bytes: number
  tx_bytes: number
}

export interface FlowSummary {
  total_flows: number
  unique_destinations: number
  total_rx_bytes: number
  total_tx_bytes: number
  protocols: Record<string, number>
  table: string
}

// --- API ---

export async function listFlows(params?: {
  agent_id?: string
  protocol?: string
  dst_port?: string
  time_range?: string
  page?: number
  page_size?: number
  sort?: string
  order?: 'asc' | 'desc'
}): Promise<{ flows: TrafficFlow[]; page: number; table: string; total_count: number }> {
  const queryParams: Record<string, string> = {}
  if (params?.agent_id) queryParams.agent_id = params.agent_id
  if (params?.protocol) queryParams.protocol = params.protocol
  if (params?.dst_port) queryParams.dst_port = params.dst_port
  if (params?.time_range) queryParams.time_range = params.time_range
  if (params?.page) queryParams.page = String(params.page)
  if (params?.page_size) queryParams.page_size = String(params.page_size)
  if (params?.sort) queryParams.sort = params.sort
  if (params?.order) queryParams.order = params.order

  const response = await apiRequest(BASE, { params: queryParams })
  return {
    flows: response.flows || [],
    page: response.page || 1,
    table: response.table || '',
    total_count: response.total_count ?? (response.flows || []).length
  }
}

export async function getTopDestinations(timeRange?: string, agentId?: string, protocol?: string): Promise<TopDestination[]> {
  const params: Record<string, string> = {}
  if (timeRange) params.time_range = timeRange
  if (agentId) params.agent_id = agentId
  if (protocol) params.protocol = protocol
  const response = await apiRequest(`${BASE}/top-destinations`, { params })
  return response.destinations || []
}

export async function getTopSources(timeRange?: string, agentId?: string): Promise<TopSource[]> {
  const params: Record<string, string> = {}
  if (timeRange) params.time_range = timeRange
  if (agentId) params.agent_id = agentId
  const response = await apiRequest(`${BASE}/top-sources`, { params })
  return response.sources || []
}

export async function getFlowsByAgent(agentId: string, timeRange?: string): Promise<TrafficFlow[]> {
  const params: Record<string, string> = {}
  if (timeRange) params.time_range = timeRange
  const response = await apiRequest(`${BASE}/by-agent/${agentId}`, { params })
  return response.flows || []
}

export async function getFlowSummary(timeRange?: string, agentId?: string, protocol?: string): Promise<FlowSummary> {
  const params: Record<string, string> = {}
  if (timeRange) params.time_range = timeRange
  if (agentId) params.agent_id = agentId
  if (protocol) params.protocol = protocol
  const response = await apiRequest(`${BASE}/summary`, { params })
  return response.summary
}
