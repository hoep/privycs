/**
 * OpenVPN API Service
 * Handles all API calls for OpenVPN interface, client, and PKI management
 *
 * CLAUDE.md Compliance:
 * - All endpoints require JWT authentication (handled by apiRequest)
 * - Comprehensive error handling
 * - Input validation
 * - NO hardcoded values
 * - Gateway-only database access (Agent via WebSocket)
 */

import { tr } from '@/i18n'
import { apiRequest } from '@/config/api'

const API_BASE = '/api/v1/openvpn'

// ============================================================================
// INTERFACE MANAGEMENT
// ============================================================================

/**
 * Get all OpenVPN interfaces with optional filtering
 * @param {Object} params - Query parameters
 * @param {string} [params.agent_id] - Filter by agent ID
 * @param {string} [params.status] - Filter by status (active, inactive, error, starting, stopping)
 * @param {string} [params.type] - Filter by type (server, client, p2p)
 * @param {number} [params.limit] - Pagination limit
 * @param {number} [params.offset] - Pagination offset
 * @returns {Promise<Object>} Interface list with total count
 * @example
 * {
 *   status: "success",
 *   data: {
 *     interfaces: [...],
 *     total: 10
 *   }
 * }
 */
export async function getOpenVPNInterfaces(params = {}) {
  return await apiRequest(`${API_BASE}/interfaces`, {
    method: 'GET',
    params
  })
}

/**
 * Get single OpenVPN interface by ID with clients and statistics
 * @param {string} id - Interface ID
 * @returns {Promise<Object>} Interface details
 */
export async function getOpenVPNInterface(id) {
  if (!id) {
    throw new Error(tr('Interface ID is required'))
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}`, {
    method: 'GET'
  })
}

/**
 * Create new OpenVPN interface
 * @param {Object} data - Interface configuration
 * @param {string} data.agent_id - Agent ID
 * @param {string} data.interface_name - Interface name (e.g., vpn0)
 * @param {string} data.interface_type - Type: server, client, p2p
 * @param {string} data.interface_role - Role: vpn_server, vpn_client, site_to_site
 * @param {string} data.interface_mode - Mode: tun, tap
 * @param {string} [data.listen_address] - Listen address (default: 0.0.0.0)
 * @param {number} data.listen_port - Listen port (e.g., 1194)
 * @param {string} [data.protocol] - Protocol: udp, tcp, udp6, tcp6 (default: udp)
 * @param {string} [data.device_type] - Device: tun, tap (default: tun)
 * @param {string} [data.topology] - Topology: subnet, p2p, net30 (default: subnet)
 * @param {string} [data.server_network] - Server network CIDR (e.g., 10.8.0.0/24)
 * @param {string} [data.server_network_ipv6] - IPv6 server network
 * @param {string[]} [data.push_routes] - Routes to push to clients
 * @param {string[]} [data.push_dns] - DNS servers to push
 * @param {number} [data.ca_id] - Certificate Authority ID
 * @param {string} [data.cipher] - Cipher (default: AES-256-GCM)
 * @param {string} [data.auth_digest] - Auth digest (default: SHA256)
 * @param {string} [data.tls_version_min] - Minimum TLS version (default: 1.2)
 * @param {number} [data.keepalive_interval] - Keepalive interval in seconds (default: 10)
 * @param {number} [data.keepalive_timeout] - Keepalive timeout in seconds (default: 120)
 * @param {number} [data.max_clients] - Maximum clients (default: 100)
 * @param {boolean} [data.duplicate_cn] - Allow duplicate CN (default: false)
 * @param {number} [data.log_verbosity] - Log verbosity 0-11 (default: 3)
 * @param {boolean} [data.autostart] - Start on boot (default: false)
 * @returns {Promise<Object>} Created interface
 */
export async function createOpenVPNInterface(data) {
  if (!data.agent_id) {
    throw new Error(tr('Agent ID is required'))
  }

  if (!data.interface_name) {
    throw new Error(tr('Interface name is required'))
  }

  // Listen port is only required for server and hybrid modes
  const isClientMode = data.interface_mode === 'client'
  if (!isClientMode && !data.listen_port) {
    throw new Error(tr('Listen port is required for server and hybrid modes'))
  }

  // Validate listen_port range if provided
  if (data.listen_port) {
    const port = parseInt(data.listen_port, 10)
    if (port < 1 || port > 65535) {
      throw new Error(tr('Listen port must be between 1 and 65535'))
    }
  }

  return await apiRequest(`${API_BASE}/interfaces`, {
    method: 'POST',
    data
  })
}

/**
 * Update existing OpenVPN interface
 * @param {string} id - Interface ID
 * @param {Object} data - Updated configuration (partial)
 * @returns {Promise<Object>} Updated interface
 */
export async function updateOpenVPNInterface(id, data) {
  if (!id) {
    throw new Error(tr('Interface ID is required'))
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete OpenVPN interface
 * @param {string} id - Interface ID
 * @returns {Promise<Object>} Deletion result
 */
export async function deleteOpenVPNInterface(id, { force = false } = {}) {
  if (!id) {
    throw new Error(tr('Interface ID is required'))
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}${force ? '?force=true' : ''}`, {
    method: 'DELETE'
  })
}

