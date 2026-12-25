import { tr } from '@/i18n'
import { apiRequest } from '../config/api'

/**
 * Simplified Overlay Provider API
 * Uses wireguard_peers with interface_role = 'overlay_providers' instead of separate table
 */

// ============================================================================
// Provider Interfaces
// ============================================================================

/**
 * Get all interfaces with role 'overlay_providers'
 * @returns {Promise} List of provider interfaces
 */
export const getProviderInterfaces = async () => {
  return await apiRequest('/api/v1/overlay/interfaces', {
    method: 'GET'
  })
}

// ============================================================================
// Provider Peers
// ============================================================================

/**
 * Get all provider peers with optional filtering
 * @param {Object} params - Query parameters
 * @param {number} params.interface_id - Filter by interface ID
 * @param {string} params.country_code - Filter by country code
 * @param {boolean} params.healthy_only - Filter to only healthy providers
 * @returns {Promise} Provider list with total count
 */
export const getProviders = async (params = {}) => {
  return await apiRequest('/api/v1/overlay/providers', {
    method: 'GET',
    params
  })
}

/**
 * Get single provider peer by ID
 * @param {number} peerId - Provider peer ID
 * @returns {Promise} Provider peer details
 */
export const getProvider = async (peerId) => {
  return await apiRequest(`/api/v1/overlay/providers/${peerId}`, {
    method: 'GET'
  })
}

/**
 * Update provider peer metadata (country code, city, latency)
 * @param {number} peerId - Provider peer ID
 * @param {Object} data - Update data
 * @param {string} data.country_code - Country code
 * @param {string} data.city - City name
 * @param {number} data.latency_ms - Latency in milliseconds
 * @returns {Promise} Update result
 */
export const updateProvider = async (peerId, data) => {
  return await apiRequest(`/api/v1/overlay/providers/${peerId}`, {
    method: 'PATCH',
    data
  })
}

/**
 * Perform health check on provider peer
 * @param {number} peerId - Provider peer ID
 * @returns {Promise} Health check result with namespace status
 */
export const healthCheckProvider = async (peerId) => {
  return await apiRequest(`/api/v1/overlay/providers/${peerId}/health`, {
    method: 'POST'
  })
}

// ============================================================================
// Provider Activation
// ============================================================================

/**
 * Activate provider peer (creates namespace and starts WireGuard)
 * @param {number} peerId - Provider peer ID
 * @returns {Promise} Activation result
 */
export const activateProvider = async (peerId) => {
  return await apiRequest('/api/v1/overlay/providers/activate', {
    method: 'POST',
    data: {
      peer_id: peerId
    }
  })
}

/**
 * Deactivate provider peer (stops WireGuard and removes namespace)
 * @param {number} peerId - Provider peer ID
 * @returns {Promise} Deactivation result
 */
export const deactivateProvider = async (peerId) => {
  return await apiRequest(`/api/v1/overlay/providers/${peerId}/deactivate`, {
    method: 'POST'
  })
}

// ============================================================================
// Provider Selection
// ============================================================================

/**
 * Select best provider based on policy
 * @param {number} providerInterfaceId - Provider interface ID
 * @param {string} policy - Selection policy: lowest_latency, round_robin, geo_nearest, manual
 * @param {string} countryCode - Country code for geo_nearest policy
 * @returns {Promise} Selected provider details
 */
export const selectBestProvider = async (providerInterfaceId, policy, countryCode = null) => {
  return await apiRequest('/api/v1/overlay/select-provider', {
    method: 'POST',
    data: {
      provider_interface_id: providerInterfaceId,
      policy: policy,
      country_code: countryCode
    }
  })
}

// ============================================================================
// Routing Rules
// ============================================================================

/**
 * Get routing rules for a server interface
 * @param {number} interfaceId - Server interface ID
 * @returns {Promise} Routing rules list
 */
export const getRoutingRules = async (interfaceId) => {
  return await apiRequest('/api/v1/overlay/routing-rules', {
    method: 'GET',
    params: { interface_id: interfaceId }
  })
}

/**
 * Set or update routing rule for a client peer or country
 * @param {Object} data - Routing rule data
 * @param {number} data.server_interface_id - Server interface ID
 * @param {number} data.peer_id - Client peer ID (mutually exclusive with peer_country_code)
 * @param {string} data.peer_country_code - Country code (mutually exclusive with peer_id)
 * @param {number} data.routing_provider_peer_id - Provider peer to route through
 * @param {string} data.routing_policy - Policy: manual, lowest_latency, round_robin, geo_nearest
 * @param {number} data.priority - Rule priority
 * @returns {Promise} Rule creation result
 */
export const setRoutingRule = async (data) => {
  return await apiRequest('/api/v1/overlay/routing-rules', {
    method: 'POST',
    data
  })
}

/**
 * Delete routing rule
 * @param {number} ruleId - Routing rule ID
 * @returns {Promise} Deletion result
 */
export const deleteRoutingRule = async (ruleId) => {
  return await apiRequest(`/api/v1/overlay/routing-rules/${ruleId}`, {
    method: 'DELETE'
  })
}

