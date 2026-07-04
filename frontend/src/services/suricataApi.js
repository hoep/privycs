/**
 * Suricata IDS/IPS API Service
 * Handles all API calls for Suricata management
 *
 * CLAUDE.md Compliance:
 * - Admin-only endpoints (authentication required)
 * - Comprehensive error handling
 * - Input validation
 * - NO hardcoded values
 */

import { apiRequest } from '@/config/api'

const API_BASE = '/api/v1/admin/suricata'

/**
 * Get Suricata status for an agent
 * @param {string} agentId - Agent ID
 * @returns {Promise<Object>} Suricata status response
 * @example
 * {
 *   status: "success",
 *   data: {
 *     installed: true,
 *     service_running: true,
 *     version: "7.0.0",
 *     interface: "eth0",
 *     home_net: "10.8.0.0/24",
 *     mode: "ids",
 *     packets_per_second: 15234,
 *     drop_rate: 0.5,
 *     cpu_usage: 12.5,
 *     memory_usage_mb: 256,
 *     rules_loaded: 35000,
 *     rules_enabled: 32000,
 *     alerts_critical: 3,
 *     alerts_high: 12,
 *     alerts_medium: 45,
 *     alerts_low: 128
 *   }
 * }
 */
export async function getSuricataStatus(agentId) {
  if (!agentId) {
    throw new Error('Agent ID is required')
  }

  return await apiRequest(`${API_BASE}/status`, {
    method: 'GET',
    params: { agent_id: agentId }
  })
}

/**
 * Install Suricata on an agent
 * @param {string} agentId - Agent ID
 * @param {Object} config - Installation configuration
 * @param {string} config.interface - Network interface to monitor (e.g., "eth0")
 * @param {string} config.home_net - Home network CIDR (e.g., "10.8.0.0/24")
 * @param {string} [config.mode='ids'] - Operation mode: "ids" or "ips"
 * @returns {Promise<Object>} Installation response with session ID
 * @example
 * {
 *   status: "success",
 *   data: {
 *     session_id: "install-abc123",
 *     message: "Suricata installation started"
 *   }
 * }
 */
export async function installSuricata(agentId, config) {
  if (!agentId) {
    throw new Error('Agent ID is required')
  }

  if (!config.interface) {
    throw new Error('Interface is required')
  }

  if (!config.home_net) {
    throw new Error('Home network CIDR is required')
  }

  // Validate CIDR format
  if (!validateCIDR(config.home_net)) {
    throw new Error('Invalid CIDR format for home_net')
  }

  // Validate mode
  if (config.mode && !['ids', 'ips'].includes(config.mode)) {
    throw new Error('Mode must be "ids" or "ips"')
  }

  return await apiRequest(`${API_BASE}/install`, {
    method: 'POST',
    data: {
      agent_id: agentId,
      interface: config.interface,
      home_net: config.home_net,
      mode: config.mode || 'ids'
    }
  })
}

/**
 * Control Suricata service (start, stop, restart)
 * @param {string} agentId - Agent ID
 * @param {string} action - Service action: "start", "stop", or "restart"
 * @returns {Promise<Object>} Service control response
 */
export async function controlSuricataService(agentId, action) {
  if (!agentId) {
    throw new Error('Agent ID is required')
  }

  if (!['start', 'stop', 'restart'].includes(action)) {
    throw new Error('Action must be "start", "stop", or "restart"')
  }

  return await apiRequest(`${API_BASE}/${action}`, {
    method: 'POST',
    data: {
      agent_id: agentId
    }
  })
}

/**
 * Get Suricata alerts for an agent
 * @param {string} agentId - Agent ID
 * @param {Object} [filters] - Alert filters
 * @param {string} [filters.time_range] - Time range: "1h", "24h", "7d", "30d"
 * @param {string} [filters.severity] - Severity filter: "critical", "high", "medium", "low"
 * @param {string} [filters.category] - Category filter
 * @param {number} [filters.limit=100] - Maximum number of alerts to return
 * @param {number} [filters.offset=0] - Pagination offset
 * @returns {Promise<Object>} Alerts response
 * @example
 * {
 *   status: "success",
 *   data: {
 *     alerts: [
 *       {
 *         alert_id: "suricata-20251016150405-12345",
 *         timestamp: "2025-10-16T15:04:05Z",
 *         src_ip: "192.168.1.100",
 *         dest_ip: "10.8.0.1",
 *         signature: "ET EXPLOIT Possible SQL Injection",
 *         severity: "high",
 *         category: "web-application-attack",
 *         auto_ban_triggered: false
 *       }
 *     ],
 *     total: 245,
 *     limit: 100,
 *     offset: 0
 *   }
 * }
 */
