/**
 * API Configuration for Privycs Frontend
 * ALL configuration values loaded dynamically from runtime config
 * NO hardcoded domains, ports, or server names
 */

// Helper function to wait for config to load
function waitForConfig() {
  return new Promise((resolve) => {
    if (window.PRIVYCS_CONFIG && !window.PRIVYCS_CONFIG.loading) {
      resolve(window.PRIVYCS_CONFIG)
    } else {
      window.addEventListener('privycs-config-loaded', (event) => {
        resolve(event.detail)
      }, { once: true })
    }
  })
}

// Dynamic API configuration - builds URLs from loaded privycs.json
async function getAPIConfig() {
  const config = await waitForConfig()
  
  const hostname = config.system_config?.hostname || window.location.hostname
  const domain = config.system_config?.domain || 'localhost'
  const gatewaySubdomain = config.system_config?.subdomains?.gateway || 'gateway'
  
  const gatewayHost = config.gateway?.host || hostname
  const gatewayPort = config.gateway?.port || 8090
  
  // Determine protocol based on current page protocol and domain
  const isProduction = window.location.protocol === 'https:'
  const protocol = isProduction ? 'https' : 'http'
  const wsProtocol = isProduction ? 'wss' : 'ws'
  
  // Build gateway URL - ALWAYS use nginx routing for privycs domains
  let gatewayURL
  if (hostname.includes('privycs.com') || hostname.includes('privycs')) {
    // ALWAYS use nginx routing for privycs domains (NO PORT!)
    gatewayURL = `${protocol}://${hostname}`
  } else if (hostname === 'localhost' || hostname.startsWith('127.0.0.1')) {
    // Local development only
    gatewayURL = `${protocol}://${hostname}:${gatewayPort}`
  } else {
    // Other development scenarios
    gatewayURL = `${protocol}://${hostname}:${gatewayPort}`
  }
  
  const wsURL = gatewayURL.replace(/^https?/, wsProtocol)
  
  return {
    API_BASE_URL: gatewayURL,
    WS_BASE_URL: wsURL,
    config
  }
}

// Initialize config loading
let apiConfigPromise = getAPIConfig()
let currentConfig = { API_BASE_URL: '', WS_BASE_URL: '', config: {} }

// Update when config loads
apiConfigPromise.then(config => {
  currentConfig = config
  window.dispatchEvent(new CustomEvent('api-config-updated', { detail: config }))
})

// Sync getters for immediate access
export function getAPIBaseURL() {
  // First try window.PRIVYCS_CONFIG set by runtime-config.js
  if (window.PRIVYCS_CONFIG && window.PRIVYCS_CONFIG.frontend && window.PRIVYCS_CONFIG.frontend.api_base_url) {
    return window.PRIVYCS_CONFIG.frontend.api_base_url
  }
  // Fallback to async loaded config
  return currentConfig.API_BASE_URL
}

export function getWSBaseURL() {
  return currentConfig.WS_BASE_URL
}

// Alias for backwards compatibility
export const getApiBaseUrl = getAPIBaseURL

// Async getter for when config is needed
export const getAPIConfigAsync = getAPIConfig

// Dynamic API endpoints - built from runtime configuration
export const API_ENDPOINTS = {
  // Configuration
  CONFIG: '/api/v1/config',
  
  // Dashboard APIs
  DASHBOARD_STATS: '/dashboard/stats',
  SERVERS: '/servers',
  INTERFACES: '/interfaces',
  
  // Agent Management
  AGENTS: '/agents',
  METRICS: '/metrics',
  COMMAND: '/command',
  
  // System
  STATUS: '/status',
  HEALTH: '/health',
  
  // Server Settings
  SERVER_SETTINGS: '/api/v1/server/settings',
  SERVER_SETTINGS_SYSTEM: '/api/v1/server/settings/system',
  SERVER_SETTINGS_NETWORK: '/api/v1/server/settings/network',
  SERVER_SETTINGS_SECURITY: '/api/v1/server/settings/security',
  SERVER_SETTINGS_BACKUP: '/api/v1/server/settings/backup',
  
  // SSL Configuration
  SSL_CONFIG: '/api/v1/ssl/config',
  SSL_TEST: '/api/v1/ssl/config/test',
  SSL_CERTIFICATE_STATUS: (domain) => `/api/v1/ssl/certificate/${domain}/status`,
  SSL_CERTIFICATE_GENERATE: (domain) => `/api/v1/ssl/certificate/${domain}/generate`,
  SSL_CERTIFICATE_RENEW: (domain) => `/api/v1/ssl/certificate/${domain}/renew`,
  SSL_CERTIFICATE_DEPLOY: (domain) => `/api/v1/ssl/certificate/${domain}/deploy`,
  SSL_CERTIFICATE_EXPORT: (domain) => `/api/v1/ssl/certificate/${domain}/export`,
  
  // SSL Auto-Renewal
  SSL_AUTO_RENEWAL_STATUS: (domain) => `/api/v1/ssl/auto-renewal/${domain}/status`,
  SSL_AUTO_RENEWAL_CONFIGURE: '/api/v1/ssl/auto-renewal/configure',
  
  // WebSocket Endpoints
  WS_METRICS: '/ws/metrics',
  WS_AGENT: '/ws/agent',
  WS_SSL_OUTPUT: '/ws/ssl-output'
}

// Helper function to build full API URL
export const buildApiUrl = (endpoint) => {
  let baseUrl = getAPIBaseURL()
  
  // Fallback: derive gateway URL from current hostname
  if (!baseUrl) {
    const hostname = window.location.hostname
    if (hostname.startsWith('app.')) {
      // Replace 'app.' with 'gateway.' for app.domain.com -> gateway.domain.com
      baseUrl = `https://${hostname.replace('app.', 'gateway.')}`
    } else {
      // For other hostnames, use same domain
      baseUrl = `https://${hostname}`
    }
  }
  
  if (endpoint.startsWith('/')) {
    return `${baseUrl}${endpoint}`
  }
  return endpoint
}

// Helper function to build WebSocket URL
export const buildWSUrl = (endpoint) => {
  // FORCE nginx routing based on current browser URL - no port!
  const currentProtocol = window.location.protocol === 'https:' ? 'wss' : 'ws'
  const currentHost = window.location.hostname
  
  // Always use nginx routing for privycs domains (no port)
  const wsBaseUrl = `${currentProtocol}://${currentHost}`
  
  if (endpoint.startsWith('/')) {
    return `${wsBaseUrl}${endpoint}`
  }
  return endpoint
}

// Fetch wrapper with error handling and dynamic URL building
export const apiRequest = async (url, options = {}) => {
  try {
    const fullUrl = buildApiUrl(url)
    const response = await fetch(fullUrl, {
      headers: {
        'Content-Type': 'application/json',
        ...options.headers
      },
      ...options
    })
    
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}: ${response.statusText}`)
    }
    
    return response
  } catch (error) {
    console.error('API Request Error:', error)
    throw error
  }
}

// Export dynamic configuration getter
export const getCurrentConfig = () => currentConfig

export default API_ENDPOINTS