// ============================================================================
// Legacy API Compatibility
// ============================================================================

/**
 * @deprecated Use activateProvider instead
 */
export const activatePeerNamespace = async (peerId, interfaceId) => {
  return await activateProvider(peerId)
}

/**
 * @deprecated Use deactivateProvider instead
 */
export const deactivatePeerNamespace = async (peerId) => {
  return await deactivateProvider(peerId)
}

/**
 * @deprecated Use getProviders instead
 */
export const importProvider = async () => {
  console.warn('importProvider is deprecated. Use standard peer import instead.')
  return { success: false, message: tr('Use standard peer import') }
}

/**
 * @deprecated Use getProviders instead
 */
export const importOverlayInterface = async () => {
  console.warn('importOverlayInterface is deprecated. Use standard interface import instead.')
  return { success: false, message: tr('Use standard interface import') }
}

/**
 * @deprecated Routing policy is now per-rule
 */
export const setRoutingPolicy = async (data) => {
  console.warn('setRoutingPolicy is deprecated. Use setRoutingRule instead.')
  return { success: false, message: tr('Use setRoutingRule instead') }
}

/**
 * @deprecated Routing policy is now per-rule
 */
export const getRoutingPolicy = async (interfaceId) => {
  console.warn('getRoutingPolicy is deprecated. Use getRoutingRules instead.')
  return await getRoutingRules(interfaceId)
}

/**
 * @deprecated Use selectBestProvider instead
 */
export const selectBestEndpoint = async (interfaceId, forceSelection = false) => {
  console.warn('selectBestEndpoint is deprecated. Use selectBestProvider instead.')
  return await selectBestProvider(interfaceId, 'lowest_latency')
}

/**
 * Get unified endpoint history (health changes + client assignments)
 * @param {Object} params - Query parameters
 * @param {number} params.limit - Max entries to return (default 50)
 * @param {number} params.offset - Offset for pagination (default 0)
 * @param {string} params.event_type - Filter by event type (health_change, client_assignment, client_reroute)
 * @param {number} params.hours - Filter by time range in hours (default 24)
 */
export const getEndpointHistory = async (params = {}) => {
  const queryParams = new URLSearchParams()
  if (params.limit) queryParams.append('limit', params.limit)
  if (params.offset) queryParams.append('offset', params.offset)
  if (params.event_type) queryParams.append('event_type', params.event_type)
  if (params.hours) queryParams.append('hours', params.hours)

  const url = `/api/v1/overlay/endpoint-history/unified${queryParams.toString() ? '?' + queryParams.toString() : ''}`
  const response = await apiRequest(url)
  return response
}

/**
 * List all overlay peer namespaces
 */
export const listNamespaces = async () => {
  const response = await apiRequest('/api/v1/overlay/namespaces')
  return response
}

/**
 * @deprecated Namespace management is automatic
 */
export const getNamespaceStatus = async () => {
  console.warn('getNamespaceStatus is deprecated.')
  return { status: 'unknown' }
}

/**
 * @deprecated Namespace cleanup is automatic
 */
export const cleanupOrphanedNamespaces = async () => {
  console.warn('cleanupOrphanedNamespaces is deprecated.')
  return { success: true }
}

/**
 * @deprecated Use standard peer delete instead
 */
export const deleteProvider = async (providerId) => {
  console.warn('deleteProvider is deprecated. Delete the peer through standard peer API.')
  return { success: false, message: tr('Use standard peer delete') }
}

/**
 * Delete an overlay peer
 */
export const deletePeer = async (peerId) => {
  const response = await apiRequest(`/api/v1/peers/${peerId}`, {
    method: 'DELETE'
  })
  return response
}

/**
 * Rename an overlay provider/exit peer
 * This initiates a two-phase rename: Gateway marks peer pending, sends command to Agent,
 * Agent renames namespace/config/interface, confirms back, Gateway updates DB
 * @param {number} peerId - Provider peer ID
 * @param {string} newPeerName - New name for the peer
 * @returns {Promise} Rename initiation result
 */
export const renameExit = async (peerId, newPeerName) => {
  return await apiRequest(`/api/v1/peers/${peerId}/rename`, {
    method: 'PUT',
    data: { new_peer_name: newPeerName }
  })
}

export default {
  // New API
  getProviderInterfaces,
  getProviders,
  getProvider,
  updateProvider,
  healthCheckProvider,
  activateProvider,
  deactivateProvider,
  selectBestProvider,
  getRoutingRules,
  setRoutingRule,
  deleteRoutingRule,

  // Legacy compatibility
  importProvider,
  importOverlayInterface,
  activatePeerNamespace,
  deactivatePeerNamespace,
  setRoutingPolicy,
  getRoutingPolicy,
  selectBestEndpoint,
  getEndpointHistory,
  listNamespaces,
  getNamespaceStatus,
  cleanupOrphanedNamespaces,
  deleteProvider,
  deletePeer,
  renameExit
}
