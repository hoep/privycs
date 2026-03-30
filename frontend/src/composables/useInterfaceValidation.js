import { ref, computed } from 'vue'

/**
 * Interface Validation Composable
 * Provides comprehensive validation for WireGuard interface configuration
 * including port conflict detection, IP address validation, and name uniqueness checks
 */
export function useInterfaceValidation(existingInterfaces = ref([])) {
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
   * Get list of already used interface names
   */
  const usedNames = computed(() => {
    return existingInterfaces.value.map(iface => iface.interface_name)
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
   * @returns {string} Error message or empty string if valid
   */
  const validateInterfaceName = (name, originalName = null) => {
    if (!name || !name.trim()) {
      return 'Interface name is required'
    }

    // Allow alphanumeric, hyphens, underscores
    if (!/^[a-zA-Z0-9_-]+$/.test(name)) {
      return 'Only alphanumeric characters, hyphens and underscores allowed'
    }

    // Max length 15 characters (Linux interface name limit)
    if (name.length > 15) {
      return 'Interface name must be 15 characters or less'
    }

    // Check if name is already used (unless it's the original name when editing)
    if (name !== originalName && usedNames.value.includes(name)) {
      return `Interface name "${name}" is already in use`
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
      return 'Port must be between 1 and 65535 (or 0 for client mode)'
    }

    // Well-known ports warning (1-1023)
    if (port < 1024) {
      return 'Ports below 1024 require root privileges and may conflict with system services'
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
        ? `Port ${port} is already in use by ${conflictingInterface.interface_name} on ${conflictingInterface.agent_id}. Suggested: ${suggestedPort}`
        : `Port ${port} is already in use by ${conflictingInterface.interface_name} on ${conflictingInterface.agent_id}`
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
      return 'IPv4 address is required'
    }

    // IPv4 with CIDR notation: xxx.xxx.xxx.xxx/xx
    const ipv4Regex = /^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\/(?:[0-9]|[1-2][0-9]|3[0-2])$/

    if (!ipv4Regex.test(address.trim())) {
      return 'Invalid IPv4 address with CIDR notation (e.g., 10.8.0.1/24)'
    }

    // Extract network portion for conflict detection
    const [ip, cidr] = address.split('/')
    const ipParts = ip.split('.').map(Number)
    const cidrNum = parseInt(cidr)

    // Validate CIDR range
    if (cidrNum < 8 || cidrNum > 32) {
      return 'CIDR notation must be between /8 and /32'
    }

    // Check for address conflicts (same IP, potentially different CIDR)
    if (address !== originalAddress) {
      const conflictingInterface = usedAddresses.value.find(usedAddr => {
        if (!usedAddr.includes('.')) return false // Skip IPv6
        const [usedIp] = usedAddr.split('/')
        return usedIp === ip
      })

      if (conflictingInterface) {
        return `IP address ${ip} is already assigned to another interface`
      }
    }

    // Validate that it's not a network address or broadcast address
    if (cidrNum < 31) {
      const hostBits = 32 - cidrNum
      const hostPart = ipParts[3]
      const maxHost = Math.pow(2, hostBits) - 1

      if (hostPart === 0) {
        return 'Cannot use network address (host part is 0)'
      }
      if (hostPart === maxHost && hostBits > 0) {
        return 'Cannot use broadcast address'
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
      return 'Invalid IPv6 address with CIDR notation (e.g., fd00::1/64)'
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
        return `Invalid DNS server: ${server}`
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
      return 'MTU must be between 1280 and 9000'
    }

    // Recommended range warning
    if (mtu < 1420 || mtu > 1500) {
      return 'MTU outside recommended range (1420-1500). This may cause connectivity issues.'
    }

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
      interfaceName: validateInterfaceName(formData.interfaceName, originalData.interfaceName),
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
    clearErrors
  }
}
