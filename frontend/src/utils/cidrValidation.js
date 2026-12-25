import { tr } from '@/i18n'
/**
 * CIDR Validation Utility
 * Supports IPv4 and IPv6 CIDR notation with multiple CIDR support
 */

/**
 * Validate IPv4 CIDR notation
 * @param {string} cidr - CIDR string (e.g., "10.0.0.0/24")
 * @returns {boolean}
 */
export function isValidIPv4CIDR(cidr) {
  const cidrRegex = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})\/(\d{1,2})$/
  const match = cidr.match(cidrRegex)

  if (!match) return false

  // Validate octets (0-255)
  for (let i = 1; i <= 4; i++) {
    const octet = parseInt(match[i], 10)
    if (octet < 0 || octet > 255) return false
  }

  // Validate prefix length (0-32)
  const prefix = parseInt(match[5], 10)
  if (prefix < 0 || prefix > 32) return false

  return true
}

/**
 * Validate IPv6 CIDR notation
 * @param {string} cidr - CIDR string (e.g., "2001:db8::/32")
 * @returns {boolean}
 */
export function isValidIPv6CIDR(cidr) {
  // Split CIDR into address and prefix
  const parts = cidr.split('/')
  if (parts.length !== 2) return false

  const address = parts[0]
  const prefix = parseInt(parts[1], 10)

  // Validate prefix length (0-128)
  if (isNaN(prefix) || prefix < 0 || prefix > 128) return false

  // IPv6 address validation (simplified)
  // Supports full notation, compressed notation (::), and mixed notation
  const ipv6Regex = /^(([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|::)$/

  return ipv6Regex.test(address)
}

/**
 * Validate single CIDR (IPv4 or IPv6)
 * @param {string} cidr - CIDR string
 * @returns {boolean}
 */
export function isValidCIDR(cidr) {
  if (!cidr || typeof cidr !== 'string') return false

  const trimmed = cidr.trim()
  if (!trimmed) return false

  // Check if it contains '/'
  if (!trimmed.includes('/')) return false

  return isValidIPv4CIDR(trimmed) || isValidIPv6CIDR(trimmed)
}

/**
 * Validate multiple CIDRs (comma-separated)
 * @param {string} cidrs - Comma-separated CIDR strings
 * @returns {{valid: boolean, invalidCIDRs: string[]}}
 */
export function validateMultipleCIDRs(cidrs) {
  if (!cidrs || typeof cidrs !== 'string') {
    return { valid: false, invalidCIDRs: [] }
  }

  // Split by comma, semicolon, or newline
  const cidrList = cidrs.split(/[,;\n]/).map(c => c.trim()).filter(c => c)

  if (cidrList.length === 0) {
    return { valid: false, invalidCIDRs: [] }
  }

  const invalidCIDRs = cidrList.filter(cidr => !isValidCIDR(cidr))

  return {
    valid: invalidCIDRs.length === 0,
    invalidCIDRs,
    validCIDRs: cidrList.filter(cidr => isValidCIDR(cidr)),
    count: cidrList.length
  }
}

/**
 * Common RFC1918 private network CIDRs
 */
export const RFC1918_PRIVATE_NETWORKS = {
  ipv4: [
    '10.0.0.0/8',        // 10.0.0.0 - 10.255.255.255
    '172.16.0.0/12',     // 172.16.0.0 - 172.31.255.255
    '192.168.0.0/16'     // 192.168.0.0 - 192.168.255.255
  ],
  ipv6: [
    'fc00::/7',          // Unique Local Addresses (ULA)
    'fe80::/10'          // Link-Local Addresses
  ]
}

/**
 * Get example CIDRs for placeholder/help text
 */
export function getExampleCIDRs() {
  return {
    single: '10.8.0.0/24',
    multiple: '10.8.0.0/24, 192.168.1.0/24',
    ipv6: '2001:db8::/32',
    rfc1918: RFC1918_PRIVATE_NETWORKS.ipv4.join(', ')
  }
}

/**
 * Format CIDR validation error message
 * @param {object} validation - Validation result from validateMultipleCIDRs
 * @returns {string}
 */
export function formatCIDRValidationError(validation) {
  if (validation.valid) return ''

  if (validation.invalidCIDRs.length === 0) {
    return tr('Please enter at least one valid CIDR notation')
  }

  if (validation.invalidCIDRs.length === 1) {
    return tr('Invalid CIDR: {0}', [validation.invalidCIDRs[0]])
  }

  return tr('Invalid CIDRs: {0}', [validation.invalidCIDRs.join(', ')])
}
