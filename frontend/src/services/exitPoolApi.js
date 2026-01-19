/**
 * Exit Pool API Service
 *
 * Manages exit pools - logical groupings of VPN exit points for routing.
 * Supports regional pools, custom pools, and cross-protocol exit assignment.
 */

import { apiRequest } from '@/config/api.js'

// ============================================================================
// EXIT POOL CRUD OPERATIONS
// ============================================================================

/**
 * Get all exit pools
 * @param {Object} options - Filter options
 * @param {string} options.poolType - 'regional', 'custom', 'provider', 'global'
 * @param {boolean} options.enabledOnly - Only return enabled pools
 * @returns {Promise<{pools: Array, total: number}>}
 */
export async function listExitPools(options = {}) {
  const params = new URLSearchParams()

  if (options.poolType) {
    params.set('pool_type', options.poolType)
  }
  if (options.enabledOnly) {
    params.set('enabled_only', 'true')
  }
  if (options.regionCode) {
    params.set('region_code', options.regionCode)
  }

  const queryString = params.toString()
  return apiRequest(`/api/v1/exit-pools${queryString ? '?' + queryString : ''}`)
}

/**
 * Get a single exit pool by ID
 * @param {string} poolId - Pool UUID
 * @returns {Promise<Object>} Pool details with members
 */
export async function getExitPool(poolId) {
  return apiRequest(`/api/v1/exit-pools/${poolId}`)
}

/**
 * Create a new exit pool
 * @param {Object} pool - Pool data
 * @param {string} pool.pool_name - Pool name (required)
 * @param {string} pool.description - Pool description
 * @param {string} pool.pool_type - 'regional', 'custom', 'provider', 'global'
 * @param {string} pool.routing_strategy - 'lowest_latency', 'round_robin', 'weighted', etc.
 * @param {string[]} pool.region_codes - Country codes for regional pools
 * @returns {Promise<{success: boolean, id: string, message: string}>}
 */
export async function createExitPool(pool) {
  return apiRequest('/api/v1/exit-pools', {
    method: 'POST',
    data: pool
  })
}

/**
 * Update an existing exit pool
 * @param {string} poolId - Pool UUID
 * @param {Object} updates - Fields to update
 * @returns {Promise<{success: boolean, message: string}>}
 */
export async function updateExitPool(poolId, updates) {
  return apiRequest(`/api/v1/exit-pools/${poolId}`, {
    method: 'PUT',
    data: updates
  })
}

/**
 * Delete an exit pool
 * @param {string} poolId - Pool UUID
 * @returns {Promise<{success: boolean, message: string}>}
 */
export async function deleteExitPool(poolId) {
  return apiRequest(`/api/v1/exit-pools/${poolId}`, {
    method: 'DELETE'
  })
}

// ============================================================================
// POOL MEMBER OPERATIONS
// ============================================================================

/**
 * Get all members of an exit pool
 * @param {string} poolId - Pool UUID
 * @param {Object} options - Filter options
 * @param {boolean} options.enabledOnly - Only enabled members
 * @param {boolean} options.healthyOnly - Only healthy members
 * @param {string} options.countryCode - Filter by country
 * @returns {Promise<{members: Array, total: number}>}
 */
export async function listPoolMembers(poolId, options = {}) {
  const params = new URLSearchParams()

  if (options.enabledOnly) {
    params.set('enabled_only', 'true')
  }
  if (options.healthyOnly) {
    params.set('healthy_only', 'true')
  }
  if (options.countryCode) {
    params.set('country_code', options.countryCode)
  }
  if (options.vpnType) {
    params.set('vpn_type', options.vpnType)
  }

  const queryString = params.toString()
  return apiRequest(`/api/v1/exit-pools/${poolId}/members${queryString ? '?' + queryString : ''}`)
}

/**
 * Add an exit to a pool
 * @param {string} poolId - Pool UUID
 * @param {Object} member - Member data
 * @param {number} member.exit_id - Exit ID (peer_id or client_id)
 * @param {string} member.exit_vpn_type - 'wireguard' or 'openvpn'
 * @param {number} member.provider_interface_id - Provider interface ID
 * @param {string} member.provider_interface_type - 'wireguard' or 'openvpn'
 * @param {number} member.weight - Routing weight (1-100)
 * @param {number} member.priority - Failover priority (1 = highest)
 * @returns {Promise<{success: boolean, id: string, message: string}>}
 */
