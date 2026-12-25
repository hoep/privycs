import { tr } from '@/i18n'
import { ref, computed } from 'vue'

/**
 * Convert IPv4 dotted-quad to 32-bit integer.
 * Returns null on invalid input.
 */
function ipv4ToInt(ip) {
  const parts = String(ip).split('.')
  if (parts.length !== 4) return null
  let result = 0
  for (const p of parts) {
    const n = parseInt(p, 10)
    if (Number.isNaN(n) || n < 0 || n > 255) return null
    result = (result * 256) + n
  }
  return result
}

/**
 * Parse an IPv4 CIDR string into a {start, end} range (inclusive).
 * Works on 32-bit unsigned numbers. Returns null on invalid input.
 */
function parseIPv4CIDR(cidr) {
  if (!cidr) return null
  const m = String(cidr).match(/^(\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3})\/(\d{1,2})$/)
  if (!m) return null
  const ip = ipv4ToInt(m[1])
  const prefix = parseInt(m[2], 10)
  if (ip === null || prefix < 0 || prefix > 32) return null
  // Mask via BigInt-safe arithmetic (32 bits fits in Number).
  const hostBits = 32 - prefix
  const size = hostBits === 32 ? 0x100000000 : (1 << hostBits)
  const network = Math.floor(ip / size) * size
  const broadcast = network + size - 1
  return { start: network, end: broadcast, family: 4 }
}

/**
 * Parse an IPv6 CIDR string into a {start, end} BigInt range (inclusive).
 * Returns null on invalid input. Supports compressed (::) notation.
 */
function parseIPv6CIDR(cidr) {
  if (!cidr) return null
  const m = String(cidr).match(/^([0-9a-fA-F:]+)\/(\d{1,3})$/)
  if (!m) return null
  const addr = m[1]
  const prefix = parseInt(m[2], 10)
  if (prefix < 0 || prefix > 128) return null
  if (!addr.includes(':')) return null

  // Expand :: into the appropriate number of zero groups.
  let groups
  if (addr.includes('::')) {
    const [head, tail] = addr.split('::')
    const headParts = head ? head.split(':') : []
    const tailParts = tail ? tail.split(':') : []
    const missing = 8 - headParts.length - tailParts.length
    if (missing < 0) return null
    groups = [...headParts, ...Array(missing).fill('0'), ...tailParts]
  } else {
    groups = addr.split(':')
  }
  if (groups.length !== 8) return null

  let ip = 0n
  for (const g of groups) {
    if (g === '') return null
    const n = parseInt(g, 16)
    if (Number.isNaN(n) || n < 0 || n > 0xffff) return null
    ip = (ip << 16n) | BigInt(n)
  }

  const hostBits = BigInt(128 - prefix)
  const size = 1n << hostBits
  const network = (ip / size) * size
  const broadcast = network + size - 1n
  return { start: network, end: broadcast, family: 6 }
}

/**
 * Test whether two CIDR ranges overlap. Returns true if any address is
 * contained in BOTH ranges. Works for IPv4 and IPv6 (separately — mixed
 * families never overlap). Invalid input returns false (conservative).
 *
 * Examples:
 *   cidrOverlap('10.0.0.1/24', '10.0.0.254/24') === true
 *   cidrOverlap('10.0.0.0/24', '10.0.1.0/24')   === false
 *   cidrOverlap('10.0.0.0/16', '10.0.5.0/24')   === true
 */
