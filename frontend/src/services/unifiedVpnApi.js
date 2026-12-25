import { tr } from '@/i18n'
import { apiRequest } from '../config/api'

/**
 * ============================================================================
 * UNIFIED VPN API SERVICE
 * ============================================================================
 * Protocol-agnostic VPN interface and connection management.
 * This service provides a unified API for WireGuard, OpenVPN, and IPSec.
 * Reference: Unified_Architecture.md
 * ============================================================================
 */

// ============================================================================
// INTERFACE OPERATIONS
// ============================================================================

/**
 * List all VPN interfaces across all protocols
 * @param {Object} params - Query parameters
 * @param {string} [params.protocol] - Filter by protocol (wireguard, openvpn, ipsec)
 * @param {string} [params.agent_id] - Filter by agent ID
 * @param {string} [params.role] - Filter by role (server, client, routing, overlay)
 * @param {string} [params.status] - Filter by status (active, inactive)
 * @param {string} [params.search] - Search by name
 * @param {number} [params.page] - Page number (default: 1)
 * @param {number} [params.page_size] - Items per page (default: 20)
 * @returns {Promise<Object>} Paginated interface list
 */
export const listInterfaces = async (params = {}) => {
  return await apiRequest('/api/v1/vpn/interfaces', { method: 'GET', params })
}

/**
 * Get interface statistics
 * @returns {Promise<Object>} Aggregate statistics for all VPN interfaces
 */
export const getInterfaceStats = async () => {
  return await apiRequest('/api/v1/vpn/interfaces/stats', { method: 'GET' })
}

/**
 * Get single interface by protocol and ID
 * @param {string} protocol - Protocol type (wireguard, openvpn, ipsec)
 * @param {number} id - Interface ID
 * @returns {Promise<Object>} Interface details
 */
export const getInterface = async (protocol, id) => {
  return await apiRequest(`/api/v1/vpn/interfaces/${protocol}/${id}`, { method: 'GET' })
}

/**
 * Create new VPN interface
 * @param {Object} data - Interface configuration
 * @param {string} data.protocol - Protocol (wireguard, openvpn, ipsec)
 * @param {string} data.agent_id - Target agent ID
 * @param {string} data.interface_name - Interface name
 * @param {string} data.interface_role - Role (server, client, routing, overlay)
 * @param {string} data.interface_mode - Mode (server, client, hybrid)
 * @param {number} data.listen_port - Listen port
 * @param {boolean} [data.autostart] - Enable autostart
 * @param {Object} [data.protocol_config] - Protocol-specific configuration
 * @returns {Promise<Object>} Creation result
 */
export const createInterface = async (data) => {
  return await apiRequest('/api/v1/vpn/interfaces', {
    method: 'POST',
    data
  })
}

/**
 * Update existing interface
 * @param {string} protocol - Protocol type
 * @param {number} id - Interface ID
 * @param {Object} data - Updated configuration
 * @returns {Promise<Object>} Update result
 */
