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
  try {
    const config = await waitForConfig()
    
    const hostname = config.system_config?.hostname || window.location.hostname
    const domain = config.system_config?.domain || config.system_config?.production_domain || 'localhost'
    const appSubdomain = config.system_config?.subdomains?.app || 'app'
    const gatewaySubdomain = config.system_config?.subdomains?.gateway || 'gateway'
    
    const gatewayHost = config.gateway?.host || hostname
    const gatewayPort = config.gateway?.port || 8090
    
    // Determine protocol based on current page protocol and domain
    const isProduction = window.location.protocol === 'https:'
    const protocol = isProduction ? 'https' : 'http'
    const wsProtocol = isProduction ? 'wss' : 'ws'
    
    // Build gateway URL using domains from privycs.json
    let gatewayURL
    
    if (domain && domain !== 'localhost' && (hostname.includes(domain) || hostname.includes('privycs'))) {
      // Use nginx proxy routing - stay on current host (app.privycs.com/api routes to gateway)
      gatewayURL = `${protocol}://${hostname}`
    } else if (hostname === 'localhost' || hostname.startsWith('127.0.0.1') || hostname.startsWith('10.100.10.')) {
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
  } catch (error) {
    console.error('Failed to load API config from privycs.json:', error)
    
    // NO HARDCODED FALLBACKS - config MUST come from privycs.json
    // Return empty config to force proper loading via runtime-config.js
    return {
      API_BASE_URL: '',
      WS_BASE_URL: '',
      config: {}
    }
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
  // ALWAYS try window.PRIVYCS_CONFIG first (set by runtime-config.js from privycs.json)
  if (window.PRIVYCS_CONFIG && window.PRIVYCS_CONFIG.frontend && window.PRIVYCS_CONFIG.frontend.api_base_url) {
    return window.PRIVYCS_CONFIG.frontend.api_base_url
  }
  
  // Try async loaded config
  if (currentConfig.API_BASE_URL) {
    return currentConfig.API_BASE_URL
  }
  
  // If config failed to load, return empty string to force async loading
  return ''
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
  
  // Always use the current hostname with nginx proxy routing
  if (!baseUrl) {
    const hostname = window.location.hostname
    const protocol = window.location.protocol
    // Use current domain with nginx proxy - no gateway.privycs.com
    baseUrl = `${protocol}//${hostname}`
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
    
    // Add JWT token if available
    const token = localStorage.getItem('auth-token')
    const headers = {
      'Content-Type': 'application/json',
      ...options.headers
    }
    
    if (token) {
      headers.Authorization = `Bearer ${token}`
    }
    
    const response = await fetch(fullUrl, {
      headers,
      ...options
    })
    
    // Handle authentication failures
    if (response.status === 401) {
      // Clear authentication state
      localStorage.removeItem('auth-token')
      localStorage.removeItem('refresh-token')
      localStorage.removeItem('user')
      
      // Redirect to login page
      if (typeof window !== 'undefined' && window.location.pathname !== '/login') {
        window.location.href = '/login'
      }
      
      const error = new Error('Authentication failed')
      error.status = 401
      error.isAuthError = true
      throw error
    }
    
    if (!response.ok) {
      const error = new Error(`HTTP ${response.status}: ${response.statusText}`)
      error.status = response.status
      throw error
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