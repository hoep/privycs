import { tr } from '@/i18n'
/**
 * WireGuard Configuration Parser and Role/Mode Detector
 * Analyzes WireGuard .conf files to automatically detect correct Role and Mode
 */

/**
 * Parse WireGuard configuration file
 * @param {string} configText - Raw .conf file content
 * @returns {Object} Parsed configuration
 */
export function parseWireguardConfig(configText) {
  const lines = configText.split('\n')
  const config = {
    interface: {},
    peers: [],
    postUpRules: [],
    postDownRules: []
  }

  let currentSection = null
  let currentPeer = null

  for (const line of lines) {
    const trimmed = line.trim()

    // Skip empty lines and comments
    if (!trimmed || trimmed.startsWith('#')) continue

    // Section headers
    if (trimmed === '[Interface]') {
      currentSection = 'interface'
      continue
    }
    if (trimmed === '[Peer]') {
      currentSection = 'peer'
      currentPeer = {}
      config.peers.push(currentPeer)
      continue
    }

    // Parse key-value pairs
    const match = trimmed.match(/^([^=]+)=(.+)$/)
    if (!match) continue

    const key = match[1].trim()
    const value = match[2].trim()

    if (currentSection === 'interface') {
      if (key === 'PostUp') {
        config.postUpRules.push(value)
      } else if (key === 'PostDown') {
        config.postDownRules.push(value)
      } else {
        config.interface[key] = value
      }
    } else if (currentSection === 'peer' && currentPeer) {
      currentPeer[key] = value
    }
  }

  return config
}

/**
 * Detect NAT configuration from PostUp rules
 * @param {Array<string>} postUpRules - PostUp rules from config
 * @returns {Object} NAT detection result
 */
export function detectNAT(postUpRules) {
  const natRules = {
    hasIPv4NAT: false,
    hasIPv6NAT: false,
    natType: 'none'
  }

  for (const rule of postUpRules) {
    // Check for IPv4 NAT/MASQUERADE
    if (rule.includes('iptables') && rule.includes('-t nat') &&
        (rule.includes('MASQUERADE') || rule.includes('SNAT'))) {
      natRules.hasIPv4NAT = true
    }

    // Check for IPv6 NAT/MASQUERADE
    if (rule.includes('ip6tables') && rule.includes('-t nat') &&
        (rule.includes('MASQUERADE') || rule.includes('SNAT'))) {
      natRules.hasIPv6NAT = true
    }
  }

  if (natRules.hasIPv4NAT && natRules.hasIPv6NAT) {
    natRules.natType = 'both'
  } else if (natRules.hasIPv4NAT) {
    natRules.natType = 'ipv4'
  } else if (natRules.hasIPv6NAT) {
    natRules.natType = 'ipv6'
  }

  return natRules
}

/**
 * Detect interface mode based on peers and listen port
 * @param {Object} config - Parsed configuration
 * @returns {string} Mode: 'server', 'client', or 'hybrid'
 */
export function detectMode(config) {
  const hasListenPort = config.interface.ListenPort && parseInt(config.interface.ListenPort) > 0
  const hasEndpoints = config.peers.some(peer => peer.Endpoint)

  if (hasListenPort && hasEndpoints) {
    return 'hybrid' // Both listens and connects
  } else if (hasListenPort && !hasEndpoints) {
    return 'server' // Only listens
  } else if (!hasListenPort && hasEndpoints) {
    return 'client' // Only connects
  }

  return 'server' // Default fallback
}

/**
 * Detect interface role based on NAT and peer patterns
 * @param {Object} config - Parsed configuration
 * @param {Object} natRules - NAT detection result
 * @returns {string} Role: 'server', 'routing', or 'overlay'
 */
