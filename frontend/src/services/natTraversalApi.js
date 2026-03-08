import { apiRequest } from '../config/api'

/**
 * NAT Traversal API
 * Manages STUN/TURN relay configuration, credentials, and sessions
 */

// ============================================================================
// Global STUN/TURN Configuration
// ============================================================================

/**
 * Get global NAT traversal config
 * @returns {Promise<Object>} Config with STUN/TURN settings
 */
export const getConfig = async () => {
  return await apiRequest('/api/v1/nat-traversal/config', { method: 'GET' })
}

/**
 * Update global NAT traversal config
 * @param {Object} data - Config fields to update
 * @returns {Promise<Object>} Updated config
 */
export const updateConfig = async (data) => {
  return await apiRequest('/api/v1/nat-traversal/config', {
    method: 'PUT',
    data
  })
}

/**
 * Get STUN/TURN server runtime status
 * @returns {Promise<Object>} Status with running state, allocations, bandwidth
 */
export const getStatus = async () => {
  return await apiRequest('/api/v1/nat-traversal/status', { method: 'GET' })
}

// ============================================================================
// TURN Credentials
// ============================================================================

/**
 * Generate a time-limited TURN credential for a client
 * @param {Object} data - Credential request
 * @param {string} data.agent_id - Target agent for relay
 * @param {number} [data.peer_id] - Optional specific peer
 * @param {string} [data.protocol] - wireguard, openvpn, ipsec
 * @returns {Promise<Object>} Generated credential with username, credential, expires_at
 */
export const generateCredential = async (data) => {
  return await apiRequest('/api/v1/nat-traversal/credentials', {
    method: 'POST',
    data
  })
}

// ============================================================================
// Relay Sessions
// ============================================================================

/**
 * List active relay sessions
 * @param {string} [agentId] - Filter by agent ID
 * @returns {Promise<Object>} { sessions, count }
 */
export const getSessions = async (agentId = null) => {
  const url = agentId
    ? `/api/v1/nat-traversal/sessions?agent_id=${agentId}`
    : '/api/v1/nat-traversal/sessions'
  return await apiRequest(url, { method: 'GET' })
}

/**
 * Force-close an active relay session
 * @param {number} sessionId - Session ID
 * @returns {Promise<Object>} { status: 'closed' }
 */
export const closeSession = async (sessionId) => {
  return await apiRequest(`/api/v1/nat-traversal/sessions/${sessionId}`, {
    method: 'DELETE'
  })
}

// ============================================================================
// Per-Agent TCP Tunnel
// ============================================================================

/**
 * Get TCP tunnel config for an agent
 * @param {string} agentId - Agent ID
 * @returns {Promise<Object>} TCP tunnel config
 */
export const getAgentTCPTunnel = async (agentId) => {
  return await apiRequest(`/api/v1/agents/${agentId}/tcp-tunnel`, { method: 'GET' })
}

/**
 * Update TCP tunnel config for an agent
 * @param {string} agentId - Agent ID
 * @param {Object} data - { tcp_tunnel_enabled, tcp_tunnel_port }
 * @returns {Promise<Object>} Updated config
 */
export const updateAgentTCPTunnel = async (agentId, data) => {
  return await apiRequest(`/api/v1/agents/${agentId}/tcp-tunnel`, {
    method: 'PUT',
    data
  })
}

// ============================================================================
// Multi-Interface TCP Tunnels
// ============================================================================

/**
 * Get all TCP tunnels for an agent
 * @param {string} agentId - Agent ID
 * @returns {Promise<Array>} List of TCP tunnel configs
 */
export const getTCPTunnels = async (agentId) => {
  return await apiRequest(`/api/v1/agents/${agentId}/tcp-tunnels`, { method: 'GET' })
}

/**
 * Create a TCP tunnel for a WireGuard interface
 * @param {string} agentId - Agent ID
 * @param {Object} data - { interface_id }
 * @returns {Promise<Object>} Created tunnel config
 */
export const createTCPTunnel = async (agentId, data) => {
  return await apiRequest(`/api/v1/agents/${agentId}/tcp-tunnels`, {
    method: 'POST',
    data
  })
}

/**
 * Update a TCP tunnel (enable/disable)
 * @param {number} tunnelId - Tunnel ID
 * @param {Object} data - { enabled }
 * @returns {Promise<Object>} Result
 */
export const updateTCPTunnel = async (tunnelId, data) => {
  return await apiRequest(`/api/v1/tcp-tunnels/${tunnelId}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete a TCP tunnel
 * @param {number} tunnelId - Tunnel ID
 * @returns {Promise<void>}
 */
export const deleteTCPTunnel = async (tunnelId) => {
  return await apiRequest(`/api/v1/tcp-tunnels/${tunnelId}`, {
    method: 'DELETE'
  })
}

export default {
  getConfig,
  updateConfig,
  getStatus,
  generateCredential,
  getSessions,
  closeSession,
  getAgentTCPTunnel,
  updateAgentTCPTunnel,
  getTCPTunnels,
  createTCPTunnel,
  updateTCPTunnel,
  deleteTCPTunnel
}
