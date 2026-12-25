import { tr } from '@/i18n'
/**
 * IP Subnet Calculator Utility
 *
 * Implements CIDR subnet arithmetic for calculating Allowed IPs
 * by excluding specific networks from allowed networks.
 *
 * Based on the algorithm from WireGuard-Allowed-IPs-Excluder
 * https://github.com/ZerGo0/WireGuard-Allowed-IPs-Excluder
 */

/**
 * IPv4 Network class for subnet arithmetic
 */
class IPv4Network {
  constructor(cidr) {
    const [address, prefixLen] = cidr.split('/')
    this.address = address
    this.prefixLength = parseInt(prefixLen, 10)
    this.version = 4

    // Convert address to 32-bit integer
    const octets = address.split('.').map(o => parseInt(o, 10))
    this.addressInt = (octets[0] << 24) | (octets[1] << 16) | (octets[2] << 8) | octets[3]
    this.addressInt = this.addressInt >>> 0 // Ensure unsigned

    // Calculate network mask and network address
    this.mask = this.prefixLength === 0 ? 0 : (0xFFFFFFFF << (32 - this.prefixLength)) >>> 0
    this.networkInt = (this.addressInt & this.mask) >>> 0
    this.broadcastInt = (this.networkInt | (~this.mask >>> 0)) >>> 0
  }

  /**
   * Get CIDR string representation
   */
  toString() {
    const o1 = (this.networkInt >>> 24) & 0xFF
    const o2 = (this.networkInt >>> 16) & 0xFF
    const o3 = (this.networkInt >>> 8) & 0xFF
    const o4 = this.networkInt & 0xFF
    return `${o1}.${o2}.${o3}.${o4}/${this.prefixLength}`
  }

  /**
   * Check if this network is a subnet of another network
   */
  subnetOf(other) {
    if (this.version !== other.version) return false
    if (this.prefixLength <= other.prefixLength) return false

    // Check if this network falls within the other network
    // Use >>> 0 to ensure unsigned comparison (JavaScript treats high bit as sign)
    return ((this.networkInt & other.mask) >>> 0) === other.networkInt
  }

  /**
   * Check if this network overlaps with another network
   */
  overlaps(other) {
    if (this.version !== other.version) return false

    // Two networks overlap if either contains the start of the other
    const thisStart = this.networkInt
    const thisEnd = this.broadcastInt
    const otherStart = other.networkInt
    const otherEnd = other.broadcastInt

    return !(thisEnd < otherStart || otherEnd < thisStart)
  }

  /**
   * Exclude a subnet from this network, returning the remaining subnets
   * This is the key algorithm for subnet exclusion
   *
   * Algorithm: For each prefix level from the excluded network down to the parent,
   * find the sibling subnet by flipping the bit at that prefix position.
   * At prefix N, flip bit N (0-indexed from left) = bit (32-N) from right.
   */
  addressExclude(other) {
    if (this.version !== other.version) return [this]
    if (!other.subnetOf(this) && !this.equals(other)) return [this]

    const results = []
    let currentPrefix = other.prefixLength
    let currentNetwork = other.networkInt

    // Work backwards from the excluded network to this network
    while (currentPrefix > this.prefixLength) {
      // The bit to flip is at position (32 - currentPrefix) from the right
      const siblingBit = (1 << (32 - currentPrefix)) >>> 0
      const siblingNetwork = (currentNetwork ^ siblingBit) >>> 0

      // Ensure sibling is within our network
      // Use >>> 0 to ensure unsigned comparison (JavaScript treats high bit as sign)
      if (((siblingNetwork & this.mask) >>> 0) === this.networkInt) {
        results.push(IPv4Network.fromInt(siblingNetwork, currentPrefix))
      }

      // Mask down to the parent prefix level
      currentPrefix--
      const mask = currentPrefix === 0 ? 0 : (0xFFFFFFFF << (32 - currentPrefix)) >>> 0
      currentNetwork = (currentNetwork & mask) >>> 0
    }

    return results
  }