export function detectRole(config, natRules) {
  const hasNAT = natRules.hasIPv4NAT || natRules.hasIPv6NAT
  const peers = config.peers

  // Analyze peer AllowedIPs patterns
  const peerPatterns = peers.map(peer => {
    const allowedIPs = peer.AllowedIPs || ''
    return {
      hasEndpoint: !!peer.Endpoint,
      isSingleHost: allowedIPs.includes('/32') || allowedIPs.includes('/128'),
      isNetwork: allowedIPs.includes('/24') || allowedIPs.includes('/16') || allowedIPs.includes('/8') || allowedIPs.includes('/64'),
      allowedIPs
    }
  })

  const allSingleHosts = peerPatterns.every(p => p.isSingleHost)
  const hasNetworks = peerPatterns.some(p => p.isNetwork)
  const hasEndpoints = peerPatterns.some(p => p.hasEndpoint)

  // Decision logic for role detection
  if (hasNAT && allSingleHosts && !hasEndpoints) {
    // Classic VPN server with NAT: individual clients, no site-to-site
    return 'server'
  } else if (!hasNAT && hasNetworks && hasEndpoints) {
    // Site-to-site routing: networks, endpoints, no NAT
    return 'routing'
  } else if (hasNAT && hasNetworks) {
    // Mixed: site-to-site with NAT (usually IPv6 only for specific use cases)
    // This is technically routing but with selective NAT
    // Check if it's primarily routing with some NAT or primarily NAT
    if (natRules.hasIPv4NAT) {
      // IPv4 NAT suggests server role
      return 'server'
    } else {
      // IPv6 only NAT for site-to-site is more routing-like
      return 'routing'
    }
  } else if (hasEndpoints && !hasNAT) {
    // Mesh/overlay: connects to peers, no NAT
    return 'overlay'
  }

  // Default fallback based on NAT
  return hasNAT ? 'server' : 'routing'
}

/**
 * Automatically detect Role and Mode from WireGuard configuration
 * @param {string} configText - Raw .conf file content
 * @returns {Object} Detected role and mode with confidence
 */
export function detectRoleAndMode(configText) {
  const config = parseWireguardConfig(configText)
  const natRules = detectNAT(config.postUpRules)
  const mode = detectMode(config)
  const role = detectRole(config, natRules)

  return {
    role,
    mode,
    nat: natRules,
    config,
    confidence: calculateConfidence(config, role, mode, natRules)
  }
}

/**
 * Calculate confidence level for the detection
 * @param {Object} config - Parsed configuration
 * @param {string} role - Detected role
 * @param {string} mode - Detected mode
 * @param {Object} natRules - NAT rules
 * @returns {string} Confidence level: 'high', 'medium', 'low'
 */
function calculateConfidence(config, role, mode, natRules) {
  let confidence = 'high'

  // Lower confidence for edge cases
  if (natRules.hasIPv6NAT && !natRules.hasIPv4NAT && role === 'routing') {
    confidence = 'medium' // IPv6-only NAT with routing is unusual
  }

  if (config.peers.length === 0) {
    confidence = 'low' // No peers makes detection uncertain
  }

  if (mode === 'hybrid' && role === 'server') {
    confidence = 'medium' // Server with endpoints is unusual
  }

  return confidence
}

/**
 * Generate human-readable description of detected configuration
 * @param {Object} detection - Result from detectRoleAndMode
 * @returns {string} Description
 */
export function getConfigDescription(detection) {
  const { role, mode, nat } = detection

  const roleDesc = {
    server: tr('VPN Server with NAT'),
    routing: tr('Site-to-Site Router'),
    overlay: tr('Mesh Network Node')
  }[role] || role

  const modeDesc = {
    server: tr('listening for incoming connections'),
    client: tr('connecting to remote peers'),
    hybrid: tr('both listening and connecting')
  }[mode] || mode

  const natDesc = nat.hasIPv4NAT && nat.hasIPv6NAT
    ? tr('(IPv4+IPv6 NAT)')
    : nat.hasIPv4NAT
      ? tr('(IPv4 NAT)')
      : nat.hasIPv6NAT
        ? tr('(IPv6 NAT)')
        : tr('(No NAT)')

  return `${roleDesc} ${modeDesc} ${natDesc}`
}

export default {
  parseWireguardConfig,
  detectNAT,
  detectMode,
  detectRole,
  detectRoleAndMode,
  getConfigDescription
}
