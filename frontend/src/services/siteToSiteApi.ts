// Site-to-Site Quick Link API Service
import { apiRequest } from '@/config/api'

const BASE = '/api/v1/site-to-site'

export interface SiteConfig {
  agent_id: string
  subnet: string
  lan_networks: string[]
}

export interface SiteToSiteLink {
  id: string
  link_name: string
  site_a_agent_id: string
  site_a_hostname: string
  site_a_subnet: string
  site_b_agent_id: string
  site_b_hostname: string
  site_b_subnet: string
  status: string
  error_message: string
  created_at: string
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