export const updateInterface = async (protocol, id, data) => {
  return await apiRequest(`/api/v1/vpn/interfaces/${protocol}/${id}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete interface
 * @param {string} protocol - Protocol type
 * @param {number} id - Interface ID
 * @param {{force?: boolean}} [options] - force: remove from the console even if the site is offline
 * @returns {Promise<Object>} Deletion result
 */
export const deleteInterface = async (protocol, id, { force = false } = {}) => {
  return await apiRequest(`/api/v1/vpn/interfaces/${protocol}/${id}${force ? '?force=true' : ''}`, { method: 'DELETE' })
}

/**
 * Start interface
 * @param {string} protocol - Protocol type
 * @param {number} id - Interface ID
 * @returns {Promise<Object>} Start result
 */
export const startInterface = async (protocol, id) => {
  return await apiRequest(`/api/v1/vpn/interfaces/${protocol}/${id}/start`, { method: 'POST' })
}

/**
 * Stop interface
 * @param {string} protocol - Protocol type
 * @param {number} id - Interface ID
 * @returns {Promise<Object>} Stop result
 */
export const stopInterface = async (protocol, id) => {
  return await apiRequest(`/api/v1/vpn/interfaces/${protocol}/${id}/stop`, { method: 'POST' })
}

/**
 * Restart interface
 * @param {string} protocol - Protocol type
 * @param {number} id - Interface ID
 * @returns {Promise<Object>} Restart result
 */
export const restartInterface = async (protocol, id) => {
  return await apiRequest(`/api/v1/vpn/interfaces/${protocol}/${id}/restart`, { method: 'POST' })
}

/**
 * Get interface status
 * @param {string} protocol - Protocol type
 * @param {number} id - Interface ID
 * @returns {Promise<Object>} Interface status
 */
export const getInterfaceStatus = async (protocol, id) => {
  return await apiRequest(`/api/v1/vpn/interfaces/${protocol}/${id}/status`, { method: 'GET' })
}

/**
 * Set interface autostart
 * @param {string} protocol - Protocol type
 * @param {number} id - Interface ID
 * @param {boolean} autostart - Enable/disable autostart
 * @returns {Promise<Object>} Update result
 */
export const setInterfaceAutostart = async (protocol, id, autostart) => {
  return await apiRequest(`/api/v1/vpn/interfaces/${protocol}/${id}/autostart`, {
    method: 'PUT',
    data: { autostart }
  })
}

// ============================================================================
// CONNECTION OPERATIONS
// ============================================================================

/**
 * List all VPN connections across all protocols
 * @param {Object} params - Query parameters
 * @param {string} [params.protocol] - Filter by protocol
 * @param {number} [params.interface_id] - Filter by interface ID
 * @param {string} [params.agent_id] - Filter by agent ID
 * @param {boolean} [params.is_connected] - Filter by connection status
 * @param {string} [params.search] - Search by name
 * @param {number} [params.page] - Page number
 * @param {number} [params.page_size] - Items per page
 * @returns {Promise<Object>} Paginated connection list
 */
export const listConnections = async (params = {}) => {
  return await apiRequest('/api/v1/vpn/connections', { method: 'GET', params })
}

/**
 * Get today's most active clients and interfaces across all protocols.
 * Ranked by bytes transferred since local midnight.
 * @param {number} [limit=7] - Max rows per list (clients, interfaces)
 * @returns {Promise<Object>} { clients: [...], interfaces: [...], period, since }
 */
export const getTopTalkers = async (limit = 7) => {
  return await apiRequest('/api/v1/vpn/top-talkers', { method: 'GET', params: { limit } })
}

/**
 * Get connections for a specific interface
 * @param {string} protocol - Protocol type
 * @param {number} interfaceId - Interface ID
 * @returns {Promise<Object>} Connection list for interface
 */
export const getInterfaceConnections = async (protocol, interfaceId) => {
  return await apiRequest(`/api/v1/vpn/interfaces/${protocol}/${interfaceId}/connections`, { method: 'GET' })
}

/**
 * Get single connection by protocol and ID
 * @param {string} protocol - Protocol type
 * @param {number} id - Connection ID
 * @returns {Promise<Object>} Connection details
 */
export const getConnection = async (protocol, id) => {
  return await apiRequest(`/api/v1/vpn/connections/${protocol}/${id}`, { method: 'GET' })
}

/**
 * Create new connection for an interface
 * @param {string} protocol - Protocol type
 * @param {number} interfaceId - Interface ID
 * @param {Object} data - Connection configuration
 * @param {string} data.connection_name - Connection name
 * @param {string} [data.public_key] - WireGuard public key
 * @param {string} [data.allowed_ips] - WireGuard allowed IPs
 * @param {string} [data.endpoint] - Endpoint address
 * @param {number} [data.persistent_keepalive] - Keepalive interval
 * @param {boolean} [data.generate_certificate] - OpenVPN: generate certificate
 * @param {Object} [data.protocol_config] - Protocol-specific configuration
 * @returns {Promise<Object>} Creation result
 */
export const createConnection = async (protocol, interfaceId, data) => {
  return await apiRequest(`/api/v1/vpn/interfaces/${protocol}/${interfaceId}/connections`, {
    method: 'POST',
    data
  })
}

/**
 * Update existing connection
 * @param {string} protocol - Protocol type
 * @param {number} id - Connection ID
 * @param {Object} data - Updated configuration
 * @returns {Promise<Object>} Update result
 */
export const updateConnection = async (protocol, id, data) => {
  return await apiRequest(`/api/v1/vpn/connections/${protocol}/${id}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete connection
 * @param {string} protocol - Protocol type
 * @param {number} id - Connection ID
 * @returns {Promise<Object>} Deletion result
 */
export const deleteConnection = async (protocol, id) => {
  return await apiRequest(`/api/v1/vpn/connections/${protocol}/${id}`, { method: 'DELETE' })
}

/**
 * Disconnect active connection (OpenVPN only)
 * @param {string} protocol - Protocol type (must be 'openvpn')
 * @param {number} id - Connection ID
 * @returns {Promise<Object>} Disconnect result
 */
export const disconnectConnection = async (protocol, id) => {
  return await apiRequest(`/api/v1/vpn/connections/${protocol}/${id}/disconnect`, { method: 'POST' })
}

/**
 * Download connection configuration file
 * @param {string} protocol - Protocol type
 * @param {number} id - Connection ID
 * @returns {Promise<Blob>} Configuration file content
 */
export const downloadConnectionConfig = async (protocol, id) => {
  return await apiRequest(`/api/v1/vpn/connections/${protocol}/${id}/config`, {
    method: 'GET',
    responseType: 'blob'
  })
}

// ============================================================================
// PROTOCOL-SPECIFIC HELPERS
// ============================================================================

/**
 * Generate WireGuard key pair
 * @returns {Promise<Object>} Generated key pair
 */
export const generateWireGuardKeyPair = async () => {
  return await apiRequest('/api/v1/vpn/protocols/wireguard/keypair', { method: 'POST' })
}

/**
 * List OpenVPN Certificate Authorities
 * @returns {Promise<Object>} CA list
 */
export const listOpenVPNCAs = async () => {
  return await apiRequest('/api/v1/vpn/protocols/openvpn/cas', { method: 'GET' })
}

/**
 * Create OpenVPN Certificate Authority
 * @param {Object} data - CA configuration
 * @returns {Promise<Object>} Created CA
 */
export const createOpenVPNCA = async (data) => {
  return await apiRequest('/api/v1/vpn/protocols/openvpn/cas', {
    method: 'POST',
    data
  })
}

// ============================================================================
// EXIT POINT OPERATIONS
// ============================================================================

/**
 * List all VPN exit points across all protocols
 * @param {Object} params - Query parameters
 * @param {string} [params.protocol] - Filter by protocol (wireguard, openvpn)
 * @param {number} [params.interface_id] - Filter by interface ID
 * @param {string} [params.health_status] - Filter by health status
 * @param {string} [params.country_code] - Filter by country code
 * @param {string} [params.search] - Search by name
 * @param {number} [params.page] - Page number
 * @param {number} [params.page_size] - Items per page
 * @returns {Promise<Object>} Paginated exit point list
 */
export const listExitPoints = async (params = {}) => {
  return await apiRequest('/api/v1/vpn/exits', { method: 'GET', params })
}

/**
 * Get exit point statistics
 * @returns {Promise<Object>} Aggregate statistics for all exit points
 */
export const getExitPointStats = async () => {
  return await apiRequest('/api/v1/vpn/exits/stats', { method: 'GET' })
}

/**
 * Get single exit point by protocol and ID
 * @param {string} protocol - Protocol type (wireguard, openvpn)
 * @param {string} id - Exit point ID
 * @returns {Promise<Object>} Exit point details
 */
export const getExitPoint = async (protocol, id) => {
  return await apiRequest(`/api/v1/vpn/exits/${protocol}/${id}`, { method: 'GET' })
}

/**
 * Get exit points for a specific provider interface
 * @param {string} protocol - Protocol type
 * @param {number} interfaceId - Interface ID
 * @returns {Promise<Object>} Exit point list for interface
 */
export const getInterfaceExitPoints = async (protocol, interfaceId) => {
  return await apiRequest(`/api/v1/vpn/interfaces/${protocol}/${interfaceId}/exits`, { method: 'GET' })
}

// ============================================================================
// UTILITY FUNCTIONS
// ============================================================================

/**
 * Get protocol display name
 * @param {string} protocol - Protocol identifier
 * @returns {string} Human-readable protocol name
 */
export const getProtocolDisplayName = (protocol) => {
  const names = {
    wireguard: tr('WireGuard'),
    openvpn: tr('OpenVPN'),
    ipsec: tr('IPSec')
  }
  return names[protocol] || protocol
}

/**
 * Get protocol icon class
 * @param {string} protocol - Protocol identifier
 * @returns {string} Icon class name
 */
export const getProtocolIcon = (protocol) => {
  const icons = {
    wireguard: 'ShieldCheckIcon',
    openvpn: 'LockClosedIcon',
    ipsec: 'KeyIcon'
  }
  return icons[protocol] || 'GlobeAltIcon'
}

/**
 * Format transfer bytes for display
 * @param {number} bytes - Bytes value
 * @returns {string} Formatted string (e.g., "1.5 GB")
 */
export const formatTransferBytes = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// Default export with all functions
export default {
  // Interface operations
  listInterfaces,
  getInterfaceStats,
  getInterface,
  createInterface,
  updateInterface,
  deleteInterface,
  startInterface,
  stopInterface,
  restartInterface,
  getInterfaceStatus,
  setInterfaceAutostart,

  // Connection operations
  listConnections,
  getTopTalkers,
  getInterfaceConnections,
  getConnection,
  createConnection,
  updateConnection,
  deleteConnection,
  disconnectConnection,
  downloadConnectionConfig,

  // Exit point operations
  listExitPoints,
  getExitPointStats,
  getExitPoint,
  getInterfaceExitPoints,

  // Protocol-specific
  generateWireGuardKeyPair,
  listOpenVPNCAs,
  createOpenVPNCA,

  // Utilities
  getProtocolDisplayName,
  getProtocolIcon,
  formatTransferBytes
}
