import { tr } from '@/i18n'
import { apiRequest } from '../config/api'

/**
 * OpenVPN Overlay API
 * Manages OpenVPN overlay providers and exits for unified cross-protocol routing
 *
 * Architecture: Frontend → Gateway (REST API) → Agent (WebSocket)
 * WICHTIG: agent_id ist IMMER erforderlich um den richtigen Agent zu identifizieren
 */

// ============================================================================
// OpenVPN Overlay Providers
// ============================================================================

/**
 * Get all OpenVPN overlay providers (optionally filtered by agent)
 * @param {string} agentId - Agent ID (optional filter)
 * @returns {Promise} List of providers
 */
export const getProviders = async (agentId = null) => {
  const url = agentId
    ? `/api/v1/openvpn-overlay/providers?agent_id=${agentId}`
    : '/api/v1/openvpn-overlay/providers'
  return await apiRequest(url, {
    method: 'GET'
  })
}

/**
 * Get single provider by ID
 * @param {number} providerId - Provider ID
 * @returns {Promise} Provider details
 */
export const getProvider = async (providerId) => {
  return await apiRequest(`/api/v1/openvpn-overlay/providers/${providerId}`, {
    method: 'GET'
  })
}

/**
 * Create new OpenVPN overlay provider
 * @param {string} agentId - Agent ID (required, sent in request body)
 * @param {Object} data - Provider data
 * @param {string} data.name - Provider name
 * @param {string} data.provider_type - commercial, self_hosted, p2p
 * @param {string} data.auth_type - certificate, userpass, certificate_userpass
 * @param {string} data.ca_certificate - CA certificate content
 * @param {string} data.client_certificate - Client certificate (optional)
 * @param {string} data.client_key - Client private key (optional)
 * @param {string} data.tls_auth_key - TLS auth key (optional)
 * @param {number} data.tls_auth_direction - TLS auth direction (optional)
 * @param {string} data.username - Username for userpass auth
 * @param {string} data.password - Password for userpass auth
 * @returns {Promise} Created provider
 */
export const createProvider = async (agentId, data) => {
  if (!agentId) {
    throw new Error(tr('agent_id is required'))
  }
  // Include agent_id in the request body
  return await apiRequest('/api/v1/openvpn-overlay/providers', {
    method: 'POST',
    data: { ...data, agent_id: agentId }
  })
}

/**
 * Update OpenVPN overlay provider
 * @param {number} providerId - Provider ID
 * @param {Object} data - Update data
 * @returns {Promise} Updated provider
 */
