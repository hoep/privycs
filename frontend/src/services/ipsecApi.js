/**
 * IPSec/IKEv2 API Service
 * Handles all API calls for IPSec interface, connection, and certificate management
 *
 * CLAUDE.md Compliance:
 * - All endpoints require JWT authentication (handled by apiRequest)
 * - Comprehensive error handling
 * - Input validation
 * - NO hardcoded values
 * - Gateway-only database access (Agent via WebSocket)
 *
 * IPSec uses strongSwan/charon daemon for IKEv1/IKEv2 connections
 * Communication with daemon is via VICI protocol on Agent side
 */

import { apiRequest } from '@/config/api'

const API_BASE = '/api/v1/ipsec'

// ============================================================================
// INTERFACE MANAGEMENT
// ============================================================================

/**
 * Get all IPSec interfaces with optional filtering
 * @param {Object} params - Query parameters
 * @param {string} [params.agent_id] - Filter by agent ID
 * @param {string} [params.status] - Filter by status (active, inactive, error, establishing)
 * @param {string} [params.interface_type] - Filter by type (roadwarrior, site_to_site, overlay)
 * @param {string} [params.auth_method] - Filter by auth method (psk, pubkey, eap)
 * @param {number} [params.limit] - Pagination limit
 * @param {number} [params.offset] - Pagination offset
 * @returns {Promise<Object>} Interface list with total count
 */
export async function getIPSecInterfaces(params = {}) {
  return await apiRequest(`${API_BASE}/interfaces`, {
    method: 'GET',
    params
  })
}

/**
 * Get single IPSec interface by ID with connections and statistics
 * @param {string} id - Interface ID
 * @returns {Promise<Object>} Interface details with child SAs
 */
export async function getIPSecInterface(id) {
  if (!id) {
    throw new Error('Interface ID is required')
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}`, {
    method: 'GET'
  })
}

/**
 * Create new IPSec interface
 * @param {Object} data - Interface configuration
 * @param {string} data.agent_id - Agent ID where interface will be created
 * @param {string} data.interface_name - Connection name (used in swanctl.conf)
 * @param {string} data.interface_type - Type: roadwarrior, site_to_site, overlay_exit
 * @param {number} [data.ike_version=2] - IKE version (1 or 2)
 * @param {string[]} [data.local_addrs] - Local addresses (default: %any)
 * @param {string[]} data.remote_addrs - Remote addresses (required for initiator)
 * @param {number} [data.local_port] - IKE local port (default: 500)
 * @param {number} [data.remote_port] - IKE remote port (default: 500)
 * @param {string[]} [data.ike_proposals] - IKE proposals (default: AES256GCM16-SHA384-ECP384)
 * @param {string[]} [data.esp_proposals] - ESP proposals (default: AES256GCM16-SHA384)
 * @param {string} data.auth_method - Authentication: psk, pubkey, eap-mschapv2, eap-tls
 * @param {string} data.local_id - Local identity (DN, email, or @fqdn)
 * @param {string} [data.remote_id] - Remote identity
 * @param {string} [data.psk] - Pre-shared key (for psk auth method, will be encrypted)
 * @param {string[]} [data.local_certs] - Local certificates (for pubkey auth)
 * @param {string[]} [data.ca_certs] - CA certificates
 * @param {string[]} [data.local_ts] - Local traffic selectors (default: 0.0.0.0/0)
 * @param {string[]} [data.remote_ts] - Remote traffic selectors (default: 0.0.0.0/0)
 * @param {string} [data.ike_lifetime='4h'] - IKE SA lifetime
 * @param {string} [data.esp_lifetime='1h'] - Child SA lifetime
 * @param {string} [data.dpd_delay='30s'] - Dead Peer Detection delay
 * @param {string} [data.dpd_timeout='120s'] - DPD timeout
 * @param {boolean} [data.encap=false] - Force UDP encapsulation
 * @param {boolean} [data.mobike=true] - Enable MOBIKE (mobile IKE)
 * @param {string} [data.start_action='trap'] - Start action: none, trap, start
 * @param {string} [data.close_action='restart'] - Close action: none, restart, trap
 * @param {string} [data.dpd_action='restart'] - DPD action: none, restart, clear
 * @param {string} [data.mode='tunnel'] - Mode: tunnel, transport
 * @param {string} [data.pool_name] - Virtual IP pool name (for roadwarrior server)
 * @param {string} [data.pool_addrs] - Pool address range (e.g., 10.10.10.0/24)
 * @param {string[]} [data.pool_dns] - DNS servers for pool
 * @param {boolean} [data.autostart=false] - Start on agent boot
 * @returns {Promise<Object>} Created interface
 */
export async function createIPSecInterface(data) {
  if (!data.agent_id) {
    throw new Error('Agent ID is required')
  }

  if (!data.interface_name) {
    throw new Error('Interface name is required')
  }

  if (!data.auth_method) {
    throw new Error('Authentication method is required')
  }

  if (!data.local_id) {
    throw new Error('Local identity is required')
  }

  // Validate auth method
  const validAuthMethods = ['psk', 'pubkey', 'eap-mschapv2', 'eap-tls', 'eap-radius']
  if (!validAuthMethods.includes(data.auth_method)) {
    throw new Error(`Invalid auth method. Must be one of: ${validAuthMethods.join(', ')}`)
  }

  // PSK required for psk auth
  if (data.auth_method === 'psk' && !data.psk) {
    throw new Error('Pre-shared key is required for PSK authentication')
  }

  // Certificates required for pubkey auth (local_certs or ca_certs must be provided)
  // The API takes the certificate by id (local_cert_id, ca_id), which is what
  // the wizard sends; local_certs/ca_certs are accepted for older callers.
  const hasCertRef = data.local_cert_id || data.ca_id ||
    (data.local_certs && data.local_certs.length > 0) || (data.ca_certs && data.ca_certs.length > 0)
  if (data.auth_method === 'pubkey' && !hasCertRef) {
    throw new Error('Local certificates or CA certificates are required for certificate authentication')
  }

  return await apiRequest(`${API_BASE}/interfaces`, {
    method: 'POST',
    data
  })
}

/**
 * Update existing IPSec interface
 * @param {string} id - Interface ID
 * @param {Object} data - Updated configuration (partial)
 * @returns {Promise<Object>} Updated interface
 */
export async function updateIPSecInterface(id, data) {
  if (!id) {
    throw new Error('Interface ID is required')
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete IPSec interface
 * @param {string} id - Interface ID
 * @returns {Promise<Object>} Deletion result
 */
export async function deleteIPSecInterface(id, { force = false } = {}) {
  if (!id) {
    throw new Error('Interface ID is required')
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}${force ? '?force=true' : ''}`, {
    method: 'DELETE'
  })
}