export function cidrOverlap(a, b) {
  if (!a || !b) return false
  // Strip whitespace and accept bare IP (treat as /32 or /128).
  const norm = (s) => {
    const v = String(s).trim()
    if (!v) return ''
    if (v.includes('/')) return v
    return v.includes(':') ? `${v}/128` : `${v}/32`
  }
  const aStr = norm(a)
  const bStr = norm(b)
  if (!aStr || !bStr) return false

  const aIs6 = aStr.includes(':')
  const bIs6 = bStr.includes(':')
  if (aIs6 !== bIs6) return false // Mixed families never overlap.

  const ra = aIs6 ? parseIPv6CIDR(aStr) : parseIPv4CIDR(aStr)
  const rb = bIs6 ? parseIPv6CIDR(bStr) : parseIPv4CIDR(bStr)
  if (!ra || !rb) return false

  // BigInt comparison works for both; coerce Number ranges to BigInt for
  // mixed-type uniformity.
  const aStart = typeof ra.start === 'bigint' ? ra.start : BigInt(ra.start)
  const aEnd = typeof ra.end === 'bigint' ? ra.end : BigInt(ra.end)
  const bStart = typeof rb.start === 'bigint' ? rb.start : BigInt(rb.start)
  const bEnd = typeof rb.end === 'bigint' ? rb.end : BigInt(rb.end)

  return aStart <= bEnd && bStart <= aEnd
}

/**
 * Interface Validation Composable
 * Provides comprehensive validation for WireGuard interface configuration
 * including port conflict detection, IP address validation, and name uniqueness checks
 */