export const updateProvider = async (providerId, data) => {
  return await apiRequest(`/api/v1/openvpn-overlay/providers/${providerId}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete OpenVPN overlay provider
 * @param {number} providerId - Provider ID
 * @returns {Promise} Deletion result
 */
export const deleteProvider = async (providerId) => {
  return await apiRequest(`/api/v1/openvpn-overlay/providers/${providerId}`, {
    method: 'DELETE'
  })
}

/**
 * Toggle provider enabled/disabled
 * @param {number} providerId - Provider ID
 * @returns {Promise} Toggle result
 */
export const toggleProvider = async (providerId) => {
  return await apiRequest(`/api/v1/openvpn-overlay/providers/${providerId}/toggle`, {
    method: 'POST'
  })
}

// ============================================================================
// OpenVPN Overlay Exits
// ============================================================================

/**
 * Get all exits for a provider
 * @param {number} providerId - Provider ID
 * @returns {Promise} List of exits
 */
export const getExits = async (providerId) => {
  return await apiRequest(`/api/v1/openvpn-overlay/providers/${providerId}/exits`, {
    method: 'GET'
  })
}

/**
 * Get single exit by ID
 * @param {number} exitId - Exit ID
 * @returns {Promise} Exit details
 */
export const getExit = async (exitId) => {
  return await apiRequest(`/api/v1/openvpn-overlay/exits/${exitId}`, {
    method: 'GET'
  })
}

/**
 * Create new OpenVPN overlay exit
 * @param {Object} data - Exit data
 * @param {number} data.provider_id - Provider ID
 * @param {string} data.exit_name - Exit name
 * @param {string} data.remote_host - Remote server hostname/IP
 * @param {number} data.remote_port - Remote server port
 * @param {string} data.protocol - udp or tcp
 * @param {string} data.country_code - Two-letter country code
 * @param {string} data.city - City name (optional)
 * @param {string} data.region - Region name (optional)
 * @param {string} data.extra_config - Extra OpenVPN config options (optional)
 * @returns {Promise} Created exit
 */
export const createExit = async (data) => {
  return await apiRequest('/api/v1/openvpn-overlay/exits', {
    method: 'POST',
    data
  })
}

/**
 * Update OpenVPN overlay exit
 * @param {number} exitId - Exit ID
 * @param {Object} data - Update data
 * @returns {Promise} Updated exit
 */
export const updateExit = async (exitId, data) => {
  return await apiRequest(`/api/v1/openvpn-overlay/exits/${exitId}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete OpenVPN overlay exit
 * @param {number} exitId - Exit ID
 * @returns {Promise} Deletion result
 */
export const deleteExit = async (exitId) => {
  return await apiRequest(`/api/v1/openvpn-overlay/exits/${exitId}`, {
    method: 'DELETE'
  })
}

/**
 * Activate exit (Gateway sends WebSocket command to Agent to start OpenVPN)
 * @param {number} exitId - Exit ID
 * @returns {Promise} Activation result
 */
export const activateExit = async (exitId) => {
  return await apiRequest(`/api/v1/openvpn-overlay/exits/${exitId}/activate`, {
    method: 'POST'
  })
}

/**
 * Deactivate exit (Gateway sends WebSocket command to Agent to stop OpenVPN)
 * @param {number} exitId - Exit ID
 * @returns {Promise} Deactivation result
 */
export const deactivateExit = async (exitId) => {
  return await apiRequest(`/api/v1/openvpn-overlay/exits/${exitId}/deactivate`, {
    method: 'POST'
  })
}

/**
 * Get real-time exit status (Gateway queries Agent via WebSocket)
 * @param {number} exitId - Exit ID
 * @returns {Promise} Exit status
 */
export const getExitStatus = async (exitId) => {
  return await apiRequest(`/api/v1/openvpn-overlay/exits/${exitId}/status`, {
    method: 'GET'
  })
}

/**
 * Get exit point history (current status of all exits formatted as history)
 * @param {Object} params - Query parameters
 * @param {number} params.hours - Time range in hours (default 24)
 * @param {string} params.event_type - Filter by event type
 * @returns {Promise} History data with entries, stats, and pagination info
 */
export const getExitHistory = async (params = {}) => {
  const queryParams = new URLSearchParams()
  if (params.hours) queryParams.append('hours', params.hours)
  if (params.event_type) queryParams.append('event_type', params.event_type)

  const url = `/api/v1/openvpn-overlay/exits/history${queryParams.toString() ? '?' + queryParams.toString() : ''}`
  return await apiRequest(url, {
    method: 'GET'
  })
}

/**
 * Delete multiple exits at once (bulk delete)
 * Active exits are automatically deactivated before deletion
 * @param {number[]} exitIds - Array of exit IDs to delete
 * @returns {Promise} Deletion results with success/failure counts
 */
export const multiDeleteExits = async (exitIds) => {
  return await apiRequest('/api/v1/openvpn-overlay/exits/multi-delete', {
    method: 'POST',
    data: { exit_ids: exitIds }
  })
}

/**
 * Rename an OpenVPN overlay exit
 * Updates the exit_name field in the database
 * @param {number} exitId - Exit ID
 * @param {string} newExitName - New name for the exit
 * @returns {Promise} Rename result
 */
export const renameExit = async (exitId, newExitName) => {
  return await apiRequest(`/api/v1/openvpn-overlay/exits/${exitId}`, {
    method: 'PUT',
    data: { exit_name: newExitName }
  })
}

// ============================================================================
// Unified Routing API
// ============================================================================

/**
 * Get all available exits (WireGuard + OpenVPN) for an agent.
 * Filters out disconnected, unhealthy and dns-only exits. Use this for
 * auto-selection flows; for UI dropdowns that must render every entry,
 * use getUnifiedExitsForUI instead.
 * @param {string} agentId - Agent ID (required)
 * @returns {Promise} List of unified exits (auto-selection-safe)
 */
export const getUnifiedExits = async (agentId) => {
  if (!agentId) {
    throw new Error(tr('agent_id is required'))
  }
  return await apiRequest(`/api/v1/unified-routing/agents/${agentId}/exits`, {
    method: 'GET'
  })
}

/**
 * Get every configured overlay exit for an agent including currently-
 * disconnected, degraded, or dns-only ones. UI-only: so a dropdown can
 * resolve the name of any exit an existing routing group references
 * and render a live connected/disconnected dot.
 * @param {string} agentId - Agent ID (required)
 * @returns {Promise} List of every configured exit (includes offline)
 */
export const getUnifiedExitsForUI = async (agentId) => {
  if (!agentId) {
    throw new Error(tr('agent_id is required'))
  }
  return await apiRequest(`/api/v1/unified-routing/agents/${agentId}/exits-ui`, {
    method: 'GET'
  })
}

/**
 * Get exits filtered by protocol for an agent
 * @param {string} agentId - Agent ID (required)
 * @param {string} protocol - wireguard or openvpn
 * @returns {Promise} Filtered exits
 */
export const getExitsByProtocol = async (agentId, protocol) => {
  if (!agentId) {
    throw new Error(tr('agent_id is required'))
  }
  return await apiRequest(`/api/v1/unified-routing/agents/${agentId}/exits/${protocol}`, {
    method: 'GET'
  })
}

/**
 * Get exit summary for an agent
 * @param {string} agentId - Agent ID (required)
 * @returns {Promise} Exit summary with counts
 */
export const getExitSummary = async (agentId) => {
  if (!agentId) {
    throw new Error(tr('agent_id is required'))
  }
  return await apiRequest(`/api/v1/unified-routing/agents/${agentId}/summary`, {
    method: 'GET'
  })
}

/**
 * Select best exit based on policy
 * @param {Object} data - Selection parameters
 * @param {string} data.agent_id - Agent ID (required)
 * @param {number} data.client_peer_id - Client peer ID
 * @param {string} data.policy - manual, geo, lowest_latency, round_robin
 * @param {string} data.protocol_preference - wireguard, openvpn, any
 * @returns {Promise} Selected exit
 */
export const selectExit = async (data) => {
  if (!data.agent_id) {
    throw new Error(tr('agent_id is required'))
  }
  return await apiRequest('/api/v1/unified-routing/select', {
    method: 'POST',
    data
  })
}

/**
 * Set routing policy for a peer
 * @param {number} peerId - Peer ID
 * @param {Object} data - Policy data
 * @param {string} data.policy - manual, geo, lowest_latency, round_robin
 * @param {string} data.protocol_preference - wireguard, openvpn, any
 * @param {number} data.exit_id - Exit ID (for manual policy)
 * @param {string} data.exit_protocol - wireguard or openvpn (for manual policy)
 * @param {string} data.region - Region code (for round_robin)
 * @param {number} data.interval_seconds - Rotation interval (for round_robin)
 * @returns {Promise} Policy update result
 */
export const setRoutingPolicy = async (peerId, data) => {
  return await apiRequest(`/api/v1/unified-routing/peers/${peerId}/policy`, {
    method: 'PUT',
    data
  })
}

/**
 * Get current routing assignment for a peer
 * @param {number} peerId - Peer ID
 * @returns {Promise} Current assignment
 */
export const getRoutingAssignment = async (peerId) => {
  return await apiRequest(`/api/v1/unified-routing/peers/${peerId}/assignment`, {
    method: 'GET'
  })
}

// REMOVED: applyRouting() -> POST /unified-routing/peers/{peerId}/apply.
// The endpoint is gone: no agent ever handled its message, so it reported
// "applied": true while applying nothing. This wrapper had no callers.
// Routing is applied by the cross-protocol path, which also runs automatically
// on peer-connect -- do not add a button for this.

export default {
  // Providers (agentId optional for listing, required for create)
  getProviders,
  getProvider,
  createProvider,
  updateProvider,
  deleteProvider,
  toggleProvider,

  // Exits
  getExits,
  getExit,
  createExit,
  updateExit,
  deleteExit,
  activateExit,
  deactivateExit,
  getExitStatus,
  getExitHistory,
  multiDeleteExits,
  renameExit,

  // Unified Routing (require agentId)
  getUnifiedExits,
  getUnifiedExitsForUI,
  getExitsByProtocol,
  getExitSummary,
  selectExit,
  setRoutingPolicy,
  getRoutingAssignment
}