/**
 * Start IPSec interface (initiate IKE SA)
 * @param {string} id - Interface ID
 * @param {Object} [options] - Start options
 * @param {string} [options.child_name] - Specific child SA to initiate
 * @param {number} [options.timeout=30] - Initiation timeout in seconds
 * @returns {Promise<Object>} Start result with status
 */
export async function startIPSecInterface(id, options = {}) {
  if (!id) {
    throw new Error('Interface ID is required')
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}/start`, {
    method: 'POST',
    data: options
  })
}

/**
 * Stop IPSec interface (terminate IKE SA)
 * @param {string} id - Interface ID
 * @param {Object} [options] - Stop options
 * @param {string} [options.child_name] - Specific child SA to terminate
 * @param {boolean} [options.force=false] - Force termination
 * @returns {Promise<Object>} Stop result
 */
export async function stopIPSecInterface(id, options = {}) {
  if (!id) {
    throw new Error('Interface ID is required')
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}/stop`, {
    method: 'POST',
    data: options
  })
}

/**
 * Restart IPSec interface
 * @param {string} id - Interface ID
 * @returns {Promise<Object>} Restart result
 */
export async function restartIPSecInterface(id) {
  if (!id) {
    throw new Error('Interface ID is required')
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}/restart`, {
    method: 'POST'
  })
}

/**
 * Get IPSec interface status with SA details
 * @param {string} id - Interface ID
 * @returns {Promise<Object>} Status with IKE and Child SA information
 */
export async function getIPSecInterfaceStatus(id) {
  if (!id) {
    throw new Error('Interface ID is required')
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}/status`, {
    method: 'GET'
  })
}

/**
 * Set interface autostart setting
 * @param {string} id - Interface ID
 * @param {boolean} autostart - Enable/disable autostart
 * @returns {Promise<Object>} Update result
 */
export async function setIPSecInterfaceAutostart(id, autostart) {
  if (!id) {
    throw new Error('Interface ID is required')
  }

  return await apiRequest(`${API_BASE}/interfaces/${id}/autostart`, {
    method: 'PUT',
    data: { autostart }
  })
}

// ============================================================================
// POST-QUANTUM PPK (RFC 8784), ONE KEY PER CLIENT
// ============================================================================

export const PPK_MODES = ['off', 'optional', 'required']

/**
 * Get the post-quantum PPK mode of an interface
 * @param {string|number} id - Interface ID
 * @returns {Promise<{mode: string, clients_total: number, clients_with_ppk: number}>}
 */
export async function getIPSecInterfacePPK(id) {
  if (!id) {
    throw new Error('Interface ID is required')
  }
  return await apiRequest(`${API_BASE}/interfaces/${id}/ppk`, { method: 'GET' })
}

/**
 * Set the post-quantum PPK mode of an interface. Clients without a PPK get
 * one; a running interface is reloaded.
 * @param {string|number} id - Interface ID
 * @param {string} mode - off, optional or required
 * @returns {Promise<Object>} Status incl. applied / apply_error
 */
export async function setIPSecInterfacePPK(id, mode) {
  if (!id) {
    throw new Error('Interface ID is required')
  }
  if (!PPK_MODES.includes(mode)) {
    throw new Error(`Invalid PPK mode: ${mode}`)
  }
  return await apiRequest(`${API_BASE}/interfaces/${id}/ppk`, {
    method: 'PUT',
    data: { mode }
  })
}

