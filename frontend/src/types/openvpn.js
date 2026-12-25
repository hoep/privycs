import { tr } from '@/i18n'
/**
 * OpenVPN Type Definitions
 * Matches backend OpenVPN types from Gateway
 *
 * CLAUDE.md Compliance:
 * - Strict type definitions matching backend responses
 * - No hardcoded values, all configurable
 * - Enum types for validation
 */

// ============================================================================
// ENUMS
// ============================================================================

/**
 * OpenVPN interface types
 * @readonly
 * @enum {string}
 */
export const InterfaceType = {
  SERVER: 'server',
  CLIENT: 'client',
  P2P: 'p2p'
}

/**
 * OpenVPN interface roles
 * @readonly
 * @enum {string}
 */
export const InterfaceRole = {
  VPN_SERVER: 'vpn_server',
  VPN_CLIENT: 'vpn_client',
  SITE_TO_SITE: 'site_to_site',
  BRIDGE: 'bridge'
}

/**
 * OpenVPN protocols
 * @readonly
 * @enum {string}
 */
export const Protocol = {
  UDP: 'udp',
  TCP: 'tcp',
  UDP6: 'udp6',
  TCP6: 'tcp6'
}

/**
 * OpenVPN device types
 * @readonly
 * @enum {string}
 */
export const DeviceType = {
  TUN: 'tun',
  TAP: 'tap'
}

/**
 * OpenVPN topologies
 * @readonly
 * @enum {string}
 */
export const Topology = {
  SUBNET: 'subnet',
  P2P: 'p2p',
  NET30: 'net30'
}

/**
 * OpenVPN authentication types
 * @readonly
 * @enum {string}
 */
export const AuthType = {
  CERTIFICATE: 'certificate',
  PASSWORD: 'password',
  BOTH: 'both'
}

/**
 * OpenVPN interface status
 * @readonly
 * @enum {string}
 */
export const Status = {
  ACTIVE: 'active',
  INACTIVE: 'inactive',
  ERROR: 'error',
  STARTING: 'starting',
  STOPPING: 'stopping'
}

/**
 * OpenVPN client types
 * @readonly
 * @enum {string}
 */
export const ClientType = {
  USER: 'user',
  DEVICE: 'device',
  SERVICE: 'service'
}

/**
 * Cipher algorithms
 * @readonly
 * @enum {string}
 */
export const Cipher = {
  AES_256_GCM: 'AES-256-GCM',
  AES_128_GCM: 'AES-128-GCM',
  AES_256_CBC: 'AES-256-CBC',
  AES_128_CBC: 'AES-128-CBC'
}

/**
 * Authentication digest algorithms
 * @readonly
 * @enum {string}
 */
export const AuthDigest = {
  SHA256: 'SHA256',
  SHA384: 'SHA384',
  SHA512: 'SHA512',
  SHA1: 'SHA1'
}

/**
 * TLS minimum versions
 * @readonly
 * @enum {string}
 */
export const TLSVersion = {
  TLS_1_2: '1.2',
  TLS_1_3: '1.3'
}

// ============================================================================
// TYPE DEFINITIONS (JSDoc format for .js compatibility)
// ============================================================================