export async function getSuricataAlerts(agentId, filters = {}) {
  if (!agentId) {
    throw new Error('Agent ID is required')
  }

  const params = {
    agent_id: agentId,
    limit: filters.limit || 100,
    offset: filters.offset || 0
  }

  if (filters.time_range) {
    params.time_range = filters.time_range
  }

  if (filters.severity) {
    params.severity = filters.severity
  }

  if (filters.category) {
    params.category = filters.category
  }

  return await apiRequest(`${API_BASE}/alerts`, {
    method: 'GET',
    params
  })
}

/**
 * Get Suricata statistics and analytics
 * @param {string} agentId - Agent ID
 * @param {string} [timeRange='24h'] - Time range: "1h", "24h", "7d", "30d"
 * @returns {Promise<Object>} Statistics response
 * @example
 * {
 *   status: "success",
 *   data: {
 *     time_range: "24h",
 *     total_alerts: 245,
 *     alerts_by_severity: {
 *       critical: 3,
 *       high: 45,
 *       medium: 97,
 *       low: 100
 *     },
 *     top_attacker_ips: [
 *       { ip: "192.168.1.100", count: 56 },
 *       { ip: "192.168.1.101", count: 32 }
 *     ],
 *     top_signatures: [
 *       { signature: "ET EXPLOIT SQL Injection", count: 78 },
 *       { signature: "ET SCAN Port Scan", count: 45 }
 *     ],
 *     auto_bans_triggered: 12
 *   }
 * }
 */
export async function getSuricataStatistics(agentId, timeRange = '24h') {
  if (!agentId) {
    throw new Error('Agent ID is required')
  }

  if (!['1h', '24h', '7d', '30d'].includes(timeRange)) {
    throw new Error('Invalid time range')
  }

  return await apiRequest(`${API_BASE}/statistics`, {
    method: 'GET',
    params: {
      agent_id: agentId,
      time_range: timeRange
    }
  })
}

/**
 * Update Suricata configuration
 * @param {string} agentId - Agent ID
 * @param {Object} config - Configuration updates (partial)
 * @param {boolean} [config.auto_ban_enabled] - Enable/disable auto-ban
 * @param {boolean} [config.auto_ban_critical] - Auto-ban critical alerts
 * @param {boolean} [config.auto_ban_high] - Auto-ban high severity alerts
 * @param {boolean} [config.auto_ban_medium] - Auto-ban medium severity alerts
 * @param {boolean} [config.auto_ban_low] - Auto-ban low severity alerts
 * @param {string} [config.ban_duration_critical] - Ban duration for critical (e.g., "168h")
 * @param {string} [config.ban_duration_high] - Ban duration for high (e.g., "24h")
 * @param {string} [config.ban_duration_medium] - Ban duration for medium
 * @param {string} [config.ban_duration_low] - Ban duration for low
 * @param {string[]} [config.auto_ban_categories] - Categories to auto-ban
 * @param {boolean} [config.respect_crowdsec_whitelist] - Respect CrowdSec whitelist
 * @returns {Promise<Object>} Configuration update response
 */
export async function updateSuricataConfig(agentId, config) {
  if (!agentId) {
    throw new Error('Agent ID is required')
  }

  // Validate duration format if provided
  const durationFields = [
    'ban_duration_critical',
    'ban_duration_high',
    'ban_duration_medium',
    'ban_duration_low'
  ]

  for (const field of durationFields) {
    if (config[field] && !validateDuration(config[field])) {
      throw new Error(`Invalid duration format for ${field}`)
    }
  }

  return await apiRequest(`${API_BASE}/config`, {
    method: 'POST',
    data: {
      agent_id: agentId,
      ...config
    }
  })
}

/**
 * Reload Suricata rules without restarting service
 * @param {string} agentId - Agent ID
 * @returns {Promise<Object>} Rule reload response
 */