// ============================================================================
// INTERFACE CONTROL
// ============================================================================

/**
 * Start OpenVPN interface
 * @param {string} id - Interface ID
 * @returns {Promise<Object>} Start result with PID
 */
export async function startOpenVPNInterface(id) {
  if (!id) {
    throw new Error(tr('Interface ID is required'))
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}/start`, {
    method: 'POST'
  })
}

/**
 * Stop OpenVPN interface
 * @param {string} id - Interface ID
 * @returns {Promise<Object>} Stop result
 */
export async function stopOpenVPNInterface(id) {
  if (!id) {
    throw new Error(tr('Interface ID is required'))
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}/stop`, {
    method: 'POST'
  })
}

/**
 * Restart OpenVPN interface
 * @param {string} id - Interface ID
 * @returns {Promise<Object>} Restart result with new PID
 */
export async function restartOpenVPNInterface(id) {
  if (!id) {
    throw new Error(tr('Interface ID is required'))
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}/restart`, {
    method: 'POST'
  })
}

/**
 * Reload OpenVPN interface configuration (SIGHUP)
 * @param {string} id - Interface ID
 * @returns {Promise<Object>} Reload result
 */
export async function reloadOpenVPNInterface(id) {
  if (!id) {
    throw new Error(tr('Interface ID is required'))
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}/reload`, {
    method: 'POST'
  })
}

/**
 * Get real-time OpenVPN interface status from agent
 * @param {string} id - Interface ID
 * @returns {Promise<Object>} Interface status with connected clients
 */
export async function getOpenVPNInterfaceStatus(id) {
  if (!id) {
    throw new Error(tr('Interface ID is required'))
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}/status`, {
    method: 'GET'
  })
}

/**
 * Set OpenVPN interface autostart configuration
 * @param {string} id - Interface ID
 * @param {boolean} autostart - Enable/disable autostart
 * @returns {Promise<Object>} Update result
 */
export async function setOpenVPNAutostart(id, autostart) {
  if (!id) {
    throw new Error(tr('Interface ID is required'))
  }

  if (typeof autostart !== 'boolean') {
    throw new Error(tr('Autostart must be a boolean value'))
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}/autostart`, {
    method: 'PUT',
    data: { autostart }
  })
}

// ============================================================================
// CLIENT MANAGEMENT
// ============================================================================

/**
 * Get all OpenVPN clients with optional filtering
 * @param {Object} params - Query parameters
 * @param {string} [params.interface_id] - Filter by interface ID
 * @param {string} [params.user_id] - Filter by user ID
 * @param {boolean} [params.is_connected] - Filter by connection status
 * @param {number} [params.limit] - Pagination limit
 * @param {number} [params.offset] - Pagination offset
 * @returns {Promise<Object>} Client list with total count
 */
