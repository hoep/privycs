import { tr } from '@/i18n'

/**
 * OpenVPN Configuration Parser
 * Analyzes .ovpn files to extract provider info, server details, and certificates
 */

/**
 * Known VPN provider patterns for auto-detection
 */
const PROVIDER_PATTERNS = {
  mullvad: {
    hostPattern: /mullvad\.net$/i,
    namePattern: /mullvad/i,
    type: 'mullvad'
  },
  nordvpn: {
    hostPattern: /nordvpn\.com$/i,
    namePattern: /nordvpn/i,
    type: 'nordvpn'
  },
  protonvpn: {
    hostPattern: /protonvpn\.(com|ch|net)$/i,
    namePattern: /proton/i,
    type: 'protonvpn'
  },
  expressvpn: {
    hostPattern: /expressvpn\.com$/i,
    namePattern: /expressvpn/i,
    type: 'expressvpn'
  },
  surfshark: {
    hostPattern: /surfshark\.(com|net)$/i,
    namePattern: /surfshark/i,
    type: 'surfshark'
  },
  windscribe: {
    hostPattern: /windscribe\.(com|net)$/i,
    namePattern: /windscribe/i,
    type: 'windscribe'
  },
  cyberghost: {
    hostPattern: /cyberghostvpn\.com$/i,
    namePattern: /cyberghost/i,
    type: 'cyberghost'
  },
  pia: {
    hostPattern: /privateinternetaccess\.com$/i,
    namePattern: /pia|privateinternet/i,
    type: 'pia'
  },
  ivpn: {
    hostPattern: /ivpn\.net$/i,
    namePattern: /ivpn/i,
    type: 'ivpn'
  },
  airvpn: {
    hostPattern: /airvpn\.(org|com)$/i,
    namePattern: /airvpn/i,
    type: 'airvpn'
  },
  perfect_privacy: {
    hostPattern: /perfect-privacy\.(com|net)$/i,
    namePattern: /perfect.?privacy/i,
    type: 'perfect_privacy'
  },
  hide_me: {
    hostPattern: /hide\.me$/i,
    namePattern: /hide\.?me/i,
    type: 'hide_me'
  },
  torguard: {
    hostPattern: /torguard\.(net|org)$/i,
    namePattern: /torguard/i,
    type: 'torguard'
  }
}

/**
 * Provider-specific authentication hints and requirements
 */