export function useInterfaceValidation(existingInterfaces = ref([]), currentAgentId = null) {
  const errors = ref({
    interfaceName: '',
    listenPort: '',
    address: '',
    dns: '',
    mtu: ''
  })

  /**
   * Get list of already used ports from existing interfaces
   */
  const usedPorts = computed(() => {
    return existingInterfaces.value
      .map(iface => iface.listen_port)
      .filter(port => port && port > 0)
  })

  /**
   * Get list of already used interface names — scoped to the current
   * agent when an agent context is available. Interface names are unique
   * per-agent (each agent has its own Linux network namespace), so names
   * on other agents do not conflict.
   */
  const usedNames = computed(() => {
    const agentRef = typeof currentAgentId === 'function'
      ? currentAgentId()
      : (currentAgentId && typeof currentAgentId === 'object' && 'value' in currentAgentId)
        ? currentAgentId.value
        : currentAgentId
    return existingInterfaces.value
      .filter(iface => !agentRef || iface.agent_id === agentRef)
      .map(iface => iface.interface_name)
  })

  /**
   * Get list of already used IP addresses
   */
  const usedAddresses = computed(() => {
    return existingInterfaces.value
      .flatMap(iface => iface.address || [])
  })

  /**
   * Suggest next available port starting from 51820
   */
  const suggestAvailablePort = (agentId = null) => {
    // Only consider ports on the same agent
    const agentPorts = agentId
      ? existingInterfaces.value.filter(i => i.agent_id === agentId).map(i => i.listen_port)
      : usedPorts.value
    let port = 51820
    while (agentPorts.includes(port) && port < 65535) {
      port++
    }
    return port <= 65535 ? port : null
  }

  /**
   * Suggest next available interface name (wg0, wg1, wg2, ...)
   */
  const suggestAvailableInterfaceName = () => {
    let index = 0
    let name = `wg${index}`
    while (usedNames.value.includes(name) && index < 100) {
      index++
      name = `wg${index}`
    }
    return index < 100 ? name : null
  }

  /**
   * Validate interface name
   * @param {string} name - Interface name to validate
   * @param {string} originalName - Original name when editing (to allow unchanged name)
   * @param {string} agentId - Optional agent ID (scopes uniqueness check). If omitted,
   *                           falls back to the composable's currentAgentId.
   * @returns {string} Error message or empty string if valid
   */
  const validateInterfaceName = (name, originalName = null, agentId = null) => {
    if (!name || !name.trim()) {
      return tr('Interface name is required')
    }

    // Allow alphanumeric, hyphens, underscores
    if (!/^[a-zA-Z0-9_-]+$/.test(name)) {
      return tr('Only alphanumeric characters, hyphens and underscores allowed')
    }

    // Max length 15 characters (Linux interface name limit)
    if (name.length > 15) {
      return tr('Interface name must be 15 characters or less')
    }

    // Determine the agent scope. Explicit param wins, otherwise fall back to
    // the composable's currentAgentId.
    const scopeAgent = agentId
      || (typeof currentAgentId === 'function'
            ? currentAgentId()
            : (currentAgentId && typeof currentAgentId === 'object' && 'value' in currentAgentId)
              ? currentAgentId.value
              : currentAgentId)

    const scopedNames = scopeAgent
      ? existingInterfaces.value
          .filter(iface => iface.agent_id === scopeAgent)
          .map(iface => iface.interface_name)
      : usedNames.value

    // Check if name is already used (unless it's the original name when editing)
    if (name !== originalName && scopedNames.includes(name)) {
      return tr('Interface name "{0}" is already in use', [name])
    }

    return ''
  }

  /**
   * Validate listen port
   * @param {number} port - Port number to validate
   * @param {number} originalPort - Original port when editing (to allow unchanged port)
   * @param {string} editingInterfaceName - Name of interface being edited (to exclude from conflict check)
   * @returns {string} Error message or empty string if valid
   */
  const validateListenPort = (port, originalPort = null, editingInterfaceName = null, agentId = null) => {
    // Port 0 is valid for client mode
    if (port === 0) {
      return ''
    }

    if (port === null || port === undefined || port === '') {
      return ''
    }

    // Port range validation
    if (port < 1 || port > 65535) {
      return tr('Port must be between 1 and 65535 (or 0 for client mode)')
    }

    // Well-known ports warning (1-1023)
    if (port < 1024) {
      return tr('Ports below 1024 require root privileges and may conflict with system services')
    }

    // Check if port is already used by OTHER interfaces ON THE SAME AGENT
    // Ports on different agents do not conflict (each agent has its own network stack)
    const conflictingInterface = existingInterfaces.value.find(iface =>
      iface.listen_port === port &&
      iface.interface_name !== editingInterfaceName &&
      (!agentId || iface.agent_id === agentId)
    )

    if (conflictingInterface) {
      const suggestedPort = suggestAvailablePort(agentId)
      return suggestedPort
        ? tr('Port {0} is already in use by {1} on {2}. Suggested: {3}', [port, conflictingInterface.interface_name, conflictingInterface.agent_id, suggestedPort])
        : tr('Port {0} is already in use by {1} on {2}', [port, conflictingInterface.interface_name, conflictingInterface.agent_id])
    }

    return ''
  }

  /**
   * Validate IPv4 address with CIDR notation
   * @param {string} address - IPv4 address to validate
   * @param {string} originalAddress - Original address when editing
   * @returns {string} Error message or empty string if valid
   */
  const validateIPv4Address = (address, originalAddress = null) => {
    if (!address || !address.trim()) {
      return tr('IPv4 address is required')
    }

    // IPv4 with CIDR notation: xxx.xxx.xxx.xxx/xx
    const ipv4Regex = /^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\/(?:[0-9]|[1-2][0-9]|3[0-2])$/

    if (!ipv4Regex.test(address.trim())) {
      return tr('Invalid IPv4 address with CIDR notation (e.g., 10.8.0.1/24)')
    }

    // Extract network portion for conflict detection
    const [ip, cidr] = address.split('/')
    const ipParts = ip.split('.').map(Number)
    const cidrNum = parseInt(cidr)

    // Validate CIDR range
    if (cidrNum < 8 || cidrNum > 32) {
      return tr('CIDR notation must be between /8 and /32')
    }

    // Check for address conflicts using CIDR overlap (not naive IP equality).
    // Conflict only matters within the same agent — distinct agents have
    // separate network namespaces and may legitimately reuse the same
    // private subnet. Pull CIDR candidates from all known protocol fields
    // so the check works against a merged cross-protocol interface list
    // (WG `address[]`, OpenVPN `server_network`, IPSec `virtual_ip_pool`).
    if (address !== originalAddress) {
      const scopeAgent = typeof currentAgentId === 'function'
        ? currentAgentId()
        : (currentAgentId && typeof currentAgentId === 'object' && 'value' in currentAgentId)
          ? currentAgentId.value
          : currentAgentId

      const scopedInterfaces = existingInterfaces.value
        .filter(iface => !scopeAgent || iface.agent_id === scopeAgent)

      const candidates = []
      for (const iface of scopedInterfaces) {
        if (Array.isArray(iface.address)) candidates.push(...iface.address)
        if (iface.server_network) candidates.push(iface.server_network)
        if (iface.virtual_ip_pool) candidates.push(iface.virtual_ip_pool)
      }

      const conflictingAddr = candidates.find(usedAddr => {
        if (!usedAddr || !usedAddr.includes('.')) return false // Skip IPv6 here
        return cidrOverlap(address, usedAddr)
      })

      if (conflictingAddr) {
        return tr('IP range {0} overlaps with existing interface ({1})', [address, conflictingAddr])
      }
    }

    // Validate that it's not a network address or broadcast address
    if (cidrNum < 31) {
      const hostBits = 32 - cidrNum
      const hostPart = ipParts[3]
      const maxHost = Math.pow(2, hostBits) - 1

      if (hostPart === 0) {
        return tr('Cannot use network address (host part is 0)')
      }
      if (hostPart === maxHost && hostBits > 0) {
        return tr('Cannot use broadcast address')
      }
    }

    return ''
  }

  /**
   * Validate IPv6 address with CIDR notation
   * @param {string} address - IPv6 address to validate
   * @returns {string} Error message or empty string if valid
   */
  const validateIPv6Address = (address) => {
    if (!address || !address.trim()) {
      return '' // IPv6 is optional
    }

    // Basic IPv6 with CIDR notation validation
    const ipv6Regex = /^([0-9a-fA-F]{0,4}:){2,7}[0-9a-fA-F]{0,4}\/(?:[0-9]|[1-9][0-9]|1[0-1][0-9]|12[0-8])$/

    if (!ipv6Regex.test(address.trim())) {
      return tr('Invalid IPv6 address with CIDR notation (e.g., fd00::1/64)')
    }

    return ''
  }

  /**
   * Validate DNS servers (comma-separated list)
   * @param {string} dns - DNS servers string
   * @returns {string} Error message or empty string if valid
   */
  const validateDNS = (dns) => {
    if (!dns || !dns.trim()) {
      return '' // DNS is optional
    }

    const dnsServers = dns.split(',').map(s => s.trim()).filter(s => s)
    const ipv4Regex = /^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$/
    const ipv6Regex = /^([0-9a-fA-F]{0,4}:){2,7}[0-9a-fA-F]{0,4}$/

    for (const server of dnsServers) {
      if (!ipv4Regex.test(server) && !ipv6Regex.test(server)) {
        return tr('Invalid DNS server: {0}', [server])
      }
    }

    return ''
  }

  /**
   * Validate MTU value
   * @param {number} mtu - MTU value
   * @returns {string} Error message or empty string if valid
   */
  const validateMTU = (mtu) => {
    if (mtu === null || mtu === undefined || mtu === '') {
      return ''
    }

    if (mtu < 1280 || mtu > 9000) {
      return tr('MTU must be between 1280 and 9000')
    }

    // No "recommended range" message: it was rendered as an error, and the
    // Shield interfaces deliberately run 1280/1320 (double encapsulation).
    return ''
  }

  /**
   * Validate all fields at once
   * @param {Object} formData - Form data object
   * @param {Object} originalData - Original data when editing
   * @returns {boolean} True if all fields are valid
   */
  const validateAll = (formData, originalData = {}) => {
    errors.value = {
      interfaceName: validateInterfaceName(formData.interfaceName, originalData.interfaceName, formData.agentId),
      listenPort: validateListenPort(formData.listenPort, originalData.listenPort, originalData.interfaceName, formData.agentId),
      address: validateIPv4Address(formData.address, originalData.address),
      dns: validateDNS(formData.dns)
    }

    return !Object.values(errors.value).some(error => error !== '')
  }

  /**
   * Clear all validation errors
   */
  const clearErrors = () => {
    errors.value = {
      interfaceName: '',
      listenPort: '',
      address: '',
      dns: '',
      mtu: ''
    }
  }

  return {
    errors,
    usedPorts,
    usedNames,
    usedAddresses,
    suggestAvailablePort,
    suggestAvailableInterfaceName,
    validateInterfaceName,
    validateListenPort,
    validateIPv4Address,
    validateIPv6Address,
    validateDNS,
    validateMTU,
    validateAll,
    clearErrors,
    cidrOverlap
  }
}
