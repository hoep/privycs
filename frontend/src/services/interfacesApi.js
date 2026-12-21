import { apiRequest } from '../config/api'

/**
 * Get all interfaces with optional filtering
 * @param {Object} params - Query parameters (agent_id, type, status)
 * @returns {Promise} Interface list
 */
export const getInterfaces = async (params = {}) => {
  return await apiRequest('/api/v1/interfaces', { method: 'GET', params })
}

/**
 * Get single interface by ID with peers
 * @param {string} id - Interface ID
 * @returns {Promise} Interface details
 */
export const getInterface = async (id) => {
  return await apiRequest(`/api/v1/interfaces/${id}`, { method: 'GET' })
}

/**
 * Create new interface with Role+Mode configuration
 * @param {Object} data - Interface configuration
 * @param {string} data.agent_id - Agent ID
 * @param {string} data.interface_name - Interface name (e.g., wg0)
 * @param {string} data.interface_role - Role: server, routing, overlay
 * @param {string} data.interface_mode - Mode: server, client, hybrid
 * @param {number} data.listen_port - Listen port (0 for client mode)
 * @param {string[]} data.address - IP addresses with CIDR
 * @param {string[]} data.dns - DNS servers (optional)
 * @param {number} data.mtu - MTU (optional, default 1420)
 * @param {Object} data.nat_config - NAT configuration
 * @param {Array} data.peers - Peer configurations (optional)
 * @returns {Promise} Creation result
 */
export const createInterface = async (data) => {
  return await apiRequest('/api/v1/interfaces', {
    method: 'POST',
    data
  })
}

/**
 * Update existing interface
 * @param {string} id - Interface ID
 * @param {Object} data - Updated interface configuration
 * @returns {Promise} Update result
 */
/**
 * Rename a WireGuard/AmneziaWG interface when the edit form changed its name.
 * The rename runs on the site and moves every reference; the normal update
 * (PUT) refuses a changed name. No-op when the name is unchanged.
 * @returns {Promise<boolean>} true when a rename was done
 */
export const renameInterfaceIfChanged = async (id, oldName, newName) => {
  const next = (newName || '').trim()
  if (!next || next === oldName) return false
  await apiRequest(`/api/v1/interfaces/${id}/rename`, {
    method: 'POST',
    data: { new_name: next }
  })
  return true
}

export const updateInterface = async (id, data) => {
  return await apiRequest(`/api/v1/interfaces/${id}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete interface
 * @param {string} id - Interface ID
 * @returns {Promise} Deletion result
 */
export const deleteInterface = async (id) => {
  return await apiRequest(`/api/v1/interfaces/${id}`, { method: 'DELETE' })
}

/**
 * Start interface
 * @param {string} id - Interface ID
 * @returns {Promise} Start result
 */
export const startInterface = async (id) => {
  return await apiRequest(`/api/v1/interfaces/${id}/start`, { method: 'POST' })
}

/**
 * Stop interface
 * @param {string} id - Interface ID
 * @returns {Promise} Stop result
 */
export const stopInterface = async (id) => {
  return await apiRequest(`/api/v1/interfaces/${id}/stop`, { method: 'POST' })
}

/**
 * Restart interface
 * @param {string} id - Interface ID
 * @returns {Promise} Restart result
 */
export const restartInterface = async (id) => {
  return await apiRequest(`/api/v1/interfaces/${id}/restart`, { method: 'POST' })
}

/**
 * Fetch a fresh AmneziaWG recommended-values set (Jc/Jmin/Jmax + S1-S4 +
 * randomised H1-H4 + optional I1 mimicry). Stateless on the server; every
 * call returns a new H1-H4 quadruple so an operator who clicks "Generate
 * Recommended" twice gets a distinct fingerprint.
 *
 * @param {string} [profile='default'] — 'default' for ISP-level blocking
 *   (Jc=7/Jmin=16/Jmax=80, I1-I5 empty), or 'aggressive' for active-DPI
 *   environments (Russia TSPU, China GFW, Iran — Jc=15/Jmin=40/Jmax=500,
 *   max padding, I1 TLS-Hello mimicry).
 * @returns {Promise<{success: boolean, profile: string, obfuscation_config: object}>}
 */
export const getRecommendedObfuscation = async (profile = 'default') => {
  const qs = profile === 'aggressive' ? '?profile=aggressive' : ''
  return await apiRequest('/api/v1/wireguard/amneziawg/recommended' + qs, { method: 'GET' })
}

export default {
  getInterfaces,
  getInterface,
  createInterface,
  updateInterface,
  deleteInterface,
  startInterface,
  stopInterface,
  restartInterface,
  getRecommendedObfuscation
}