export const PROVIDER_AUTH_HINTS = {
  mullvad: {
    name: 'Mullvad',
    usernameHint: tr('Your 16-digit Mullvad account number'),
    passwordHint: tr('Enter the letter "m" (lowercase)'),
    usernameLabel: tr('Account Number'),
    passwordLabel: tr('Password'),
    example: { username: '1234567890123456', password: 'm' }
  },
  nordvpn: {
    name: 'NordVPN',
    usernameHint: tr('Your NordVPN service credentials username (not email)'),
    passwordHint: tr('Your NordVPN service credentials password'),
    usernameLabel: tr('Service Username'),
    passwordLabel: tr('Service Password'),
    helpUrl: 'https://my.nordaccount.com/dashboard/nordvpn/'
  },
  protonvpn: {
    name: 'ProtonVPN',
    usernameHint: tr('Your ProtonVPN OpenVPN username (ends with +oXX)'),
    passwordHint: tr('Your ProtonVPN OpenVPN password'),
    usernameLabel: tr('OpenVPN Username'),
    passwordLabel: tr('OpenVPN Password'),
    helpUrl: 'https://account.protonvpn.com/account#openvpn'
  },
  surfshark: {
    name: 'Surfshark',
    usernameHint: tr('Your Surfshark service credentials'),
    passwordHint: tr('Your Surfshark service password'),
    usernameLabel: tr('Service Credentials'),
    passwordLabel: tr('Password'),
    helpUrl: 'https://my.surfshark.com/vpn/manual-setup/main'
  },
  windscribe: {
    name: 'Windscribe',
    usernameHint: tr('Your Windscribe OpenVPN username'),
    passwordHint: tr('Your Windscribe OpenVPN password'),
    usernameLabel: tr('OpenVPN Username'),
    passwordLabel: tr('OpenVPN Password'),
    helpUrl: 'https://windscribe.com/getconfig/openvpn'
  },
  expressvpn: {
    name: 'ExpressVPN',
    usernameHint: tr('Your ExpressVPN username'),
    passwordHint: tr('Your ExpressVPN password'),
    usernameLabel: tr('Username'),
    passwordLabel: tr('Password')
  },
  pia: {
    name: 'Private Internet Access',
    usernameHint: tr('Your PIA username (from client area)'),
    passwordHint: tr('Your PIA password'),
    usernameLabel: tr('Username'),
    passwordLabel: tr('Password')
  },
  ivpn: {
    name: 'IVPN',
    usernameHint: tr('Your IVPN account ID (starts with ivpn-)'),
    passwordHint: tr('Any value (IVPN only uses account ID)'),
    usernameLabel: tr('Account ID'),
    passwordLabel: tr('Password'),
    example: { username: 'ivpn-xxxxxxxxxx', password: 'x' }
  },
  cyberghost: {
    name: 'CyberGhost',
    usernameHint: tr('Your CyberGhost device username'),
    passwordHint: tr('Your CyberGhost device password'),
    usernameLabel: tr('Device Username'),
    passwordLabel: tr('Device Password')
  },
  airvpn: {
    name: 'AirVPN',
    usernameHint: tr('Your AirVPN username'),
    passwordHint: tr('Your AirVPN password'),
    usernameLabel: tr('Username'),
    passwordLabel: tr('Password')
  },
  custom: {
    name: 'Custom Provider',
    usernameHint: tr('Your VPN username'),
    passwordHint: tr('Your VPN password'),
    usernameLabel: tr('Username'),
    passwordLabel: tr('Password')
  }
}

/**
 * Country code mapping from hostname patterns
 * Format: hostname contains country indicator
 */
const COUNTRY_PATTERNS = {
  // Two-letter codes in hostname
  'at-': { code: 'AT', name: 'Austria' },
  'au-': { code: 'AU', name: 'Australia' },
  'be-': { code: 'BE', name: 'Belgium' },
  'br-': { code: 'BR', name: 'Brazil' },
  'ca-': { code: 'CA', name: 'Canada' },
  'ch-': { code: 'CH', name: 'Switzerland' },
  'cz-': { code: 'CZ', name: 'Czech Republic' },
  'de-': { code: 'DE', name: 'Germany' },
  'dk-': { code: 'DK', name: 'Denmark' },
  'es-': { code: 'ES', name: 'Spain' },
  'fi-': { code: 'FI', name: 'Finland' },
  'fr-': { code: 'FR', name: 'France' },
  'gb-': { code: 'GB', name: 'United Kingdom' },
  'hk-': { code: 'HK', name: 'Hong Kong' },
  'hu-': { code: 'HU', name: 'Hungary' },
  'ie-': { code: 'IE', name: 'Ireland' },
  'il-': { code: 'IL', name: 'Israel' },
  'in-': { code: 'IN', name: 'India' },
  'it-': { code: 'IT', name: 'Italy' },
  'jp-': { code: 'JP', name: 'Japan' },
  'kr-': { code: 'KR', name: 'South Korea' },
  'lu-': { code: 'LU', name: 'Luxembourg' },
  'mx-': { code: 'MX', name: 'Mexico' },
  'nl-': { code: 'NL', name: 'Netherlands' },
  'no-': { code: 'NO', name: 'Norway' },
  'nz-': { code: 'NZ', name: 'New Zealand' },
  'pl-': { code: 'PL', name: 'Poland' },
  'pt-': { code: 'PT', name: 'Portugal' },
  'ro-': { code: 'RO', name: 'Romania' },
  'rs-': { code: 'RS', name: 'Serbia' },
  'ru-': { code: 'RU', name: 'Russia' },
  'se-': { code: 'SE', name: 'Sweden' },
  'sg-': { code: 'SG', name: 'Singapore' },
  'ua-': { code: 'UA', name: 'Ukraine' },
  'uk-': { code: 'GB', name: 'United Kingdom' },
  'us-': { code: 'US', name: 'United States' },
  'za-': { code: 'ZA', name: 'South Africa' }
}

