import { apiRequest } from '@/config/api'

// Axios-compatible wrapper around apiRequest for easy migration
const axios = {
  async get(url: string, config?: any) {
    const cleanUrl = url.replace(/^https?:\/\/[^/]+/, '') // Remove domain if present
    return { data: await apiRequest(cleanUrl, { ...config, method: 'GET' }) }
  },
  async post(url: string, data?: any, config?: any) {
    const cleanUrl = url.replace(/^https?:\/\/[^/]+/, '')
    return { data: await apiRequest(cleanUrl, { ...config, method: 'POST', data }) }
  },
  async put(url: string, data?: any, config?: any) {
    const cleanUrl = url.replace(/^https?:\/\/[^/]+/, '')
    return { data: await apiRequest(cleanUrl, { ...config, method: 'PUT', data }) }
  },
  async delete(url: string, config?: any) {
    const cleanUrl = url.replace(/^https?:\/\/[^/]+/, '')
    return { data: await apiRequest(cleanUrl, { ...config, method: 'DELETE' }) }
  },
  async patch(url: string, data?: any, config?: any) {
    const cleanUrl = url.replace(/^https?:\/\/[^/]+/, '')
    return { data: await apiRequest(cleanUrl, { ...config, method: 'PATCH', data }) }
  }
}

const API_BASE_URL = '' // Empty - use relative paths for nginx proxy

// Type definitions
export interface UserNetworkAccess {
  id: string
  user_id: string
  network_id: string
  access_type: 'full' | 'ssh_only' | 'web_only' | 'rdp_only' | 'custom'
  allowed_protocols?: string[]
  allowed_ports?: number[]
  denied_ports?: number[]
  is_active: boolean
  priority: number
  starts_at?: string
  expires_at?: string
  created_at: string
  updated_at: string
  created_by?: string
  updated_by?: string
  metadata?: Record<string, any>
  user_email?: string
  network_name?: string
  network_cidr?: string
}

export interface VPNPeer {
  id: string
  peer_name: string
  user_id?: string
  interface_id: number
  peer_type: string
  public_key?: string
  preshared_key?: string
  vpn_ip: string
  allowed_ips: string[]
  endpoint?: string
  persistent_keepalive: number
  is_active: boolean
  last_handshake?: string
  created_at: string
  updated_at: string
  created_by?: string
  metadata?: Record<string, any>
  user_email?: string
}

export interface UserGroup {
  id: string
  group_name: string
  description?: string
  is_active: boolean
  created_at: string
  updated_at: string
  created_by?: string
  updated_by?: string
  metadata?: Record<string, any>
  member_count?: number
}

export interface UserGroupMember {
  id: string
  user_group_id: string
  user_id: string
  is_active: boolean
  added_at: string
  added_by?: string
  metadata?: Record<string, any>
  user_email?: string
}

export interface GroupNetworkAccess {
  id: string
  user_group_id: string
  network_id: string
  access_type: 'full' | 'ssh_only' | 'web_only' | 'rdp_only' | 'custom'
  allowed_protocols?: string[]
  allowed_ports?: number[]
  denied_ports?: number[]
  is_active: boolean
  priority: number
  starts_at?: string
  expires_at?: string
  created_at: string
  updated_at: string
  created_by?: string
  updated_by?: string
  metadata?: Record<string, any>
  group_name?: string
  network_name?: string
  network_cidr?: string
}

export interface GrantAccessRequest {
  network_id: string
  access_type: 'full' | 'ssh_only' | 'web_only' | 'rdp_only' | 'custom'
  allowed_protocols?: string[]
  allowed_ports?: number[]
  denied_ports?: number[]
  priority?: number
  starts_at?: string
  expires_at?: string
}

export interface BulkGrantAccessRequest {
  user_ids: string[]
  network_id: string
  access_type: 'full' | 'ssh_only' | 'web_only' | 'rdp_only' | 'custom'
  allowed_protocols?: string[]
  allowed_ports?: number[]
  denied_ports?: number[]
  priority?: number
  starts_at?: string
  expires_at?: string
}

export interface CreateVPNPeerRequest {
  peer_name: string
  user_id?: string
  interface_id: number
  peer_type?: string
  public_key?: string
  preshared_key?: string
  vpn_ip: string
  allowed_ips?: string[]
  endpoint?: string
  persistent_keepalive?: number
}

export interface UpdateVPNPeerRequest {
  peer_name?: string
  public_key?: string
  preshared_key?: string
  allowed_ips?: string[]
  endpoint?: string
  persistent_keepalive?: number
  is_active?: boolean
}

export interface CreateUserGroupRequest {
  group_name: string
  description?: string
  is_active?: boolean
}

export interface UpdateUserGroupRequest {
  group_name?: string
  description?: string
  is_active?: boolean
}

// User Network Access API
export async function listUserNetworkAccess(userId: string): Promise<UserNetworkAccess[]> {
  const response = await axios.get(`${API_BASE_URL}/api/v1/users/${userId}/network-access`)
  return response.data.data || []
}

export async function getUserCombinedNetworkAccess(userId: string): Promise<UserNetworkAccess[]> {
  const response = await axios.get(`${API_BASE_URL}/api/v1/users/${userId}/network-access/combined`)
  return response.data.data || []
}

