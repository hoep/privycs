/**
 * Whitelist API Service
 * Handles all API calls for CrowdSec whitelist management
 */

import { tr } from '@/i18n'
import { apiRequest } from '@/config/api'

const API_BASE = '/api/v1/admin'

/**
 * Get all whitelist entries for an agent
 * @param {string} agentId - Agent ID
 * @returns {Promise<Object>} Whitelist entries response
 */
export async function getWhitelistEntries(agentId) {
  return await apiRequest(`${API_BASE}/agent/${agentId}/crowdsec/whitelist`, {
    method: 'GET'
  })
}

/**
 * Add new whitelist entry
 * @param {string} agentId - Agent ID
 * @param {Object} entry - Whitelist entry data
 * @param {string} entry.cidr_notation - IP or CIDR (e.g., "192.168.1.0/24")
 * @param {string} entry.whitelist_type - Type: "ip" or "cidr"
 * @param {string} [entry.reason] - Reason for whitelisting
 * @param {boolean} [entry.defer_sync] - Only store it, see syncWhitelist
 * @returns {Promise<Object>} Creation response
 */
export async function addWhitelistEntry(agentId, entry) {
  return await apiRequest(`${API_BASE}/agent/${agentId}/crowdsec/whitelist`, {
    method: 'POST',
    body: JSON.stringify(entry)
  })
}

/**
 * Push the stored whitelist to the site and wait until it is in force
 * @param {string} agentId - Agent ID
 * @returns {Promise<Object>} Sync response
 */
export async function syncWhitelist(agentId) {
  return await apiRequest(`${API_BASE}/agent/${agentId}/crowdsec/whitelist/sync`, { method: 'POST' })
}

/**
 * Update existing whitelist entry
 * @param {string} agentId - Agent ID
 * @param {number} entryId - Entry ID
 * @param {Object} entry - Updated entry data
 * @returns {Promise<Object>} Update response
 */
export async function updateWhitelistEntry(agentId, entryId, entry) {
  return await apiRequest(`${API_BASE}/agent/${agentId}/crowdsec/whitelist/${entryId}`, {
    method: 'PUT',
    body: JSON.stringify(entry)
  })
}

/**
 * Delete whitelist entry
 * @param {string} agentId - Agent ID
 * @param {number} entryId - Entry ID
 * @returns {Promise<Object>} Deletion response
 */
export async function deleteWhitelistEntry(agentId, entryId) {
  return await apiRequest(`${API_BASE}/agent/${agentId}/crowdsec/whitelist/${entryId}`, {
    method: 'DELETE'
  })
}

/**
 * Validate IP or CIDR notation
 * @param {string} input - IP or CIDR to validate
 * @returns {Object} Validation result { valid: boolean, type: 'ip'|'cidr', message: string }
 */
export function validateIPOrCIDR(input) {
  if (!input || typeof input !== 'string') {
    return { valid: false, type: null, message: tr('Input cannot be empty') }
  }

  const trimmed = input.trim()

  // Check for CIDR notation
  if (trimmed.includes('/')) {
    return validateCIDR(trimmed)
  }

  // Validate as single IP
  return validateIP(trimmed)
}

/**
 * Validate single IP address
 * @param {string} ip - IP address to validate
 * @returns {Object} Validation result
 */
function validateIP(ip) {
  // IPv4 pattern
  const ipv4Pattern = /^(\d{1,3}\.){3}\d{1,3}$/

  // Comprehensive IPv6 pattern supporting all valid formats:
  // - Compressed notation: 2001:db8::1
  // - Full notation: 2001:0db8:0000:0000:0000:0000:0000:0001
  // - Mixed IPv4/IPv6: ::ffff:192.0.2.1
  // - Link-local: fe80::1
  // - Loopback: ::1
  // - All zeros: ::
  const ipv6Pattern = /^(([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$/

  if (ipv4Pattern.test(ip)) {
    // Validate IPv4 octets
    const octets = ip.split('.')
    for (const octet of octets) {
      const num = parseInt(octet, 10)
      if (num < 0 || num > 255) {
        return { valid: false, type: null, message: tr('Invalid IPv4 octet (must be 0-255)') }
      }
    }
    return { valid: true, type: 'ip', message: tr('Valid IPv4 address') }
  }

  if (ipv6Pattern.test(ip)) {
    return { valid: true, type: 'ip', message: tr('Valid IPv6 address') }
  }

  return { valid: false, type: null, message: tr('Invalid IP address format') }
}

/**
 * Validate CIDR notation
 * @param {string} cidr - CIDR notation to validate
 * @returns {Object} Validation result
 */
function validateCIDR(cidr) {
  const parts = cidr.split('/')
  if (parts.length !== 2) {
    return { valid: false, type: null, message: tr('Invalid CIDR format (must be IP/prefix)') }
  }

  const [ip, prefix] = parts

  // Validate IP part
  const ipValidation = validateIP(ip)
  if (!ipValidation.valid) {
    return { valid: false, type: null, message: tr('Invalid CIDR IP part: {0}', [ipValidation.message]) }
  }

  // Validate prefix
  const prefixNum = parseInt(prefix, 10)
  if (isNaN(prefixNum)) {
    return { valid: false, type: null, message: tr('Invalid CIDR prefix (must be a number)') }
  }

  // Check prefix range based on IP type.
  //
  // The family test must key off the colon, not the dot. IPv4-mapped and
  // IPv4-embedded IPv6 addresses (::ffff:192.0.2.0, 64:ff9b::192.0.2.1) contain
  // dots, so `ip.includes('.')` classified them as IPv4 and capped their prefix
  // at 32 -- rejecting every such CIDR with a prefix above /32 (e.g. the /120 a
  // mapped host range needs) even though validateIP had just accepted the address.
  // Only IPv6 can contain a colon, and IPv4 never does, so the colon is the
  // reliable discriminator.
  const isIPv4 = !ip.includes(':')
  const maxPrefix = isIPv4 ? 32 : 128

  if (prefixNum < 0 || prefixNum > maxPrefix) {
    return {
      valid: false,
      type: null,
      message: tr('Invalid {0} CIDR prefix (must be 0-{1})', [isIPv4 ? 'IPv4' : 'IPv6', maxPrefix])
    }
  }

  return { valid: true, type: 'cidr', message: tr('Valid CIDR notation') }
}