/**
 * City code mapping (common patterns)
 */
const CITY_PATTERNS = {
  'vie': 'Vienna',
  'ber': 'Berlin',
  'fra': 'Frankfurt',
  'muc': 'Munich',
  'ams': 'Amsterdam',
  'lon': 'London',
  'par': 'Paris',
  'nyc': 'New York',
  'lax': 'Los Angeles',
  'sfo': 'San Francisco',
  'chi': 'Chicago',
  'mia': 'Miami',
  'dal': 'Dallas',
  'sea': 'Seattle',
  'tor': 'Toronto',
  'van': 'Vancouver',
  'syd': 'Sydney',
  'mel': 'Melbourne',
  'tok': 'Tokyo',
  'sin': 'Singapore',
  'hkg': 'Hong Kong',
  'zur': 'Zurich',
  'mad': 'Madrid',
  'mil': 'Milan',
  'rom': 'Rome',
  'sto': 'Stockholm',
  'osl': 'Oslo',
  'hel': 'Helsinki',
  'cph': 'Copenhagen',
  'bru': 'Brussels',
  'war': 'Warsaw',
  'pra': 'Prague',
  'bud': 'Budapest',
  'buc': 'Bucharest',
  'lis': 'Lisbon',
  'dub': 'Dublin',
  'atl': 'Atlanta',
  'den': 'Denver',
  'phx': 'Phoenix'
}

/**
 * Parse OpenVPN configuration file
 * @param {string} configText - Raw .ovpn file content
 * @returns {Object} Parsed configuration
 */