/**
 * @typedef {Object} OpenVPNInterface
 * @property {number} id - Interface ID
 * @property {string} agent_id - Agent ID
 * @property {string} interface_name - Interface name (e.g., vpn0)
 * @property {string} interface_type - Interface type (server, client, p2p)
 * @property {string} interface_role - Interface role
 * @property {string} interface_mode - Interface mode (tun, tap)
 * @property {string} listen_address - Listen address
 * @property {number} listen_port - Listen port
 * @property {string} protocol - Protocol (udp, tcp, udp6, tcp6)
 * @property {string} device_type - Device type (tun, tap)
 * @property {string} topology - Topology (subnet, p2p, net30)
 * @property {string} server_network - Server network CIDR
 * @property {string} [server_network_ipv6] - IPv6 server network
 * @property {string[]} push_routes - Routes to push to clients
 * @property {string[]} push_dns - DNS servers to push
 * @property {number} [ca_id] - Certificate Authority ID
 * @property {string} [ca_name] - Certificate Authority name
 * @property {string} server_cert_path - Server certificate path
 * @property {string} dh_params_path - DH parameters path
 * @property {string} [tls_auth_key_path] - TLS-Auth key path
 * @property {string} [tls_crypt_key_path] - TLS-Crypt key path
 * @property {string} [crl_path] - Certificate Revocation List path
 * @property {string} auth_type - Authentication type
 * @property {string} cipher - Cipher algorithm
 * @property {string} auth_digest - Auth digest algorithm
 * @property {string} tls_version_min - Minimum TLS version
 * @property {number} keepalive_interval - Keepalive interval in seconds
 * @property {number} keepalive_timeout - Keepalive timeout in seconds
 * @property {number} max_clients - Maximum clients
 * @property {boolean} duplicate_cn - Allow duplicate CN
 * @property {string} log_file - Log file path
 * @property {number} log_verbosity - Log verbosity (0-11)
 * @property {string} status_file - Status file path
 * @property {number} status_interval - Status update interval
 * @property {number} management_port - Management interface port
 * @property {string} [client_connect_script] - Client connect script path
 * @property {string} [client_disconnect_script] - Client disconnect script path
 * @property {string} config_file_path - Configuration file path
 * @property {string} status - Interface status
 * @property {number} [process_id] - OpenVPN process ID
 * @property {boolean} autostart - Start on boot
 * @property {boolean} systemd_enabled - systemd service enabled
 * @property {Date} created_at - Creation timestamp
 * @property {Date} updated_at - Update timestamp
 * @property {number} [client_count] - Total client count
 * @property {number} [connected_clients] - Connected clients count
 * @property {OpenVPNClient[]} [clients] - Client list (if included)
 * @property {OpenVPNStatistics} [statistics] - Interface statistics (if included)
 */

/**
 * @typedef {Object} OpenVPNClient
 * @property {number} id - Client ID
 * @property {number} interface_id - Interface ID
 * @property {string} client_name - Client name
 * @property {string} client_type - Client type (user, device, service)
 * @property {string} [user_id] - Associated user ID
 * @property {string} certificate_cn - Certificate common name
 * @property {string} [certificate_serial] - Certificate serial number
 * @property {string} [certificate_fingerprint] - Certificate fingerprint
 * @property {Date} [certificate_expires_at] - Certificate expiration
 * @property {boolean} certificate_revoked - Certificate revoked status
 * @property {string} certificate_path - Certificate file path
 * @property {string} [assigned_ip] - Static IP assignment
 * @property {string} [assigned_ip_ipv6] - IPv6 static assignment
 * @property {string[]} [push_routes] - Client-specific routes to push
 * @property {string[]} [iroute] - Networks accessible via this client
 * @property {string} [ccd_config] - Raw CCD configuration
 * @property {Date} [connected_since] - Connection start time
 * @property {string} [real_address] - Real IP:port address
 * @property {string} [virtual_address] - Virtual IP address
 * @property {number} bytes_received - Bytes received
 * @property {number} bytes_sent - Bytes sent
 * @property {boolean} is_connected - Currently connected
 * @property {Date} [last_ref] - Last reference time
 * @property {Date} created_at - Creation timestamp
 * @property {Date} updated_at - Update timestamp
 * @property {boolean} [can_download_config] - Config download allowed
 */

/**
 * @typedef {Object} OpenVPNCA
 * @property {number} id - CA ID
 * @property {string} name - CA name
 * @property {string} agent_id - Agent ID
 * @property {string} ca_cert - CA certificate PEM
 * @property {number} ca_serial - Current serial number
 * @property {number} key_size - Key size (2048, 4096)
 * @property {string} digest - Digest algorithm
 * @property {number} days_valid - Days valid
 * @property {string} [crl] - Certificate Revocation List PEM
 * @property {Date} [crl_updated_at] - CRL last update
 * @property {Date} created_at - Creation timestamp
 * @property {Date} updated_at - Update timestamp
 */

