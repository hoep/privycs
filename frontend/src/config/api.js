/**
 * API Configuration for Privycs Frontend
 * Manages API endpoints and base URLs for Gateway communication
 */

// Load configuration from privycs.json
let config = null
try {
  const response = await fetch('/config/privycs.json')
  if (response.ok) {
    config = await response.json()
  }
} catch (error) {
  console.warn('Could not load privycs.json config, using defaults')
}

// Get the current environment and host information dynamically
const hostname = window.location.hostname
const isDevelopment = import.meta.env.MODE === 'development'

// Gateway API Configuration - from config.json or fallback
const GATEWAY_PORT = config?.gateway?.port || import.meta.env.VITE_GATEWAY_PORT || 8090
const API_BASE_URL = config?.frontend?.api_base_url || `http://${hostname}:${GATEWAY_PORT}`

// WebSocket Configuration
const WS_BASE_URL = config?.frontend?.websocket_url || `ws://${hostname}:${GATEWAY_PORT}`

// API Endpoints
export const API_ENDPOINTS = {
  // Dashboard APIs
  DASHBOARD_STATS: `${API_BASE_URL}/api/dashboard/stats`,
  SERVERS: `${API_BASE_URL}/api/servers`,
  INTERFACES: `${API_BASE_URL}/api/interfaces`,
  
  // Agent Management
  AGENTS: `${API_BASE_URL}/api/agents`,
  METRICS: `${API_BASE_URL}/api/metrics`,
  COMMAND: `${API_BASE_URL}/api/command`,
  
  // System
  STATUS: `${API_BASE_URL}/api/status`,
  HEALTH: `${API_BASE_URL}/health`,
  
  // SSL Configuration
  SSL_CONFIG: `${API_BASE_URL}/api/v1/ssl/config`,
  SSL_TEST: `${API_BASE_URL}/api/v1/ssl/config/test`,
  SSL_CERTIFICATE_STATUS: (domain) => `${API_BASE_URL}/api/v1/ssl/certificate/${domain}/status`,
  SSL_CERTIFICATE_GENERATE: (domain) => `${API_BASE_URL}/api/v1/ssl/certificate/${domain}/generate`,
  
  // WebSocket Endpoints
  WS_METRICS: `${WS_BASE_URL}/ws/metrics`,
  WS_AGENT: `${WS_BASE_URL}/ws/agent`
}

// Helper function to build API URL
export const buildApiUrl = (endpoint) => {
  if (endpoint.startsWith('/')) {
    return `${API_BASE_URL}${endpoint}`
  }
  return endpoint
}

// Fetch wrapper with error handling
export const apiRequest = async (url, options = {}) => {
  try {
    const response = await fetch(buildApiUrl(url), {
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

// Export configuration
export const API_CONFIG = {
  BASE_URL: API_BASE_URL,
  WS_BASE_URL: WS_BASE_URL,
  GATEWAY_PORT,
  isDevelopment
}

export default API_ENDPOINTS