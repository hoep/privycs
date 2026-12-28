import { apiRequest } from '@/config/api'

/**
 * Shield API Service
 * Handles Active Shields (Overlay Client Connections) API calls
 */

/**
 * Get all active shield connections
 * @param {Object} filters - Optional filters (interface, policy, latency)
 * @returns {Promise<Array>} Active shield connections with geo data
 */
export async function getActiveShields(filters = {}) {
  const params = new URLSearchParams()

  if (filters.interface) params.append('interface', filters.interface)
  if (filters.policy) params.append('policy', filters.policy)
  if (filters.min_latency) params.append('min_latency', filters.min_latency)
  if (filters.max_latency) params.append('max_latency', filters.max_latency)

  const queryString = params.toString()
  const url = `/api/v1/vpn/overlay/active-shields${queryString ? `?${queryString}` : ''}`

  return apiRequest(url, { method: 'GET' })
}

/**
 * Get shield statistics
 * @returns {Promise<Object>} Shield statistics (total, by policy, latency distribution)
 */
export async function getShieldStats() {
  return apiRequest('/api/v1/vpn/overlay/shield-stats', { method: 'GET' })
}

/**
 * Get available exit points for routing
 * @param {number} peerId - Optional peer ID to filter by routing policy
 * @param {string} clientProtocol - wireguard, openvpn or ipsec
 * @returns {Promise<Array>} Available exit points with geo data
 */
export async function getExitPoints(peerId = null, clientProtocol = 'wireguard') {
  const url = peerId
    ? `/api/v1/vpn/overlay/exit-points?peer_id=${peerId}&client_protocol=${encodeURIComponent(clientProtocol)}`
    : '/api/v1/vpn/overlay/exit-points'
  return apiRequest(url, { method: 'GET' })
}

/**
 * Get details for a specific shield connection
 * @param {string} peerId - Peer ID (public key)
 * @returns {Promise<Object>} Shield connection details
 */
export async function getShieldDetail(peerId) {
  return apiRequest(`/api/v1/vpn/overlay/shields/${encodeURIComponent(peerId)}`, {
    method: 'GET'
  })
}

/**
 * Change exit point for a shield connection
 * @param {number} peerId - Client ID, unique only within its protocol
 * @param {number} exitPeerId - New exit peer ID
 * @param {string} clientProtocol - wireguard, openvpn or ipsec
 * @returns {Promise<Object>} Updated shield connection
 */
export async function changeExitPoint(peerId, exitPeerId, clientProtocol) {
  return apiRequest(`/api/v1/vpn/overlay/shields/${encodeURIComponent(peerId)}/change-exit?client_protocol=${encodeURIComponent(clientProtocol)}`, {
    method: 'POST',
    body: JSON.stringify({
      new_exit_peer_id: exitPeerId,
      reason: 'manual'
    })
  })
}
