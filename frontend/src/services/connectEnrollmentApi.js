import { apiRequest } from '../config/api'

/**
 * Connect Enrollment API
 * Manages enrollment tokens for privycs-connect clients
 */

/**
 * Get all enrollment tokens
 * @param {number} [interfaceId] - Optional filter by interface ID
 * @returns {Promise<Array>} List of enrollment tokens
 */
export const getEnrollmentTokens = async (interfaceId) => {
  const params = interfaceId ? `?interface_id=${interfaceId}` : ''
  return await apiRequest(`/api/v1/connect/enrollment-tokens${params}`, { method: 'GET' })
}

/**
 * Create a new enrollment token
 * @param {Object} data - Token configuration
 * @param {string} data.label - Display label
 * @param {number} data.interface_id - WireGuard interface ID
 * @param {string} [data.peer_type] - Peer type (default: connect_client)
 * @param {string} [data.tunnel_type] - full or split (default: full)
 * @param {string} [data.server_networks] - Comma-separated networks for split tunnel
 * @param {string} [data.dns_override] - Custom DNS for this token
 * @param {number} [data.expires_in_hours] - Token validity in hours (default: 24)
 * @param {number} [data.max_uses] - Max enrollment uses (default: 1)
 * @returns {Promise<Object>} Created token with plaintext token value
 */
export const createEnrollmentToken = async (data) => {
  return await apiRequest('/api/v1/connect/enrollment-tokens', {
    method: 'POST',
    body: JSON.stringify(data)
  })
}

/**
 * Revoke an enrollment token
 * @param {number} id - Token ID
 * @returns {Promise<void>}
 */
export const revokeEnrollmentToken = async (id) => {
  return await apiRequest(`/api/v1/connect/enrollment-tokens/${id}`, {
    method: 'DELETE'
  })
}

/**
 * Permanently delete an enrollment token
 * @param {number} id - Token ID
 * @returns {Promise<void>}
 */
export const deleteEnrollmentToken = async (id) => {
  return await apiRequest(`/api/v1/connect/enrollment-tokens/${id}?permanent=true`, {
    method: 'DELETE'
  })
}