  /**
   * Check equality with another network
   */
  equals(other) {
    return this.version === other.version &&
           this.networkInt === other.networkInt &&
           this.prefixLength === other.prefixLength
  }

  /**
   * Create from integer address and prefix
   */
  static fromInt(addressInt, prefixLength) {
    const o1 = (addressInt >>> 24) & 0xFF
    const o2 = (addressInt >>> 16) & 0xFF
    const o3 = (addressInt >>> 8) & 0xFF
    const o4 = addressInt & 0xFF
    return new IPv4Network(`${o1}.${o2}.${o3}.${o4}/${prefixLength}`)
  }
}

/**
 * IPv6 Network class for subnet arithmetic
 * Uses BigInt for 128-bit address handling
 */
class IPv6Network {
  constructor(cidr) {
    const [address, prefixLen] = cidr.split('/')
    this.address = address
    this.prefixLength = parseInt(prefixLen, 10)
    this.version = 6

    // Expand and parse IPv6 address
    this.addressBigInt = this.parseIPv6(address)

    // Calculate network mask and network address
    this.mask = this.prefixLength === 0 ? 0n : ((1n << 128n) - 1n) << BigInt(128 - this.prefixLength)
    this.networkBigInt = this.addressBigInt & this.mask
    this.broadcastBigInt = this.networkBigInt | ((1n << BigInt(128 - this.prefixLength)) - 1n)
  }

  /**
   * Parse IPv6 address string to BigInt
   */
  parseIPv6(address) {
    // Handle :: compression
    let parts = address.split(':')

    // Find :: and expand it
    const emptyIndex = parts.indexOf('')
    if (emptyIndex !== -1) {
      const before = parts.slice(0, emptyIndex).filter(p => p !== '')
      const after = parts.slice(emptyIndex + 1).filter(p => p !== '')
      const missing = 8 - before.length - after.length
      parts = [...before, ...Array(missing).fill('0'), ...after]
    }

    // Ensure we have 8 parts
    while (parts.length < 8) parts.push('0')

    // Convert to BigInt
    let result = 0n
    for (let i = 0; i < 8; i++) {
      const value = BigInt(parseInt(parts[i] || '0', 16))
      result = (result << 16n) | value
    }

    return result
  }

  /**
   * Convert BigInt back to IPv6 string
   */
  bigIntToIPv6(value) {
    const parts = []
    for (let i = 0; i < 8; i++) {
      const part = (value >> BigInt((7 - i) * 16)) & 0xFFFFn
      parts.push(part.toString(16))
    }

    // Find longest run of zeros for compression
    let longestStart = -1
    let longestLen = 0
    let currentStart = -1
    let currentLen = 0

    for (let i = 0; i < 8; i++) {
      if (parts[i] === '0') {
        if (currentStart === -1) {
          currentStart = i
          currentLen = 1
        } else {
          currentLen++
        }
      } else {
        if (currentLen > longestLen && currentLen > 1) {
          longestStart = currentStart
          longestLen = currentLen
        }
        currentStart = -1
        currentLen = 0
      }
    }
    if (currentLen > longestLen && currentLen > 1) {
      longestStart = currentStart
      longestLen = currentLen
    }

    // Apply compression
    if (longestStart !== -1) {
      const before = parts.slice(0, longestStart)
      const after = parts.slice(longestStart + longestLen)
      if (before.length === 0 && after.length === 0) {
        return '::'
      } else if (before.length === 0) {
        return '::' + after.join(':')
      } else if (after.length === 0) {
        return before.join(':') + '::'
      } else {
        return before.join(':') + '::' + after.join(':')
      }
    }

    return parts.join(':')
  }

  /**
   * Get CIDR string representation
   */
  toString() {
    return `${this.bigIntToIPv6(this.networkBigInt)}/${this.prefixLength}`
  }

  /**
   * Check if this network is a subnet of another network
   */
  subnetOf(other) {
    if (this.version !== other.version) return false
    if (this.prefixLength <= other.prefixLength) return false

    return (this.networkBigInt & other.mask) === other.networkBigInt
  }