export async function reloadSuricataRules(agentId) {
  if (!agentId) {
    throw new Error('Agent ID is required')
  }

  return await apiRequest(`${API_BASE}/reload-rules`, {
    method: 'POST',
    data: {
      agent_id: agentId
    }
  })
}

/**
 * Get real-time installation progress (WebSocket session)
 * @param {string} sessionId - Installation session ID
 * @returns {WebSocket} WebSocket connection for progress updates
 */
export function connectToInstallProgress(sessionId) {
  if (!sessionId) {
    throw new Error('Session ID is required')
  }

  // Auth is carried by the httpOnly auth-token cookie, which the browser sends
  // automatically on the same-origin WebSocket handshake. No token in the URL,
  // so the JWT is never leaked into access logs or browser history.
  const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const wsUrl = `${wsProtocol}//${window.location.host}${API_BASE}/stream/${sessionId}`

  return new WebSocket(wsUrl)
}

// ============================================================================
// VALIDATION HELPERS
// ============================================================================

/**
 * Validate CIDR notation (supports multiple CIDRs)
 * @param {string} cidr - CIDR to validate (can be comma/newline/semicolon separated)
 * @returns {boolean} True if valid
 */
export function validateCIDR(cidr) {
  if (!cidr || typeof cidr !== 'string') {
    return false
  }

  // Support multiple CIDRs separated by comma, semicolon, or newline
  const cidrs = cidr.split(/[,;\n]/).map(c => c.trim()).filter(c => c)

  if (cidrs.length === 0) {
    return false
  }

  // Validate each CIDR
  for (const singleCidr of cidrs) {
    if (!validateSingleCIDR(singleCidr)) {
      return false
    }
  }

  return true
}

/**
 * Validate single CIDR notation
 * @param {string} cidr - Single CIDR to validate
 * @returns {boolean} True if valid
 */
function validateSingleCIDR(cidr) {
  const cidrRegex = /^(\d{1,3}\.){3}\d{1,3}\/\d{1,2}$/
  if (!cidrRegex.test(cidr)) {
    return false
  }

  const [ip, mask] = cidr.split('/')
  const maskNum = parseInt(mask, 10)

  // Validate mask (0-32)
  if (maskNum < 0 || maskNum > 32) {
    return false
  }

  // Validate IP octets
  const octets = ip.split('.')
  for (const octet of octets) {
    const num = parseInt(octet, 10)
    if (num < 0 || num > 255) {
      return false
    }
  }

  return true
}

/**
 * Validate duration format (e.g., "24h", "7d", "168h")
 * @param {string} duration - Duration string
 * @returns {boolean} True if valid
 */
export function validateDuration(duration) {
  if (!duration || typeof duration !== 'string') {
    return false
  }

  // Format: number followed by unit (h, m, s, d)
  const durationRegex = /^\d+(h|m|s|d)$/
  return durationRegex.test(duration)
}

/**
 * Format severity for display
 * @param {string} severity - Severity level
 * @returns {Object} Severity display info
 */
export function formatSeverity(severity) {
  const severityMap = {
    critical: {
      label: 'Critical',
      color: 'error',
      bgColor: 'bg-error-100',
      textColor: 'text-error-800',
      badgeColor: 'bg-error-500',
      icon: 'ExclamationCircleIcon'
    },
    high: {
      label: 'High',
      color: 'warning',
      bgColor: 'bg-warning-100',
      textColor: 'text-warning-800',
      badgeColor: 'bg-warning-500',
      icon: 'ExclamationTriangleIcon'
    },
    medium: {
      label: 'Medium',
      color: 'warning',
      bgColor: 'bg-warning-100',
      textColor: 'text-warning-800',
      badgeColor: 'bg-warning-500',
      icon: 'InformationCircleIcon'
    },
    low: {
      label: 'Low',
      color: 'info',
      bgColor: 'bg-info-100',
      textColor: 'text-info-800',
      badgeColor: 'bg-info-500',
      icon: 'InformationCircleIcon'
    }
  }

  return severityMap[severity] || severityMap.medium
}

/**
 * Format category for display
 * @param {string} category - Category name
 * @returns {string} Formatted category
 */
export function formatCategory(category) {
  if (!category) return 'Unknown'

  // Convert kebab-case to Title Case
  return category
    .split('-')
    .map(word => word.charAt(0).toUpperCase() + word.slice(1))
    .join(' ')
}
