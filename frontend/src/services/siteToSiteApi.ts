// Site-to-Site Quick Link API Service
import { apiRequest } from '@/config/api'

const BASE = '/api/v1/site-to-site'

export interface SiteConfig {
  agent_id: string
  tunnel_address: string   // CIDR — the gateway's IP within the shared tunnel network, e.g. "10.100.50.254/24"
  lan_networks: string[]
}

export interface SiteToSiteLink {
  id: string
  link_name: string
  site_a_agent_id: string
  site_a_hostname: string
  site_a_subnet: string          // backend stores the tunnel_address here
  site_a_lan_networks?: string[]
  site_b_agent_id: string
  site_b_hostname: string
  site_b_subnet: string          // backend stores the tunnel_address here
  site_b_lan_networks?: string[]
  server_side?: 'a' | 'b'       // which side listens; absent on legacy rows defaults to "a"
  status: string
  error_message: string
  transit_subnet?: string
  persistent_keepalive?: number
  mtu?: number
  created_at: string
  // Live stats from the WireGuard peer on the link interface (added by the list API)
  latency_ms?: number
  rx_bytes?: number
  tx_bytes?: number
  peer_connected?: boolean
}

export interface AvailableAgent {
  agent_id: string
  hostname: string
  public_ip: string
  connected: boolean
}

export async function createQuickLink(data: {
  site_a: SiteConfig
  site_b: SiteConfig
  server_side: 'a' | 'b'
  link_name: string
  persistent_keepalive?: number
  mtu?: number
}): Promise<{ link_id: string }> {
  const response = await apiRequest(`${BASE}/quick-link`, {
    method: 'POST',
    body: JSON.stringify(data)
  })
  return response
}

export async function listLinks(): Promise<SiteToSiteLink[]> {
  const response = await apiRequest(`${BASE}/links`)
  return response.links || []
}

export async function getLink(id: string): Promise<SiteToSiteLink> {
  const response = await apiRequest(`${BASE}/links/${id}`)
  return response.link
}

export async function updateLink(id: string, data: {
  site_a: { tunnel_address: string; lan_networks: string[] }
  site_b: { tunnel_address: string; lan_networks: string[] }
  server_side: 'a' | 'b'
  link_name: string
  persistent_keepalive?: number
  mtu?: number
}): Promise<void> {
  await apiRequest(`${BASE}/links/${id}`, {
    method: 'PUT',
    body: JSON.stringify(data)
  })
}

export async function deleteLink(id: string): Promise<void> {
  await apiRequest(`${BASE}/links/${id}`, { method: 'DELETE' })
}

export async function getAvailableAgents(): Promise<AvailableAgent[]> {
  const response = await apiRequest(`${BASE}/available-agents`)
  return response.agents || []
}

export async function suggestSubnet(): Promise<string> {
  const response = await apiRequest(`${BASE}/suggest-subnet`)
  return response.subnet || '10.100.50.0/24'
}
