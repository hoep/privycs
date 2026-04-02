/**
 * Exit Assignment API Service
 *
 * Manages m:n relationships between Provider Interfaces and Exits.
 * Supports cross-protocol assignments (WireGuard/OpenVPN exits to any provider interface).
 */

import { apiRequest } from '@/config/api.js'

/**
 * Get all exit assignments for a provider interface
 * @param {number} interfaceId - The provider interface ID
 * @param {string} vpnType - 'wireguard' or 'openvpn'
 * @param {Object} options - Optional filters
 * @returns {Promise<{assignments: Array, total: number}>}
 */
export async function getExitAssignments(interfaceId, vpnType, options = {}) {
  const params = new URLSearchParams({
    interface_id: interfaceId,
    interface_vpn_type: vpnType
  })

  if (options.enabledOnly) {
    params.set('enabled_only', 'true')
  }
  if (options.healthyOnly) {
    params.set('healthy_only', 'true')
  }

  return apiRequest(`/api/v1/overlay/interface-exits?${params}`)
}

/**
 * Create a new exit assignment
 * @param {Object} assignment - Assignment data
 * @returns {Promise<{success: boolean, id: number, message: string}>}
 */
export async function createExitAssignment(assignment) {
  return apiRequest('/api/v1/overlay/interface-exits', {
    method: 'POST',
    data: assignment
  })
}

/**
 * Update an exit assignment
 * @param {number} assignmentId - Assignment ID
 * @param {Object} updates - Fields to update (priority, weight, enabled, notes)
 * @returns {Promise<{success: boolean, message: string}>}
 */
export async function updateExitAssignment(assignmentId, updates) {
  return apiRequest(`/api/v1/overlay/interface-exits/${assignmentId}`, {
    method: 'PUT',
    data: updates
  })
}

/**
 * Delete an exit assignment
 * @param {number} assignmentId - Assignment ID
 * @returns {Promise<{success: boolean, message: string}>}
 */
export async function deleteExitAssignment(assignmentId) {
  return apiRequest(`/api/v1/overlay/interface-exits/${assignmentId}`, {
    method: 'DELETE'
  })
}

/**
 * Get all provider interfaces using an exit
 * @param {string} exitId - Exit ID (UUID for WireGuard, number for OpenVPN)
 * @param {string} vpnType - 'wireguard' or 'openvpn'
 * @returns {Promise<{interfaces: Array, total: number}>}
 */
export async function getInterfacesForExit(exitId, vpnType) {
  const params = new URLSearchParams({
    exit_id: exitId,
    exit_vpn_type: vpnType
  })

  return apiRequest(`/api/v1/overlay/exit-interfaces?${params}`)
}

/**
 * Get all available exits for assignment
 * @param {string} vpnType - 'wireguard', 'openvpn', or 'all'
 * @returns {Promise<{exits: Array, total: number}>}
 */
export async function getAvailableExits(vpnType = 'all', agentId = '') {
  const params = new URLSearchParams({ vpn_type: vpnType })
  if (agentId) params.set('agent_id', agentId)
  return apiRequest(`/api/v1/overlay/available-exits?${params}`)
}

/**
 * Bulk assign exits to a provider interface
 * @param {number} interfaceId - Provider interface ID
 * @param {string} interfaceVpnType - 'wireguard' or 'openvpn'
 * @param {Array<{exitId: string, exitVpnType: string, priority?: number, weight?: number}>} exits
 * @returns {Promise<{success: boolean, created: number, errors: Array}>}
 */
export async function bulkAssignExits(interfaceId, interfaceVpnType, exits) {
  const results = {
    success: true,
    created: 0,
    errors: []
  }

  for (const exit of exits) {
    try {
      await createExitAssignment({
        interface_id: interfaceId,
        interface_vpn_type: interfaceVpnType,
        exit_id: exit.exitId,
        exit_vpn_type: exit.exitVpnType,
        priority: exit.priority || 100,
        weight: exit.weight || 100,
        enabled: true
      })
      results.created++
    } catch (error) {
      results.errors.push({
        exitId: exit.exitId,
        exitVpnType: exit.exitVpnType,
        error: error.message
      })
      results.success = false
    }
  }

  return results
}

/**
 * Get statistics for exit assignments
 * @param {number} interfaceId - Provider interface ID
 * @param {string} vpnType - 'wireguard' or 'openvpn'
 * @returns {Promise<{total: number, enabled: number, healthy: number}>}
 */
export async function getAssignmentStats(interfaceId, vpnType) {
  const params = new URLSearchParams({
    interface_id: interfaceId,
    interface_vpn_type: vpnType
  })
  return apiRequest(`/api/v1/overlay/interface-exits/stats?${params}`)
}
