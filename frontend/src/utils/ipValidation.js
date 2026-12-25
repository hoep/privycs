import { tr } from '@/i18n'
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
    return tr('IP address is required')
  }

  return tr('Invalid IP address: {0}', [ip])
}

/**
 * Whether an endpoint host ("10.0.0.5", "[fd00::1]", "vpn.example.com") is an
 * address only reachable inside a private network: RFC 1918, carrier-grade
 * NAT (100.64.0.0/10), loopback, link-local, IPv6 unique-local or
 * link-local. Hostnames return false (they cannot be judged here).
 * @param {string} host
 * @returns {boolean}
 */
export function isInternalAddress(host) {
  const h = String(host || '').trim().replace(/^\[|\]$/g, '')
  if (isValidIPv4(h)) {
    const [a, b] = h.split('.').map(Number)
    return a === 10 || a === 127 ||
      (a === 172 && b >= 16 && b <= 31) ||
      (a === 192 && b === 168) ||
      (a === 169 && b === 254) ||
      (a === 100 && b >= 64 && b <= 127)
  }
  if (isValidIPv6(h)) {
    const first = parseInt(h.split(':')[0] || '0', 16)
    return h === '::1' || (first & 0xfe00) === 0xfc00 || (first & 0xffc0) === 0xfe80
  }
  return false
}

/**
 * Host part of a WireGuard endpoint ("host:port", "[v6]:port").
 * @param {string} endpoint
 * @returns {string}
 */
export function endpointHost(endpoint) {
  const e = String(endpoint || '').trim()
  const v6 = e.match(/^\[([^\]]+)\](?::\d+)?$/)
  if (v6) return v6[1]
  const i = e.lastIndexOf(':')
  return i > 0 && e.indexOf(':') === i ? e.slice(0, i) : e
}

