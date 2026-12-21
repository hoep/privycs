// Site-to-Site Quick Link API Service
import { apiRequest } from '@/config/api'

const BASE = '/api/v1/site-to-site'

// A link side. The default ('agent') is a Privycs-managed agent. 'standard' is a
// generic WireGuard router (UniFi, OPNsense/pfSense, …); 'fritzbox' is a FRITZ!Box,
// which is very picky about its .conf. For external sides we either GENERATE the
// device's config to download (public_key empty) or INGEST a config the device
// already has (public_key supplied).
export type EndpointType = 'agent' | 'standard' | 'fritzbox'

export interface SiteConfig {
  agent_id: string
  tunnel_address: string   // CIDR — the gateway's IP within the shared tunnel network, e.g. "10.0.0.254/24"
  lan_networks: string[]

  // External (non-agent) endpoints
  endpoint_type?: EndpointType
  public_key?: string      // ingest: the device's existing WireGuard public key
  endpoint?: string        // the device's reachable host:port (when it listens / we dial it)
  device_address?: string  // device [Interface] Address (the box LAN IP for fritzbox)

  // Agent-as-client: a private key adopted from an uploaded device config, so the
  // agent uses it (+ tunnel_address from the file) instead of generating a key.
  private_key?: string
  // The PresharedKey of that uploaded config (the device already uses it).
  preshared_key?: string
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

// listLinksMeta returns the links plus the gateway host's own hostname, so the
// topology can anchor the hub on the Privycs server itself.
export async function listLinksMeta(): Promise<{ links: SiteToSiteLink[]; gatewayHostname: string }> {
  const response = await apiRequest(`${BASE}/links`)
  return { links: response.links || [], gatewayHostname: response.gateway_hostname || '' }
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

// force deletes even when a site is offline (its tunnel stays there).
export async function deleteLink(id: string, force = false): Promise<void> {
  await apiRequest(`${BASE}/links/${id}${force ? '?force=true' : ''}`, { method: 'DELETE' })
}

export async function getAvailableAgents(): Promise<AvailableAgent[]> {
  const response = await apiRequest(`${BASE}/available-agents`)
  return response.agents || []
}

export async function suggestSubnet(): Promise<string> {
  const response = await apiRequest(`${BASE}/suggest-subnet`)
  return response.subnet || ''
}

// fetchExternalConfig returns the generated WireGuard .conf of an external link
// side as text (the wizard reads its Endpoint before offering the download).
export async function fetchExternalConfig(linkId: string, side: 'a' | 'b'): Promise<string> {
  const blob = await apiRequest(`${BASE}/links/${linkId}/config/${side}`, { responseType: 'blob' })
  return await blob.text()
}

// downloadExternalConfig fetches the generated WireGuard .conf for an external link
// side ('a' | 'b') and triggers a browser download. Only generated (not ingested)
// external sides have a downloadable config.
export async function downloadExternalConfig(linkId: string, side: 'a' | 'b', filename: string): Promise<void> {
  const text = await fetchExternalConfig(linkId, side)
  const url = URL.createObjectURL(new Blob([text], { type: 'text/plain' }))
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}
