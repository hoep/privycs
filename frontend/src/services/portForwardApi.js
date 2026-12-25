import { tr } from '@/i18n'
import { apiRequest } from '@/config/api'

/**
 * Port Forward API Service
 * Manages inbound port-forwards ("Published Services") on a relay agent.
 * REST base: /api/v1/routing/agents/{agentId}/port-forwards
 * (GET list, POST create, PUT {id}, PATCH {id}/enabled, DELETE {id})
 */

const base = (agentId) => `/api/v1/routing/agents/${agentId}/port-forwards`

/**
 * List all port-forwards for a relay agent.
 * @param {string} agentId - Relay agent ID
 * @returns {Promise<Array>} List of port-forwards
 */
export const listPortForwards = async (agentId) => {
  return await apiRequest(base(agentId), { method: 'GET' })
}

/**
 * Create a new port-forward on a relay agent.
 * @param {string} agentId - Relay agent ID
 * @param {object} forward - Port-forward definition (protocol, listen_port,
 *   listen_family, source_cidr, target_kind, target_ref, dest_ip, dest_port,
 *   wg_interface, preserve_source, description, enabled)
 * @returns {Promise<object>} Created port-forward
 */
export const createPortForward = async (agentId, forward) => {
  return await apiRequest(base(agentId), {
    method: 'POST',
    data: forward
  })
}

/**
 * Update an existing port-forward.
 * @param {string} agentId - Relay agent ID
 * @param {number} id - Port-forward ID
 * @param {object} forward - Updated port-forward fields
 * @returns {Promise<object>} Updated port-forward
 */
export const updatePortForward = async (agentId, id, forward) => {
  return await apiRequest(`${base(agentId)}/${id}`, {
    method: 'PUT',
    data: forward
  })
}

/**
 * Enable or disable a port-forward (triggers a resync push to the agent).
 * @param {string} agentId - Relay agent ID
 * @param {number} id - Port-forward ID
 * @param {boolean} enabled - Desired enabled state
 * @returns {Promise<object>} Result
 */
export const setPortForwardEnabled = async (agentId, id, enabled) => {
  return await apiRequest(`${base(agentId)}/${id}/enabled`, {
    method: 'PATCH',
    data: { enabled }
  })
}

/**
 * Delete a port-forward.
 * @param {string} agentId - Relay agent ID
 * @param {number} id - Port-forward ID
 * @returns {Promise<object>} Deletion result
 */
export const deletePortForward = async (agentId, id) => {
  return await apiRequest(`${base(agentId)}/${id}`, {
    method: 'DELETE'
  })
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

/**
 * Protocol options for the AppListbox protocol select.
 */
export const protocolOptions = [
  { value: 'tcp', label: tr('TCP') },
  { value: 'udp', label: tr('UDP') }
]

/**
 * Listen-family options for the AppListbox listen-family select.
 */
export const listenFamilyOptions = [
  { value: 'v4', label: 'IPv4' },
  { value: 'v6', label: 'IPv6' },
  { value: 'both', label: 'IPv4 + IPv6' }
]

/**
 * Human-readable label for a listen family code.
 * @param {string} family - v4 | v6 | both
 * @returns {string} Display label
 */
export const getListenFamilyName = (family) => {
  const names = { v4: 'IPv4', v6: 'IPv6', both: 'IPv4 + IPv6' }
  return names[family] || family
}

export default {
  listPortForwards,
  createPortForward,
  updatePortForward,
  setPortForwardEnabled,
  deletePortForward,
  protocolOptions,
  listenFamilyOptions,
  getListenFamilyName
}