export async function getOpenVPNClients(params = {}) {
  return await apiRequest(`${API_BASE}/clients`, {
    method: 'GET',
    params
  })
}

/**
 * Get single OpenVPN client by ID
 * @param {string} id - Client ID
 * @returns {Promise<Object>} Client details
 */
export async function getOpenVPNClient(id) {
  if (!id) {
    throw new Error(tr('Client ID is required'))
  }

  return await apiRequest(`${API_BASE}/clients/${id}`, {
    method: 'GET'
  })
}

/**
 * Create new OpenVPN client with certificate generation
 * @param {string} interfaceId - Interface ID
 * @param {Object} data - Client configuration
 * @param {string} data.client_name - Client name (used as CN)
 * @param {string} [data.client_type] - Client type: user, device, service (default: user)
 * @param {string} [data.user_id] - User ID to associate client with
 * @param {string} [data.assigned_ip] - Static IP assignment (e.g., 10.8.0.100)
 * @param {string[]} [data.push_routes] - Client-specific routes to push
 * @param {string[]} [data.iroute] - Networks accessible via this client
 * @param {string} [data.ccd_config] - Raw CCD configuration
 * @returns {Promise<Object>} Created client with certificate
 */
export async function createOpenVPNClient(interfaceId, data) {
  if (!interfaceId) {
    throw new Error(tr('Interface ID is required'))
  }

  if (!data.client_name) {
    throw new Error(tr('Client name is required'))
  }

  // Validate client_name (no special characters except dash, underscore, dot)
  if (!/^[a-zA-Z0-9._-]+$/.test(data.client_name)) {
    throw new Error(tr('Client name can only contain letters, numbers, dots, dashes, and underscores'))
  }

  return await apiRequest(`${API_BASE}/interfaces/${interfaceId}/clients`, {
    method: 'POST',
    data
  })
}

/**
 * Update OpenVPN client configuration
 * @param {string} id - Client ID
 * @param {Object} data - Updated configuration (partial)
 * @param {string} [data.assigned_ip] - Static IP assignment
 * @param {string[]} [data.push_routes] - Client-specific routes
 * @param {string[]} [data.iroute] - Networks accessible via client
 * @param {string} [data.ccd_config] - Raw CCD configuration
 * @returns {Promise<Object>} Updated client
 */
