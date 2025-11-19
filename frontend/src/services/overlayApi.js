import { apiRequest } from '../config/api'

/**
 * Import overlay interface configuration file with namespace-based multi-peer support
 * Creates a single "overlay0" interface with multiple peers, each running in isolated namespace
 * @param {Object} data - Interface configuration data
 * @param {string} data.config_file - Base64-encoded WireGuard config file content
 * @param {string} data.country_code - REQUIRED: ISO 3166-1 alpha-2 country code (DE, US, FR)
 * @returns {Promise} Import result with interface, peer, and namespace details
 * @example
 * importOverlayInterface({
 *   config_file: 'W0ludGVyZmFjZV0K...',
 *   country_code: 'DE'
 * })
 */
export const importOverlayInterface = async (data) => {
  return await apiRequest('/api/v1/overlay/interfaces/import', {
    method: 'POST',
    data
  })
}

/**
 * DEPRECATED: Use importOverlayInterface instead
 * @deprecated
 */
export const importProvider = importOverlayInterface

/**
 * Get all overlay providers from global pool with optional filtering
 * @param {Object} params - Query parameters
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
 * Activate overlay provider (triggers WebSocket to agent)
 * @param {string} providerId - Provider UUID
 * @param {Object} metadata - Optional activation metadata
 * @returns {Promise} Activation result
 */
export const activateProvider = async (providerId, metadata = {}) => {
  return await apiRequest('/api/v1/overlay/providers/activate', {
    method: 'POST',
    data: {
      provider_id: providerId,
      metadata
    }
  })
}

/**
 * Perform health check on provider
 * @param {string} providerId - Provider UUID
 * @returns {Promise} Health check result with latency metrics
 */
export const healthCheckProvider = async (providerId) => {
  return await apiRequest(`/api/v1/overlay/providers/${providerId}/health-check`, {
    method: 'POST'
  })
}

/**
 * Delete overlay provider
 * @param {string} providerId - Provider UUID
 * @returns {Promise} Deletion confirmation
 */
export const deleteProvider = async (providerId) => {
  return await apiRequest(`/api/v1/overlay/providers/${providerId}`, {
    method: 'DELETE'
  })
}

/**
 * Set or update routing policy for interface
 * @param {Object} data - Routing policy configuration
 * @param {number} data.interface_id - Interface ID
 * @param {string} data.selection_strategy - Strategy: manual, lowest_latency, country_preference, round_robin, random
 * @param {Array<string>} data.preferred_countries - Country codes for country_preference strategy
 * @param {number} data.rotation_interval_minutes - Auto-rotation interval (0 = disabled)
 * @returns {Promise} Policy update result
 */
export const setRoutingPolicy = async (data) => {
  return await apiRequest('/api/v1/overlay/routing-policy', {
    method: 'POST',
    data
  })
}

/**
 * Get current routing policy for interface
 * @param {number} interfaceId - Interface ID
 * @returns {Promise} Current routing policy configuration
 */
export const getRoutingPolicy = async (interfaceId) => {
  return await apiRequest('/api/v1/overlay/routing-policy', {
    method: 'GET',
    params: { interface_id: interfaceId }
  })
}

/**
 * Manually trigger endpoint selection based on policy
 * @param {number} interfaceId - Interface ID
 * @param {boolean} forceSelection - Force selection even if current is healthy
 * @returns {Promise} Selected endpoint details
 */
export const selectBestEndpoint = async (interfaceId, forceSelection = false) => {
  return await apiRequest('/api/v1/overlay/select-endpoint', {
    method: 'POST',
    data: {
      interface_id: interfaceId,
      force_selection: forceSelection
    }
  })
}

/**
 * Get endpoint selection history with pagination
 * @param {Object} params - Query parameters
 * @param {number} params.interface_id - Filter by interface ID
 * @param {number} params.limit - Results per page (default: 50)
 * @param {number} params.offset - Pagination offset
 * @returns {Promise} Endpoint history entries with metadata
 */
export const getEndpointHistory = async (params = {}) => {
  return await apiRequest('/api/v1/overlay/endpoint-history', {
    method: 'GET',
    params
  })
}

/**
 * Activate peer in its dedicated network namespace
 * @param {number} peerId - Peer ID to activate
 * @param {number} interfaceId - Interface ID
 * @returns {Promise} Activation result with namespace details
 */
export const activatePeerNamespace = async (peerId, interfaceId) => {
  return await apiRequest('/api/v1/overlay/peers/activate', {
    method: 'POST',
    data: {
      peer_id: peerId,
      interface_id: interfaceId
    }
  })
}

/**
 * Deactivate peer and remove its network namespace
 * @param {number} peerId - Peer ID to deactivate
 * @returns {Promise} Deactivation confirmation
 */
export const deactivatePeerNamespace = async (peerId) => {
  return await apiRequest('/api/v1/overlay/peers/deactivate', {
    method: 'POST',
    data: {
      peer_id: peerId
    }
  })
}

/**
 * List all overlay peer namespaces with status
 * @returns {Promise} List of namespaces with peer details
 */
export const listNamespaces = async () => {
  return await apiRequest('/api/v1/overlay/namespaces', {
    method: 'GET'
  })
}

/**
 * Get status of a specific namespace
 * @param {string} namespace - Namespace name (e.g., ns-overlay-peer123)
 * @returns {Promise} Namespace status details
 */
export const getNamespaceStatus = async (namespace) => {
  return await apiRequest(`/api/v1/overlay/namespaces/${namespace}/status`, {
    method: 'GET'
  })
}

/**
 * Cleanup orphaned namespaces (namespaces without database entries)
 * @returns {Promise} Cleanup confirmation
 */
export const cleanupOrphanedNamespaces = async () => {
  return await apiRequest('/api/v1/overlay/namespaces/cleanup', {
    method: 'POST'
  })
}

export default {
  importProvider,
  importOverlayInterface,
  getProviders,
  activateProvider,
  healthCheckProvider,
  deleteProvider,
  setRoutingPolicy,
  getRoutingPolicy,
  selectBestEndpoint,
  getEndpointHistory,
  activatePeerNamespace,
  deactivatePeerNamespace,
  listNamespaces,
  getNamespaceStatus,
  cleanupOrphanedNamespaces
}
