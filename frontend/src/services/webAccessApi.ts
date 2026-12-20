// Web Access API Service - Browser-based Reverse Proxy Management
import { apiRequest } from '@/config/api'

const BASE = '/api/v1/web-access'

// --- Types ---

export interface WebAccessDomain {
  id: number
  base_domain: string
  wildcard_cert_path?: string
  wildcard_key_path?: string
  cert_expiry?: string
  auto_renew: boolean
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface CustomLocation {
  path_prefix: string
  target_protocol: string
  target_host: string
  target_port: number
  target_path: string
}

export interface WebAccessResource {
  id: number
  name: string
  subdomain: string
  domain_id: number
  target_host: string
  target_port: number
  target_protocol: string
  target_path?: string
  description: string
  is_active: boolean
  require_mfa: boolean
  allowed_user_ids: string[]
  allowed_group_ids: string[] // user_groups.id (UUID)
  health_status: string
  health_check_path: string
  health_check_interval_seconds?: number
  custom_headers: Record<string, string>
  preserve_host: boolean
  created_at: string
  updated_at: string
  base_domain?: string

  // Routing
  path_mode?: 'rewrite' | 'redirect' | 'none'
  custom_locations?: CustomLocation[]

  // Host & Headers
  host_mode?: 'incoming' | 'target' | 'custom'
  custom_host?: string
  forwarded_proto?: 'auto' | 'http' | 'https'
  response_headers?: Record<string, string>

  // Response rewriting
  rewrite_redirects?: boolean
  rewrite_cookies?: boolean
  rewrite_body?: boolean

  // TLS (target side)
  insecure_skip_verify?: boolean
  target_ca_cert?: string
  tls_servername?: string

  // WebSocket & streaming
  websocket_enabled?: boolean
  stream_responses?: boolean

  // Timeouts (seconds)
  connect_timeout_seconds?: number
  read_timeout_seconds?: number
  idle_timeout_seconds?: number

  // Security & access
  block_common_exploits?: boolean
  rate_limit_rpm?: number
  basic_auth_user?: string
  // basic_auth_password is write-only — never returned by the API
  hsts_enabled?: boolean
  hsts_max_age?: number
  hsts_subdomains?: boolean

  // Caching
  cache_assets?: boolean
}

export interface WebAccessStats {
  total: number
  active: number
  healthy: number
  unhealthy: number
}

export interface CertStatus {
  status: string
  cert_path: string
  key_path: string
  expiry: string | null
  days_remaining: number
}

// --- Resource API ---

export async function getResources(search?: string, status?: string): Promise<WebAccessResource[]> {
  const params: Record<string, string> = {}
  if (search) params.search = search
  if (status) params.status = status
  const response = await apiRequest(`${BASE}/resources`, { params })
  return response.resources || []
}

export async function getResource(id: number): Promise<WebAccessResource> {
  const response = await apiRequest(`${BASE}/resources/${id}`)
  return response.resource
}

export async function createResource(resource: Partial<WebAccessResource>): Promise<WebAccessResource> {
  const response = await apiRequest(`${BASE}/resources`, {
    method: 'POST',
    body: JSON.stringify(resource)
  })
  return response.resource
}

export async function updateResource(id: number, resource: Partial<WebAccessResource>): Promise<WebAccessResource> {
  const response = await apiRequest(`${BASE}/resources/${id}`, {
    method: 'PUT',
    body: JSON.stringify(resource)
  })
  return response.resource
}

export async function deleteResource(id: number): Promise<void> {
  await apiRequest(`${BASE}/resources/${id}`, { method: 'DELETE' })
}

export async function getStats(): Promise<WebAccessStats> {
  const response = await apiRequest(`${BASE}/stats`)
  return response.stats
}

export async function triggerHealthCheck(id: number): Promise<string> {
  const response = await apiRequest(`${BASE}/resources/${id}/health-check`, { method: 'POST' })
  return response.health_status
}

// --- Domain API ---

export async function getDomains(): Promise<WebAccessDomain[]> {
  const response = await apiRequest(`${BASE}/domains`)
  return response.domains || []
}

export async function createDomain(baseDomain: string, autoRenew: boolean = true): Promise<WebAccessDomain> {
  const response = await apiRequest(`${BASE}/domains`, {
    method: 'POST',
    body: JSON.stringify({ base_domain: baseDomain, auto_renew: autoRenew })
  })
  return response.domain
}

export async function updateDomain(id: number, domain: Partial<WebAccessDomain>): Promise<WebAccessDomain> {
  const response = await apiRequest(`${BASE}/domains/${id}`, {
    method: 'PUT',
    body: JSON.stringify(domain)
  })
  return response.domain
}

export async function deleteDomain(id: number): Promise<{ warning?: string }> {
  const response = await apiRequest(`${BASE}/domains/${id}`, { method: 'DELETE' })
  return { warning: response?.warning }
}

export async function generateCert(id: number): Promise<{ cert_path: string; key_path: string; expiry: string; warning?: string }> {
  const response = await apiRequest(`${BASE}/domains/${id}/generate-cert`, { method: 'POST' })
  return { cert_path: response.cert_path, key_path: response.key_path, expiry: response.expiry, warning: response.warning }
}

export async function getCertStatus(id: number): Promise<CertStatus> {
  const response = await apiRequest(`${BASE}/domains/${id}/cert-status`)
  return response as CertStatus
}

export async function getHealthHistory(id: number, limit: number = 50): Promise<any[]> {
  const response = await apiRequest(`${BASE}/resources/${id}/health-history`, { params: { limit: String(limit) } })
  return response.history || []
}

export async function checkDNSStatus(id: number): Promise<{ dns_status: string; records: any[] }> {
  const response = await apiRequest(`${BASE}/domains/${id}/dns-status`)
  return { dns_status: response.dns_status, records: response.records || [] }
}

export async function setupDNS(id: number): Promise<{ records: string[] }> {
  const response = await apiRequest(`${BASE}/domains/${id}/setup-dns`, { method: 'POST' })
  return { records: response.records || [] }
}

export async function removeDNS(id: number): Promise<{ removed: number }> {
  const response = await apiRequest(`${BASE}/domains/${id}/remove-dns`, { method: 'DELETE' })
  return { removed: response.removed || 0 }
}