export function parseOpenVPNConfig(configText) {
  const lines = configText.split('\n')
  const config = {
    // Connection settings
    protocol: 'udp',
    port: 1194,
    remotes: [],

    // Device
    deviceType: 'tun',

    // Authentication
    authType: 'certificate', // certificate, userpass, certificate_userpass
    authUserPassFile: null,

    // Encryption
    cipher: null,
    auth: null,
    tlsCipher: null,

    // Certificates (inline or file reference)
    ca: { inline: null, file: null },
    cert: { inline: null, file: null },
    key: { inline: null, file: null },
    tlsAuth: { inline: null, file: null, direction: null },
    tlsCrypt: { inline: null, file: null },

    // Connection behavior
    persistKey: false,
    persistTun: false,
    resolveRetry: 'infinite',
    nobind: false,
    remoteRandom: false,

    // Keepalive
    ping: null,
    pingRestart: null,

    // Buffers
    sndbuf: null,
    rcvbuf: null,

    // DNS
    blockOutsideDns: false,

    // Service
    serviceName: null,

    // Misc options
    verb: 3,
    remoteCertTls: null,

    // X.509 verification (used by Windscribe for stealth domains)
    verifyX509Name: null,
    verifyX509NameType: null,

    // NCP (cipher negotiation)
    ncpCiphers: null,

    // Raw extra options (for passthrough)
    extraOptions: []
  }

  let currentInlineBlock = null
  let inlineBlockContent = []

  for (const line of lines) {
    const trimmed = line.trim()

    // Skip empty lines and comments
    if (!trimmed || trimmed.startsWith('#') || trimmed.startsWith(';')) continue

    // Handle inline block start
    const blockStartMatch = trimmed.match(/^<(\w+(?:-\w+)?)>$/)
    if (blockStartMatch) {
      currentInlineBlock = blockStartMatch[1]
      inlineBlockContent = []
      continue
    }

    // Handle inline block end
    const blockEndMatch = trimmed.match(/^<\/(\w+(?:-\w+)?)>$/)
    if (blockEndMatch && currentInlineBlock === blockEndMatch[1]) {
      const blockName = currentInlineBlock
      const content = inlineBlockContent.join('\n')

      switch (blockName) {
        case 'ca':
          config.ca.inline = content
          break
        case 'cert':
          config.cert.inline = content
          break
        case 'key':
          config.key.inline = content
          break
        case 'tls-auth':
          config.tlsAuth.inline = content
          break
        case 'tls-crypt':
          config.tlsCrypt.inline = content
          break
      }

      currentInlineBlock = null
      inlineBlockContent = []
      continue
    }

    // Collect inline block content
    if (currentInlineBlock) {
      inlineBlockContent.push(line)
      continue
    }

    // Parse options
    const parts = trimmed.split(/\s+/)
    const option = parts[0].toLowerCase()
    const args = parts.slice(1)

    switch (option) {
      case 'client':
        // Client mode (implicit)
        break

      case 'dev':
        config.deviceType = args[0] || 'tun'
        break

      case 'proto':
        config.protocol = args[0] || 'udp'
        break

      case 'remote':
        config.remotes.push({
          host: args[0],
          port: parseInt(args[1]) || 1194,
          proto: args[2] || config.protocol
        })
        break

      case 'port':
        config.port = parseInt(args[0]) || 1194
        break

      case 'cipher':
        config.cipher = args[0]
        break

      case 'auth':
        config.auth = args[0]
        break

      case 'tls-cipher':
        config.tlsCipher = args[0]
        break

      case 'ca':
        config.ca.file = args[0]
        break

      case 'cert':
        config.cert.file = args[0]
        break

      case 'key':
        config.key.file = args[0]
        break

      case 'tls-auth':
        config.tlsAuth.file = args[0]
        if (args[1]) {
          config.tlsAuth.direction = parseInt(args[1])
        }
        break

      case 'tls-crypt':
        config.tlsCrypt.file = args[0]
        break

      case 'key-direction':
        config.tlsAuth.direction = parseInt(args[0])
        break

      case 'auth-user-pass':
        config.authType = config.cert.file || config.cert.inline
          ? 'certificate_userpass'
          : 'userpass'
        config.authUserPassFile = args[0] || null
        break

      case 'persist-key':
        config.persistKey = true
        break

      case 'persist-tun':
        config.persistTun = true
        break

      case 'resolv-retry':
        config.resolveRetry = args[0] || 'infinite'
        break

      case 'nobind':
        config.nobind = true
        break

      case 'remote-random':
        config.remoteRandom = true
        break

      case 'ping':
        config.ping = parseInt(args[0])
        break

      case 'ping-restart':
        config.pingRestart = parseInt(args[0])
        break

      case 'sndbuf':
        config.sndbuf = parseInt(args[0])
        break

      case 'rcvbuf':
        config.rcvbuf = parseInt(args[0])
        break

      case 'block-outside-dns':
        config.blockOutsideDns = true
        break

      case 'service':
        config.serviceName = args[0]
        break

      case 'verb':
        config.verb = parseInt(args[0]) || 3
        break

      case 'remote-cert-tls':
        config.remoteCertTls = args[0]
        break

      case 'verify-x509-name':
        // Format: verify-x509-name <name> [type]
        // type can be: name, name-prefix, subject
        config.verifyX509Name = args[0]
        config.verifyX509NameType = args[1] || 'name'
        break

      case 'ncp-ciphers':
        // Negotiable ciphers list (colon separated)
        config.ncpCiphers = args[0]
        break

      case 'mute-replay-warnings':
        // Suppress replay warnings (common option, just acknowledge)
        break

      default:
        // Store unknown options for passthrough
        config.extraOptions.push(trimmed)
    }
  }

  // Set default port from first remote if not set
  if (config.remotes.length > 0) {
    config.port = config.remotes[0].port
    config.protocol = config.remotes[0].proto || config.protocol
  }

  return config
}

/**
 * Detect VPN provider from hostname or verify-x509-name
 * @param {string} hostname - Server hostname
 * @param {string} verifyX509Name - Optional verify-x509-name value (for stealth domains)
 * @returns {Object} Provider info
 */