/**
 * @typedef {Object} OpenVPNStatistics
 * @property {number} total_clients - Total client count
 * @property {number} connected_clients - Connected clients
 * @property {number} revoked_clients - Revoked clients
 * @property {number} total_bytes_in - Total bytes received
 * @property {number} total_bytes_out - Total bytes sent
 * @property {Date} [last_client_connect] - Last client connection time
 * @property {Date} [last_client_disconnect] - Last client disconnect time
 */

/**
 * @typedef {Object} OpenVPNClientStats
 * @property {string} client_id - Client ID
 * @property {string} client_name - Client name
 * @property {number} total_bytes_received - Total bytes received
 * @property {number} total_bytes_sent - Total bytes sent
 * @property {number} connection_count - Total connections
 * @property {number} total_connection_time - Total connection time in seconds
 * @property {Date} [first_connection] - First connection timestamp
 * @property {Date} [last_connection] - Last connection timestamp
 */

/**
 * @typedef {Object} OpenVPNMetrics
 * @property {number} total_interfaces - Total interface count
 * @property {number} active_interfaces - Active interfaces
 * @property {number} total_clients - Total clients
 * @property {number} connected_clients - Connected clients
 * @property {number} total_traffic_bytes - Total traffic in bytes
 * @property {Object} interfaces_by_status - Interfaces grouped by status
 * @property {Object} clients_by_type - Clients grouped by type
 */

/**
 * @typedef {Object} OpenVPNConnectionHistoryEntry
 * @property {Date} timestamp - Entry timestamp
 * @property {number} connected_clients - Clients connected at this time
 * @property {number} bytes_received - Bytes received
 * @property {number} bytes_sent - Bytes sent
 */

/**
 * @typedef {Object} OpenVPNHookConfig
 * @property {string} hook_type - Hook type (client-connect, client-disconnect, auth)
 * @property {boolean} enabled - Hook enabled status
 * @property {string} script - Script path or content
 */

// ============================================================================
// REQUEST TYPES
// ============================================================================

/**
 * @typedef {Object} CreateInterfaceRequest
 * @property {string} agent_id - Agent ID
 * @property {string} interface_name - Interface name
 * @property {string} interface_type - Interface type
 * @property {string} interface_role - Interface role
 * @property {string} interface_mode - Interface mode
 * @property {string} [listen_address] - Listen address
 * @property {number} listen_port - Listen port
 * @property {string} [protocol] - Protocol
 * @property {string} [device_type] - Device type
 * @property {string} [topology] - Topology
 * @property {string} [server_network] - Server network CIDR
 * @property {string} [server_network_ipv6] - IPv6 network
 * @property {string[]} [push_routes] - Routes to push
 * @property {string[]} [push_dns] - DNS servers
 * @property {number} [ca_id] - CA ID
 * @property {string} [cipher] - Cipher
 * @property {string} [auth_digest] - Auth digest
 * @property {string} [tls_version_min] - Min TLS version
 * @property {number} [keepalive_interval] - Keepalive interval
 * @property {number} [keepalive_timeout] - Keepalive timeout
 * @property {number} [max_clients] - Max clients
 * @property {boolean} [duplicate_cn] - Allow duplicate CN
 * @property {number} [log_verbosity] - Log verbosity
 * @property {boolean} [autostart] - Autostart on boot
 */

/**
 * @typedef {Object} UpdateInterfaceRequest
 * @property {string} [listen_address] - Listen address
 * @property {number} [listen_port] - Listen port
 * @property {string[]} [push_routes] - Routes to push
 * @property {string[]} [push_dns] - DNS servers
 * @property {string} [cipher] - Cipher
 * @property {number} [max_clients] - Max clients
 * @property {number} [log_verbosity] - Log verbosity
 */