export async function updateOpenVPNClient(id, data) {
  if (!id) {
    throw new Error(tr('Client ID is required'))
  }

  return await apiRequest(`${API_BASE}/clients/${id}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete OpenVPN client and revoke certificate
 * @param {string} id - Client ID
 * @returns {Promise<Object>} Deletion result
 */
export async function deleteOpenVPNClient(id) {
  if (!id) {
    throw new Error(tr('Client ID is required'))
  }

  return await apiRequest(`${API_BASE}/clients/${id}`, {
    method: 'DELETE'
  })
}

/**
 * Disconnect OpenVPN client (kill active session)
 * @param {string} id - Client ID
 * @returns {Promise<Object>} Disconnect result
 */
export async function disconnectOpenVPNClient(id) {
  if (!id) {
    throw new Error(tr('Client ID is required'))
  }

  return await apiRequest(`${API_BASE}/clients/${id}/disconnect`, {
    method: 'POST'
  })
}

/**
 * Regenerate OpenVPN client certificate
 * @param {string} id - Client ID
 * @returns {Promise<Object>} New certificate data
 */
export async function regenerateOpenVPNClientCert(id) {
  if (!id) {
    throw new Error(tr('Client ID is required'))
  }

  return await apiRequest(`${API_BASE}/clients/${id}/regenerate-cert`, {
    method: 'POST'
  })
}

/**
 * Revoke OpenVPN client certificate
 * @param {string} id - Client ID
 * @returns {Promise<Object>} Revocation result with updated CRL
 */
export async function revokeOpenVPNClientCert(id) {
  if (!id) {
    throw new Error(tr('Client ID is required'))
  }

  return await apiRequest(`${API_BASE}/clients/${id}/revoke`, {
    method: 'POST'
  })
}

// ============================================================================
// CLIENT CONFIGURATION
// ============================================================================

/**
 * Download OpenVPN client configuration file (.ovpn)
 * @param {string} id - Client ID
 * @returns {Promise<string>} Configuration file content as text
 */
export async function downloadOpenVPNClientConfig(id) {
  if (!id) {
    throw new Error(tr('Client ID is required'))
  }

  // Config endpoint returns raw .ovpn text (not JSON). Fetch as a blob so
  // apiRequest skips its default JSON parsing, letting auth ride the httpOnly
  // auth-token cookie (credentials: 'include'); return its text to preserve
  // the string return contract.
  const blob = await apiRequest(`${API_BASE}/clients/${id}/config`, {
    method: 'GET',
    responseType: 'blob'
  })

  // Return as text for .ovpn file download
  return await blob.text()
}

/**
 * Get OpenVPN client QR code for mobile import
 * @param {string} id - Client ID
 * @returns {Promise<Object>} QR code data URL
 */
export async function getOpenVPNClientQRCode(id) {
  if (!id) {
    throw new Error(tr('Client ID is required'))
  }

  return await apiRequest(`${API_BASE}/clients/${id}/qrcode`, {
    method: 'GET'
  })
}

/**
 * Get all OpenVPN configurations for a user
 * @param {string} userId - User ID
 * @returns {Promise<Object>} List of user's client configs
 */
export async function getUserOpenVPNConfigs(userId) {
  if (!userId) {
    throw new Error(tr('User ID is required'))
  }

  return await apiRequest(`${API_BASE}/users/${userId}/configs`, {
    method: 'GET'
  })
}

// ============================================================================
// PKI MANAGEMENT
// ============================================================================

/**
 * Get all OpenVPN Certificate Authorities
 * @param {Object} params - Query parameters
 * @param {string} [params.agent_id] - Filter by agent ID
 * @returns {Promise<Object>} CA list
 */
export async function getOpenVPNCAs(params = {}) {
  return await apiRequest(`${API_BASE}/cas`, {
    method: 'GET',
    params
  })
}

/**
 * Get single OpenVPN CA by ID
 * @param {string} id - CA ID
 * @returns {Promise<Object>} CA details (without private key)
 */
export async function getOpenVPNCA(id) {
  if (!id) {
    throw new Error(tr('CA ID is required'))
  }

  return await apiRequest(`${API_BASE}/cas/${id}`, {
    method: 'GET'
  })
}

/**
 * Create new OpenVPN Certificate Authority
 * @param {Object} data - CA configuration
 * @param {string} data.name - CA name
 * @param {string} data.agent_id - Agent ID where CA will be created
 * @param {number} [data.key_size] - Key size: 2048 or 4096 (default: 2048)
 * @param {number} [data.days_valid] - Days valid (default: 3650)
 * @param {string} [data.country] - Country code (e.g., US)
 * @param {string} [data.state] - State/Province
 * @param {string} [data.locality] - City/Locality
 * @param {string} [data.organization] - Organization name
 * @param {string} [data.organizational_unit] - Organizational Unit
 * @returns {Promise<Object>} Created CA
 */
export async function createOpenVPNCA(data) {
  if (!data.name) {
    throw new Error(tr('CA name is required'))
  }

  if (!data.agent_id) {
    throw new Error(tr('Agent ID is required'))
  }

  // Validate key_size if provided
  if (data.key_size && ![2048, 4096].includes(data.key_size)) {
    throw new Error(tr('Key size must be 2048 or 4096'))
  }

  return await apiRequest(`${API_BASE}/cas`, {
    method: 'POST',
    data
  })
}

/**
 * Delete OpenVPN CA
 * @param {string} id - CA ID
 * @returns {Promise<Object>} Deletion result
 */
export async function deleteOpenVPNCA(id) {
  if (!id) {
    throw new Error(tr('CA ID is required'))
  }

  return await apiRequest(`${API_BASE}/cas/${id}`, {
    method: 'DELETE'
  })
}

/**
 * Rename OpenVPN CA (database-only operation)
 * @param {string} id - CA ID
 * @param {string} newName - New name for the CA
 * @returns {Promise<Object>} Rename result
 */
export async function renameOpenVPNCA(id, newName) {
  if (!id) {
    throw new Error(tr('CA ID is required'))
  }
  if (!newName || newName.trim() === '') {
    throw new Error(tr('New name is required'))
  }

  return await apiRequest(`${API_BASE}/cas/${id}/rename`, {
    method: 'PATCH',
    data: { name: newName.trim() }
  })
}

/**
 * Get Certificate Revocation List (CRL) for CA
 * @param {string} id - CA ID
 * @param {string} [format='pem'] - Format: pem or json
 * @returns {Promise<Object>} CRL data
 */
export async function getOpenVPNCRL(id, format = null) {
  if (!id) {
    throw new Error(tr('CA ID is required'))
  }

  const options = { method: 'GET' }
  if (format) {
    options.params = { format }
  }

  return await apiRequest(`${API_BASE}/cas/${id}/crl`, options)
}

/**
 * Generate Diffie-Hellman parameters
 * @param {string} caId - CA ID
 * @param {number} [keySize=2048] - Key size: 2048 or 4096
 * @returns {Promise<Object>} DH parameters
 */
export async function generateOpenVPNDH(caId, keySize = 2048) {
  if (!caId) {
    throw new Error(tr('CA ID is required'))
  }

  if (![2048, 4096].includes(keySize)) {
    throw new Error(tr('Key size must be 2048 or 4096'))
  }

  return await apiRequest(`${API_BASE}/cas/${caId}/generate-dh`, {
    method: 'POST',
    data: { key_size: keySize }
  })
}

/**
 * Generate TLS-Auth key
 * @param {string} caId - CA ID
 * @returns {Promise<Object>} TLS-Auth key
 */
export async function generateOpenVPNTLSAuth(caId) {
  if (!caId) {
    throw new Error(tr('CA ID is required'))
  }

  return await apiRequest(`${API_BASE}/cas/${caId}/generate-tls-auth`, {
    method: 'POST'
  })
}

/**
 * Update Certificate Revocation List
 * @param {string} id - CA ID
 * @returns {Promise<Object>} Updated CRL
 */
export async function updateOpenVPNCRL(id) {
  if (!id) {
    throw new Error(tr('CA ID is required'))
  }

  return await apiRequest(`${API_BASE}/cas/${id}/update-crl`, {
    method: 'POST'
  })
}

// ============================================================================
// ANALYTICS & METRICS
// ============================================================================

/**
 * Get OpenVPN metrics summary
 * @param {Object} params - Query parameters
 * @param {string} [params.agent_id] - Filter by agent ID
 * @param {string} [params.interface_id] - Filter by interface ID
 * @returns {Promise<Object>} Metrics summary
 */
export async function getOpenVPNMetrics(params = {}) {
  return await apiRequest(`${API_BASE}/metrics`, {
    method: 'GET',
    params
  })
}

/**
 * Get OpenVPN client statistics
 * @param {string} id - Client ID
 * @returns {Promise<Object>} Client statistics
 */
export async function getOpenVPNClientStats(id) {
  if (!id) {
    throw new Error(tr('Client ID is required'))
  }

  return await apiRequest(`${API_BASE}/clients/${id}/stats`, {
    method: 'GET'
  })
}

/**
 * Get OpenVPN interface statistics
 * @param {string} id - Interface ID
 * @returns {Promise<Object>} Interface statistics with top clients
 */
export async function getOpenVPNInterfaceStats(id) {
  if (!id) {
    throw new Error(tr('Interface ID is required'))
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}/stats`, {
    method: 'GET'
  })
}