/**
 * Give one client a new PPK. The client needs a fresh profile afterwards.
 * @param {string|number} connectionId - Connection ID
 * @returns {Promise<Object>} Status incl. applied / apply_error
 */
export async function rotateIPSecConnectionPPK(connectionId) {
  if (!connectionId) {
    throw new Error('Connection ID is required')
  }
  return await apiRequest(`${API_BASE}/connections/${connectionId}/ppk/rotate`, { method: 'POST' })
}

// ============================================================================
// CONNECTION (CHILD SA) MANAGEMENT
// ============================================================================

/**
 * Get all IPSec connections across all interfaces
 * @param {Object} [params] - Query parameters
 * @param {string} [params.agent_id] - Filter by agent ID
 * @param {string} [params.interface_id] - Filter by interface ID
 * @param {string} [params.state] - Filter by state (installed, rekeying, deleting)
 * @returns {Promise<Object>} List of all child SA connections
 */
export async function getIPSecConnections(params = {}) {
  return await apiRequest(`${API_BASE}/connections`, {
    method: 'GET',
    params
  })
}

/**
 * Get all connections for a specific interface
 * @param {string} interfaceId - Interface ID
 * @returns {Promise<Object>} List of child SA connections for that interface
 */
export async function getIPSecInterfaceConnections(interfaceId) {
  if (!interfaceId) {
    throw new Error('Interface ID is required')
  }

  return await apiRequest(`${API_BASE}/interfaces/${interfaceId}/connections`, {
    method: 'GET'
  })
}

/**
 * Add connection (child SA) to interface
 * @param {string} interfaceId - Interface ID
 * @param {Object} data - Connection configuration
 * @param {string} data.connection_name - Child SA name
 * @param {string[]} [data.local_ts] - Local traffic selectors
 * @param {string[]} [data.remote_ts] - Remote traffic selectors
 * @param {string[]} [data.esp_proposals] - ESP proposals
 * @param {string} [data.mode='tunnel'] - Mode: tunnel, transport
 * @param {string} [data.start_action='trap'] - Start action
 * @param {string} [data.close_action='restart'] - Close action
 * @param {string} [data.dpd_action='restart'] - DPD action
 * @returns {Promise<Object>} Created connection
 */
export async function addIPSecConnection(interfaceId, data) {
  if (!interfaceId) {
    throw new Error('Interface ID is required')
  }

  if (!data.connection_name) {
    throw new Error('Connection name is required')
  }

  return await apiRequest(`${API_BASE}/interfaces/${interfaceId}/connections`, {
    method: 'POST',
    data
  })
}

/**
 * Remove connection (child SA) from interface
 * @param {string} interfaceId - Interface ID
 * @param {string} connectionId - Connection ID
 * @returns {Promise<Object>} Deletion result
 */
export async function removeIPSecConnection(interfaceId, connectionId) {
  if (!interfaceId) {
    throw new Error('Interface ID is required')
  }

  if (!connectionId) {
    throw new Error('Connection ID is required')
  }

  return await apiRequest(`${API_BASE}/interfaces/${interfaceId}/connections/${connectionId}`, {
    method: 'DELETE'
  })
}

/**
 * Initiate specific child SA
 * @param {string} interfaceId - Interface ID
 * @param {string} connectionId - Connection ID
 * @param {Object} [options] - Initiation options
 * @param {number} [options.timeout=30] - Timeout in seconds
 * @returns {Promise<Object>} Initiation result
 */
export async function initiateIPSecConnection(interfaceId, connectionId, options = {}) {
  if (!interfaceId) {
    throw new Error('Interface ID is required')
  }

  if (!connectionId) {
    throw new Error('Connection ID is required')
  }

  return await apiRequest(`${API_BASE}/interfaces/${interfaceId}/connections/${connectionId}/initiate`, {
    method: 'POST',
    data: options
  })
}

/**
 * Terminate specific child SA by connection ID (global endpoint)
 * @param {string} connectionId - Connection ID
 * @param {Object} [options] - Termination options
 * @param {boolean} [options.force=false] - Force termination
 * @returns {Promise<Object>} Termination result
 */
export async function terminateIPSecConnection(connectionId, options = {}) {
  if (!connectionId) {
    throw new Error('Connection ID is required')
  }

  return await apiRequest(`${API_BASE}/connections/${connectionId}/terminate`, {
    method: 'POST',
    data: options
  })
}

/**
 * Terminate specific child SA within an interface context
 * @param {string} interfaceId - Interface ID
 * @param {string} connectionId - Connection ID
 * @param {Object} [options] - Termination options
 * @param {boolean} [options.force=false] - Force termination
 * @returns {Promise<Object>} Termination result
 */