/**
 * @typedef {Object} CreateClientRequest
 * @property {string} client_name - Client name (CN)
 * @property {string} [client_type] - Client type
 * @property {string} [user_id] - User ID
 * @property {string} [assigned_ip] - Static IP
 * @property {string[]} [push_routes] - Client routes
 * @property {string[]} [iroute] - Accessible networks
 * @property {string} [ccd_config] - CCD config
 */

/**
 * @typedef {Object} UpdateClientRequest
 * @property {string} [assigned_ip] - Static IP
 * @property {string[]} [push_routes] - Client routes
 * @property {string[]} [iroute] - Accessible networks
 * @property {string} [ccd_config] - CCD config
 */

/**
 * @typedef {Object} CreateCARequest
 * @property {string} name - CA name
 * @property {string} agent_id - Agent ID
 * @property {number} [key_size] - Key size (2048, 4096)
 * @property {number} [days_valid] - Days valid
 * @property {string} [country] - Country code
 * @property {string} [state] - State/Province
 * @property {string} [locality] - City/Locality
 * @property {string} [organization] - Organization
 * @property {string} [organizational_unit] - Organizational Unit
 */

// ============================================================================
// RESPONSE TYPES
// ============================================================================

/**
 * @typedef {Object} APIResponse
 * @property {string} status - Response status (success, error)
 * @property {*} data - Response data
 * @property {string} [message] - Optional message
 * @property {string} [error] - Error message if status is error
 */

/**
 * @typedef {Object} InterfaceListResponse
 * @property {string} status - Response status
 * @property {Object} data - Response data
 * @property {OpenVPNInterface[]} data.interfaces - Interface list
 * @property {number} data.total - Total count
 */

/**
 * @typedef {Object} ClientListResponse
 * @property {string} status - Response status
 * @property {Object} data - Response data
 * @property {OpenVPNClient[]} data.clients - Client list
 * @property {number} data.total - Total count
 */

/**
 * @typedef {Object} CAListResponse
 * @property {string} status - Response status
 * @property {Object} data - Response data
 * @property {OpenVPNCA[]} data.cas - CA list
 * @property {number} data.total - Total count
 */

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

/**
 * Validate CIDR notation
 * @param {string} cidr - CIDR to validate
 * @returns {boolean} True if valid
 */
export function validateCIDR(cidr) {
  if (!cidr || typeof cidr !== 'string') {
    return false
  }

  const cidrRegex = /^(\d{1,3}\.){3}\d{1,3}\/\d{1,2}$/
  if (!cidrRegex.test(cidr)) {
    return false
  }

  const [ip, mask] = cidr.split('/')
  const maskNum = parseInt(mask, 10)

  if (maskNum < 0 || maskNum > 32) {
    return false
  }

  const octets = ip.split('.')
  for (const octet of octets) {
    const num = parseInt(octet, 10)
    if (num < 0 || num > 255) {
      return false
    }
  }

  return true
}

/**
 * Validate port number
 * @param {number} port - Port number
 * @returns {boolean} True if valid
 */
export function validatePort(port) {
  const portNum = parseInt(port, 10)
  return portNum >= 1 && portNum <= 65535
}

/**
 * Format bytes to human-readable string
 * @param {number} bytes - Bytes
 * @param {number} [decimals=2] - Decimal places
 * @returns {string} Formatted string
 */
export function formatBytes(bytes, decimals = 2) {
  if (!bytes || bytes === 0) return tr('0 Bytes')

  const k = 1024
  const dm = decimals < 0 ? 0 : decimals
  const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB', 'PB']

  const i = Math.floor(Math.log(bytes) / Math.log(k))

  return `${parseFloat((bytes / Math.pow(k, i)).toFixed(dm))} ${sizes[i]}`
}