  /**
   * Check if this network overlaps with another network
   */
  overlaps(other) {
    if (this.version !== other.version) return false

    const thisStart = this.networkBigInt
    const thisEnd = this.broadcastBigInt
    const otherStart = other.networkBigInt
    const otherEnd = other.broadcastBigInt

    return !(thisEnd < otherStart || otherEnd < thisStart)
  }

  /**
   * Exclude a subnet from this network
   *
   * Algorithm: For each prefix level from the excluded network down to the parent,
   * find the sibling subnet by flipping the bit at that prefix position.
   * At prefix N, flip bit N (0-indexed from left) = bit (128-N) from right.
   */
  addressExclude(other) {
    if (this.version !== other.version) return [this]
    if (!other.subnetOf(this) && !this.equals(other)) return [this]

    const results = []
    let currentPrefix = other.prefixLength
    let currentNetwork = other.networkBigInt

    while (currentPrefix > this.prefixLength) {
      // The bit to flip is at position (128 - currentPrefix) from the right
      const siblingBit = 1n << BigInt(128 - currentPrefix)
      const siblingNetwork = currentNetwork ^ siblingBit

      if ((siblingNetwork & this.mask) === this.networkBigInt) {
        results.push(IPv6Network.fromBigInt(siblingNetwork, currentPrefix))
      }

      // Mask down to the parent prefix level
      currentPrefix--
      const mask = currentPrefix === 0 ? 0n : ((1n << 128n) - 1n) << BigInt(128 - currentPrefix)
      currentNetwork = currentNetwork & mask
    }

    return results
  }

  /**
   * Check equality
   */
  equals(other) {
    return this.version === other.version &&
           this.networkBigInt === other.networkBigInt &&
           this.prefixLength === other.prefixLength
  }

  /**
   * Create from BigInt and prefix
   */
  static fromBigInt(addressBigInt, prefixLength) {
    const temp = new IPv6Network('::/0')
    temp.prefixLength = prefixLength
    temp.networkBigInt = addressBigInt
    temp.mask = prefixLength === 0 ? 0n : ((1n << 128n) - 1n) << BigInt(128 - prefixLength)
    temp.broadcastBigInt = addressBigInt | ((1n << BigInt(128 - prefixLength)) - 1n)
    return temp
  }
}

/**
 * Parse a CIDR string into the appropriate Network object
 * @param {string} cidr - CIDR notation string (e.g., "10.0.0.0/8" or "2001:db8::/32")
 * @returns {IPv4Network|IPv6Network|null}
 */
export function parseNetwork(cidr) {
  if (!cidr || typeof cidr !== 'string') return null

  const trimmed = cidr.trim()
  if (!trimmed.includes('/')) return null

  try {
    if (trimmed.includes(':')) {
      return new IPv6Network(trimmed)
    } else {
      return new IPv4Network(trimmed)
    }
  } catch (e) {
    console.error('Failed to parse network:', cidr, e)
    return null
  }
}

/**
 * Parse comma-separated list of CIDRs
 * @param {string} cidrList - Comma-separated CIDR strings
 * @returns {{networks: Array, invalidCIDRs: string[]}}
 */
export function parseNetworkList(cidrList) {
  if (!cidrList || typeof cidrList !== 'string') {
    return { networks: [], invalidCIDRs: [] }
  }

  const items = cidrList.split(/[,;\n]/).map(s => s.trim()).filter(s => s)
  const networks = []
  const invalidCIDRs = []

  for (const item of items) {
    const network = parseNetwork(item)
    if (network) {
      networks.push(network)
    } else {
      invalidCIDRs.push(item)
    }
  }

  return { networks, invalidCIDRs }
}

/**
 * Exclude networks from allowed networks
 * Core algorithm: removes disallowed network ranges from allowed ranges
 *
 * @param {Array} allowedNetworks - Array of Network objects to start with
 * @param {Array} disallowedNetworks - Array of Network objects to exclude
 * @returns {Array} - Array of remaining Network objects
 */