export async function terminateIPSecInterfaceConnection(interfaceId, connectionId, options = {}) {
  if (!interfaceId) {
    throw new Error('Interface ID is required')
  }

  if (!connectionId) {
    throw new Error('Connection ID is required')
  }

  return await apiRequest(`${API_BASE}/interfaces/${interfaceId}/connections/${connectionId}/terminate`, {
    method: 'POST',
    data: options
  })
}

// ============================================================================
// OVERLAY PROVIDER MANAGEMENT
// ============================================================================

/**
 * Get all IPSec overlay providers
 * @param {Object} [params] - Query parameters
 * @returns {Promise<Object>} Provider list
 */
export async function getIPSecOverlayProviders(params = {}) {
  return await apiRequest(`${API_BASE}/overlay/providers`, {
    method: 'GET',
    params
  })
}

/**
 * Get single overlay provider
 * @param {string} id - Provider ID
 * @returns {Promise<Object>} Provider details
 */
export async function getIPSecOverlayProvider(id) {
  if (!id) {
    throw new Error('Provider ID is required')
  }

  return await apiRequest(`${API_BASE}/overlay/providers/${id}`, {
    method: 'GET'
  })
}

/**
 * Create IPSec overlay provider
 * @param {Object} data - Provider configuration
 * @param {string} data.name - Provider display name
 * @param {string} data.provider_type - Type: mullvad, nordvpn, custom
 * @param {string} data.auth_method - Authentication method
 * @param {string} [data.username] - Username (for EAP auth)
 * @param {string} [data.password] - Password (encrypted)
 * @param {string} [data.psk] - Pre-shared key (encrypted)
 * @param {Object} [data.metadata] - Additional provider-specific data
 * @returns {Promise<Object>} Created provider
 */
export async function createIPSecOverlayProvider(data) {
  if (!data.name) {
    throw new Error('Provider name is required')
  }

  if (!data.provider_type) {
    throw new Error('Provider type is required')
  }

  if (!data.auth_method) {
    throw new Error('Authentication method is required')
  }

  return await apiRequest(`${API_BASE}/overlay/providers`, {
    method: 'POST',
    data
  })
}

/**
 * Update overlay provider
 * @param {string} id - Provider ID
 * @param {Object} data - Updated configuration
 * @returns {Promise<Object>} Updated provider
 */