export async function addPoolMember(poolId, member) {
  return apiRequest(`/api/v1/exit-pools/${poolId}/members`, {
    method: 'POST',
    data: member
  })
}

/**
 * Update a pool member
 * @param {string} poolId - Pool UUID
 * @param {string} memberId - Member UUID
 * @param {Object} updates - Fields to update (weight, priority, enabled)
 * @returns {Promise<{success: boolean, message: string}>}
 */
export async function updatePoolMember(poolId, memberId, updates) {
  return apiRequest(`/api/v1/exit-pools/${poolId}/members/${memberId}`, {
    method: 'PUT',
    data: updates
  })
}

/**
 * Remove an exit from a pool
 * @param {string} poolId - Pool UUID
 * @param {string} memberId - Member UUID
 * @returns {Promise<{success: boolean, message: string}>}
 */
export async function removePoolMember(poolId, memberId) {
  return apiRequest(`/api/v1/exit-pools/${poolId}/members/${memberId}`, {
    method: 'DELETE'
  })
}

/**
 * Bulk add exits to a pool
 * @param {string} poolId - Pool UUID
 * @param {Array} members - Array of member objects
 * @returns {Promise<{success: boolean, added: number, errors: Array}>}
 */
export async function bulkAddPoolMembers(poolId, members) {
  return apiRequest(`/api/v1/exit-pools/${poolId}/members/bulk`, {
    method: 'POST',
    data: { members }
  })
}

/**
 * Enable all members in a pool
 * @param {string} poolId - Pool UUID
 * @returns {Promise<{success: boolean, updated: number}>}
 */
export async function enableAllPoolMembers(poolId) {
  return apiRequest(`/api/v1/exit-pools/${poolId}/members/enable-all`, {
    method: 'POST'
  })
}

/**
 * Disable all members in a pool
 * @param {string} poolId - Pool UUID
 * @returns {Promise<{success: boolean, updated: number}>}
 */
export async function disableAllPoolMembers(poolId) {
  return apiRequest(`/api/v1/exit-pools/${poolId}/members/disable-all`, {
    method: 'POST'
  })
}

// ============================================================================
// INTERFACE POOL ASSIGNMENTS
// ============================================================================

/**
 * Get all pool assignments for an interface
 * @param {number} interfaceId - Interface ID
 * @param {string} vpnType - 'wireguard' or 'openvpn'
 * @returns {Promise<{assignments: Array, total: number}>}
 */
export async function getInterfacePoolAssignments(interfaceId, vpnType) {
  const params = new URLSearchParams({
    interface_id: interfaceId,
    interface_vpn_type: vpnType
  })
  return apiRequest(`/api/v1/exit-pools/assignments?${params}`)
}

/**
 * Assign a pool to an interface
 * @param {Object} assignment - Assignment data
 * @param {number} assignment.interface_id - Interface ID
 * @param {string} assignment.interface_vpn_type - 'wireguard' or 'openvpn'
 * @param {string} assignment.pool_id - Pool UUID
 * @param {number} assignment.priority - Priority (1 = primary)
 * @param {number} assignment.weight - Routing weight
 * @returns {Promise<{success: boolean, id: string, message: string}>}
 */
export async function assignPoolToInterface(assignment) {
  return apiRequest('/api/v1/exit-pools/assignments', {
    method: 'POST',
    data: assignment
  })
}

/**
 * Update a pool assignment
 * @param {string} assignmentId - Assignment UUID
 * @param {Object} updates - Fields to update
 * @returns {Promise<{success: boolean, message: string}>}
 */
export async function updatePoolAssignment(assignmentId, updates) {
  return apiRequest(`/api/v1/exit-pools/assignments/${assignmentId}`, {
    method: 'PUT',
    data: updates
  })
}

/**
 * Remove a pool assignment from an interface
 * @param {string} assignmentId - Assignment UUID
 * @returns {Promise<{success: boolean, message: string}>}
 */