export async function grantNetworkAccess(userId: string, data: GrantAccessRequest): Promise<UserNetworkAccess> {
  const response = await axios.post(`${API_BASE_URL}/api/v1/users/${userId}/network-access`, data)
  return response.data.data
}

export async function revokeNetworkAccess(userId: string, networkId: string): Promise<void> {
  await axios.delete(`${API_BASE_URL}/api/v1/users/${userId}/network-access/${networkId}`)
}

export async function checkUserNetworkAccess(userId: string, networkId: string): Promise<UserNetworkAccess | null> {
  const response = await axios.get(`${API_BASE_URL}/api/v1/users/${userId}/network-access/${networkId}`)
  return response.data.data || null
}

// Network Users API
export async function listNetworkUsers(networkId: string): Promise<UserNetworkAccess[]> {
  const response = await axios.get(`${API_BASE_URL}/api/v1/networks/${networkId}/users`)
  return response.data.data || []
}

// Bulk Operations API
export async function bulkGrantAccess(data: BulkGrantAccessRequest): Promise<void> {
  await axios.post(`${API_BASE_URL}/api/v1/network-access/bulk-grant`, data)
}

export async function listExpiringAccess(days?: number): Promise<UserNetworkAccess[]> {
  const response = await axios.get(`${API_BASE_URL}/api/v1/network-access/expiring`, {
    params: { days: days || 7 }
  })
  return response.data.data || []
}

// VPN Peers API
export async function createVPNPeer(data: CreateVPNPeerRequest): Promise<VPNPeer> {
  const response = await axios.post(`${API_BASE_URL}/api/v1/vpn/peers`, data)
  return response.data.data
}

export async function getVPNPeer(peerId: string): Promise<VPNPeer> {
  const response = await axios.get(`${API_BASE_URL}/api/v1/vpn/peers/${peerId}`)
  return response.data.data
}

export async function updateVPNPeer(peerId: string, data: UpdateVPNPeerRequest): Promise<VPNPeer> {
  const response = await axios.put(`${API_BASE_URL}/api/v1/vpn/peers/${peerId}`, data)
  return response.data.data
}

export async function deleteVPNPeer(peerId: string): Promise<void> {
  await axios.delete(`${API_BASE_URL}/api/v1/vpn/peers/${peerId}`)
}

export async function listUserVPNPeers(userId: string): Promise<VPNPeer[]> {
  const response = await axios.get(`${API_BASE_URL}/api/v1/vpn/users/${userId}/peers`)
  return response.data.data || []
}

export async function listInterfaceVPNPeers(interfaceId: number): Promise<VPNPeer[]> {
  const response = await axios.get(`${API_BASE_URL}/api/v1/vpn/interfaces/${interfaceId}/peers`)
  return response.data.data || []
}

// User Groups API
export async function createUserGroup(data: CreateUserGroupRequest): Promise<UserGroup> {
  const response = await axios.post(`${API_BASE_URL}/api/v1/user-groups`, data)
  return response.data.data
}

export async function listUserGroups(): Promise<UserGroup[]> {
  const response = await axios.get(`${API_BASE_URL}/api/v1/user-groups`)
  return response.data.data || []
}

export async function getUserGroup(groupId: string): Promise<UserGroup> {
  const response = await axios.get(`${API_BASE_URL}/api/v1/user-groups/${groupId}`)
  return response.data.data
}

export async function updateUserGroup(groupId: string, data: UpdateUserGroupRequest): Promise<UserGroup> {
  const response = await axios.put(`${API_BASE_URL}/api/v1/user-groups/${groupId}`, data)
  return response.data.data
}

export async function deleteUserGroup(groupId: string): Promise<void> {
  await axios.delete(`${API_BASE_URL}/api/v1/user-groups/${groupId}`)
}

// Group Members API
export async function addGroupMember(groupId: string, userId: string): Promise<void> {
  await axios.post(`${API_BASE_URL}/api/v1/user-groups/${groupId}/members`, { user_id: userId })
}

export async function listGroupMembers(groupId: string): Promise<UserGroupMember[]> {
  const response = await axios.get(`${API_BASE_URL}/api/v1/user-groups/${groupId}/members`)
  return response.data.data || []
}

export async function removeGroupMember(groupId: string, userId: string): Promise<void> {
  await axios.delete(`${API_BASE_URL}/api/v1/user-groups/${groupId}/members/${userId}`)
}

export async function listUserGroupsForUser(userId: string): Promise<UserGroup[]> {
  const response = await axios.get(`${API_BASE_URL}/api/v1/users/${userId}/groups`)
  return response.data.data || []
}

// Group Network Access API
export async function grantGroupNetworkAccess(groupId: string, data: GrantAccessRequest): Promise<GroupNetworkAccess> {
  const response = await axios.post(`${API_BASE_URL}/api/v1/user-groups/${groupId}/network-access`, data)
  return response.data.data
}

export async function listGroupNetworkAccess(groupId: string): Promise<GroupNetworkAccess[]> {
  const response = await axios.get(`${API_BASE_URL}/api/v1/user-groups/${groupId}/network-access`)
  return response.data.data || []
}

export async function revokeGroupNetworkAccess(groupId: string, networkId: string): Promise<void> {
  await axios.delete(`${API_BASE_URL}/api/v1/user-groups/${groupId}/network-access/${networkId}`)
}