/**
 * Get top clients by data usage
 * @param {string} id - Interface ID
 * @param {number} [limit=10] - Number of top clients to return (max 100)
 * @returns {Promise<Object>} Top clients list
 */
export async function getOpenVPNTopClients(id, limit = 10) {
  if (!id) {
    throw new Error(tr('Interface ID is required'))
  }

  if (limit < 1 || limit > 100) {
    throw new Error(tr('Limit must be between 1 and 100'))
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}/top-clients`, {
    method: 'GET',
    params: { limit }
  })
}

/**
 * Get connection history for interface
 * @param {string} id - Interface ID
 * @param {number} [hours=24] - Hours of history to retrieve (max 720 = 30 days)
 * @returns {Promise<Object>} Connection history
 */
export async function getOpenVPNConnectionHistory(id, hours = 24) {
  if (!id) {
    throw new Error(tr('Interface ID is required'))
  }

  if (hours < 1 || hours > 720) {
    throw new Error(tr('Hours must be between 1 and 720'))
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}/connection-history`, {
    method: 'GET',
    params: { hours }
  })
}

// ============================================================================
// HOOKS MANAGEMENT
// ============================================================================

/**
 * Get OpenVPN hooks for interface
 * @param {string} interfaceId - Interface ID
 * @returns {Promise<Object>} Hooks configuration
 */