export function excludeNetworks(allowedNetworks, disallowedNetworks) {
  let remaining = new Set(allowedNetworks)

  for (const disallowed of disallowedNetworks) {
    const newRemaining = new Set()

    for (const allowed of remaining) {
      if (allowed.version === disallowed.version) {
        if (disallowed.subnetOf(allowed) || disallowed.equals(allowed)) {
          // Disallowed is within or equals allowed - split it
          const excluded = allowed.addressExclude(disallowed)
          for (const net of excluded) {
            newRemaining.add(net)
          }
        } else if (allowed.subnetOf(disallowed)) {
          // Allowed is completely within disallowed - remove it entirely
          // Don't add to newRemaining
        } else if (allowed.overlaps(disallowed)) {
          // Partial overlap - more complex handling
          // For simplicity, keep the allowed network (conservative approach)
          // A full implementation would split the overlapping portion
          newRemaining.add(allowed)
        } else {
          // No overlap - keep the allowed network
          newRemaining.add(allowed)
        }
      } else {
        // Different IP versions - no interaction
        newRemaining.add(allowed)
      }
    }

    remaining = newRemaining
  }

  return Array.from(remaining)
}

/**
 * Sort networks by IP version (IPv4 first) then by address
 * @param {Array} networks - Array of Network objects
 * @returns {Array} - Sorted array
 */
export function sortNetworks(networks) {
  const ipv4 = networks.filter(n => n.version === 4)
  const ipv6 = networks.filter(n => n.version === 6)

  ipv4.sort((a, b) => a.networkInt - b.networkInt)
  ipv6.sort((a, b) => {
    if (a.networkBigInt < b.networkBigInt) return -1
    if (a.networkBigInt > b.networkBigInt) return 1
    return 0
  })

  return [...ipv4, ...ipv6]
}

/**
 * Main function: Calculate allowed IPs by excluding specific networks
 *
 * @param {string} allowedIPs - Comma-separated allowed CIDRs (e.g., "0.0.0.0/0, ::/0")
 * @param {string} excludedIPs - Comma-separated excluded CIDRs (e.g., "192.168.0.0/16, 10.0.0.0/8")
 * @returns {{result: string, networks: Array, error: string|null}}
 */
export function calculateAllowedIPs(allowedIPs, excludedIPs) {
  // Parse allowed networks
  const { networks: allowed, invalidCIDRs: invalidAllowed } = parseNetworkList(allowedIPs)

  if (invalidAllowed.length > 0) {
    return {
      result: '',
      networks: [],
      error: tr('Invalid allowed IPs: {0}', [invalidAllowed.join(', ')])
    }
  }

  if (allowed.length === 0) {
    return {
      result: '',
      networks: [],
      error: tr('No valid allowed IPs provided')
    }
  }

  // Parse excluded networks
  const { networks: excluded, invalidCIDRs: invalidExcluded } = parseNetworkList(excludedIPs)

  if (invalidExcluded.length > 0) {
    return {
      result: '',
      networks: [],
      error: tr('Invalid excluded IPs: {0}', [invalidExcluded.join(', ')])
    }
  }

  // If no exclusions, return allowed as-is
  if (excluded.length === 0) {
    const sorted = sortNetworks(allowed)
    return {
      result: sorted.map(n => n.toString()).join(', '),
      networks: sorted,
      error: null
    }
  }

  // Calculate exclusion
  const remaining = excludeNetworks(allowed, excluded)

  if (remaining.length === 0) {
    return {
      result: '',
      networks: [],
      error: tr('No IPs remaining after exclusions')
    }
  }

  // Sort and format result
  const sorted = sortNetworks(remaining)

  return {
    result: sorted.map(n => n.toString()).join(', '),
    networks: sorted,
    error: null
  }
}

/**
 * Common preset exclusions for convenience
 */