/**
 * Format status for display
 * @param {string} status - Status value
 * @returns {Object} Status display info
 */
export function formatStatus(status) {
  const statusMap = {
    active: {
      label: tr('Active'),
      color: 'success',
      bgColor: 'bg-success/10',
      textColor: 'text-success-600 dark:text-success-400',
      badgeColor: 'bg-success',
      ringColor: 'ring-success/20'
    },
    inactive: {
      label: tr('Inactive'),
      color: 'secondary',
      bgColor: 'bg-secondary/10',
      textColor: 'text-secondary-600 dark:text-secondary-400',
      badgeColor: 'bg-secondary',
      ringColor: 'ring-secondary/20'
    },
    error: {
      label: tr('Error'),
      color: 'error',
      bgColor: 'bg-error/10',
      textColor: 'text-error-600 dark:text-error-400',
      badgeColor: 'bg-error',
      ringColor: 'ring-error/20'
    },
    starting: {
      label: tr('Starting'),
      color: 'warning',
      bgColor: 'bg-warning/10',
      textColor: 'text-warning-600 dark:text-warning-400',
      badgeColor: 'bg-warning',
      ringColor: 'ring-warning/20'
    },
    stopping: {
      label: tr('Stopping'),
      color: 'warning',
      bgColor: 'bg-warning/10',
      textColor: 'text-warning-600 dark:text-warning-400',
      badgeColor: 'bg-warning',
      ringColor: 'ring-warning/20'
    }
  }

  return statusMap[status] || statusMap.inactive
}

/**
 * Format protocol for display
 * @param {string} protocol - Protocol value
 * @returns {string} Formatted protocol
 */
export function formatProtocol(protocol) {
  if (!protocol) return tr('UDP')
  return protocol.toUpperCase()
}

/**
 * Validate client name
 * @param {string} name - Client name
 * @returns {boolean} True if valid
 */
export function validateClientName(name) {
  if (!name || typeof name !== 'string') {
    return false
  }

  // Only letters, numbers, dots, dashes, underscores
  return /^[a-zA-Z0-9._-]+$/.test(name)
}

/**
 * Get default cipher
 * @returns {string} Default cipher
 */
export function getDefaultCipher() {
  return Cipher.AES_256_GCM
}

/**
 * Get default auth digest
 * @returns {string} Default auth digest
 */
export function getDefaultAuthDigest() {
  return AuthDigest.SHA256
}

/**
 * Get default TLS version
 * @returns {string} Default TLS version
 */
export function getDefaultTLSVersion() {
  return TLSVersion.TLS_1_2
}

/**
 * Get cipher options for select
 * @returns {Array<{value: string, label: string}>} Cipher options
 */
export function getCipherOptions() {
  return Object.entries(Cipher).map(([key, value]) => ({
    value,
    label: value
  }))
}

/**
 * Get auth digest options for select
 * @returns {Array<{value: string, label: string}>} Auth digest options
 */
export function getAuthDigestOptions() {
  return Object.entries(AuthDigest).map(([key, value]) => ({
    value,
    label: value
  }))
}

/**
 * Get protocol options for select
 * @returns {Array<{value: string, label: string}>} Protocol options
 */
export function getProtocolOptions() {
  return Object.entries(Protocol).map(([key, value]) => ({
    value,
    label: value.toUpperCase()
  }))
}

/**
 * Get device type options for select
 * @returns {Array<{value: string, label: string}>} Device type options
 */
export function getDeviceTypeOptions() {
  return Object.entries(DeviceType).map(([key, value]) => ({
    value,
    label: value.toUpperCase()
  }))
}

/**
 * Get topology options for select
 * @returns {Array<{value: string, label: string}>} Topology options
 */
export function getTopologyOptions() {
  return Object.entries(Topology).map(([key, value]) => ({
    value,
    label: value.charAt(0).toUpperCase() + value.slice(1)
  }))
}