export async function getOpenVPNHooks(interfaceId) {
  if (!interfaceId) {
    throw new Error(tr('Interface ID is required'))
  }

  return await apiRequest(`${API_BASE}/interfaces/${interfaceId}/hooks`, {
    method: 'GET'
  })
}

/**
 * Update OpenVPN hook configuration
 * @param {string} interfaceId - Interface ID
 * @param {string} hookType - Hook type: client-connect, client-disconnect, auth
 * @param {Object} config - Hook configuration
 * @param {boolean} config.enabled - Enable/disable hook
 * @param {string} config.script - Hook script path or content
 * @returns {Promise<Object>} Updated hook configuration
 */
export async function updateOpenVPNHook(interfaceId, hookType, config) {
  if (!interfaceId) {
    throw new Error(tr('Interface ID is required'))
  }

  if (!hookType) {
    throw new Error(tr('Hook type is required'))
  }

  const validHookTypes = ['client-connect', 'client-disconnect', 'auth']
  if (!validHookTypes.includes(hookType)) {
    throw new Error(tr('Hook type must be one of: client-connect, client-disconnect, auth'))
  }

  return await apiRequest(`${API_BASE}/interfaces/${interfaceId}/hooks/${hookType}`, {
    method: 'PUT',
    data: config
  })
}

// ============================================================================
// EXPORT
// ============================================================================

export default {
  // Interface management
  getOpenVPNInterfaces,
  getOpenVPNInterface,
  createOpenVPNInterface,
  updateOpenVPNInterface,
  deleteOpenVPNInterface,

  // Interface control
  startOpenVPNInterface,
  stopOpenVPNInterface,
  restartOpenVPNInterface,
  reloadOpenVPNInterface,
  getOpenVPNInterfaceStatus,
  setOpenVPNAutostart,

  // Client management
  getOpenVPNClients,
  getOpenVPNClient,
  createOpenVPNClient,
  updateOpenVPNClient,
  deleteOpenVPNClient,
  disconnectOpenVPNClient,
  regenerateOpenVPNClientCert,
  revokeOpenVPNClientCert,

  // Client configuration
  downloadOpenVPNClientConfig,
  getOpenVPNClientQRCode,
  getUserOpenVPNConfigs,

  // PKI management
  getOpenVPNCAs,
  getOpenVPNCA,
  createOpenVPNCA,
  deleteOpenVPNCA,
  getOpenVPNCRL,
  generateOpenVPNDH,
  generateOpenVPNTLSAuth,
  updateOpenVPNCRL,

  // Analytics & metrics
  getOpenVPNMetrics,
  getOpenVPNClientStats,
  getOpenVPNInterfaceStats,
  getOpenVPNTopClients,
  getOpenVPNConnectionHistory,

  // Hooks
  getOpenVPNHooks,
  updateOpenVPNHook
}