export const COMMON_EXCLUSIONS = {
  // RFC1918 private networks (IPv4 only)
  privateNetworksIPv4: '10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16',

  // RFC4193 Unique Local Addresses (IPv6 equivalent of RFC1918)
  privateNetworksIPv6: 'fc00::/7',

  // Private networks dual-stack (RFC1918 + ULA)
  privateNetworks: '10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, fc00::/7',

  // Loopback
  loopback: '127.0.0.0/8, ::1/128',

  // Link-local
  linkLocal: '169.254.0.0/16, fe80::/10',

  // Multicast
  multicast: '224.0.0.0/4, ff00::/8',

  // All local networks IPv4 (common for split tunnel excluding local)
  allLocalIPv4: '10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 127.0.0.0/8, 169.254.0.0/16',

  // All local networks IPv6
  allLocalIPv6: 'fc00::/7, fe80::/10, ::1/128, ff00::/8',

  // All local networks dual-stack
  allLocal: '10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 127.0.0.0/8, 169.254.0.0/16, fc00::/7, fe80::/10, ::1/128',

  // Comprehensive IPv4 (all special-use addresses)
  comprehensiveIPv4: '0.0.0.0/8, 10.0.0.0/8, 100.64.0.0/10, 127.0.0.0/8, 169.254.0.0/16, 172.16.0.0/12, 192.0.0.0/24, 192.0.2.0/24, 192.88.99.0/24, 192.168.0.0/16, 198.18.0.0/15, 198.51.100.0/24, 203.0.113.0/24, 224.0.0.0/4, 240.0.0.0/4, 255.255.255.255/32',

  // Comprehensive IPv6 (all special-use addresses)
  comprehensiveIPv6: '::1/128, ::/128, ::ffff:0:0/96, 64:ff9b::/96, 100::/64, 2001::/32, 2001:20::/28, 2001:db8::/32, 2002::/16, fc00::/7, fe80::/10, ff00::/8',

  // Comprehensive dual-stack (all special-use addresses)
  comprehensive: '0.0.0.0/8, 10.0.0.0/8, 100.64.0.0/10, 127.0.0.0/8, 169.254.0.0/16, 172.16.0.0/12, 192.0.0.0/24, 192.0.2.0/24, 192.88.99.0/24, 192.168.0.0/16, 198.18.0.0/15, 198.51.100.0/24, 203.0.113.0/24, 224.0.0.0/4, 240.0.0.0/4, 255.255.255.255/32, ::1/128, ::/128, ::ffff:0:0/96, 64:ff9b::/96, 100::/64, 2001::/32, 2001:20::/28, 2001:db8::/32, 2002::/16, fc00::/7, fe80::/10, ff00::/8',

  // ============================================================================
  // MICROSOFT 365 / OFFICE 365 ENDPOINTS
  // Source: https://learn.microsoft.com/en-us/microsoft-365/enterprise/urls-and-ip-address-ranges
  // ============================================================================

  // M365 Authentication Only (Azure AD / Entra ID login endpoints)
  m365Auth: '20.190.128.0/18, 40.126.0.0/18, 13.107.6.0/24, 13.107.9.0/24, 13.107.42.0/24, 13.107.43.0/24',

  // M365 Core Services (Exchange, SharePoint, Teams essential)
  m365Core: '13.107.6.0/24, 13.107.9.0/24, 13.107.18.0/24, 13.107.19.0/24, 13.107.42.0/24, 13.107.43.0/24, 13.107.128.0/22, 13.107.136.0/22, 20.190.128.0/18, 40.126.0.0/18, 52.96.0.0/14, 52.108.0.0/14, 52.112.0.0/14, 104.146.128.0/17, 150.171.32.0/22, 150.171.40.0/22',

  // M365 Full (comprehensive - all optimize + allow categories)
  m365Full: '13.64.0.0/11, 13.96.0.0/13, 13.104.0.0/14, 13.107.6.0/24, 13.107.9.0/24, 13.107.18.0/24, 13.107.19.0/24, 13.107.42.0/24, 13.107.43.0/24, 13.107.128.0/22, 13.107.136.0/22, 20.20.32.0/19, 20.190.128.0/18, 20.231.128.0/19, 40.96.0.0/13, 40.104.0.0/15, 40.126.0.0/18, 52.96.0.0/14, 52.100.0.0/14, 52.104.0.0/14, 52.108.0.0/14, 52.112.0.0/14, 52.120.0.0/14, 52.238.119.141/32, 52.244.37.168/32, 52.244.160.207/32, 104.146.128.0/17, 131.253.33.215/32, 132.245.0.0/16, 150.171.32.0/22, 150.171.40.0/22, 191.234.140.0/22, 204.79.197.215/32',

  // M365 Teams Media (for optimal voice/video quality - UDP ports 3478-3481)
  m365TeamsMedia: '13.107.64.0/18, 52.112.0.0/14, 52.120.0.0/14, 52.238.119.141/32, 52.244.160.207/32',

  // M365 Exchange Online
  m365Exchange: '13.107.6.152/31, 13.107.18.10/31, 13.107.128.0/22, 23.103.160.0/20, 40.96.0.0/13, 40.104.0.0/15, 52.96.0.0/14, 52.100.0.0/14, 52.238.78.88/32, 104.47.0.0/17, 150.171.32.0/22, 191.234.140.0/22',

  // M365 SharePoint Online
  m365SharePoint: '13.107.136.0/22, 40.108.128.0/17, 52.104.0.0/14, 104.146.128.0/17, 150.171.40.0/22'
}