export async function updateIPSecOverlayProvider(id, data) {
  if (!id) {
    throw new Error('Provider ID is required')
  }

  return await apiRequest(`${API_BASE}/overlay/providers/${id}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete overlay provider
 * @param {string} id - Provider ID
 * @returns {Promise<Object>} Deletion result
 */
export async function deleteIPSecOverlayProvider(id) {
  if (!id) {
    throw new Error('Provider ID is required')
  }

  return await apiRequest(`${API_BASE}/overlay/providers/${id}`, {
    method: 'DELETE'
  })
}

// ============================================================================
// OVERLAY EXIT MANAGEMENT
// ============================================================================

/**
 * Get all IPSec overlay exits
 * @param {Object} [params] - Query parameters
 * @param {string} [params.provider_id] - Filter by provider
 * @param {string} [params.agent_id] - Filter by agent
 * @param {string} [params.health_status] - Filter by health status
 * @param {string} [params.country_code] - Filter by country
 * @returns {Promise<Object>} Exit list
 */
export async function getIPSecOverlayExits(params = {}) {
  return await apiRequest(`${API_BASE}/overlay/exits`, {
    method: 'GET',
    params
  })
}

/**
 * Get single overlay exit
 * @param {string} id - Exit ID
 * @returns {Promise<Object>} Exit details with status
 */
export async function getIPSecOverlayExit(id) {
  if (!id) {
    throw new Error('Exit ID is required')
  }

  return await apiRequest(`${API_BASE}/overlay/exits/${id}`, {
    method: 'GET'
  })
}

/**
 * Create IPSec overlay exit
 * @param {Object} data - Exit configuration
 * @param {string} data.agent_id - Agent ID where exit will be created
 * @param {string} data.provider_id - Provider ID
 * @param {string} data.name - Exit display name
 * @param {string} data.server_hostname - Server hostname or IP
 * @param {number} [data.server_port=500] - IKE port
 * @param {string} [data.server_id] - Server identity
 * @param {string} [data.country_code] - ISO country code
 * @param {string} [data.city] - City name
 * @param {number} [data.latitude] - Latitude
 * @param {number} [data.longitude] - Longitude
 * @param {string[]} [data.ike_proposals] - IKE proposals override
 * @param {string[]} [data.esp_proposals] - ESP proposals override
 * @returns {Promise<Object>} Created exit
 */
export async function createIPSecOverlayExit(data) {
  if (!data.agent_id) {
    throw new Error('Agent ID is required')
  }

  if (!data.provider_id) {
    throw new Error('Provider ID is required')
  }

  if (!data.name) {
    throw new Error('Exit name is required')
  }

  if (!data.server_hostname) {
    throw new Error('Server hostname is required')
  }

  return await apiRequest(`${API_BASE}/overlay/exits`, {
    method: 'POST',
    data
  })
}

/**
 * Update overlay exit
 * @param {string} id - Exit ID
 * @param {Object} data - Updated configuration
 * @returns {Promise<Object>} Updated exit
 */
export async function updateIPSecOverlayExit(id, data) {
  if (!id) {
    throw new Error('Exit ID is required')
  }

  return await apiRequest(`${API_BASE}/overlay/exits/${id}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete overlay exit
 * @param {string} id - Exit ID
 * @returns {Promise<Object>} Deletion result
 */
export async function deleteIPSecOverlayExit(id) {
  if (!id) {
    throw new Error('Exit ID is required')
  }

  return await apiRequest(`${API_BASE}/overlay/exits/${id}`, {
    method: 'DELETE'
  })
}

/**
 * Connect overlay exit (establish IPSec tunnel)
 * @param {string} id - Exit ID
 * @returns {Promise<Object>} Connection result
 */
export async function connectIPSecOverlayExit(id) {
  if (!id) {
    throw new Error('Exit ID is required')
  }

  return await apiRequest(`${API_BASE}/overlay/exits/${id}/connect`, {
    method: 'POST'
  })
}

/**
 * Disconnect overlay exit
 * @param {string} id - Exit ID
 * @returns {Promise<Object>} Disconnection result
 */
export async function disconnectIPSecOverlayExit(id) {
  if (!id) {
    throw new Error('Exit ID is required')
  }

  return await apiRequest(`${API_BASE}/overlay/exits/${id}/disconnect`, {
    method: 'POST'
  })
}

/**
 * Get overlay exit status
 * @param {string} id - Exit ID
 * @returns {Promise<Object>} Status with connection details
 */
export async function getIPSecOverlayExitStatus(id) {
  if (!id) {
    throw new Error('Exit ID is required')
  }

  return await apiRequest(`${API_BASE}/overlay/exits/${id}/status`, {
    method: 'GET'
  })
}

// ============================================================================
// CERTIFICATE AUTHORITY MANAGEMENT
// ============================================================================

/**
 * Get all IPSec certificate authorities
 * @param {Object} [params] - Query parameters
 * @returns {Promise<Object>} CA list
 */
export async function getIPSecCAs(params = {}) {
  return await apiRequest(`${API_BASE}/ca`, {
    method: 'GET',
    params
  })
}

/**
 * Get single CA
 * @param {string} id - CA ID
 * @returns {Promise<Object>} CA details with certificates
 */
export async function getIPSecCA(id) {
  if (!id) {
    throw new Error('CA ID is required')
  }

  return await apiRequest(`${API_BASE}/ca/${id}`, {
    method: 'GET'
  })
}

/**
 * Create new Certificate Authority
 * @param {Object} data - CA configuration
 * @param {string} data.name - CA name
 * @param {string} data.common_name - CA common name
 * @param {string} [data.organization] - Organization
 * @param {string} [data.country] - Country code
 * @param {number} [data.validity_days=3650] - Validity in days (default 10 years)
 * @param {string} [data.key_type='ecdsa'] - Key type: rsa, ecdsa
 * @param {number} [data.key_size=384] - Key size (384 for ECDSA, 4096 for RSA)
 * @returns {Promise<Object>} Created CA
 */
export async function createIPSecCA(data) {
  if (!data.name) {
    throw new Error('CA name is required')
  }

  if (!data.common_name) {
    throw new Error('Common name is required')
  }

  return await apiRequest(`${API_BASE}/ca`, {
    method: 'POST',
    data
  })
}

/**
 * Delete Certificate Authority
 * @param {string} id - CA ID
 * @returns {Promise<Object>} Deletion result
 */
export async function deleteIPSecCA(id) {
  if (!id) {
    throw new Error('CA ID is required')
  }

  return await apiRequest(`${API_BASE}/ca/${id}`, {
    method: 'DELETE'
  })
}

/**
 * Get CA certificate (PEM format)
 * @param {string} id - CA ID
 * @returns {Promise<Object>} CA certificate data
 */
export async function getIPSecCACertificate(id) {
  if (!id) {
    throw new Error('CA ID is required')
  }

  return await apiRequest(`${API_BASE}/ca/${id}/certificate`, {
    method: 'GET'
  })
}

/**
 * Get Certificate Revocation List
 * @param {string} id - CA ID
 * @returns {Promise<Object>} CRL data
 */
export async function getIPSecCRL(id) {
  if (!id) {
    throw new Error('CA ID is required')
  }

  return await apiRequest(`${API_BASE}/ca/${id}/crl`, {
    method: 'GET'
  })
}

// ============================================================================
// CERTIFICATE MANAGEMENT
// ============================================================================

/**
 * Get all certificates for a CA
 * @param {string} caId - CA ID
 * @param {Object} [params] - Query parameters
 * @param {string} [params.type] - Filter by type: server, client
 * @param {string} [params.status] - Filter by status: valid, revoked, expired
 * @returns {Promise<Object>} Certificate list
 */
export async function getIPSecCertificates(caId, params = {}) {
  if (!caId) {
    throw new Error('CA ID is required')
  }

  return await apiRequest(`${API_BASE}/ca/${caId}/certificates`, {
    method: 'GET',
    params
  })
}

/**
 * Issue new certificate
 * @param {string} caId - CA ID
 * @param {Object} data - Certificate configuration
 * @param {string} data.common_name - Certificate common name
 * @param {string} data.cert_type - Type: server, client
 * @param {string} [data.san] - Subject Alternative Names (comma separated)
 * @param {number} [data.validity_days=365] - Validity in days
 * @param {string} [data.key_type='ecdsa'] - Key type
 * @param {number} [data.key_size=384] - Key size
 * @returns {Promise<Object>} Issued certificate
 */
export async function issueIPSecCertificate(caId, data) {
  if (!caId) {
    throw new Error('CA ID is required')
  }

  if (!data.common_name) {
    throw new Error('Common name is required')
  }

  // Accept both cert_type and certificate_type for convenience
  const certType = data.cert_type || data.certificate_type
  if (!certType) {
    throw new Error('Certificate type is required')
  }

  const validTypes = ['server', 'client']
  if (!validTypes.includes(certType)) {
    throw new Error(`Invalid certificate type. Must be one of: ${validTypes.join(', ')}`)
  }

  // Map to backend expected field name
  const requestData = {
    ...data,
    certificate_type: certType
  }
  // Remove the frontend-style field if present
  delete requestData.cert_type

  return await apiRequest(`${API_BASE}/ca/${caId}/certificates`, {
    method: 'POST',
    data: requestData
  })
}

/**
 * Revoke certificate
 * @param {string} certId - Certificate ID
 * @param {Object} [data] - Revocation data
 * @param {string} [data.reason] - Revocation reason
 * @returns {Promise<Object>} Revocation result
 */
export async function revokeIPSecCertificate(certId, data = {}) {
  if (!certId) {
    throw new Error('Certificate ID is required')
  }

  const params = data.reason ? { reason: data.reason } : {}
  return await apiRequest(`${API_BASE}/certificates/${certId}`, {
    method: 'DELETE',
    params
  })
}

/**
 * Regenerate a certificate: revoke the existing one and issue a new one
 * with the same Common Name, type, SANs and validity window but a fresh
 * key pair and current extensions (EKU, KeyUsage, CRL DP). Use this to
 * fix IPSec client certs that were issued by older gateway code without
 * the extensions Windows IKEv2 requires.
 * @param {string|number} certId - Certificate ID to regenerate
 * @returns {Promise<Object>} { success, revoked_certificate, new_certificate }
 */
export async function regenerateIPSecCertificate(certId) {
  if (!certId) {
    throw new Error('Certificate ID is required')
  }
  return await apiRequest(`${API_BASE}/certificates/${certId}/regenerate`, {
    method: 'POST'
  })
}

/**
 * Download certificate bundle (cert + key + CA)
 * @param {string} certId - Certificate ID
 * @param {string} [format='pem'] - Format: pem, p12
 * @returns {Promise<Object>} Certificate bundle
 */
export async function downloadIPSecCertificate(certId, format = 'pem') {
  if (!certId) {
    throw new Error('Certificate ID is required')
  }

  return await apiRequest(`${API_BASE}/certificates/${certId}/download`, {
    method: 'GET',
    params: { format }
  })
}

// ============================================================================
// STATISTICS AND MONITORING
// ============================================================================

/**
 * Get strongSwan daemon statistics
 * @param {string} agentId - Agent ID
 * @returns {Promise<Object>} Daemon statistics
 */
export async function getIPSecDaemonStats(agentId) {
  if (!agentId) {
    throw new Error('Agent ID is required')
  }

  return await apiRequest(`${API_BASE}/agents/${agentId}/stats`, {
    method: 'GET'
  })
}

/**
 * List all Security Associations on an agent
 * @param {string} agentId - Agent ID
 * @returns {Promise<Object>} SA list
 */
export async function getIPSecSecurityAssociations(agentId) {
  if (!agentId) {
    throw new Error('Agent ID is required')
  }

  return await apiRequest(`${API_BASE}/agents/${agentId}/sas`, {
    method: 'GET'
  })
}

/**
 * List all loaded connections on an agent
 * @param {string} agentId - Agent ID
 * @returns {Promise<Object>} Connection configuration list
 */
export async function getIPSecLoadedConnections(agentId) {
  if (!agentId) {
    throw new Error('Agent ID is required')
  }

  return await apiRequest(`${API_BASE}/agents/${agentId}/connections`, {
    method: 'GET'
  })
}

/**
 * Get IPSec interface counts by status
 * @returns {Promise<Object>} Status counts
 */
export async function getIPSecInterfaceCounts() {
  return await apiRequest(`${API_BASE}/interfaces/counts`, {
    method: 'GET'
  })
}

/**
 * Get IPSec connection statistics
 * @param {string} interfaceId - Interface ID
 * @param {Object} [params] - Query parameters
 * @param {string} [params.period='1h'] - Time period: 1h, 6h, 24h, 7d
 * @returns {Promise<Object>} Connection statistics
 */
export async function getIPSecConnectionStats(interfaceId, params = {}) {
  if (!interfaceId) {
    throw new Error('Interface ID is required')
  }

  return await apiRequest(`${API_BASE}/interfaces/${interfaceId}/stats`, {
    method: 'GET',
    params
  })
}

// ============================================================================
// UTILITY FUNCTIONS
// ============================================================================

/**
 * Validate IPSec configuration
 * @param {Object} config - Configuration to validate
 * @returns {Promise<Object>} Validation result
 */
export async function validateIPSecConfig(config) {
  return await apiRequest(`${API_BASE}/validate`, {
    method: 'POST',
    data: config
  })
}

/**
 * Generate IKE proposals based on security level
 * @param {string} level - Security level: high, medium, compatible
 * @returns {Object} Proposal arrays
 */
export function generateIPSecProposals(level = 'high') {
  const proposals = {
    high: {
      ike: ['aes256gcm16-sha384-ecp384', 'aes256gcm16-sha256-ecp256'],
      esp: ['aes256gcm16-sha384', 'aes256gcm16-sha256']
    },
    medium: {
      ike: ['aes256gcm16-sha384-ecp384', 'aes256-sha256-modp2048'],
      esp: ['aes256gcm16-sha384', 'aes256-sha256']
    },
    compatible: {
      ike: ['aes256-sha256-modp2048', 'aes128-sha256-modp2048', '3des-sha1-modp1024'],
      esp: ['aes256-sha256', 'aes128-sha256', '3des-sha1']
    }
  }

  return proposals[level] || proposals.high
}

/**
 * Format traffic selector for display
 * @param {string[]} ts - Traffic selectors
 * @returns {string} Formatted string
 */
export function formatTrafficSelectors(ts) {
  if (!ts || ts.length === 0) {
    return 'any'
  }
  if (ts.includes('0.0.0.0/0') && ts.includes('::/0')) {
    return 'any (IPv4 + IPv6)'
  }
  if (ts.includes('0.0.0.0/0')) {
    return 'any (IPv4)'
  }
  if (ts.includes('::/0')) {
    return 'any (IPv6)'
  }
  return ts.join(', ')
}

/**
 * Get human-readable auth method name
 * @param {string} method - Auth method code
 * @returns {string} Display name
 */
export function getAuthMethodName(method) {
  const methods = {
    psk: 'Pre-Shared Key',
    pubkey: 'Certificate (RSA/ECDSA)',
    'eap-mschapv2': 'EAP-MSCHAPv2',
    'eap-tls': 'EAP-TLS (Certificate)',
    'eap-radius': 'EAP-RADIUS'
  }
  return methods[method] || method
}

/**
 * Get human-readable SA state
 * @param {string} state - SA state code
 * @returns {Object} State info with color
 */
export function getSAStateInfo(state) {
  const states = {
    ESTABLISHED: { label: 'Established', color: 'success' },
    CONNECTING: { label: 'Connecting', color: 'warning' },
    INSTALLED: { label: 'Installed', color: 'success' },
    REKEYING: { label: 'Rekeying', color: 'info' },
    REKEYED: { label: 'Rekeyed', color: 'info' },
    DELETING: { label: 'Deleting', color: 'warning' },
    DESTROYING: { label: 'Destroying', color: 'warning' },
    PASSIVE: { label: 'Passive', color: 'gray' }
  }
  return states[state] || { label: state || 'Unknown', color: 'gray' }
}

// ============================================================================
// Client Routing (Overlay Client -> Exit)
// ============================================================================

export async function assignIPSecConnectionRouting(connectionId, data) {
  if (!connectionId) throw new Error('Connection ID is required')
  if (!data.exit_id) throw new Error('Exit ID is required')
  return await apiRequest(`${API_BASE}/connections/${connectionId}/routing`, {
    method: 'POST',
    data
  })
}

export async function removeIPSecConnectionRouting(connectionId) {
  if (!connectionId) throw new Error('Connection ID is required')
  return await apiRequest(`${API_BASE}/connections/${connectionId}/routing`, {
    method: 'DELETE'
  })
}

export async function getIPSecConnectionRouting(connectionId) {
  if (!connectionId) throw new Error('Connection ID is required')
  return await apiRequest(`${API_BASE}/connections/${connectionId}/routing`, {
    method: 'GET'
  })
}

// ============================================================================
// Bypass Networks (Split Tunneling)
// ============================================================================

export async function listIPSecBypassNetworks(connectionId, networkType = 'bypass') {
  if (!connectionId) throw new Error('Connection ID is required')
  return await apiRequest(`${API_BASE}/connections/${connectionId}/bypass-networks?network_type=${networkType}`, {
    method: 'GET'
  })
}

export async function addIPSecBypassNetwork(connectionId, data, networkType = 'bypass') {
  if (!connectionId) throw new Error('Connection ID is required')
  if (!data.network) throw new Error('Network CIDR is required')
  return await apiRequest(`${API_BASE}/connections/${connectionId}/bypass-networks?network_type=${networkType}`, {
    method: 'POST',
    data
  })
}

export async function deleteIPSecBypassNetwork(connectionId, networkId) {
  if (!connectionId) throw new Error('Connection ID is required')
  if (!networkId) throw new Error('Network ID is required')
  return await apiRequest(`${API_BASE}/connections/${connectionId}/bypass-networks/${networkId}`, {
    method: 'DELETE'
  })
}

// ============================================================================
// Mobile Profile Downloads
// ============================================================================

export async function downloadIPSecIOSProfile(connectionId) {
  if (!connectionId) throw new Error('Connection ID is required')
  return await apiRequest(`${API_BASE}/connections/${connectionId}/profile/ios`, {
    method: 'GET',
    responseType: 'blob'
  })
}

export async function downloadIPSecAndroidProfile(connectionId) {
  if (!connectionId) throw new Error('Connection ID is required')
  return await apiRequest(`${API_BASE}/connections/${connectionId}/profile/android`, {
    method: 'GET',
    responseType: 'blob'
  })
}

export async function downloadIPSecWindowsProfile(connectionId) {
  if (!connectionId) throw new Error('Connection ID is required')
  return await apiRequest(`${API_BASE}/connections/${connectionId}/profile/windows`, {
    method: 'GET',
    responseType: 'blob'
  })
}

export async function downloadIPSecLinuxProfile(connectionId) {
  if (!connectionId) throw new Error('Connection ID is required')
  return await apiRequest(`${API_BASE}/connections/${connectionId}/profile/linux`, {
    method: 'GET',
    responseType: 'blob'
  })
}

export async function downloadIPSecPKCS12(connectionId) {
  if (!connectionId) throw new Error('Connection ID is required')
  return await apiRequest(`${API_BASE}/connections/${connectionId}/profile/pkcs12`, {
    method: 'GET',
    responseType: 'blob'
  })
}

// ============================================================================
// CONNECTION UPDATE (Name / Device Type)
// ============================================================================

/**
 * Update an IPSec connection (name, device_type)
 * @param {string} connectionId - Connection ID
 * @param {Object} data - Fields to update
 * @param {string} [data.connection_name] - New connection name
 * @param {string} [data.device_type] - New device type
 * @returns {Promise<Object>} Updated connection
 */
export async function updateIPSecConnection(connectionId, data) {
  if (!connectionId) {
    throw new Error('Connection ID is required')
  }

  return await apiRequest(`${API_BASE}/connections/${connectionId}`, {
    method: 'PUT',
    data
  })
}

// Alias for consistency with other API modules
export const listIPSecInterfaces = getIPSecInterfaces

export default {
  // Interface Management
  getIPSecInterfaces,
  listIPSecInterfaces,
  getIPSecInterface,
  createIPSecInterface,
  updateIPSecInterface,
  deleteIPSecInterface,
  startIPSecInterface,
  stopIPSecInterface,
  restartIPSecInterface,
  getIPSecInterfaceStatus,
  setIPSecInterfaceAutostart,

  // Connection Management
  getIPSecConnections,
  getIPSecInterfaceConnections,
  addIPSecConnection,
  removeIPSecConnection,
  initiateIPSecConnection,
  terminateIPSecConnection,
  terminateIPSecInterfaceConnection,

  // Overlay Providers
  getIPSecOverlayProviders,
  getIPSecOverlayProvider,
  createIPSecOverlayProvider,
  updateIPSecOverlayProvider,
  deleteIPSecOverlayProvider,

  // Overlay Exits
  getIPSecOverlayExits,
  getIPSecOverlayExit,
  createIPSecOverlayExit,
  updateIPSecOverlayExit,
  deleteIPSecOverlayExit,
  connectIPSecOverlayExit,
  disconnectIPSecOverlayExit,
  getIPSecOverlayExitStatus,

  // Certificate Authorities
  getIPSecCAs,
  getIPSecCA,
  createIPSecCA,
  deleteIPSecCA,
  getIPSecCACertificate,
  getIPSecCRL,

  // Certificates
  getIPSecCertificates,
  issueIPSecCertificate,
  revokeIPSecCertificate,
  downloadIPSecCertificate,

  // Statistics
  getIPSecDaemonStats,
  getIPSecSecurityAssociations,
  getIPSecLoadedConnections,
  getIPSecInterfaceCounts,
  getIPSecConnectionStats,

  // Client Routing
  assignIPSecConnectionRouting,
  removeIPSecConnectionRouting,
  getIPSecConnectionRouting,

  // Connection Update
  updateIPSecConnection,

  // Bypass Networks
  listIPSecBypassNetworks,
  addIPSecBypassNetwork,
  deleteIPSecBypassNetwork,

  // Mobile Profiles
  downloadIPSecIOSProfile,
  downloadIPSecAndroidProfile,
  downloadIPSecPKCS12,

  // Utilities
  validateIPSecConfig,
  generateIPSecProposals,
  formatTrafficSelectors,
  getAuthMethodName,
  getSAStateInfo
}