export function detectProvider(hostname, verifyX509Name = null) {
  // Check both hostname and verify-x509-name (Windscribe uses stealth domains)
  const hostsToCheck = [hostname, verifyX509Name].filter(Boolean)

  if (hostsToCheck.length === 0) {
    return { type: 'custom', name: 'Custom Provider' }
  }

  for (const host of hostsToCheck) {
    const lowerHost = host.toLowerCase()

    for (const [name, pattern] of Object.entries(PROVIDER_PATTERNS)) {
      if (pattern.hostPattern.test(lowerHost)) {
        return {
          type: pattern.type,
          name: name.charAt(0).toUpperCase() + name.slice(1),
          detectedFrom: host === verifyX509Name ? 'verify-x509-name' : 'hostname'
        }
      }
    }
  }

  return { type: 'custom', name: 'Custom Provider' }
}

/**
 * Extract geo information from hostname
 * @param {string} hostname - Server hostname
 * @returns {Object} Geo info
 */
export function extractGeoFromHostname(hostname) {
  if (!hostname) {
    return { countryCode: null, countryName: null, city: null }
  }

  const lowerHost = hostname.toLowerCase()
  let countryCode = null
  let countryName = null
  let city = null

  // Try to match country patterns
  for (const [pattern, info] of Object.entries(COUNTRY_PATTERNS)) {
    if (lowerHost.includes(pattern)) {
      countryCode = info.code
      countryName = info.name
      break
    }
  }

  // Try to match city patterns
  for (const [pattern, cityName] of Object.entries(CITY_PATTERNS)) {
    if (lowerHost.includes(pattern)) {
      city = cityName
      break
    }
  }

  return { countryCode, countryName, city }
}

/**
 * Generate exit name from hostname
 * @param {string} hostname - Server hostname
 * @returns {string} Exit name
 */
export function generateExitName(hostname) {
  if (!hostname) return 'unknown'

  // Extract meaningful parts from hostname
  // e.g., "at-vie-ovpn-002.relays.mullvad.net" -> "at-vie-002"
  const parts = hostname.split('.')
  const serverPart = parts[0]

  // Remove common suffixes
  return serverPart
    .replace(/-ovpn-/g, '-')
    .replace(/-openvpn-/g, '-')
    .replace(/-tcp-/g, '-')
    .replace(/-udp-/g, '-')
    .toLowerCase()
}

/**
 * Detect authentication type from config
 * @param {Object} config - Parsed config
 * @returns {string} Auth type
 */
export function detectAuthType(config) {
  const hasCert = config.cert.inline || config.cert.file
  const hasUserPass = config.authType.includes('userpass') || config.authUserPassFile

  if (hasCert && hasUserPass) {
    return 'certificate_userpass'
  } else if (hasCert) {
    return 'certificate'
  } else if (hasUserPass) {
    return 'userpass'
  }

  return 'certificate' // Default
}

/**
 * Validate OpenVPN configuration
 * @param {Object} config - Parsed config
 * @returns {Object} Validation result
 */
export function validateConfig(config) {
  const errors = []
  const warnings = []

  // Must have at least one remote
  if (config.remotes.length === 0) {
    errors.push(tr('No remote server specified'))
  }

  // Must have CA certificate
  if (!config.ca.inline && !config.ca.file) {
    errors.push(tr('No CA certificate specified (ca option or <ca> block)'))
  }

  // Check for external file references (need to be uploaded separately)
  if (config.ca.file) {
    warnings.push(tr('External CA file referenced: {0}', [config.ca.file]))
  }
  if (config.authUserPassFile) {
    warnings.push(tr('External auth file referenced: {0}', [config.authUserPassFile]))
  }
  if (config.tlsAuth.file) {
    warnings.push(tr('External tls-auth file referenced: {0}', [config.tlsAuth.file]))
  }
  if (config.tlsCrypt.file) {
    warnings.push(tr('External tls-crypt file referenced: {0}', [config.tlsCrypt.file]))
  }

  // Check cipher strength
  if (config.cipher && !config.cipher.includes('256') && !config.cipher.includes('AES')) {
    warnings.push(tr('Cipher {0} may not be optimal for security', [config.cipher]))
  }

  return {
    valid: errors.length === 0,
    errors,
    warnings,
    hasExternalFiles: warnings.some(w => w.includes('External'))
  }
}

/**
 * Extract provider creation data from parsed config
 * @param {Object} config - Parsed config
 * @param {Object} overrides - User overrides
 * @returns {Object} Provider creation data
 */