export async function removePoolAssignment(assignmentId) {
  return apiRequest(`/api/v1/exit-pools/assignments/${assignmentId}`, {
    method: 'DELETE'
  })
}

// ============================================================================
// POOL STATISTICS AND HEALTH
// ============================================================================

/**
 * Get pool statistics
 * @param {string} poolId - Pool UUID
 * @returns {Promise<Object>} Pool stats including member health, traffic, latency
 */
export async function getPoolStats(poolId) {
  return apiRequest(`/api/v1/exit-pools/${poolId}/stats`)
}

/**
 * Trigger health check for all members in a pool
 * @param {string} poolId - Pool UUID
 * @returns {Promise<{success: boolean, checked: number}>}
 */
export async function triggerPoolHealthCheck(poolId) {
  return apiRequest(`/api/v1/exit-pools/${poolId}/health-check`, {
    method: 'POST'
  })
}

/**
 * Get pool summary for visualization (Sankey diagram data)
 * @param {number} interfaceId - Optional interface ID to filter
 * @param {string} vpnType - Optional VPN type filter
 * @returns {Promise<Object>} Data formatted for Sankey visualization
 */
export async function getPoolVisualizationData(interfaceId = null, vpnType = null) {
  const params = new URLSearchParams()

  if (interfaceId) {
    params.set('interface_id', interfaceId)
  }
  if (vpnType) {
    params.set('vpn_type', vpnType)
  }

  const queryString = params.toString()
  return apiRequest(`/api/v1/exit-pools/visualization${queryString ? '?' + queryString : ''}`)
}

/**
 * Get all available exits not yet assigned to a pool
 * @param {string} poolId - Pool UUID
 * @param {Object} options - Filter options
 * @returns {Promise<{exits: Array, total: number}>}
 */
export async function getAvailableExitsForPool(poolId, options = {}) {
  const params = new URLSearchParams()

  if (options.vpnType) {
    params.set('vpn_type', options.vpnType)
  }
  if (options.countryCode) {
    params.set('country_code', options.countryCode)
  }
  if (options.providerInterfaceId) {
    params.set('provider_interface_id', options.providerInterfaceId)
  }

  const queryString = params.toString()
  return apiRequest(`/api/v1/exit-pools/${poolId}/available-exits${queryString ? '?' + queryString : ''}`)
}

// ============================================================================
// REGIONAL POOL HELPERS
// ============================================================================

/**
 * Get default regional pools (EU, US, Asia, Global)
 * @returns {Promise<{pools: Array}>}
 */
export async function getDefaultRegionalPools() {
  return apiRequest('/api/v1/exit-pools?pool_type=regional')
}

/**
 * Auto-populate a regional pool based on country codes
 * @param {string} poolId - Pool UUID
 * @returns {Promise<{success: boolean, added: number, message: string}>}
 */
export async function autoPopulatePool(poolId) {
  return apiRequest(`/api/v1/exit-pools/${poolId}/auto-populate`, {
    method: 'POST'
  })
}

/**
 * Sync pool members with source (update health, latency from providers)
 * @param {string} poolId - Pool UUID
 * @returns {Promise<{success: boolean, updated: number}>}
 */
export async function syncPoolMembers(poolId) {
  return apiRequest(`/api/v1/exit-pools/${poolId}/sync`, {
    method: 'POST'
  })
}

// ============================================================================
// EXPORTS
// ============================================================================

export default {
  // Pool CRUD
  listExitPools,
  getExitPool,
  createExitPool,
  updateExitPool,
  deleteExitPool,

  // Pool Members
  listPoolMembers,
  addPoolMember,
  updatePoolMember,
  removePoolMember,
  bulkAddPoolMembers,
  enableAllPoolMembers,
  disableAllPoolMembers,

  // Interface Assignments
  getInterfacePoolAssignments,
  assignPoolToInterface,
  updatePoolAssignment,
  removePoolAssignment,

  // Stats and Health
  getPoolStats,
  triggerPoolHealthCheck,
  getPoolVisualizationData,
  getAvailableExitsForPool,

  // Regional Pools
  getDefaultRegionalPools,
  autoPopulatePool,
  syncPoolMembers
}