/**
 * Default allowed IPs for different tunnel types
 */
export const DEFAULT_ALLOWED = {
  fullTunnel: '0.0.0.0/0, ::/0',
  fullTunnelIPv4Only: '0.0.0.0/0',
  fullTunnelIPv6Only: '::/0'
}

/**
 * Convert CIDR prefix length to dotted decimal netmask
 * @param {number} prefix - CIDR prefix length (0-32)
 * @returns {string} Dotted decimal netmask (e.g., "255.255.255.0")
 */
export function prefixToNetmask(prefix) {
  if (prefix < 0 || prefix > 32) return '0.0.0.0'
  const mask = prefix === 0 ? 0 : (0xFFFFFFFF << (32 - prefix)) >>> 0
  const o1 = (mask >>> 24) & 0xFF
  const o2 = (mask >>> 16) & 0xFF
  const o3 = (mask >>> 8) & 0xFF
  const o4 = mask & 0xFF
  return `${o1}.${o2}.${o3}.${o4}`
}

/**
 * Format networks as OpenVPN push route commands
 * @param {Array} networks - Array of Network objects
 * @returns {string[]} Array of push route strings
 */
export function formatAsOpenVPNPushRoutes(networks) {
  const routes = []
  for (const net of networks) {
    if (net.version === 4) {
      const netmask = prefixToNetmask(net.prefixLength)
      const o1 = (net.networkInt >>> 24) & 0xFF
      const o2 = (net.networkInt >>> 16) & 0xFF
      const o3 = (net.networkInt >>> 8) & 0xFF
      const o4 = net.networkInt & 0xFF
      routes.push(`route ${o1}.${o2}.${o3}.${o4} ${netmask}`)
    }
    // Note: IPv6 push routes use different format, skip for now
  }
  return routes
}

/**
 * Calculate allowed IPs and format for OpenVPN push routes
 * @param {string} allowedIPs - Comma-separated allowed CIDRs
 * @param {string} excludedIPs - Comma-separated excluded CIDRs
 * @returns {{pushRoutes: string[], cidrRoutes: string[], error: string|null}}
 */
export function calculateOpenVPNPushRoutes(allowedIPs, excludedIPs) {
  const result = calculateAllowedIPs(allowedIPs, excludedIPs)

  if (result.error) {
    return {
      pushRoutes: [],
      cidrRoutes: [],
      error: result.error
    }
  }

  return {
    pushRoutes: formatAsOpenVPNPushRoutes(result.networks),
    cidrRoutes: result.networks.map(n => n.toString()),
    error: null
  }
}

export { IPv4Network, IPv6Network }