export function extractProviderData(config, overrides = {}) {
  const firstRemote = config.remotes[0] || {}
  // Use verify-x509-name for provider detection (Windscribe stealth domains)
  const provider = detectProvider(firstRemote.host, config.verifyX509Name)
  // For geo, try verify-x509-name first (has actual server name), then fallback to hostname
  const geo = extractGeoFromHostname(config.verifyX509Name || firstRemote.host)

  return {
    name: overrides.name || provider.name,
    description: overrides.description || tr('{0} VPN Provider', [provider.name]),
    provider_type: provider.type,
    auth_type: detectAuthType(config),
    ca_certificate: config.ca.inline || '',
    client_certificate: config.cert.inline || '',
    client_key: config.key.inline || '',
    tls_auth_key: config.tlsAuth.inline || '',
    tls_auth_direction: config.tlsAuth.direction,
    tls_crypt_key: config.tlsCrypt.inline || '',
    default_cipher: config.cipher || 'AES-256-GCM',
    default_auth: config.auth || 'SHA512',
    use_dco: true, // Default to DCO enabled
    extra_options: config.extraOptions.join('\n'),
    enabled: true
  }
}

/**
 * Extract exit point data from parsed config
 * @param {Object} config - Parsed config
 * @param {number} providerId - Provider ID
 * @param {Object} overrides - User overrides
 * @returns {Array} Exit point creation data (one per remote)
 */
export function extractExitData(config, providerId, overrides = {}) {
  return config.remotes.map((remote, index) => {
    // For geo extraction, prefer verify-x509-name (Windscribe stealth domains have real names there)
    const geoSource = config.verifyX509Name || remote.host
    const geo = extractGeoFromHostname(geoSource)
    const exitName = generateExitName(config.verifyX509Name || remote.host)

    return {
      provider_id: providerId,
      exit_name: overrides.exitName || exitName,
      description: overrides.description || tr('{0} Exit', [geo.city || geo.countryName || tr('Server')]),
      server_hostname: remote.host,
      port: remote.port || 1194,
      protocol: remote.proto || config.protocol || 'udp',
      cipher: config.cipher,
      auth: config.auth,
      country_code: overrides.countryCode || geo.countryCode || '',
      country_name: overrides.countryName || geo.countryName || '',
      city: overrides.city || geo.city || '',
      weight: 100,
      autostart: overrides.autostart !== undefined ? overrides.autostart : false
    }
  })
}

/**
 * Full analysis of OpenVPN configuration
 * @param {string} configText - Raw .ovpn file content
 * @returns {Object} Complete analysis
 */
export function analyzeOpenVPNConfig(configText) {
  const config = parseOpenVPNConfig(configText)
  const validation = validateConfig(config)
  const firstRemote = config.remotes[0] || {}
  // Use verify-x509-name for provider detection (Windscribe stealth domains)
  const provider = detectProvider(firstRemote.host, config.verifyX509Name)
  // For geo, try verify-x509-name first (has actual server name), then fallback to hostname
  const geo = extractGeoFromHostname(config.verifyX509Name || firstRemote.host)

  return {
    config,
    validation,
    provider,
    geo,
    summary: {
      serverCount: config.remotes.length,
      protocol: config.protocol,
      port: config.port,
      cipher: config.cipher,
      ncpCiphers: config.ncpCiphers,
      authType: detectAuthType(config),
      hasInlineCA: !!config.ca.inline,
      hasInlineCert: !!config.cert.inline,
      hasInlineTlsAuth: !!config.tlsAuth.inline,
      hasInlineTlsCrypt: !!config.tlsCrypt.inline,
      hasExternalFiles: validation.hasExternalFiles,
      verifyX509Name: config.verifyX509Name,
      usesStealthDomain: config.verifyX509Name && firstRemote.host !== config.verifyX509Name
    }
  }
}

export default {
  parseOpenVPNConfig,
  detectProvider,
  extractGeoFromHostname,
  generateExitName,
  detectAuthType,
  validateConfig,
  extractProviderData,
  extractExitData,
  analyzeOpenVPNConfig,
  PROVIDER_AUTH_HINTS
}
