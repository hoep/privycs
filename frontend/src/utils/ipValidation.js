/**
 * IP Address Validation Utility
 * Supports IPv4 and IPv6 address validation (without CIDR prefix)
 */

/**
 * Validate IPv4 address
 * @param {string} ip - IPv4 address string (e.g., "192.168.1.1")
 * @returns {boolean}
 */
export function isValidIPv4(ip) {
  const ipv4Regex = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/
  const match = ip.match(ipv4Regex)

  if (!match) return false

  // Validate octets (0-255)
  for (let i = 1; i <= 4; i++) {
    const octet = parseInt(match[i], 10)
    if (octet < 0 || octet > 255) return false
  }

  return true
}

/**
 * Validate IPv6 address
 * @param {string} ip - IPv6 address string (e.g., "2001:db8::1")
 * @returns {boolean}
 */
export function isValidIPv6(ip) {
  // IPv6 address validation
  // Supports full notation, compressed notation (::), and mixed notation
  const ipv6Regex = /^(([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|::)$/

  return ipv6Regex.test(ip)
}

/**
 * Validate IP address (IPv4 or IPv6)
 * @param {string} ip - IP address string
 * @returns {boolean}
 */
export function isValidIP(ip) {
  if (!ip || typeof ip !== 'string') return false

  const trimmed = ip.trim()
  if (!trimmed) return false

  return isValidIPv4(trimmed) || isValidIPv6(trimmed)
}

/**
 * Get IP version
 * @param {string} ip - IP address string
 * @returns {4|6|null} - IP version or null if invalid
 */
export function getIPVersion(ip) {
  if (!ip || typeof ip !== 'string') return null

  const trimmed = ip.trim()
  if (!trimmed) return null

  if (isValidIPv4(trimmed)) return 4
  if (isValidIPv6(trimmed)) return 6

  return null
}

/**
 * Format IP validation error message
 * @param {string} ip - Invalid IP address
 * @returns {string}
 */
export function formatIPValidationError(ip) {
  if (!ip || !ip.trim()) {
    return 'IP address is required'
  }

  return `Invalid IP address: ${ip}`
}
