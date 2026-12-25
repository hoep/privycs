import { serverText, tr, translateAnswer } from '@/i18n'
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

    if (domain && domain !== 'localhost' && hostname.includes(domain)) {
      // Served via nginx on the configured domain: stay on the current host (nginx proxies /api to the gateway)
      gatewayURL = `${protocol}://${hostname}`
    } else {
      // Direct gateway access (localhost / dev / any host without nginx proxy):
      // talk to the gateway port on the current host -- no hardcoded subnet.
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
  // Use nginx proxy routing - relative URL to avoid Mixed Content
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

  // Email Configuration
  EMAIL_CONFIG: '/api/v1/email/config',
  EMAIL_TEST: '/api/v1/email/test',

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

// Fired after every successful write request, so long-lived components that
// show counts (the sidebar) can refresh without each page having to tell them.
export const API_MUTATION_EVENT = 'privycs:api-mutation'
const MUTATING_METHODS = new Set(['POST', 'PUT', 'PATCH', 'DELETE'])

const notifyApiMutation = (method) => {
  if (typeof window === 'undefined' || !method) return
  if (!MUTATING_METHODS.has(String(method).toUpperCase())) return
  window.dispatchEvent(new CustomEvent(API_MUTATION_EVENT, { detail: { method } }))
}

// Fetch wrapper with error handling and dynamic URL building
export const apiRequest = async (url, options = {}) => {
  try {
    let fullUrl = buildApiUrl(url)

    // Handle query parameters if provided
    if (options.params) {
      const queryParams = new URLSearchParams()
      Object.entries(options.params).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          queryParams.append(key, value)
        }
      })
      const queryString = queryParams.toString()
      if (queryString) {
        fullUrl = `${fullUrl}?${queryString}`
      }
    }

    // Authentication strategy: cookie-only.
    //   - The HttpOnly auth-token cookie authenticates every request (credentials:
    //     'include' below). It is never readable by JS.
    //   - The csrf-token cookie (JS-readable, set alongside auth-token at every
    //     login/refresh) is echoed back in X-CSRF-Token for the server's
    //     double-submit CSRF check.
    // The legacy Bearer-from-localStorage fallback was removed: no JWT is read from
    // localStorage anymore, closing the XSS token-extraction vector. A stale pre-
    // migration session (cookie absent) simply 401s once and is bounced to re-login.
    const csrfToken = document.cookie.split('; ')
      .find(row => row.startsWith('csrf-token='))
      ?.split('=')[1] || ''

    const headers = {
      'Content-Type': 'application/json',
      'X-Requested-With': 'XMLHttpRequest', // CSRF protection: browsers enforce CORS preflight for custom headers
      ...(csrfToken && { 'X-CSRF-Token': csrfToken }), // Double-submit CSRF token
      ...options.headers
    }

    // Merge options but ensure headers are not overwritten
    // Convert 'data' to 'body' if present (axios-style API)
    const { headers: optionsHeaders, data: requestData, params, responseType, withHeaders, ...restOptions } = options
    const fetchOptions = {
      ...restOptions,
      headers,
      credentials: 'include', // Send httpOnly cookies with every request
    }

    // If data is provided, stringify it to body
    if (requestData !== undefined) {
      fetchOptions.body = JSON.stringify(requestData)
    }

    const response = await fetch(fullUrl, fetchOptions)

    // Handle authentication failures - Auto-logout on token expiration
    if (response.status === 401) {
      // Clone response to read body without consuming it
      const responseClone = response.clone()
      let shouldAutoLogout = false

      try {
        const responseData = await responseClone.json()
        // Auto-logout on expired tokens
        if (responseData.message && (
            responseData.message.includes('expired') ||
            responseData.message.includes('invalid') ||
            responseData.message.includes('Unauthorized')
          )) {
          shouldAutoLogout = true
        }
      } catch (e) {
        // If we can't parse JSON, check response text
        try {
          const responseText = await responseClone.text()
          if (responseText && (
              responseText.includes('expired') ||
              responseText.includes('invalid') ||
              responseText.includes('Unauthorized')
            )) {
            shouldAutoLogout = true
          }
        } catch (textError) {
          // Assume token expiration if we can't read the response
          shouldAutoLogout = true
        }
      }

      if (shouldAutoLogout) {

        // If we're already on the login page, a redirect/reload here would create
        // an INFINITE reload loop whenever an unauthenticated boot request (e.g. a
        // theme/user-settings fetch fired on module load) returns 401. Just stop --
        // never redirect while already on /login. (Auth lives in httpOnly cookies;
        // there is no client-side token to clear.)
        const currentPath = typeof window !== 'undefined' ? window.location.pathname : ''
        if (currentPath.startsWith('/login')) {
          return
        }

        // Import auth store dynamically to avoid circular dependencies
        try {
          const { useAuthStore } = await import('@/stores/auth')
          const authStore = useAuthStore()
          authStore.silentLogout()
        } catch (importError) {
          console.error('Failed to import auth store for logout:', importError)
          // Fallback: redirect manually (auth is cookie-based; nothing to clear client-side)
          window.location.href = '/login'
        }

        return // Don't throw error, just logout silently
      }

      const error = new Error(tr('Authentication failed'))
      error.status = 401
      error.isAuthError = true
      throw error
    }

    if (!response.ok) {
      // Try to read error message from response body
      let errorMessage = response.statusText
      let errorCode
      let errorOutput
      try {
        const errorData = await response.json()
        errorCode = errorData.code
        errorOutput = errorData.output // what a failed command printed
        if (errorData.message) {
          errorMessage = errorData.message
        } else if (errorData.error) {
          errorMessage = errorData.error
        }
      } catch (e) {
        // If JSON parsing fails, try to read as text
        try {
          const errorText = await response.text()
          if (errorText) {
            errorMessage = errorText
          }
        } catch (textError) {
          // Use statusText as fallback
        }
      }

      const error = new Error(`HTTP ${response.status}: ${serverText(errorMessage)}`)
      error.status = response.status
      if (errorCode) error.code = errorCode
      if (errorOutput) error.output = errorOutput
      throw error
    }

    notifyApiMutation(fetchOptions.method)

    // Handle blob response type
    if (responseType === 'blob') {
      const blob = await response.blob()
      // withHeaders: for downloads that carry information in a header.
      return withHeaders ? { blob, headers: response.headers } : blob
    }

    // Handle 204 No Content (e.g. DELETE responses)
    if (response.status === 204) {
      return null
    }

    // Parse JSON response for API consumption
    const data = await response.json()
    return MUTATING_METHODS.has(String(fetchOptions.method).toUpperCase()) || data?.success !== undefined || data?.error ? translateAnswer(data) : data
  } catch (error) {
    // Don't log 404 errors - they are often expected (resource not found)
    if (error.status !== 404) {
      console.error('API Request Error:', error)
    }
    throw error
  }
}

// Export dynamic configuration getter
export const getCurrentConfig = () => currentConfig

export default API_ENDPOINTS
